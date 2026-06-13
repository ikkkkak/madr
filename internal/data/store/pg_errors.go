package store

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// isUndefinedColumn returns true when the running DB schema
// doesn't have a referenced column (typically because migrations weren't applied yet).
func isUndefinedColumn(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// 42703 = undefined_column
		return pgErr.Code == "42703"
	}
	return false
}

// IsUndefinedTable reports PostgreSQL undefined_table (42P01), e.g. missing migration.
func IsUndefinedTable(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "42P01"
	}
	return false
}

