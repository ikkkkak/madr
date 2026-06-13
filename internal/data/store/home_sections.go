package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func listHomeSections(ctx context.Context, q *db.DB, includeInactive bool) ([]db.HomeSection, error) {
	query := `SELECT id, title_en, title_fr, title_ar, description_en, description_fr, description_ar, banner_image_url, "order", is_active, created_at, updated_at
FROM home_sections`
	if !includeInactive {
		query += ` WHERE is_active = true`
	}
	query += ` ORDER BY "order", created_at`

	rows, err := q.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.HomeSection
	for rows.Next() {
		var s db.HomeSection
		if err := rows.Scan(&s.ID, &s.TitleEn, &s.TitleFr, &s.TitleAr, &s.DescriptionEn, &s.DescriptionFr, &s.DescriptionAr, &s.BannerImageURL, &s.Order, &s.IsActive, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func getHomeSectionByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.HomeSection, error) {
	var s db.HomeSection
	err := q.Pool.QueryRow(ctx, `SELECT id, title_en, title_fr, title_ar, description_en, description_fr, description_ar, banner_image_url, "order", is_active, created_at, updated_at
FROM home_sections WHERE id = $1`, id).
		Scan(&s.ID, &s.TitleEn, &s.TitleFr, &s.TitleAr, &s.DescriptionEn, &s.DescriptionFr, &s.DescriptionAr, &s.BannerImageURL, &s.Order, &s.IsActive, &s.CreatedAt, &s.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &s, err
}

func createHomeSection(ctx context.Context, q *db.DB, s *db.HomeSection) (*db.HomeSection, error) {
	var out db.HomeSection
	err := q.Pool.QueryRow(ctx, `INSERT INTO home_sections
  (title_en, title_fr, title_ar, description_en, description_fr, description_ar, banner_image_url, "order", is_active)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
RETURNING id, title_en, title_fr, title_ar, description_en, description_fr, description_ar, banner_image_url, "order", is_active, created_at, updated_at`,
		s.TitleEn, s.TitleFr, s.TitleAr, s.DescriptionEn, s.DescriptionFr, s.DescriptionAr, s.BannerImageURL, s.Order, s.IsActive).
		Scan(&out.ID, &out.TitleEn, &out.TitleFr, &out.TitleAr, &out.DescriptionEn, &out.DescriptionFr, &out.DescriptionAr, &out.BannerImageURL, &out.Order, &out.IsActive, &out.CreatedAt, &out.UpdatedAt)
	return &out, err
}

func updateHomeSection(ctx context.Context, q *db.DB, s *db.HomeSection) (*db.HomeSection, error) {
	var out db.HomeSection
	err := q.Pool.QueryRow(ctx, `UPDATE home_sections SET
  title_en = $2,
  title_fr = $3,
  title_ar = $4,
  description_en = $5,
  description_fr = $6,
  description_ar = $7,
  banner_image_url = $8,
  "order" = $9,
  is_active = $10
WHERE id = $1
RETURNING id, title_en, title_fr, title_ar, description_en, description_fr, description_ar, banner_image_url, "order", is_active, created_at, updated_at`,
		s.ID, s.TitleEn, s.TitleFr, s.TitleAr, s.DescriptionEn, s.DescriptionFr, s.DescriptionAr, s.BannerImageURL, s.Order, s.IsActive).
		Scan(&out.ID, &out.TitleEn, &out.TitleFr, &out.TitleAr, &out.DescriptionEn, &out.DescriptionFr, &out.DescriptionAr, &out.BannerImageURL, &out.Order, &out.IsActive, &out.CreatedAt, &out.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &out, err
}

func deleteHomeSection(ctx context.Context, q *db.DB, id uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM home_sections WHERE id = $1`, id)
	return err
}

func listHomeSectionProducts(ctx context.Context, q *db.DB, sectionID uuid.UUID) ([]db.HomeSectionProduct, error) {
	rows, err := q.Pool.Query(ctx, `SELECT home_section_id, product_id, position, created_at
FROM home_section_products WHERE home_section_id = $1 ORDER BY position, created_at`, sectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.HomeSectionProduct
	for rows.Next() {
		var r db.HomeSectionProduct
		if err := rows.Scan(&r.HomeSectionID, &r.ProductID, &r.Position, &r.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func listHomeSectionProductCards(ctx context.Context, q *db.DB, sectionID uuid.UUID) ([]db.HomeSectionProductCard, error) {
	rows, err := q.Pool.Query(ctx, `SELECT
  p.id,
  p.name,
  p.description,
  p.gender,
  p.base_price_cents,
  p.currency,
  (SELECT url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.position ASC, pi.created_at ASC LIMIT 1) AS main_image_url,
  COALESCE(p.gravure_enabled, false)
FROM home_section_products hsp
JOIN products p ON p.id = hsp.product_id
WHERE hsp.home_section_id = $1 AND p.deleted_at IS NULL AND p.is_active = true
ORDER BY hsp.position, hsp.created_at`, sectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.HomeSectionProductCard
	for rows.Next() {
		var c db.HomeSectionProductCard
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.Gender, &c.BasePriceCents, &c.Currency, &c.MainImageURL, &c.GravureEnabled); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func setHomeSectionProducts(ctx context.Context, q *db.DB, sectionID uuid.UUID, productIDs []uuid.UUID) error {
	tx, err := q.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM home_section_products WHERE home_section_id = $1`, sectionID); err != nil {
		return err
	}
	for i, pid := range productIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO home_section_products (home_section_id, product_id, position) VALUES ($1,$2,$3)`,
			sectionID, pid, i); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

