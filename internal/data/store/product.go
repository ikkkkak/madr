package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func getProductByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.Product, error) {
	var p db.Product
	err := q.Pool.QueryRow(ctx, `SELECT id, sku, name, name_en, name_fr, name_ar, slug, description, description_en, description_fr, description_ar, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, gift_wrap_available, is_active, is_best_seller, metadata, created_at, updated_at, deleted_at FROM products WHERE id = $1 AND deleted_at IS NULL`, id).Scan(
		&p.ID, &p.Sku, &p.Name, &p.NameEn, &p.NameFr, &p.NameAr, &p.Slug, &p.Description, &p.DescriptionEn, &p.DescriptionFr, &p.DescriptionAr, &p.ProductTypeID, &p.Gender, &p.BasePriceCents, &p.Currency, &p.AvailableQty, &p.GravureEnabled, &p.GiftWrapAvailable, &p.IsActive, &p.IsBestSeller, &p.Metadata, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt)
	if err != nil && isUndefinedColumn(err) {
		// Backward compatible path: DB not migrated yet.
		err = q.Pool.QueryRow(ctx, `SELECT id, sku, name, slug, description, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, gift_wrap_available, is_active, is_best_seller, metadata, created_at, updated_at, deleted_at FROM products WHERE id = $1 AND deleted_at IS NULL`, id).Scan(
			&p.ID, &p.Sku, &p.Name, &p.Slug, &p.Description, &p.ProductTypeID, &p.Gender, &p.BasePriceCents, &p.Currency, &p.AvailableQty, &p.GravureEnabled, &p.GiftWrapAvailable, &p.IsActive, &p.IsBestSeller, &p.Metadata, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt)
	}
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &p, err
}

func getProductBySlug(ctx context.Context, q *db.DB, slug string) (*db.Product, error) {
	var p db.Product
	err := q.Pool.QueryRow(ctx, `SELECT id, sku, name, name_en, name_fr, name_ar, slug, description, description_en, description_fr, description_ar, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, gift_wrap_available, is_active, is_best_seller, metadata, created_at, updated_at, deleted_at FROM products WHERE slug = $1 AND deleted_at IS NULL`, slug).Scan(
		&p.ID, &p.Sku, &p.Name, &p.NameEn, &p.NameFr, &p.NameAr, &p.Slug, &p.Description, &p.DescriptionEn, &p.DescriptionFr, &p.DescriptionAr, &p.ProductTypeID, &p.Gender, &p.BasePriceCents, &p.Currency, &p.AvailableQty, &p.GravureEnabled, &p.GiftWrapAvailable, &p.IsActive, &p.IsBestSeller, &p.Metadata, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt)
	if err != nil && isUndefinedColumn(err) {
		err = q.Pool.QueryRow(ctx, `SELECT id, sku, name, slug, description, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, gift_wrap_available, is_active, is_best_seller, metadata, created_at, updated_at, deleted_at FROM products WHERE slug = $1 AND deleted_at IS NULL`, slug).Scan(
			&p.ID, &p.Sku, &p.Name, &p.Slug, &p.Description, &p.ProductTypeID, &p.Gender, &p.BasePriceCents, &p.Currency, &p.AvailableQty, &p.GravureEnabled, &p.GiftWrapAvailable, &p.IsActive, &p.IsBestSeller, &p.Metadata, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt)
	}
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &p, err
}

func listProducts(ctx context.Context, q *db.DB, productTypeID *uuid.UUID, gender *string, minPrice, maxPrice *int32, query *string, limit, offset int32) ([]db.Product, error) {
	sql := `SELECT id, sku, name, name_en, name_fr, name_ar, slug, description, description_en, description_fr, description_ar, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, gift_wrap_available, is_active, is_best_seller, metadata, created_at, updated_at, deleted_at FROM products WHERE deleted_at IS NULL AND is_active = true`
	args := []interface{}{}
	n := 1
	if productTypeID != nil {
		sql += ` AND product_type_id = $` + fmt.Sprint(n)
		args = append(args, *productTypeID)
		n++
	}
	if gender != nil {
		sql += ` AND gender = $` + fmt.Sprint(n)
		args = append(args, *gender)
		n++
	}
	if minPrice != nil {
		sql += ` AND base_price_cents >= $` + fmt.Sprint(n)
		args = append(args, *minPrice)
		n++
	}
	if maxPrice != nil {
		sql += ` AND base_price_cents <= $` + fmt.Sprint(n)
		args = append(args, *maxPrice)
		n++
	}
	if query != nil && *query != "" {
		sql += ` AND (name ILIKE $` + fmt.Sprint(n) + ` OR description ILIKE $` + fmt.Sprint(n) + `)`
		args = append(args, "%"+*query+"%")
		n++
	}
	sql += ` ORDER BY created_at DESC LIMIT $` + fmt.Sprint(n) + ` OFFSET $` + fmt.Sprint(n+1)
	args = append(args, limit, offset)
	rows, err := q.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.Product
	for rows.Next() {
		var p db.Product
		if err := rows.Scan(&p.ID, &p.Sku, &p.Name, &p.NameEn, &p.NameFr, &p.NameAr, &p.Slug, &p.Description, &p.DescriptionEn, &p.DescriptionFr, &p.DescriptionAr, &p.ProductTypeID, &p.Gender, &p.BasePriceCents, &p.Currency, &p.AvailableQty, &p.GravureEnabled, &p.GiftWrapAvailable, &p.IsActive, &p.IsBestSeller, &p.Metadata, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func createProduct(ctx context.Context, q *db.DB, p *db.Product) (*db.Product, error) {
	metadata := p.Metadata
	if metadata == nil || len(metadata) == 0 {
		metadata = []byte("{}")
	}
	err := q.Pool.QueryRow(ctx, `INSERT INTO products (sku, name, name_en, name_fr, name_ar, slug, description, description_en, description_fr, description_ar, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, gift_wrap_available, is_active, is_best_seller, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, COALESCE($14, 'MRU'), $15, COALESCE($16, false), COALESCE($17, true), COALESCE($18, true), COALESCE($19, false), $20::jsonb)
		RETURNING id, sku, name, name_en, name_fr, name_ar, slug, description, description_en, description_fr, description_ar, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, gift_wrap_available, is_active, is_best_seller, metadata, created_at, updated_at, deleted_at`,
		p.Sku, p.Name, p.NameEn, p.NameFr, p.NameAr, p.Slug, p.Description, p.DescriptionEn, p.DescriptionFr, p.DescriptionAr, p.ProductTypeID, p.Gender, p.BasePriceCents, p.Currency, p.AvailableQty, p.GravureEnabled, p.GiftWrapAvailable, p.IsActive, p.IsBestSeller, metadata).Scan(
		&p.ID, &p.Sku, &p.Name, &p.NameEn, &p.NameFr, &p.NameAr, &p.Slug, &p.Description, &p.DescriptionEn, &p.DescriptionFr, &p.DescriptionAr, &p.ProductTypeID, &p.Gender, &p.BasePriceCents, &p.Currency, &p.AvailableQty, &p.GravureEnabled, &p.GiftWrapAvailable, &p.IsActive, &p.IsBestSeller, &p.Metadata, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt)
	return p, err
}

func getProductVariantByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.ProductVariant, error) {
	var v db.ProductVariant
	err := q.Pool.QueryRow(ctx, `SELECT id, product_id, name, price_cents, sku, available_qty, created_at, updated_at FROM product_variants WHERE id = $1`, id).Scan(
		&v.ID, &v.ProductID, &v.Name, &v.PriceCents, &v.Sku, &v.AvailableQty, &v.CreatedAt, &v.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &v, err
}

func listProductVariantsByProductID(ctx context.Context, q *db.DB, productID uuid.UUID) ([]db.ProductVariant, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, product_id, name, price_cents, sku, available_qty, created_at, updated_at FROM product_variants WHERE product_id = $1 ORDER BY price_cents`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.ProductVariant
	for rows.Next() {
		var v db.ProductVariant
		if err := rows.Scan(&v.ID, &v.ProductID, &v.Name, &v.PriceCents, &v.Sku, &v.AvailableQty, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func createProductVariant(ctx context.Context, q *db.DB, productID uuid.UUID, name string, priceCents int32, sku *string, availableQty *int32) (*db.ProductVariant, error) {
	var v db.ProductVariant
	err := q.Pool.QueryRow(ctx, `INSERT INTO product_variants (product_id, name, price_cents, sku, available_qty) VALUES ($1, $2, $3, $4, $5) RETURNING id, product_id, name, price_cents, sku, available_qty, created_at, updated_at`,
		productID, name, priceCents, sku, availableQty).Scan(&v.ID, &v.ProductID, &v.Name, &v.PriceCents, &v.Sku, &v.AvailableQty, &v.CreatedAt, &v.UpdatedAt)
	return &v, err
}

func getProductTypeByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.ProductType, error) {
	var t db.ProductType
	err := q.Pool.QueryRow(ctx, `SELECT id, name, name_en, name_fr, name_ar, label, label_en, label_fr, label_ar, banner_image_url, image_url, description, description_en, description_fr, description_ar, gender, created_at FROM product_types WHERE id = $1`, id).
		Scan(&t.ID, &t.Name, &t.NameEn, &t.NameFr, &t.NameAr, &t.Label, &t.LabelEn, &t.LabelFr, &t.LabelAr, &t.BannerImageURL, &t.ImageURL, &t.Description, &t.DescriptionEn, &t.DescriptionFr, &t.DescriptionAr, &t.Gender, &t.CreatedAt)
	if err != nil && isUndefinedColumn(err) {
		err = q.Pool.QueryRow(ctx, `SELECT id, name, label, banner_image_url, image_url, description, gender, created_at FROM product_types WHERE id = $1`, id).
			Scan(&t.ID, &t.Name, &t.Label, &t.BannerImageURL, &t.ImageURL, &t.Description, &t.Gender, &t.CreatedAt)
	}
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &t, err
}

func listProductTypes(ctx context.Context, q *db.DB) ([]db.ProductType, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, name, name_en, name_fr, name_ar, label, label_en, label_fr, label_ar, banner_image_url, image_url, description, description_en, description_fr, description_ar, gender, created_at FROM product_types ORDER BY name`)
	legacy := false
	if err != nil && isUndefinedColumn(err) {
		legacy = true
		rows, err = q.Pool.Query(ctx, `SELECT id, name, label, banner_image_url, image_url, description, gender, created_at FROM product_types ORDER BY name`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.ProductType
	for rows.Next() {
		var t db.ProductType
		if legacy {
			if err := rows.Scan(&t.ID, &t.Name, &t.Label, &t.BannerImageURL, &t.ImageURL, &t.Description, &t.Gender, &t.CreatedAt); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&t.ID, &t.Name, &t.NameEn, &t.NameFr, &t.NameAr, &t.Label, &t.LabelEn, &t.LabelFr, &t.LabelAr, &t.BannerImageURL, &t.ImageURL, &t.Description, &t.DescriptionEn, &t.DescriptionFr, &t.DescriptionAr, &t.Gender, &t.CreatedAt); err != nil {
				return nil, err
			}
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// Admin helpers

func listAllProductsAdmin(ctx context.Context, q *db.DB, limit, offset int32) ([]db.Product, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, sku, name, name_en, name_fr, name_ar, slug, description, description_en, description_fr, description_ar, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, gift_wrap_available, is_active, is_best_seller, metadata, created_at, updated_at, deleted_at
FROM products
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.Product
	for rows.Next() {
		var p db.Product
		if err := rows.Scan(&p.ID, &p.Sku, &p.Name, &p.NameEn, &p.NameFr, &p.NameAr, &p.Slug, &p.Description, &p.DescriptionEn, &p.DescriptionFr, &p.DescriptionAr, &p.ProductTypeID, &p.Gender, &p.BasePriceCents, &p.Currency, &p.AvailableQty, &p.GravureEnabled, &p.GiftWrapAvailable, &p.IsActive, &p.IsBestSeller, &p.Metadata, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func updateProductAdmin(ctx context.Context, q *db.DB, p *db.Product) (*db.Product, error) {
	err := q.Pool.QueryRow(ctx, `UPDATE products
SET sku = COALESCE($2, sku),
    name = COALESCE($3, name),
    name_en = COALESCE($4, name_en),
    name_fr = COALESCE($5, name_fr),
    name_ar = COALESCE($6, name_ar),
    slug = COALESCE($7, slug),
    description = COALESCE($8, description),
    description_en = COALESCE($9, description_en),
    description_fr = COALESCE($10, description_fr),
    description_ar = COALESCE($11, description_ar),
    product_type_id = COALESCE($12, product_type_id),
    gender = COALESCE($13, gender),
    base_price_cents = COALESCE($14, base_price_cents),
    available_qty = COALESCE($15, available_qty),
    gravure_enabled = COALESCE($16, gravure_enabled),
    gift_wrap_available = COALESCE($17, gift_wrap_available),
    is_active = COALESCE($18, is_active),
    is_best_seller = $19,
    metadata = COALESCE($20::jsonb, metadata),
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING id, sku, name, name_en, name_fr, name_ar, slug, description, description_en, description_fr, description_ar, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, gift_wrap_available, is_active, is_best_seller, metadata, created_at, updated_at, deleted_at`,
		p.ID, p.Sku, p.Name, p.NameEn, p.NameFr, p.NameAr, p.Slug, p.Description, p.DescriptionEn, p.DescriptionFr, p.DescriptionAr, p.ProductTypeID, p.Gender, p.BasePriceCents, p.AvailableQty, p.GravureEnabled, p.GiftWrapAvailable, p.IsActive, p.IsBestSeller, p.Metadata).
		Scan(&p.ID, &p.Sku, &p.Name, &p.NameEn, &p.NameFr, &p.NameAr, &p.Slug, &p.Description, &p.DescriptionEn, &p.DescriptionFr, &p.DescriptionAr, &p.ProductTypeID, &p.Gender, &p.BasePriceCents, &p.Currency, &p.AvailableQty, &p.GravureEnabled, &p.GiftWrapAvailable, &p.IsActive, &p.IsBestSeller, &p.Metadata, &p.CreatedAt, &p.UpdatedAt, &p.DeletedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func softDeleteProduct(ctx context.Context, q *db.DB, id uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `UPDATE products SET deleted_at = now(), is_active = false WHERE id = $1`, id)
	return err
}

func createProductType(ctx context.Context, q *db.DB, p *db.ProductType) (*db.ProductType, error) {
	var t db.ProductType
	err := q.Pool.QueryRow(ctx, `INSERT INTO product_types (name, name_en, name_fr, name_ar, label, label_en, label_fr, label_ar, banner_image_url, image_url, description, description_en, description_fr, description_ar, gender)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
RETURNING id, name, name_en, name_fr, name_ar, label, label_en, label_fr, label_ar, banner_image_url, image_url, description, description_en, description_fr, description_ar, gender, created_at`,
		p.Name, p.NameEn, p.NameFr, p.NameAr, p.Label, p.LabelEn, p.LabelFr, p.LabelAr, p.BannerImageURL, p.ImageURL, p.Description, p.DescriptionEn, p.DescriptionFr, p.DescriptionAr, p.Gender).
		Scan(&t.ID, &t.Name, &t.NameEn, &t.NameFr, &t.NameAr, &t.Label, &t.LabelEn, &t.LabelFr, &t.LabelAr, &t.BannerImageURL, &t.ImageURL, &t.Description, &t.DescriptionEn, &t.DescriptionFr, &t.DescriptionAr, &t.Gender, &t.CreatedAt)
	return &t, err
}

func updateProductType(ctx context.Context, q *db.DB, p *db.ProductType) (*db.ProductType, error) {
	var t db.ProductType
	err := q.Pool.QueryRow(ctx, `UPDATE product_types SET
  name = COALESCE(NULLIF(TRIM($2), ''), name),
  name_en = COALESCE($3, name_en),
  name_fr = COALESCE($4, name_fr),
  name_ar = COALESCE($5, name_ar),
  label = COALESCE($6, label),
  label_en = COALESCE($7, label_en),
  label_fr = COALESCE($8, label_fr),
  label_ar = COALESCE($9, label_ar),
  banner_image_url = COALESCE($10, banner_image_url),
  image_url = COALESCE($11, image_url),
  description = COALESCE($12, description),
  description_en = COALESCE($13, description_en),
  description_fr = COALESCE($14, description_fr),
  description_ar = COALESCE($15, description_ar),
  gender = COALESCE($16, gender)
WHERE id = $1
RETURNING id, name, name_en, name_fr, name_ar, label, label_en, label_fr, label_ar, banner_image_url, image_url, description, description_en, description_fr, description_ar, gender, created_at`,
		p.ID, p.Name, p.NameEn, p.NameFr, p.NameAr, p.Label, p.LabelEn, p.LabelFr, p.LabelAr, p.BannerImageURL, p.ImageURL, p.Description, p.DescriptionEn, p.DescriptionFr, p.DescriptionAr, p.Gender).
		Scan(&t.ID, &t.Name, &t.NameEn, &t.NameFr, &t.NameAr, &t.Label, &t.LabelEn, &t.LabelFr, &t.LabelAr, &t.BannerImageURL, &t.ImageURL, &t.Description, &t.DescriptionEn, &t.DescriptionFr, &t.DescriptionAr, &t.Gender, &t.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &t, err
}

func deleteProductType(ctx context.Context, q *db.DB, id uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM product_types WHERE id = $1`, id)
	return err
}
