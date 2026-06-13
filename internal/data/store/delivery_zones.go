package store

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

// ListCityZonesCities returns cities (type = city) for delivery pickers.
func (s *Store) ListCityZonesCities(ctx context.Context) ([]db.CityZone, error) {
	rows, err := s.db.Pool.Query(ctx, `
SELECT id, name, type, default_shipping_fee_cents, created_at, updated_at
FROM cities_zones
WHERE lower(trim(coalesce(type, ''))) = 'city'
ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []db.CityZone
	for rows.Next() {
		var c db.CityZone
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.DefaultShippingFeeCents, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListDeliveryQuartiersByCityZoneID returns quartiers for a city.
func (s *Store) ListDeliveryQuartiersByCityZoneID(ctx context.Context, cityID uuid.UUID) ([]db.DeliveryQuartier, error) {
	rows, err := s.db.Pool.Query(ctx, `
SELECT id, city_zone_id, name, delivery_fee_cents, sort_order, created_at, updated_at
FROM delivery_quartiers
WHERE city_zone_id = $1
ORDER BY sort_order ASC, name ASC`, cityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []db.DeliveryQuartier
	for rows.Next() {
		var q db.DeliveryQuartier
		if err := rows.Scan(&q.ID, &q.CityZoneID, &q.Name, &q.DeliveryFeeCents, &q.SortOrder, &q.CreatedAt, &q.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// GetDeliveryFeeByCityAndQuartierNames returns fee in cents when both match (case-insensitive trim).
func (s *Store) GetDeliveryFeeByCityAndQuartierNames(ctx context.Context, cityName, quartierName string) (*int32, error) {
	cityName = strings.TrimSpace(cityName)
	quartierName = strings.TrimSpace(quartierName)
	if cityName == "" || quartierName == "" {
		return nil, nil
	}
	var fee int32
	err := s.db.Pool.QueryRow(ctx, `
SELECT q.delivery_fee_cents
FROM delivery_quartiers q
JOIN cities_zones c ON c.id = q.city_zone_id AND lower(trim(coalesce(c.type, ''))) = 'city'
WHERE lower(trim(c.name)) = lower(trim($1)) AND lower(trim(q.name)) = lower(trim($2))
LIMIT 1`, cityName, quartierName).Scan(&fee)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &fee, nil
}

// GetCityZoneByNameCaseInsensitive finds a city zone by name (any type).
func (s *Store) GetCityZoneByNameCaseInsensitive(ctx context.Context, name string) (*db.CityZone, error) {
	name = strings.TrimSpace(name)
	var c db.CityZone
	err := s.db.Pool.QueryRow(ctx, `
SELECT id, name, type, default_shipping_fee_cents, created_at, updated_at
FROM cities_zones
WHERE lower(trim(name)) = lower(trim($1))
LIMIT 1`, name).Scan(
		&c.ID, &c.Name, &c.Type, &c.DefaultShippingFeeCents, &c.CreatedAt, &c.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// --- Admin ---

func (s *Store) AdminCreateCityZone(ctx context.Context, name, zoneType string, defaultFeeCents int32) (*db.CityZone, error) {
	var c db.CityZone
	err := s.db.Pool.QueryRow(ctx, `
INSERT INTO cities_zones (name, type, default_shipping_fee_cents)
VALUES ($1, $2, $3)
RETURNING id, name, type, default_shipping_fee_cents, created_at, updated_at`,
		name, zoneType, defaultFeeCents).Scan(
		&c.ID, &c.Name, &c.Type, &c.DefaultShippingFeeCents, &c.CreatedAt, &c.UpdatedAt)
	return &c, err
}

func (s *Store) AdminUpdateCityZone(ctx context.Context, id uuid.UUID, name string, defaultFeeCents int32) (*db.CityZone, error) {
	var c db.CityZone
	err := s.db.Pool.QueryRow(ctx, `
UPDATE cities_zones SET name = $2, default_shipping_fee_cents = $3, updated_at = now()
WHERE id = $1 AND type = 'city'
RETURNING id, name, type, default_shipping_fee_cents, created_at, updated_at`,
		id, name, defaultFeeCents).Scan(
		&c.ID, &c.Name, &c.Type, &c.DefaultShippingFeeCents, &c.CreatedAt, &c.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func (s *Store) AdminDeleteCityZone(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.Pool.Exec(ctx, `DELETE FROM cities_zones WHERE id = $1 AND lower(trim(coalesce(type, ''))) = 'city'`, id)
	return err
}

func (s *Store) AdminCreateDeliveryQuartier(ctx context.Context, cityZoneID uuid.UUID, name string, feeCents, sortOrder int32) (*db.DeliveryQuartier, error) {
	var q db.DeliveryQuartier
	err := s.db.Pool.QueryRow(ctx, `
INSERT INTO delivery_quartiers (city_zone_id, name, delivery_fee_cents, sort_order)
VALUES ($1, $2, $3, $4)
RETURNING id, city_zone_id, name, delivery_fee_cents, sort_order, created_at, updated_at`,
		cityZoneID, name, feeCents, sortOrder).Scan(
		&q.ID, &q.CityZoneID, &q.Name, &q.DeliveryFeeCents, &q.SortOrder, &q.CreatedAt, &q.UpdatedAt)
	return &q, err
}

func (s *Store) AdminUpdateDeliveryQuartier(ctx context.Context, id uuid.UUID, name string, feeCents, sortOrder int32) (*db.DeliveryQuartier, error) {
	var q db.DeliveryQuartier
	err := s.db.Pool.QueryRow(ctx, `
UPDATE delivery_quartiers SET name = $2, delivery_fee_cents = $3, sort_order = $4, updated_at = now()
WHERE id = $1
RETURNING id, city_zone_id, name, delivery_fee_cents, sort_order, created_at, updated_at`,
		id, name, feeCents, sortOrder).Scan(
		&q.ID, &q.CityZoneID, &q.Name, &q.DeliveryFeeCents, &q.SortOrder, &q.CreatedAt, &q.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &q, err
}

func (s *Store) AdminDeleteDeliveryQuartier(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.Pool.Exec(ctx, `DELETE FROM delivery_quartiers WHERE id = $1`, id)
	return err
}
