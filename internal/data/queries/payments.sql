-- name: CreatePaymentTransaction :one
INSERT INTO payment_transactions (order_id, provider, provider_tx_id, amount_cents, status, payload)
VALUES ($1, $2, $3, $4, $5, COALESCE($6, '{}'))
RETURNING *;

-- name: GetPaymentByProviderTxID :one
SELECT * FROM payment_transactions WHERE provider = $1 AND provider_tx_id = $2;
