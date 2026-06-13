package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
	apperr "github.com/maison-adrar/maison-adrar-server/internal/pkg/errors"
)

type CheckoutRequest struct {
	ShippingCity          string  `json:"shipping_city"`
	ShippingQuartier      string  `json:"shipping_quartier"`
	ShippingAddressLine1  string  `json:"shipping_address_line1"`
	ShippingAddressLine2  string  `json:"shipping_address_line2"`
	DiscountCode          *string `json:"discount_code"`
	PaymentMethod         string  `json:"payment_method"`
	PaymentMethodID       *string `json:"payment_method_id"`
	PaymentProofURL       *string `json:"payment_proof_url"`
}

type CheckoutResult struct {
	Order         *db.Order
	PaymentIntent *PaymentIntent
}

type PaymentIntent struct {
	Provider      string
	IntentID      string
	AmountCents   int32
	Currency      string
	ReturnURL     string
	Metadata      map[string]string
}

type OrderService struct {
	store    *store.Store
	shipping *ShippingService
	payments PaymentRegistry
}

type PaymentRegistry interface {
	CreatePaymentIntent(ctx context.Context, provider string, amountCents int32, currency, returnURL string, metadata map[string]string) (*PaymentIntent, error)
}

func NewOrderService(s *store.Store, shipping *ShippingService, payments PaymentRegistry) *OrderService {
	return &OrderService{store: s, shipping: shipping, payments: payments}
}

// Checkout validates cart, applies discount, computes shipping, creates order and payment intent.
func (svc *OrderService) Checkout(ctx context.Context, userID uuid.UUID, req CheckoutRequest) (*CheckoutResult, error) {
	cart, err := svc.store.GetCartByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		cart, err = svc.store.CreateCart(ctx, userID)
		if err != nil {
			return nil, err
		}
	}
	items, err := svc.store.ListCartItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, apperr.New(apperr.CodeBadRequest, "cart is empty", nil)
	}
	if req.ShippingCity == "" || req.ShippingAddressLine1 == "" {
		return nil, apperr.New(apperr.CodeBadRequest, "shipping address required", nil)
	}

	subtotalCents, err := svc.storeCartSubtotal(items)
	if err != nil {
		return nil, err
	}

	discountCents := int32(0)
	if req.DiscountCode != nil && *req.DiscountCode != "" {
		dc, err := svc.store.GetDiscountByCode(ctx, *req.DiscountCode)
		if err != nil {
			return nil, err
		}
		if dc == nil {
			return nil, apperr.New(apperr.CodeBadRequest, "invalid discount code", nil)
		}
		now := time.Now()
		if now.Before(dc.ValidFrom) || now.After(dc.ValidTo) {
			return nil, apperr.New(apperr.CodeBadRequest, "discount code expired or not yet valid", nil)
		}
		if dc.MaxUses != nil && dc.UsesCount >= *dc.MaxUses {
			return nil, apperr.New(apperr.CodeBadRequest, "discount code usage limit reached", nil)
		}
		if dc.MinOrderCents != nil && subtotalCents < *dc.MinOrderCents {
			return nil, apperr.New(apperr.CodeBadRequest, "minimum order not met for discount", nil)
		}
		switch strings.ToLower(strings.TrimSpace(dc.Type)) {
		case "percentage", "percent":
			discountCents = subtotalCents * dc.Value / 100
		case "fixed", "amount":
			discountCents = dc.Value
		}
		if discountCents > subtotalCents {
			discountCents = subtotalCents
		}
	}

	afterDiscount := subtotalCents - discountCents
	shippingResult, err := svc.shipping.Calculate(ctx, afterDiscount, req.ShippingCity, req.ShippingQuartier)
	if err != nil {
		return nil, err
	}
	taxCents := int32(0)
	totalCents := afterDiscount + taxCents + shippingResult.ShippingFeeCents

	orderNumber := generateOrderNumber()
	trackingCode := "MA-" + base36(time.Now().UnixNano()+int64(rand.Intn(1000)))

	order := &db.Order{
		UserID:               userID,
		OrderNumber:          orderNumber,
		TrackingCode:         &trackingCode,
		Status:               "pending_payment",
		TotalCents:           totalCents,
		ShippingFeeCents:     shippingResult.ShippingFeeCents,
		TaxCents:             taxCents,
		DiscountCents:        discountCents,
		DiscountCode:         req.DiscountCode,
		Currency:             "MRU",
		PaymentMethod:        &req.PaymentMethod,
		PaymentStatus:        strPtr("pending"),
		PaymentProofURL:      req.PaymentProofURL,
		DeliveryProviderID:   shippingResult.ProviderID,
		DeliveryMetadata:     []byte("{}"),
		ShippingCity:         &req.ShippingCity,
		ShippingAddressLine1: &req.ShippingAddressLine1,
		ShippingAddressLine2: strPtr(req.ShippingAddressLine2),
	}

	if req.PaymentMethodID != nil && *req.PaymentMethodID != "" {
		if pmID, err := uuid.Parse(*req.PaymentMethodID); err == nil {
			order.PaymentMethodID = &pmID
		}
	}
	created, err := svc.store.CreateOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	for _, it := range items {
		orderItem, err := svc.store.CreateOrderItem(ctx, created.ID, it.ProductVariantID, it.Quantity, it.UnitPriceCents, nil, nil, it.Metadata)
		if err != nil {
			return nil, err
		}
		var meta map[string]interface{}
		_ = json.Unmarshal(it.Metadata, &meta)
		if e, ok := meta["engraving_text"].(string); ok && e != "" {
			eng, err := svc.store.CreateEngravingRequest(ctx, &orderItem.ID, e, nil, nil)
			if err == nil {
				_ = svc.store.UpdateOrderItemEngraving(ctx, orderItem.ID, eng.ID)
			}
		}
	}
	if req.DiscountCode != nil && *req.DiscountCode != "" {
		dc, _ := svc.store.GetDiscountByCode(ctx, *req.DiscountCode)
		if dc != nil {
			_ = svc.store.IncrementDiscountUses(ctx, dc.ID)
		}
	}
	_ = svc.store.DeleteCartItemsByCartID(ctx, cart.ID)

	intent, err := svc.payments.CreatePaymentIntent(ctx, req.PaymentMethod, totalCents, "MRU", "", map[string]string{"order_id": created.ID.String(), "order_number": orderNumber})
	if err != nil {
		return &CheckoutResult{Order: created, PaymentIntent: nil}, nil
	}
	return &CheckoutResult{Order: created, PaymentIntent: intent}, nil
}

func (svc *OrderService) storeCartSubtotal(items []db.CartItem) (int32, error) {
	var t int32
	for _, i := range items {
		t += i.Quantity * i.UnitPriceCents
	}
	return t, nil
}

func generateOrderNumber() string {
	return "MA" + strconv.FormatInt(time.Now().Unix(), 10) + fmt.Sprintf("%04d", rand.Intn(10000))
}

func base36(n int64) string {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	if n < 0 {
		n = -n
	}
	var s string
	for n > 0 {
		s = string(digits[n%36]) + s
		n /= 36
	}
	if len(s) > 12 {
		s = s[len(s)-12:]
	}
	return s
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
