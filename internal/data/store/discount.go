package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func getDiscountByCode(ctx context.Context, q *db.DB, code string) (*db.DiscountCode, error) {
	var d db.DiscountCode
	err := q.Pool.QueryRow(ctx, `SELECT id, code, type, value, min_order_cents, max_uses, uses_count, valid_from, valid_to, created_at, updated_at FROM discount_codes WHERE code = $1`, code).Scan(
		&d.ID, &d.Code, &d.Type, &d.Value, &d.MinOrderCents, &d.MaxUses, &d.UsesCount, &d.ValidFrom, &d.ValidTo, &d.CreatedAt, &d.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &d, err
}

func incrementDiscountUses(ctx context.Context, q *db.DB, id uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `UPDATE discount_codes SET uses_count = uses_count + 1, updated_at = now() WHERE id = $1`, id)
	return err
}

func createDiscountCode(ctx context.Context, q *db.DB, dc *db.DiscountCode) (*db.DiscountCode, error) {
	err := q.Pool.QueryRow(ctx, `INSERT INTO discount_codes (code, type, value, min_order_cents, max_uses, valid_from, valid_to) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, code, type, value, min_order_cents, max_uses, uses_count, valid_from, valid_to, created_at, updated_at`,
		dc.Code, dc.Type, dc.Value, dc.MinOrderCents, dc.MaxUses, dc.ValidFrom, dc.ValidTo).Scan(
		&dc.ID, &dc.Code, &dc.Type, &dc.Value, &dc.MinOrderCents, &dc.MaxUses, &dc.UsesCount, &dc.ValidFrom, &dc.ValidTo, &dc.CreatedAt, &dc.UpdatedAt)
	return dc, err
}

func listDiscountCodes(ctx context.Context, q *db.DB, limit, offset int32) ([]db.DiscountCode, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, code, type, value, min_order_cents, max_uses, uses_count, valid_from, valid_to, created_at, updated_at
FROM discount_codes
ORDER BY valid_to DESC
LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.DiscountCode
	for rows.Next() {
		var d db.DiscountCode
		if err := rows.Scan(&d.ID, &d.Code, &d.Type, &d.Value, &d.MinOrderCents, &d.MaxUses, &d.UsesCount, &d.ValidFrom, &d.ValidTo, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func listActiveDiscountCodes(ctx context.Context, q *db.DB) ([]db.DiscountCode, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, code, type, value, min_order_cents, max_uses, uses_count, valid_from, valid_to, created_at, updated_at
FROM discount_codes
WHERE now() BETWEEN valid_from AND valid_to
  AND (max_uses IS NULL OR uses_count < max_uses)
ORDER BY valid_to ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.DiscountCode
	for rows.Next() {
		var d db.DiscountCode
		if err := rows.Scan(&d.ID, &d.Code, &d.Type, &d.Value, &d.MinOrderCents, &d.MaxUses, &d.UsesCount, &d.ValidFrom, &d.ValidTo, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}
