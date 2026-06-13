package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

func createPaymentTransaction(ctx context.Context, q *db.DB, orderID uuid.UUID, provider, providerTxID string, amountCents int32, status string, payload []byte) (*db.PaymentTransaction, error) {
	if payload == nil {
		payload = []byte("{}")
	}
	var t db.PaymentTransaction
	err := q.Pool.QueryRow(ctx, `INSERT INTO payment_transactions (order_id, provider, provider_tx_id, amount_cents, status, payload) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, order_id, provider, provider_tx_id, amount_cents, status, payload, created_at`,
		orderID, provider, providerTxID, amountCents, status, payload).Scan(&t.ID, &t.OrderID, &t.Provider, &t.ProviderTxID, &t.AmountCents, &t.Status, &t.Payload, &t.CreatedAt)
	return &t, err
}
