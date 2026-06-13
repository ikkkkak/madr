package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func listProductImages(ctx context.Context, q *db.DB, productID uuid.UUID) ([]db.ProductImage, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, product_id, url, position, type, created_at FROM product_images WHERE product_id = $1 ORDER BY position, created_at`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.ProductImage
	for rows.Next() {
		var i db.ProductImage
		if err := rows.Scan(&i.ID, &i.ProductID, &i.URL, &i.Position, &i.Type, &i.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, i)
	}
	return list, rows.Err()
}

func addProductImage(ctx context.Context, q *db.DB, productID uuid.UUID, url string, position int32, imgType string) (*db.ProductImage, error) {
	var i db.ProductImage
	err := q.Pool.QueryRow(ctx, `INSERT INTO product_images (product_id, url, position, type) VALUES ($1, $2, $3, COALESCE(NULLIF($4, ''), 'gallery')) RETURNING id, product_id, url, position, type, created_at`,
		productID, url, position, imgType).Scan(&i.ID, &i.ProductID, &i.URL, &i.Position, &i.Type, &i.CreatedAt)
	return &i, err
}

func deleteProductImagesByProductID(ctx context.Context, q *db.DB, productID uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM product_images WHERE product_id = $1`, productID)
	return err
}

func deleteProductVariantByID(ctx context.Context, q *db.DB, id uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM product_variants WHERE id = $1`, id)
	return err
}

func deleteProductVariantsByProductID(ctx context.Context, q *db.DB, productID uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM product_variants WHERE product_id = $1`, productID)
	return err
}
