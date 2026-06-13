-- name: CreateUser :one
INSERT INTO users (email, phone, password_hash, is_verified, role_id, metadata)
VALUES ($1, $2, $3, $4, $5, COALESCE($6, '{}'))
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1 AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 AND deleted_at IS NULL;

-- name: GetUserByPhone :one
SELECT * FROM users WHERE phone = $1 AND deleted_at IS NULL;

-- name: UpdateUser :one
UPDATE users SET email = COALESCE($2, email), phone = COALESCE($3, phone), password_hash = COALESCE($4, password_hash),
  is_verified = COALESCE($5, is_verified), role_id = COALESCE($6, role_id), metadata = COALESCE($7, metadata), updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetRefreshTokenByHash :one
SELECT * FROM refresh_tokens WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now();

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1;
