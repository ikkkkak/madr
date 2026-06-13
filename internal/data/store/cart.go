package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func getCartByUserID(ctx context.Context, q *db.DB, userID uuid.UUID) (*db.Cart, error) {
	var c db.Cart
	err := q.Pool.QueryRow(ctx, `SELECT id, user_id, expires_at, metadata, created_at, updated_at FROM carts WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID).Scan(
		&c.ID, &c.UserID, &c.ExpiresAt, &c.Metadata, &c.CreatedAt, &c.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func createCart(ctx context.Context, q *db.DB, userID uuid.UUID) (*db.Cart, error) {
	var c db.Cart
	err := q.Pool.QueryRow(ctx, `INSERT INTO carts (user_id, expires_at, metadata) VALUES ($1, $2, '{}') RETURNING id, user_id, expires_at, metadata, created_at, updated_at`,
		userID, time.Now().Add(30*24*time.Hour)).Scan(&c.ID, &c.UserID, &c.ExpiresAt, &c.Metadata, &c.CreatedAt, &c.UpdatedAt)
	return &c, err
}

func listCartItems(ctx context.Context, q *db.DB, cartID uuid.UUID) ([]db.CartItem, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, cart_id, product_variant_id, quantity, unit_price_cents, metadata, created_at, updated_at FROM cart_items WHERE cart_id = $1 ORDER BY created_at`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.CartItem
	for rows.Next() {
		var i db.CartItem
		if err := rows.Scan(&i.ID, &i.CartID, &i.ProductVariantID, &i.Quantity, &i.UnitPriceCents, &i.Metadata, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, i)
	}
	return list, rows.Err()
}

func addCartItem(ctx context.Context, q *db.DB, cartID, productVariantID uuid.UUID, quantity, unitPriceCents int32, metadata []byte) (*db.CartItem, error) {
	if metadata == nil {
		metadata = []byte("{}")
	}
	var i db.CartItem
	err := q.Pool.QueryRow(ctx, `INSERT INTO cart_items (cart_id, product_variant_id, quantity, unit_price_cents, metadata) VALUES ($1, $2, $3, $4, $5) RETURNING id, cart_id, product_variant_id, quantity, unit_price_cents, metadata, created_at, updated_at`,
		cartID, productVariantID, quantity, unitPriceCents, metadata).Scan(&i.ID, &i.CartID, &i.ProductVariantID, &i.Quantity, &i.UnitPriceCents, &i.Metadata, &i.CreatedAt, &i.UpdatedAt)
	return &i, err
}

func updateCartItem(ctx context.Context, q *db.DB, id uuid.UUID, quantity, unitPriceCents int32, metadata []byte) (*db.CartItem, error) {
	if metadata == nil {
		metadata = []byte("{}")
	}
	var i db.CartItem
	err := q.Pool.QueryRow(ctx, `UPDATE cart_items SET quantity = $2, unit_price_cents = $3, metadata = COALESCE($4, metadata), updated_at = now() WHERE id = $1 RETURNING id, cart_id, product_variant_id, quantity, unit_price_cents, metadata, created_at, updated_at`,
		id, quantity, unitPriceCents, metadata).Scan(&i.ID, &i.CartID, &i.ProductVariantID, &i.Quantity, &i.UnitPriceCents, &i.Metadata, &i.CreatedAt, &i.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &i, err
}

func getCartItemByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.CartItem, error) {
	var i db.CartItem
	err := q.Pool.QueryRow(ctx, `SELECT id, cart_id, product_variant_id, quantity, unit_price_cents, metadata, created_at, updated_at FROM cart_items WHERE id = $1`, id).Scan(
		&i.ID, &i.CartID, &i.ProductVariantID, &i.Quantity, &i.UnitPriceCents, &i.Metadata, &i.CreatedAt, &i.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &i, err
}

func deleteCartItem(ctx context.Context, q *db.DB, id uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM cart_items WHERE id = $1`, id)
	return err
}

func deleteCartItemsByCartID(ctx context.Context, q *db.DB, cartID uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cartID)
	return err
}
