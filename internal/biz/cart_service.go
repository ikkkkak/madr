package biz

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
	apperr "github.com/maison-adrar/maison-adrar-server/internal/pkg/errors"
)

type CartService struct {
	store *store.Store
}

func NewCartService(s *store.Store) *CartService {
	return &CartService{store: s}
}

// GetOrCreateCart returns the user's cart or creates one.
func (s *CartService) GetOrCreateCart(ctx context.Context, userID uuid.UUID) (*db.Cart, []db.CartItem, error) {
	cart, err := s.store.GetCartByUserID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	if cart == nil {
		cart, err = s.store.CreateCart(ctx, userID)
		if err != nil {
			return nil, nil, err
		}
	}
	items, err := s.store.ListCartItems(ctx, cart.ID)
	if err != nil {
		return nil, nil, err
	}
	return cart, items, nil
}

// AddItem adds a cart item (or updates quantity if same variant + same metadata).
func (s *CartService) AddItem(ctx context.Context, userID uuid.UUID, productVariantID uuid.UUID, quantity int32, engravingText string) error {
	cart, _, err := s.GetOrCreateCart(ctx, userID)
	if err != nil {
		return err
	}
	// First, try to interpret the incoming ID as a variant ID.
	variant, err := s.store.GetProductVariantByID(ctx, productVariantID)
	if err != nil {
		return err
	}
	if variant == nil {
		// Fallback: treat the ID as a product ID.
		// 1) Try to list variants by product_id.
		variants, err := s.store.ListProductVariantsByProductID(ctx, productVariantID)
		if err != nil {
			return err
		}
		if len(variants) > 0 {
			variant = &variants[0]
		} else {
			// 2) No variants exist yet for this product. Create a default variant
			// using the product's base price so cart/checkout can work seamlessly.
			p, err := s.store.GetProductByID(ctx, productVariantID)
			if err != nil {
				return err
			}
			if p == nil {
				return apperr.New(apperr.CodeNotFound, "product variant not found", nil)
			}
			created, err := s.store.CreateProductVariant(
				ctx,
				p.ID,
				p.Name,
				int32(p.BasePriceCents),
				nil,
				nil,
			)
			if err != nil {
				return err
			}
			variant = created
		}
	}
	metadata := []byte("{}")
	if engravingText != "" {
		metadata, _ = json.Marshal(map[string]string{"engraving_text": engravingText})
	}
	_, err = s.store.AddCartItem(ctx, cart.ID, variant.ID, quantity, variant.PriceCents, metadata)
	return err
}

// UpdateItem updates quantity (and optionally metadata) of a cart item.
func (s *CartService) UpdateItem(ctx context.Context, userID uuid.UUID, cartItemID uuid.UUID, quantity int32, engravingText string) error {
	cart, items, err := s.GetOrCreateCart(ctx, userID)
	if err != nil {
		return err
	}
	var item *db.CartItem
	for i := range items {
		if items[i].ID == cartItemID && items[i].CartID == cart.ID {
			item = &items[i]
			break
		}
	}
	if item == nil {
		return apperr.New(apperr.CodeNotFound, "cart item not found", nil)
	}
	metadata := item.Metadata
	if engravingText != "" {
		metadata, _ = json.Marshal(map[string]string{"engraving_text": engravingText})
	}
	_, err = s.store.UpdateCartItem(ctx, cartItemID, quantity, item.UnitPriceCents, metadata)
	return err
}

// RemoveItem removes a cart item.
func (s *CartService) RemoveItem(ctx context.Context, userID uuid.UUID, cartItemID uuid.UUID) error {
	cart, items, err := s.GetOrCreateCart(ctx, userID)
	if err != nil {
		return err
	}
	for i := range items {
		if items[i].ID == cartItemID && items[i].CartID == cart.ID {
			return s.store.DeleteCartItem(ctx, cartItemID)
		}
	}
	return apperr.New(apperr.CodeNotFound, "cart item not found", nil)
}

// CartSubtotalCents returns sum of (quantity * unit_price_cents) for the user's cart.
func (s *CartService) CartSubtotalCents(ctx context.Context, userID uuid.UUID) (int32, error) {
	_, items, err := s.GetOrCreateCart(ctx, userID)
	if err != nil {
		return 0, err
	}
	var total int32
	for _, i := range items {
		total += i.Quantity * i.UnitPriceCents
	}
	return total, nil
}
