package payments

import (
	"context"
)

// PaymentIntent is returned when creating a payment.
type PaymentIntent struct {
	Provider    string
	IntentID    string
	AmountCents int32
	Currency    string
	ReturnURL   string
	Metadata    map[string]string
}

// Provider creates payment intents and verifies webhooks.
type Provider interface {
	CreatePaymentIntent(ctx context.Context, amountCents int32, currency, returnURL string, metadata map[string]string) (*PaymentIntent, error)
	VerifyWebhookSignature(headers map[string]string, body []byte) error
}
