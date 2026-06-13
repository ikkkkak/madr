package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func listActiveBanners(ctx context.Context, q *db.DB) ([]db.Banner, error) {
	rows, err := q.Pool.Query(ctx, `
SELECT id, title, image_url, link_url, position, active, start_at, end_at, created_at, updated_at
FROM banners
WHERE active = true
  AND (start_at IS NULL OR start_at <= now())
  AND (end_at IS NULL OR end_at >= now())
ORDER BY position, created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.Banner
	for rows.Next() {
		var b db.Banner
		if err := rows.Scan(&b.ID, &b.Title, &b.ImageURL, &b.LinkURL, &b.Position, &b.Active, &b.StartAt, &b.EndAt, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

func createBanner(ctx context.Context, q *db.DB, title *string, imageURL string, linkURL *string, position int32, active bool) (*db.Banner, error) {
	row := q.Pool.QueryRow(ctx, `
INSERT INTO banners (title, image_url, link_url, position, active)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, title, image_url, link_url, position, active, start_at, end_at, created_at, updated_at`,
		title, imageURL, linkURL, position, active,
	)
	var b db.Banner
	if err := row.Scan(&b.ID, &b.Title, &b.ImageURL, &b.LinkURL, &b.Position, &b.Active, &b.StartAt, &b.EndAt, &b.CreatedAt, &b.UpdatedAt); err != nil {
		return nil, err
	}
	return &b, nil
}

func listBannersAdmin(ctx context.Context, q *db.DB, limit, offset int32) ([]db.Banner, error) {
	rows, err := q.Pool.Query(ctx, `
SELECT id, title, image_url, link_url, position, active, start_at, end_at, created_at, updated_at
FROM banners
ORDER BY position, created_at DESC
LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.Banner
	for rows.Next() {
		var b db.Banner
		if err := rows.Scan(&b.ID, &b.Title, &b.ImageURL, &b.LinkURL, &b.Position, &b.Active, &b.StartAt, &b.EndAt, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

// updateBanner updates mutable fields on a banner.
func updateBanner(ctx context.Context, q *db.DB, id uuid.UUID, title, imageURL, linkURL *string, position *int32, active *bool) (*db.Banner, error) {
	row := q.Pool.QueryRow(ctx, `
UPDATE banners
SET
  title     = COALESCE($2, title),
  image_url = COALESCE($3, image_url),
  link_url  = COALESCE($4, link_url),
  position  = COALESCE($5, position),
  active    = COALESCE($6, active),
  updated_at = now()
WHERE id = $1
RETURNING id, title, image_url, link_url, position, active, start_at, end_at, created_at, updated_at`,
		id, title, imageURL, linkURL, position, active,
	)
	var b db.Banner
	if err := row.Scan(&b.ID, &b.Title, &b.ImageURL, &b.LinkURL, &b.Position, &b.Active, &b.StartAt, &b.EndAt, &b.CreatedAt, &b.UpdatedAt); err != nil {
		return nil, err
	}
	return &b, nil
}
