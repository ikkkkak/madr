package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s *Store) GetSettingInt(ctx context.Context, key string) (*int32, error) {
	var v sql.NullInt32
	err := s.db.Pool.QueryRow(ctx, `SELECT value_int FROM app_settings WHERE key = $1`, key).Scan(&v)
	if err == nil {
		if v.Valid {
			val := v.Int32
			return &val, nil
		}
		return nil, nil
	}
	if errors.Is(err, pgx.ErrNoRows) || err == sql.ErrNoRows {
		return nil, nil
	}
	return nil, err
}

func (s *Store) UpsertSettingInt(ctx context.Context, key string, value int32) error {
	_, err := s.db.Pool.Exec(ctx, `
INSERT INTO app_settings (key, value_int)
VALUES ($1, $2)
ON CONFLICT (key) DO UPDATE SET value_int = EXCLUDED.value_int
`, key, value)
	return err
}

