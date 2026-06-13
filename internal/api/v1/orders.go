package v1

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
)

type OrdersHandler struct {
	Store *store.Store
}

// TrackByCode is a public endpoint used by the mobile "Suivi de commande" screen.
// GET /v1/public/orders/track?tracking_code=XXXX
//
// Returns a limited, safe payload (order + enriched items + events) so guests can
// track their order without authentication.
func (h *OrdersHandler) TrackByCode(w http.ResponseWriter, r *http.Request) {
	trackingCode := r.URL.Query().Get("tracking_code")
	if trackingCode == "" {
		Err(w, http.StatusBadRequest, "tracking_code required")
		return
	}
	order, err := h.Store.GetOrderByTrackingCode(r.Context(), trackingCode)
	if err != nil || order == nil {
		Err(w, http.StatusNotFound, "order not found")
		return
	}

	// Items + events are safe to show to a user who has the tracking code.
	items, _ := h.Store.ListOrderItems(r.Context(), order.ID)
	events, _ := h.Store.ListOrderEvents(r.Context(), order.ID)

	// Enrich items with product name + main image (same idea as authenticated Get).
	type itemDTO struct {
		ID                  uuid.UUID `json:"id"`
		ProductVariantID    uuid.UUID `json:"product_variant_id"`
		Quantity            int32     `json:"quantity"`
		UnitPriceCents      int32     `json:"unit_price_cents"`
		Metadata            []byte    `json:"metadata"`
		ProductName         *string   `json:"product_name,omitempty"`
		ProductMainImageURL *string   `json:"product_main_image_url,omitempty"`
	}
	enriched := make([]itemDTO, 0, len(items))
	for _, it := range items {
		dto := itemDTO{
			ID:               it.ID,
			ProductVariantID: it.ProductVariantID,
			Quantity:         it.Quantity,
			UnitPriceCents:   it.UnitPriceCents,
			Metadata:         it.Metadata,
		}
		variant, err := h.Store.GetProductVariantByID(r.Context(), it.ProductVariantID)
		if err == nil && variant != nil {
			if p, err := h.Store.GetProductByID(r.Context(), variant.ProductID); err == nil && p != nil {
				dto.ProductName = &p.Name
				if imgs, err := h.Store.ListProductImages(r.Context(), p.ID); err == nil && len(imgs) > 0 {
					dto.ProductMainImageURL = &imgs[0].URL
				}
			}
		}
		enriched = append(enriched, dto)
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"order":  order,
		"items":  enriched,
		"events": events,
	})
}

func (h *OrdersHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	limit := int32(20)
	offset := int32(0)
	if s := r.URL.Query().Get("limit"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			limit = int32(i)
		}
	}
	if s := r.URL.Query().Get("offset"); s != "" {
		if i, err := strconv.ParseInt(s, 10, 32); err == nil {
			offset = int32(i)
		}
	}
	orders, err := h.Store.ListOrdersByUserID(r.Context(), userID, limit, offset)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"orders": orders})
}

func (h *OrdersHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	order, err := h.Store.GetOrderByUserID(r.Context(), orderID, userID)
	if err != nil || order == nil {
		Err(w, http.StatusNotFound, "order not found")
		return
	}
	items, _ := h.Store.ListOrderItems(r.Context(), order.ID)

	// Enrich items with product name + main image for the tracking screen.
	type itemDTO struct {
		ID                  uuid.UUID  `json:"id"`
		ProductVariantID    uuid.UUID  `json:"product_variant_id"`
		Quantity            int32      `json:"quantity"`
		UnitPriceCents      int32      `json:"unit_price_cents"`
		Metadata            []byte     `json:"metadata"`
		ProductName         *string    `json:"product_name,omitempty"`
		ProductMainImageURL *string    `json:"product_main_image_url,omitempty"`
	}
	enriched := make([]itemDTO, 0, len(items))
	for _, it := range items {
		dto := itemDTO{
			ID:               it.ID,
			ProductVariantID: it.ProductVariantID,
			Quantity:         it.Quantity,
			UnitPriceCents:   it.UnitPriceCents,
			Metadata:         it.Metadata,
		}
		variant, err := h.Store.GetProductVariantByID(r.Context(), it.ProductVariantID)
		if err == nil && variant != nil {
			if p, err := h.Store.GetProductByID(r.Context(), variant.ProductID); err == nil && p != nil {
				dto.ProductName = &p.Name
				if imgs, err := h.Store.ListProductImages(r.Context(), p.ID); err == nil && len(imgs) > 0 {
					dto.ProductMainImageURL = &imgs[0].URL
				}
			}
		}
		enriched = append(enriched, dto)
	}
	events, _ := h.Store.ListOrderEvents(r.Context(), order.ID)
	JSON(w, http.StatusOK, map[string]interface{}{"order": order, "items": enriched, "events": events})
}

func (h *OrdersHandler) UploadTicket(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		Err(w, http.StatusBadRequest, "id required")
		return
	}
	orderID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	order, err := h.Store.GetOrderByUserID(r.Context(), orderID, userID)
	if err != nil || order == nil {
		Err(w, http.StatusNotFound, "order not found")
		return
	}
	var req struct {
		TicketURL string `json:"ticket_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TicketURL == "" {
		Err(w, http.StatusBadRequest, "ticket_url required")
		return
	}
	meta := []byte(`{"ticket_url":"` + req.TicketURL + `"}`)
	_, err = h.Store.UpdateOrderDeliveryMetadata(r.Context(), orderID, meta)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = h.Store.CreateOrderEvent(r.Context(), orderID, "ticket_uploaded", &userID, nil)
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
