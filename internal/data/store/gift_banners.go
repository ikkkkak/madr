package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

// listActiveGiftBanners returns active gift banners ordered by position then created_at.
func listActiveGiftBanners(ctx context.Context, q *db.DB) ([]db.GiftBanner, error) {
	rows, err := q.Pool.Query(ctx, `
SELECT id, title, subtitle, image_url, gender, product_type_id, position, active, created_at, updated_at
FROM gift_banners
WHERE active = true
ORDER BY position, created_at`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []db.GiftBanner
	for rows.Next() {
		var b db.GiftBanner
		if err := rows.Scan(
			&b.ID,
			&b.Title,
			&b.Subtitle,
			&b.ImageURL,
			&b.Gender,
			&b.ProductTypeID,
			&b.Position,
			&b.Active,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

// createGiftBanner inserts a new gift banner row.
func createGiftBanner(ctx context.Context, q *db.DB, title, subtitle *string, imageURL string, gender *string, productTypeID *uuid.UUID, position int32, active bool) (*db.GiftBanner, error) {
	row := q.Pool.QueryRow(ctx, `
INSERT INTO gift_banners (title, subtitle, image_url, gender, product_type_id, position, active)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, title, subtitle, image_url, gender, product_type_id, position, active, created_at, updated_at`,
		title, subtitle, imageURL, gender, productTypeID, position, active,
	)
	var b db.GiftBanner
	if err := row.Scan(
		&b.ID,
		&b.Title,
		&b.Subtitle,
		&b.ImageURL,
		&b.Gender,
		&b.ProductTypeID,
		&b.Position,
		&b.Active,
		&b.CreatedAt,
		&b.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &b, nil
}

// listGiftBannersAdmin returns all gift banners for admin listing.
func listGiftBannersAdmin(ctx context.Context, q *db.DB, limit, offset int32) ([]db.GiftBanner, error) {
	rows, err := q.Pool.Query(ctx, `
SELECT id, title, subtitle, image_url, gender, product_type_id, position, active, created_at, updated_at
FROM gift_banners
ORDER BY position, created_at DESC
LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []db.GiftBanner
	for rows.Next() {
		var b db.GiftBanner
		if err := rows.Scan(
			&b.ID,
			&b.Title,
			&b.Subtitle,
			&b.ImageURL,
			&b.Gender,
			&b.ProductTypeID,
			&b.Position,
			&b.Active,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

// updateGiftBanner updates mutable fields on a gift banner.
func updateGiftBanner(ctx context.Context, q *db.DB, id uuid.UUID, title, subtitle, imageURL, gender *string, productTypeID *uuid.UUID, position *int32, active *bool) (*db.GiftBanner, error) {
	row := q.Pool.QueryRow(ctx, `
UPDATE gift_banners
SET
  title          = COALESCE($2, title),
  subtitle       = COALESCE($3, subtitle),
  image_url      = COALESCE($4, image_url),
  gender         = COALESCE($5, gender),
  product_type_id = COALESCE($6, product_type_id),
  position       = COALESCE($7, position),
  active         = COALESCE($8, active),
  updated_at     = now()
WHERE id = $1
RETURNING id, title, subtitle, image_url, gender, product_type_id, position, active, created_at, updated_at`,
		id, title, subtitle, imageURL, gender, productTypeID, position, active,
	)
	var b db.GiftBanner
	if err := row.Scan(
		&b.ID,
		&b.Title,
		&b.Subtitle,
		&b.ImageURL,
		&b.Gender,
		&b.ProductTypeID,
		&b.Position,
		&b.Active,
		&b.CreatedAt,
		&b.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &b, nil
}

