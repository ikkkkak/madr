package biz

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

// ShippingStore is the minimal store needed for shipping calculation (for testing).
type ShippingStore interface {
	GetCityZoneByName(ctx context.Context, name string) (*db.CityZone, error)
	GetCityZoneByNameCaseInsensitive(ctx context.Context, name string) (*db.CityZone, error)
	GetDeliveryFeeByCityAndQuartierNames(ctx context.Context, city, quartier string) (*int32, error)
	GetDeliveryProvider1erClasse(ctx context.Context) (*db.DeliveryProvider, error)
	GetSettingInt(ctx context.Context, key string) (*int32, error)
}

// ShippingResult holds shipping fee and provider info.
type ShippingResult struct {
	ShippingFeeCents  int32
	ProviderID        *uuid.UUID
	RequiresTicketURL bool
}

// ShippingService calculates shipping fees by city and cart total.
type ShippingService struct {
	store              ShippingStore
	freeThresholdCents int
}

func NewShippingService(s ShippingStore, freeThresholdCents int) *ShippingService {
	if freeThresholdCents <= 0 {
		freeThresholdCents = 500000 // 5000 MRU
	}
	return &ShippingService{store: s, freeThresholdCents: freeThresholdCents}
}

// Calculate returns shipping fee using quartier row when city+quartier match, else city default from DB, else legacy fallback.
func (svc *ShippingService) Calculate(ctx context.Context, cartTotalCents int32, cityName, quartierName string) (ShippingResult, error) {
	threshold := int32(svc.freeThresholdCents)
	if v, err := svc.store.GetSettingInt(ctx, "free_shipping_threshold_cents"); err == nil && v != nil && *v > 0 {
		threshold = *v
	}
	if cartTotalCents >= threshold {
		return ShippingResult{ShippingFeeCents: 0, ProviderID: nil, RequiresTicketURL: false}, nil
	}

	cityName = strings.TrimSpace(cityName)
	quartierName = strings.TrimSpace(quartierName)

	if quartierName != "" {
		if fee, err := svc.store.GetDeliveryFeeByCityAndQuartierNames(ctx, cityName, quartierName); err == nil && fee != nil {
			res := ShippingResult{ShippingFeeCents: *fee, ProviderID: nil, RequiresTicketURL: false}
			if strings.EqualFold(cityName, "Nouadhibou") {
				provider, err := svc.store.GetDeliveryProvider1erClasse(ctx)
				if err == nil && provider != nil {
					id := provider.ID
					res.ProviderID = &id
					res.RequiresTicketURL = true
				} else {
					res.RequiresTicketURL = true
				}
			}
			return res, nil
		}
	}

	if z, err := svc.store.GetCityZoneByNameCaseInsensitive(ctx, cityName); err == nil && z != nil {
		if strings.EqualFold(z.Name, "Nouadhibou") {
			provider, err := svc.store.GetDeliveryProvider1erClasse(ctx)
			if err != nil || provider == nil {
				return ShippingResult{ShippingFeeCents: z.DefaultShippingFeeCents, ProviderID: nil, RequiresTicketURL: true}, nil
			}
			id := provider.ID
			return ShippingResult{ShippingFeeCents: z.DefaultShippingFeeCents, ProviderID: &id, RequiresTicketURL: true}, nil
		}
		return ShippingResult{ShippingFeeCents: z.DefaultShippingFeeCents, ProviderID: nil, RequiresTicketURL: false}, nil
	}

	zone, err := svc.store.GetCityZoneByName(ctx, cityName)
	if err != nil || zone == nil {
		return ShippingResult{ShippingFeeCents: 10000, ProviderID: nil, RequiresTicketURL: false}, nil
	}
	return ShippingResult{ShippingFeeCents: zone.DefaultShippingFeeCents, ProviderID: nil, RequiresTicketURL: false}, nil
}
