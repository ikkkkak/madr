package biz

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
)

type mockShippingStore struct {
	zoneFee    int32
	providerID *uuid.UUID
}

func (m *mockShippingStore) GetCityZoneByName(ctx context.Context, name string) (*db.CityZone, error) {
	if name == "UnknownCity" {
		return nil, nil
	}
	return &db.CityZone{Name: name, DefaultShippingFeeCents: m.zoneFee}, nil
}

func (m *mockShippingStore) GetCityZoneByNameCaseInsensitive(ctx context.Context, name string) (*db.CityZone, error) {
	return m.GetCityZoneByName(ctx, name)
}

func (m *mockShippingStore) GetDeliveryFeeByCityAndQuartierNames(ctx context.Context, city, quartier string) (*int32, error) {
	if city == "Nouakchott" && quartier == "Tevragh Zeina" {
		f := int32(10000)
		return &f, nil
	}
	if city == "Nouakchott" && quartier == "Sebkha" {
		f := int32(15000)
		return &f, nil
	}
	if city == "Nouakchott" && quartier == "Dar Naim" {
		f := int32(10000)
		return &f, nil
	}
	return nil, nil
}

func (m *mockShippingStore) GetDeliveryProvider1erClasse(ctx context.Context) (*db.DeliveryProvider, error) {
	if m.providerID == nil {
		return nil, nil
	}
	return &db.DeliveryProvider{ID: *m.providerID}, nil
}

func (m *mockShippingStore) GetSettingInt(ctx context.Context, key string) (*int32, error) {
	return nil, nil
}

func TestShippingService_Calculate_FreeOverThreshold(t *testing.T) {
	svc := NewShippingService(&mockShippingStore{}, 500000)
	ctx := context.Background()
	result, err := svc.Calculate(ctx, 500000, "Nouakchott", "Tevragh Zeina")
	if err != nil {
		t.Fatal(err)
	}
	if result.ShippingFeeCents != 0 {
		t.Errorf("expected 0, got %d", result.ShippingFeeCents)
	}
}

func TestShippingService_Calculate_TevraghZeina(t *testing.T) {
	svc := NewShippingService(&mockShippingStore{}, 500000)
	ctx := context.Background()
	result, err := svc.Calculate(ctx, 10000, "Nouakchott", "Tevragh Zeina")
	if err != nil {
		t.Fatal(err)
	}
	if result.ShippingFeeCents != 10000 {
		t.Errorf("expected 10000 (100 MRU), got %d", result.ShippingFeeCents)
	}
	if result.RequiresTicketURL {
		t.Error("Nouakchott quartier should not require ticket")
	}
}

func TestShippingService_Calculate_Sebkha(t *testing.T) {
	svc := NewShippingService(&mockShippingStore{}, 500000)
	ctx := context.Background()
	result, err := svc.Calculate(ctx, 10000, "Nouakchott", "Sebkha")
	if err != nil {
		t.Fatal(err)
	}
	if result.ShippingFeeCents != 15000 {
		t.Errorf("expected 15000 (150 MRU), got %d", result.ShippingFeeCents)
	}
}

func TestShippingService_Calculate_Nouadhibou(t *testing.T) {
	pid := uuid.MustParse("22222222-2222-2222-2222-222222222201")
	svc := NewShippingService(&mockShippingStore{providerID: &pid, zoneFee: 10000}, 500000)
	ctx := context.Background()
	result, err := svc.Calculate(ctx, 10000, "Nouadhibou", "")
	if err != nil {
		t.Fatal(err)
	}
	if result.ShippingFeeCents != 10000 {
		t.Errorf("expected 10000 (100 MRU), got %d", result.ShippingFeeCents)
	}
	if !result.RequiresTicketURL {
		t.Error("Nouadhibou should require ticket upload")
	}
	if result.ProviderID == nil || *result.ProviderID != pid {
		t.Error("Nouadhibou should set provider ID")
	}
}

func TestShippingService_Calculate_DarNaim(t *testing.T) {
	svc := NewShippingService(&mockShippingStore{}, 500000)
	ctx := context.Background()
	result, err := svc.Calculate(ctx, 10000, "Nouakchott", "Dar Naim")
	if err != nil {
		t.Fatal(err)
	}
	if result.ShippingFeeCents != 10000 {
		t.Errorf("expected 10000, got %d", result.ShippingFeeCents)
	}
}

func TestShippingService_Calculate_DefaultCity(t *testing.T) {
	svc := NewShippingService(&mockShippingStore{zoneFee: 12000}, 500000)
	ctx := context.Background()
	result, err := svc.Calculate(ctx, 10000, "OtherCity", "")
	if err != nil {
		t.Fatal(err)
	}
	if result.ShippingFeeCents != 12000 {
		t.Errorf("expected 12000 from zone default, got %d", result.ShippingFeeCents)
	}
}
