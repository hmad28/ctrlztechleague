package storage

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var (
	ErrStorageDisabled  = errors.New("R2 object storage belum dikonfigurasi")
	ErrUnsupportedType  = errors.New("format file tidak didukung")
	ErrFileTooLarge     = errors.New("ukuran file melebihi batas")
)

const (
	FolderAvatars      = "studio/avatars"
	FolderLogos        = "studio/logos"
	FolderBriefs       = "briefs"
	FolderChat         = "chat"
	FolderChangeOrders = "change-orders"
)

type R2Config struct {
	AccountID       string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	PublicBaseURL   string
}

type UploadResult struct {
	Bucket      string `json:"bucket"`
	ObjectKey   string `json:"object_key"`
	PublicURL   string `json:"public_url"`
	Folder      string `json:"folder"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
}

type R2Client struct {
	client        *s3.Client
	bucket        string
	publicBaseURL string
}

func NewR2Client(cfg R2Config) *R2Client {
	if strings.TrimSpace(cfg.AccountID) == "" ||
		strings.TrimSpace(cfg.AccessKeyID) == "" ||
		strings.TrimSpace(cfg.SecretAccessKey) == "" ||
		strings.TrimSpace(cfg.Bucket) == "" {
		return nil
	}

	endpoint := fmt.Sprintf("https://%s.r2.cloudflarestorage.com", strings.TrimSpace(cfg.AccountID))
	awsCfg := aws.Config{
		Region:                     "auto",
		Credentials:                credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	}
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	})

	return &R2Client{
		client:        client,
		bucket:        strings.TrimSpace(cfg.Bucket),
		publicBaseURL: strings.TrimRight(cfg.PublicBaseURL, "/"),
	}
}

func (r *R2Client) Enabled() bool {
	return r != nil && r.client != nil
}

func (r *R2Client) Bucket() string {
	if r == nil {
		return ""
	}
	return r.bucket
}

// BuildObjectKey menyusun path objek rapi di R2:
// - Profil studio: studio/avatars/<YYYYMMDD>-<rand>.<ext> | studio/logos/<YYYYMMDD>-<rand>.<ext>
// - Dokumen proyek: projects/<projectID>/<subFolder>/<YYYYMMDD>-<rand>.<ext>
func BuildObjectKey(folder string, projectID *int64, ext string, now time.Time) (string, string, error) {
	ext = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
	if ext == "" {
		ext = "bin"
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	name := fmt.Sprintf("%s-%s.%s", now.UTC().Format("20060102"), hex.EncodeToString(b), ext)

	cleanFolder := strings.Trim(folder, "/")
	if projectID != nil {
		cleanFolder = fmt.Sprintf("projects/%d/%s", *projectID, strings.TrimPrefix(cleanFolder, fmt.Sprintf("projects/%d/", *projectID)))
	}
	return cleanFolder + "/" + name, cleanFolder, nil
}

// ValidateMedia memeriksa magic bytes & ekstensi agar hanya tipe aman yang masuk ke R2.
func ValidateMedia(kind string, filename string, data []byte) (contentType string, ext string, err error) {
	maxBytes := int64(5 << 20) // 5 MB untuk dokumen/lampiran
	if kind == "avatar" || kind == "logo" {
		maxBytes = 3 << 20 // 3 MB untuk gambar profil/logo
	}
	if int64(len(data)) > maxBytes || len(data) == 0 {
		return "", "", ErrFileTooLarge
	}

	detected := http.DetectContentType(data)
	origExt := strings.ToLower(filepath.Ext(filename))

	switch {
	case detected == "image/jpeg":
		return "image/jpeg", "jpg", nil
	case detected == "image/png":
		return "image/png", "png", nil
	case detected == "image/webp":
		return "image/webp", "webp", nil
	case kind != "avatar" && kind != "logo" && (detected == "application/pdf" || (origExt == ".pdf" && bytes.HasPrefix(data, []byte("%PDF-")))):
		return "application/pdf", "pdf", nil
	case kind != "avatar" && kind != "logo" && strings.HasPrefix(detected, "text/plain") && (origExt == ".txt" || origExt == ".md" || origExt == ".csv" || origExt == ""):
		if origExt == ".md" {
			return "text/markdown; charset=utf-8", "md", nil
		}
		return "text/plain; charset=utf-8", "txt", nil
	default:
		return "", "", ErrUnsupportedType
	}
}

func (r *R2Client) Upload(ctx context.Context, folder string, projectID *int64, filename string, kind string, data []byte) (UploadResult, error) {
	if !r.Enabled() {
		return UploadResult{}, ErrStorageDisabled
	}
	ct, ext, err := ValidateMedia(kind, filename, data)
	if err != nil {
		return UploadResult{}, err
	}
	key, resolvedFolder, err := BuildObjectKey(folder, projectID, ext, time.Now())
	if err != nil {
		return UploadResult{}, err
	}

	_, err = r.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:       aws.String(r.bucket),
		Key:          aws.String(key),
		Body:         bytes.NewReader(data),
		ContentType:  aws.String(ct),
		CacheControl: aws.String("public, max-age=31536000, immutable"),
	})
	if err != nil {
		return UploadResult{}, err
	}

	pubURL := key
	if r.publicBaseURL != "" {
		pubURL = r.publicBaseURL + "/" + key
	}

	return UploadResult{
		Bucket:      r.bucket,
		ObjectKey:   key,
		PublicURL:   pubURL,
		Folder:      resolvedFolder,
		ContentType: ct,
		SizeBytes:   int64(len(data)),
	}, nil
}

func (r *R2Client) Delete(ctx context.Context, objectKey string) error {
	if !r.Enabled() || strings.TrimSpace(objectKey) == "" {
		return nil
	}
	_, err := r.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(objectKey),
	})
	return err
}
