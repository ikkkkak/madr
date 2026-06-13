-- name: GetCartByUserID :one
SELECT * FROM carts WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: CreateCart :one
INSERT INTO carts (user_id, expires_at, metadata) VALUES ($1, $2, COALESCE($3, '{}'))
RETURNING *;

-- name: GetCartByID :one
SELECT * FROM carts WHERE id = $1;

-- name: ListCartItems :many
SELECT * FROM cart_items WHERE cart_id = $1 ORDER BY created_at;

-- name: AddCartItem :one
INSERT INTO cart_items (cart_id, product_variant_id, quantity, unit_price_cents, metadata)
VALUES ($1, $2, $3, $4, COALESCE($5, '{}'))
RETURNING *;

-- name: UpdateCartItem :one
UPDATE cart_items SET quantity = $2, unit_price_cents = $3, metadata = COALESCE($4, metadata), updated_at = now()
WHERE id = $1
RETURNING *;

-- name: GetCartItemByID :one
SELECT * FROM cart_items WHERE id = $1;

-- name: DeleteCartItem :exec
DELETE FROM cart_items WHERE id = $1;

-- name: DeleteCartItemsByCartID :exec
DELETE FROM cart_items WHERE cart_id = $1;
