package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func addFavorite(ctx context.Context, q *db.DB, userID, productID uuid.UUID) (*db.Favorite, error) {
	var f db.Favorite
	err := q.Pool.QueryRow(ctx, `INSERT INTO favorites (user_id, product_id) VALUES ($1, $2) ON CONFLICT (user_id, product_id) DO UPDATE SET user_id = EXCLUDED.user_id RETURNING id, user_id, product_id, created_at`,
		userID, productID).Scan(&f.ID, &f.UserID, &f.ProductID, &f.CreatedAt)
	return &f, err
}

func removeFavorite(ctx context.Context, q *db.DB, userID, productID uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM favorites WHERE user_id = $1 AND product_id = $2`, userID, productID)
	return err
}

func listFavorites(ctx context.Context, q *db.DB, userID uuid.UUID) ([]db.ListFavoritesRow, error) {
	rows, err := q.Pool.Query(ctx, `SELECT f.id, f.user_id, f.product_id, f.created_at, p.name as product_name, p.slug as product_slug FROM favorites f JOIN products p ON p.id = f.product_id AND p.deleted_at IS NULL WHERE f.user_id = $1 ORDER BY f.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.ListFavoritesRow
	for rows.Next() {
		var r db.ListFavoritesRow
		if err := rows.Scan(&r.ID, &r.UserID, &r.ProductID, &r.CreatedAt, &r.ProductName, &r.ProductSlug); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}
