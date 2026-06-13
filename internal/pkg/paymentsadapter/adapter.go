package paymentsadapter

import (
	"context"

	"github.com/maison-adrar/maison-adrar-server/internal/biz"
	"github.com/maison-adrar/maison-adrar-server/internal/integrations/payments"
)

// Adapter adapts payments.Registry to biz.PaymentRegistry.
type Adapter struct {
	Registry *payments.Registry
}

func (a *Adapter) CreatePaymentIntent(ctx context.Context, provider string, amountCents int32, currency, returnURL string, metadata map[string]string) (*biz.PaymentIntent, error) {
	pi, err := a.Registry.CreatePaymentIntent(ctx, provider, amountCents, currency, returnURL, metadata)
	if err != nil || pi == nil {
		return nil, err
	}
	return &biz.PaymentIntent{
		Provider:    pi.Provider,
		IntentID:    pi.IntentID,
		AmountCents: pi.AmountCents,
		Currency:    pi.Currency,
		ReturnURL:   pi.ReturnURL,
		Metadata:    pi.Metadata,
	}, nil
}
