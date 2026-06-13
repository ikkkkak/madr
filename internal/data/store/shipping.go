package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func getCityZoneByName(ctx context.Context, q *db.DB, name string) (*db.CityZone, error) {
	var c db.CityZone
	err := q.Pool.QueryRow(ctx, `SELECT id, name, type, default_shipping_fee_cents, created_at, updated_at FROM cities_zones WHERE name = $1`, name).Scan(
		&c.ID, &c.Name, &c.Type, &c.DefaultShippingFeeCents, &c.CreatedAt, &c.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func getDeliveryProviderByName(ctx context.Context, q *db.DB, name string) (*db.DeliveryProvider, error) {
	var d db.DeliveryProvider
	err := q.Pool.QueryRow(ctx, `SELECT id, name, type, metadata, created_at, updated_at FROM delivery_providers WHERE name = $1`, name).Scan(
		&d.ID, &d.Name, &d.Type, &d.Metadata, &d.CreatedAt, &d.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &d, err
}
