package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

// CreateAddress inserts a new address for the user. quartier, line2, region, postal_code, latitude, longitude are optional.
func (s *Store) CreateAddress(ctx context.Context, userID uuid.UUID, line1, city string, quartier, line2, region, postalCode *string, lat, lng *float64) (*db.Address, error) {
	var a db.Address
	err := s.db.Pool.QueryRow(ctx, `INSERT INTO addresses (user_id, line1, line2, city, quartier, region, postal_code, latitude, longitude)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, user_id, label, line1, line2, city, quartier, region, postal_code, latitude, longitude, created_at, updated_at`,
		userID, line1, line2, city, quartier, region, postalCode, lat, lng).Scan(
		&a.ID, &a.UserID, &a.Label, &a.Line1, &a.Line2, &a.City, &a.Quartier, &a.Region, &a.PostalCode, &a.Latitude, &a.Longitude, &a.CreatedAt, &a.UpdatedAt)
	return &a, err
}

// ListAddressesByUserID returns all addresses for the user, newest first.
func (s *Store) ListAddressesByUserID(ctx context.Context, userID uuid.UUID) ([]db.Address, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT id, user_id, label, line1, line2, city, quartier, region, postal_code, latitude, longitude, created_at, updated_at
		FROM addresses WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.Address
	for rows.Next() {
		var a db.Address
		if err := rows.Scan(&a.ID, &a.UserID, &a.Label, &a.Line1, &a.Line2, &a.City, &a.Quartier, &a.Region, &a.PostalCode, &a.Latitude, &a.Longitude, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

// GetAddressByIDAndUserID returns one address if it belongs to the user.
func (s *Store) GetAddressByIDAndUserID(ctx context.Context, addressID, userID uuid.UUID) (*db.Address, error) {
	var a db.Address
	err := s.db.Pool.QueryRow(ctx, `SELECT id, user_id, label, line1, line2, city, quartier, region, postal_code, latitude, longitude, created_at, updated_at
		FROM addresses WHERE id = $1 AND user_id = $2`, addressID, userID).Scan(
		&a.ID, &a.UserID, &a.Label, &a.Line1, &a.Line2, &a.City, &a.Quartier, &a.Region, &a.PostalCode, &a.Latitude, &a.Longitude, &a.CreatedAt, &a.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &a, err
}
