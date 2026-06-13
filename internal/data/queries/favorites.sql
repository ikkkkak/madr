-- name: AddFavorite :one
INSERT INTO favorites (user_id, product_id) VALUES ($1, $2)
ON CONFLICT (user_id, product_id) DO UPDATE SET user_id = EXCLUDED.user_id
RETURNING *;

-- name: RemoveFavorite :exec
DELETE FROM favorites WHERE user_id = $1 AND product_id = $2;

-- name: ListFavorites :many
SELECT f.*, p.name as product_name, p.slug as product_slug FROM favorites f
JOIN products p ON p.id = f.product_id AND p.deleted_at IS NULL
WHERE f.user_id = $1 ORDER BY f.created_at DESC;
