package payments

import (
	"context"
	"sync"
)

// Registry returns a payment provider by name and implements CreatePaymentIntent for the order service.
type Registry struct {
	mu        sync.RWMutex
	providers map[string]Provider
	defaultProvider string
}

func NewRegistry(defaultProvider string) *Registry {
	return &Registry{providers: make(map[string]Provider), defaultProvider: defaultProvider}
}

func (r *Registry) Register(name string, p Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[name] = p
}

func (r *Registry) Get(name string) Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if p, ok := r.providers[name]; ok {
		return p
	}
	return r.providers[r.defaultProvider]
}

// CreatePaymentIntent creates a payment intent using the given provider name.
func (r *Registry) CreatePaymentIntent(ctx context.Context, provider string, amountCents int32, currency, returnURL string, metadata map[string]string) (*PaymentIntent, error) {
	p := r.Get(provider)
	if p == nil {
		return nil, nil
	}
	return p.CreatePaymentIntent(ctx, amountCents, currency, returnURL, metadata)
}
