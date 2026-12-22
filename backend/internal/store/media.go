package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/jackc/pgx/v5"
)

func (s *Store) UpdateProfileMedia(ctx context.Context, kind, publicURL, objectKey string) (models.StudioProfile, error) {
	colURL, colKey := "avatar_url", "avatar_key"
	if kind == "logo" {
		colURL, colKey = "logo_url", "logo_key"
	}
	q := fmt.Sprintf(`UPDATE studio_profiles SET %s = $1, %s = $2 WHERE slug = 'default-demo'`, colURL, colKey)
	if _, err := s.pool.Exec(ctx, q, publicURL, objectKey); err != nil {
		return models.StudioProfile{}, err
	}
	return s.GetDefaultProfile(ctx)
}

func (s *Store) UpdateProjectBriefFile(ctx context.Context, projectID int64, publicURL, objectKey string) error {
	_, err := s.pool.Exec(ctx, `UPDATE projects SET brief_file_url = $2, brief_file_key = $3 WHERE id = $1`, projectID, publicURL, objectKey)
	return err
}

func (s *Store) CreateMediaAsset(ctx context.Context, m models.MediaAsset) (models.MediaAsset, error) {
	var out models.MediaAsset
	err := s.pool.QueryRow(ctx, `
		INSERT INTO media_assets (bucket, object_key, public_url, folder, original_name, content_type, size_bytes, project_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, bucket, object_key, public_url, folder, original_name, content_type, size_bytes, project_id, created_at
	`, m.Bucket, m.ObjectKey, m.PublicURL, m.Folder, m.OriginalName, m.ContentType, m.SizeBytes, m.ProjectID).Scan(
		&out.ID, &out.Bucket, &out.ObjectKey, &out.PublicURL, &out.Folder,
		&out.OriginalName, &out.ContentType, &out.SizeBytes, &out.ProjectID, &out.CreatedAt,
	)
	return out, err
}

func (s *Store) ListMediaAssets(ctx context.Context, projectID *int64, folder string) ([]models.MediaAsset, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, bucket, object_key, public_url, folder, original_name, content_type, size_bytes, project_id, created_at
		FROM media_assets
		WHERE ($1::bigint IS NULL OR project_id = $1)
		  AND ($2 = '' OR folder = $2)
		ORDER BY created_at DESC, id DESC
		LIMIT 100
	`, projectID, folder)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.MediaAsset, 0)
	for rows.Next() {
		var m models.MediaAsset
		if err := rows.Scan(
			&m.ID, &m.Bucket, &m.ObjectKey, &m.PublicURL, &m.Folder,
			&m.OriginalName, &m.ContentType, &m.SizeBytes, &m.ProjectID, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetMediaAsset(ctx context.Context, id int64) (models.MediaAsset, error) {
	var m models.MediaAsset
	err := s.pool.QueryRow(ctx, `
		SELECT id, bucket, object_key, public_url, folder, original_name, content_type, size_bytes, project_id, created_at
		FROM media_assets WHERE id = $1
	`, id).Scan(
		&m.ID, &m.Bucket, &m.ObjectKey, &m.PublicURL, &m.Folder,
		&m.OriginalName, &m.ContentType, &m.SizeBytes, &m.ProjectID, &m.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return m, ErrNotFound
	}
	return m, err
}

func (s *Store) DeleteMediaAsset(ctx context.Context, id int64) (models.MediaAsset, error) {
	m, err := s.GetMediaAsset(ctx, id)
	if err != nil {
		return m, err
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM media_assets WHERE id = $1`, id); err != nil {
		return models.MediaAsset{}, err
	}
	return m, nil
}
