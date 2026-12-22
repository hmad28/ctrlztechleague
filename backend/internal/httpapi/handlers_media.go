package httpapi

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/hmad28/ctrlztechleague/backend/internal/storage"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
)

func (s *Server) uploadProfileMedia(c fiber.Ctx) error {
	if s.storage == nil || !s.storage.Enabled() {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error": "Cloudflare R2 storage belum dikonfigurasi (R2_ACCESS_KEY_ID / R2_SECRET_ACCESS_KEY kosong)",
		})
	}

	kind := strings.ToLower(strings.TrimSpace(c.FormValue("kind")))
	if kind == "" {
		kind = "avatar"
	}
	if kind != "avatar" && kind != "logo" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "kind harus avatar atau logo"})
	}

	fh, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "file gambar wajib diunggah (field: file)"})
	}
	data, err := readUploadedBytes(fh, 3<<20)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	folder := storage.FolderAvatars
	if kind == "logo" {
		folder = storage.FolderLogos
	}

	ctx := c.Context()
	prevProfile, _ := s.store.GetDefaultProfile(ctx)

	up, err := s.storage.Upload(ctx, folder, nil, fh.Filename, kind, data)
	if err != nil {
		return mapStorageError(c, err)
	}

	// Hapus file lama di R2 agar tidak ada file orphan di bucket
	oldKey := prevProfile.AvatarKey
	if kind == "logo" {
		oldKey = prevProfile.LogoKey
	}
	if oldKey != "" && oldKey != up.ObjectKey {
		_ = s.storage.Delete(ctx, oldKey)
	}

	profile, err := s.store.UpdateProfileMedia(ctx, kind, up.PublicURL, up.ObjectKey)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	asset, _ := s.store.CreateMediaAsset(ctx, models.MediaAsset{
		Bucket:       up.Bucket,
		ObjectKey:    up.ObjectKey,
		PublicURL:    up.PublicURL,
		Folder:       up.Folder,
		OriginalName: fh.Filename,
		ContentType:  up.ContentType,
		SizeBytes:    up.SizeBytes,
	})

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"profile": profile,
		"asset":   asset,
	})
}

func (s *Server) uploadProjectAttachment(c fiber.Ctx) error {
	if s.storage == nil || !s.storage.Enabled() {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error": "Cloudflare R2 storage belum dikonfigurasi",
		})
	}

	ctx := c.Context()
	proj, err := s.store.GetProjectByIDOrSlug(ctx, c.Params("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	kind := strings.ToLower(strings.TrimSpace(c.FormValue("kind")))
	if kind == "" {
		kind = "chat"
	}
	if kind != "brief" && kind != "chat" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "kind harus brief atau chat"})
	}

	fh, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "file wajib diunggah (field: file)"})
	}
	data, err := readUploadedBytes(fh, 5<<20)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	subFolder := storage.FolderChat
	if kind == "brief" {
		subFolder = storage.FolderBriefs
	}

	up, err := s.storage.Upload(ctx, subFolder, &proj.ID, fh.Filename, kind, data)
	if err != nil {
		return mapStorageError(c, err)
	}

	if kind == "brief" {
		if proj.BriefFileKey != "" && proj.BriefFileKey != up.ObjectKey {
			_ = s.storage.Delete(ctx, proj.BriefFileKey)
		}
		_ = s.store.UpdateProjectBriefFile(ctx, proj.ID, up.PublicURL, up.ObjectKey)
	}

	asset, err := s.store.CreateMediaAsset(ctx, models.MediaAsset{
		Bucket:       up.Bucket,
		ObjectKey:    up.ObjectKey,
		PublicURL:    up.PublicURL,
		Folder:       up.Folder,
		OriginalName: fh.Filename,
		ContentType:  up.ContentType,
		SizeBytes:    up.SizeBytes,
		ProjectID:    &proj.ID,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"asset": asset,
	})
}

func (s *Server) listMediaAssets(c fiber.Ctx) error {
	var projectID *int64
	if raw := strings.TrimSpace(c.Query("project_id")); raw != "" {
		if p, err := s.store.GetProjectByIDOrSlug(c.Context(), raw); err == nil {
			projectID = &p.ID
		} else {
			return c.JSON(fiber.Map{"assets": []models.MediaAsset{}})
		}
	}
	folder := strings.TrimSpace(c.Query("folder"))
	items, err := s.store.ListMediaAssets(c.Context(), projectID, folder)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"assets": items})
}

func (s *Server) deleteMediaAsset(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id media tidak valid"})
	}
	asset, err := s.store.DeleteMediaAsset(c.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "aset media tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if s.storage != nil && s.storage.Enabled() {
		_ = s.storage.Delete(c.Context(), asset.ObjectKey)
	}
	return c.JSON(fiber.Map{"deleted": true, "object_key": asset.ObjectKey})
}

func readUploadedBytes(fh *multipart.FileHeader, maxBytes int64) ([]byte, error) {
	if fh.Size > maxBytes {
		return nil, fmt.Errorf("ukuran file maksimal %d MB", maxBytes>>20)
	}
	f, err := fh.Open()
	if err != nil {
		return nil, fmt.Errorf("gagal membuka file")
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("gagal membaca file")
	}
	if int64(len(data)) > maxBytes || len(data) == 0 {
		return nil, fmt.Errorf("ukuran file tidak valid (maksimal %d MB)", maxBytes>>20)
	}
	return data, nil
}

func mapStorageError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, storage.ErrStorageDisabled):
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, storage.ErrUnsupportedType), errors.Is(err, storage.ErrFileTooLarge):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "gagal mengunggah ke R2: " + err.Error()})
	}
}
