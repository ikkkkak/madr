-- name: GetProductByID :one
SELECT * FROM products WHERE id = $1 AND deleted_at IS NULL;

-- name: GetProductBySlug :one
SELECT * FROM products WHERE slug = $1 AND deleted_at IS NULL;

-- name: ListProducts :many
SELECT * FROM products
WHERE deleted_at IS NULL AND is_active = true
  AND (sqlc.narg('product_type_id')::uuid IS NULL OR product_type_id = sqlc.narg('product_type_id'))
  AND (sqlc.narg('gender')::text IS NULL OR gender = sqlc.narg('gender'))
  AND (sqlc.narg('min_price')::int IS NULL OR base_price_cents >= sqlc.narg('min_price'))
  AND (sqlc.narg('max_price')::int IS NULL OR base_price_cents <= sqlc.narg('max_price'))
  AND (sqlc.narg('query')::text IS NULL OR name ILIKE '%' || sqlc.narg('query') || '%' OR description ILIKE '%' || sqlc.narg('query') || '%')
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CreateProduct :one
INSERT INTO products (sku, name, slug, description, product_type_id, gender, base_price_cents, currency, available_qty, gravure_enabled, is_active, metadata)
VALUES ($1, $2, $3, $4, $5, $6, $7, COALESCE($8, 'MRU'), $9, COALESCE($10, false), COALESCE($11, true), COALESCE($12, '{}'))
RETURNING *;

-- name: UpdateProduct :one
UPDATE products SET sku = COALESCE($2, sku), name = COALESCE($3, name), slug = COALESCE($4, slug), description = COALESCE($5, description),
  product_type_id = COALESCE($6, product_type_id), gender = COALESCE($7, gender), base_price_cents = COALESCE($8, base_price_cents),
  available_qty = COALESCE($9, available_qty), gravure_enabled = COALESCE($10, gravure_enabled), is_active = COALESCE($11, is_active), metadata = COALESCE($12, metadata), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: GetProductVariantByID :one
SELECT * FROM product_variants WHERE id = $1;

-- name: ListProductVariantsByProductID :many
SELECT * FROM product_variants WHERE product_id = $1 ORDER BY price_cents;

-- name: CreateProductVariant :one
INSERT INTO product_variants (product_id, name, price_cents, sku, available_qty)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetProductTypeByID :one
SELECT * FROM product_types WHERE id = $1;

-- name: ListProductTypes :many
SELECT * FROM product_types ORDER BY name;
