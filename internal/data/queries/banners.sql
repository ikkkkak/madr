-- name: ListActiveBanners :many
SELECT * FROM banners
WHERE active = true
  AND (start_at IS NULL OR start_at <= now())
  AND (end_at IS NULL OR end_at >= now())
ORDER BY position, created_at;

-- name: CreateBanner :one
INSERT INTO banners (title, image_url, link_url, position, active, start_at, end_at)
VALUES ($1, $2, $3, $4, COALESCE($5, true), $6, $7)
RETURNING *;

-- name: ListBannersAdmin :many
SELECT * FROM banners ORDER BY position, created_at DESC LIMIT $1 OFFSET $2;
