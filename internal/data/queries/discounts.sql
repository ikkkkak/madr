-- name: GetDiscountByCode :one
SELECT * FROM discount_codes WHERE code = $1;

-- name: CreateDiscountCode :one
INSERT INTO discount_codes (code, type, value, min_order_cents, max_uses, valid_from, valid_to)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: IncrementDiscountUses :one
UPDATE discount_codes SET uses_count = uses_count + 1, updated_at = now() WHERE id = $1 RETURNING *;

-- name: ListDiscountCodes :many
SELECT * FROM discount_codes ORDER BY valid_to DESC LIMIT $1 OFFSET $2;
