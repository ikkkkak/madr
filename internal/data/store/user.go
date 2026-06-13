package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

// ErrUserAlreadyDeleted is returned when SoftDeleteUserAccount finds no active user row.
var ErrUserAlreadyDeleted = errors.New("user not found or already deleted")

func createUser(ctx context.Context, q *db.DB, email, phone *string, passwordHash string, roleID *uuid.UUID) (*db.User, error) {
	var u db.User
	err := q.Pool.QueryRow(ctx, `INSERT INTO users (email, phone, password_hash, is_verified, role_id, notification_enabled, expo_push_token, metadata)
		VALUES ($1, $2, $3, false, $4, false, NULL, '{}')
		RETURNING id, email, phone, password_hash, is_verified, role_id, notification_enabled, expo_push_token, metadata, created_at, updated_at, deleted_at`,
		email, phone, passwordHash, roleID).Scan(
		&u.ID, &u.Email, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.RoleID, &u.NotificationEnabled, &u.ExpoPushToken, &u.Metadata, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	return &u, err
}

func getUserByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.User, error) {
	var u db.User
	err := q.Pool.QueryRow(ctx, `SELECT id, email, phone, password_hash, is_verified, role_id, COALESCE(notification_enabled, false), expo_push_token, metadata, created_at, updated_at, deleted_at FROM users WHERE id = $1 AND deleted_at IS NULL`, id).Scan(
		&u.ID, &u.Email, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.RoleID, &u.NotificationEnabled, &u.ExpoPushToken, &u.Metadata, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

func getUserByEmail(ctx context.Context, q *db.DB, email string) (*db.User, error) {
	var u db.User
	err := q.Pool.QueryRow(ctx, `SELECT id, email, phone, password_hash, is_verified, role_id, COALESCE(notification_enabled, false), expo_push_token, metadata, created_at, updated_at, deleted_at FROM users WHERE email = $1 AND deleted_at IS NULL`, email).Scan(
		&u.ID, &u.Email, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.RoleID, &u.NotificationEnabled, &u.ExpoPushToken, &u.Metadata, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

func getUserByPhone(ctx context.Context, q *db.DB, phone string) (*db.User, error) {
	var u db.User
	err := q.Pool.QueryRow(ctx, `SELECT id, email, phone, password_hash, is_verified, role_id, COALESCE(notification_enabled, false), expo_push_token, metadata, created_at, updated_at, deleted_at FROM users WHERE phone = $1 AND deleted_at IS NULL`, phone).Scan(
		&u.ID, &u.Email, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.RoleID, &u.NotificationEnabled, &u.ExpoPushToken, &u.Metadata, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

func getRoleByName(ctx context.Context, q *db.DB, name string) (*db.Role, error) {
	var r db.Role
	err := q.Pool.QueryRow(ctx, `SELECT id, name, permissions, created_at, updated_at FROM roles WHERE name = $1`, name).Scan(
		&r.ID, &r.Name, &r.Permissions, &r.CreatedAt, &r.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &r, err
}

func getRoleByID(ctx context.Context, q *db.DB, id uuid.UUID) (*db.Role, error) {
	var r db.Role
	err := q.Pool.QueryRow(ctx, `SELECT id, name, permissions, created_at, updated_at FROM roles WHERE id = $1`, id).Scan(
		&r.ID, &r.Name, &r.Permissions, &r.CreatedAt, &r.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &r, err
}

func createRefreshToken(ctx context.Context, q *db.DB, userID uuid.UUID, tokenHash string, expiresAt interface{}) error {
	var t time.Time
	switch v := expiresAt.(type) {
	case time.Time:
		t = v
	default:
		t = time.Now().Add(7 * 24 * time.Hour)
	}
	_, err := q.Pool.Exec(ctx, `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`, userID, tokenHash, t)
	return err
}

func getRefreshTokenByHash(ctx context.Context, q *db.DB, tokenHash string) (*db.RefreshToken, error) {
	var r db.RefreshToken
	err := q.Pool.QueryRow(ctx, `SELECT id, user_id, token_hash, expires_at, revoked_at, created_at FROM refresh_tokens WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()`, tokenHash).Scan(
		&r.ID, &r.UserID, &r.TokenHash, &r.ExpiresAt, &r.RevokedAt, &r.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &r, err
}

func revokeRefreshToken(ctx context.Context, q *db.DB, tokenHash string) error {
	_, err := q.Pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1`, tokenHash)
	return err
}

// SoftDeleteUserAccount marks the user deleted, clears PII, revokes sessions, and removes dependent rows
// that are safe to delete (cart, addresses, favorites, devices, notification subscriptions).
// The user row is kept because orders reference it with ON DELETE RESTRICT.
func (s *Store) SoftDeleteUserAccount(ctx context.Context, userID uuid.UUID) error {
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM notification_subscriptions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_devices WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE cart_id IN (SELECT id FROM carts WHERE user_id = $1)`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM carts WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM favorites WHERE user_id = $1`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM addresses WHERE user_id = $1`, userID); err != nil {
		return err
	}

	tag, err := tx.Exec(ctx, `
UPDATE users SET
  deleted_at = now(),
  email = NULL,
  phone = NULL,
  password_hash = NULL,
  is_verified = false,
  expo_push_token = NULL,
  notification_enabled = false,
  metadata = '{}'::jsonb,
  appwrite_user_id = NULL,
  updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
`, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserAlreadyDeleted
	}
	return tx.Commit(ctx)
}

func listUsers(ctx context.Context, q *db.DB, limit, offset int32) ([]db.User, error) {
	rows, err := q.Pool.Query(ctx, `SELECT id, email, phone, password_hash, is_verified, role_id, COALESCE(notification_enabled, false), expo_push_token, metadata, created_at, updated_at, deleted_at
FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.User
	for rows.Next() {
		var u db.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.RoleID, &u.NotificationEnabled, &u.ExpoPushToken, &u.Metadata, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

func updateUserRole(ctx context.Context, q *db.DB, userID, roleID uuid.UUID) error {
	_, err := q.Pool.Exec(ctx, `UPDATE users SET role_id = $2, updated_at = now() WHERE id = $1`, userID, roleID)
	return err
}

// UpdateUserNotificationEnabled sets the user's notification preference (e.g. after they grant push permission).
func (s *Store) UpdateUserNotificationEnabled(ctx context.Context, userID uuid.UUID, enabled bool) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE users SET notification_enabled = $2, updated_at = now() WHERE id = $1`, userID, enabled)
	return err
}

// UpdateUserExpoPushToken stores (or clears) the Expo push token for the user.
func (s *Store) UpdateUserExpoPushToken(ctx context.Context, userID uuid.UUID, token *string) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE users SET expo_push_token = $2, updated_at = now() WHERE id = $1`, userID, token)
	return err
}

// GetAdminUser retrieves the first user with the admin role.
func (s *Store) GetAdminUser(ctx context.Context) (*db.User, error) {
	var u db.User
	err := s.db.Pool.QueryRow(ctx, `
		SELECT id, email, phone, password_hash, is_verified, role_id, COALESCE(notification_enabled, false), expo_push_token, metadata, created_at, updated_at, deleted_at 
		FROM users 
		WHERE role_id = (SELECT id FROM roles WHERE name = 'admin' LIMIT 1) 
		  AND deleted_at IS NULL 
		LIMIT 1
	`).Scan(&u.ID, &u.Email, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.RoleID, &u.NotificationEnabled, &u.ExpoPushToken, &u.Metadata, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

// UpdateUserPassword updates the password hash for a given user.
func (s *Store) UpdateUserPassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`, userID, passwordHash)
	return err
}

