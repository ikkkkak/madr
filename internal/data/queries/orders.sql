-- name: CreateOrder :one
INSERT INTO orders (user_id, order_number, tracking_code, status, total_cents, shipping_fee_cents, tax_cents, discount_cents, currency, payment_method, payment_status, delivery_provider_id, delivery_metadata, shipping_city, shipping_address_line1, shipping_address_line2)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, COALESCE($13, '{}'), $14, $15, $16)
RETURNING *;

-- name: GetOrderByID :one
SELECT * FROM orders WHERE id = $1;

-- name: GetOrderByOrderNumber :one
SELECT * FROM orders WHERE order_number = $1;

-- name: GetOrderByUserID :one
SELECT * FROM orders WHERE id = $1 AND user_id = $2;

-- name: ListOrdersByUserID :many
SELECT * FROM orders WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;

-- name: ListOrdersAdmin :many
SELECT * FROM orders
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: UpdateOrderStatus :one
UPDATE orders SET status = $2, updated_at = now() WHERE id = $1 RETURNING *;

-- name: UpdateOrderPaymentStatus :one
UPDATE orders SET payment_status = $2, updated_at = now() WHERE id = $1 RETURNING *;

-- name: UpdateOrderDeliveryMetadata :one
UPDATE orders SET delivery_metadata = delivery_metadata || $2::jsonb, updated_at = now() WHERE id = $1 RETURNING *;

-- name: CreateOrderItem :one
INSERT INTO order_items (order_id, product_variant_id, quantity, unit_price_cents, engraving_id, gift_option_id, metadata)
VALUES ($1, $2, $3, $4, $5, $6, COALESCE($7, '{}'))
RETURNING *;

-- name: CreateEngravingRequest :one
INSERT INTO engraving_requests (order_item_id, text, font, char_limit, status)
VALUES ($1, $2, $3, $4, COALESCE($5, 'pending'))
RETURNING *;

-- name: CreateOrderEvent :one
INSERT INTO order_events (order_id, type, actor_id, metadata)
VALUES ($1, $2, $3, COALESCE($4, '{}'))
RETURNING *;

-- name: ListOrderItems :many
SELECT * FROM order_items WHERE order_id = $1;

-- name: ListOrderEvents :many
SELECT * FROM order_events WHERE order_id = $1 ORDER BY created_at;
