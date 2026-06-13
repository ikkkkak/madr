package mock

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/integrations/payments"
)

// MockProvider returns a fake payment intent for testing/checkout flow.
type MockProvider struct{}

func (m *MockProvider) CreatePaymentIntent(ctx context.Context, amountCents int32, currency, returnURL string, metadata map[string]string) (*payments.PaymentIntent, error) {
	return &payments.PaymentIntent{
		Provider:    "mock",
		IntentID:    "mock-" + uuid.New().String(),
		AmountCents: amountCents,
		Currency:    currency,
		ReturnURL:   returnURL,
		Metadata:    metadata,
	}, nil
}

func (m *MockProvider) VerifyWebhookSignature(headers map[string]string, body []byte) error {
	if headers["X-Mock-Signature"] != "valid" {
		return fmt.Errorf("invalid mock signature")
	}
	return nil
}
