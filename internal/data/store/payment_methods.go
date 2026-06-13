package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func (s *Store) CreatePaymentMethod(ctx context.Context, bankName string, logoURL *string, accountName string, accountPhone string, isActive bool) (*db.PaymentMethod, error) {
	var pm db.PaymentMethod
	err := s.db.Pool.QueryRow(ctx, `INSERT INTO payment_methods (bank_name, logo_url, account_name, account_phone, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, bank_name, logo_url, account_name, account_phone, is_active, created_at, updated_at`,
		bankName, logoURL, accountName, accountPhone, isActive).Scan(
		&pm.ID, &pm.BankName, &pm.LogoURL, &pm.AccountName, &pm.AccountPhone, &pm.IsActive, &pm.CreatedAt, &pm.UpdatedAt,
	)
	return &pm, err
}

func (s *Store) ListPaymentMethods(ctx context.Context, includeInactive bool) ([]db.PaymentMethod, error) {
	sql := `SELECT id, bank_name, logo_url, account_name, account_phone, is_active, created_at, updated_at
FROM payment_methods`
	if !includeInactive {
		sql += ` WHERE is_active = true`
	}
	sql += ` ORDER BY bank_name ASC`

	rows, err := s.db.Pool.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.PaymentMethod
	for rows.Next() {
		var pm db.PaymentMethod
		if err := rows.Scan(&pm.ID, &pm.BankName, &pm.LogoURL, &pm.AccountName, &pm.AccountPhone, &pm.IsActive, &pm.CreatedAt, &pm.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, pm)
	}
	return list, rows.Err()
}

func (s *Store) GetPaymentMethodByID(ctx context.Context, id uuid.UUID) (*db.PaymentMethod, error) {
	var pm db.PaymentMethod
	err := s.db.Pool.QueryRow(ctx, `SELECT id, bank_name, logo_url, account_name, account_phone, is_active, created_at, updated_at
FROM payment_methods WHERE id = $1`, id).Scan(
		&pm.ID, &pm.BankName, &pm.LogoURL, &pm.AccountName, &pm.AccountPhone, &pm.IsActive, &pm.CreatedAt, &pm.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &pm, err
}

