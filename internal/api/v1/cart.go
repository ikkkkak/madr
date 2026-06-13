package v1

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/biz"
)

type CartHandler struct {
	CartService *biz.CartService
}

func (h *CartHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	cart, items, err := h.CartService.GetOrCreateCart(r.Context(), userID)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"cart": cart, "items": items})
}

func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		ProductVariantID string `json:"product_variant_id"`
		Quantity         int32  `json:"quantity"`
		EngravingText    string `json:"engraving_text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductVariantID == "" || req.Quantity <= 0 {
		Err(w, http.StatusBadRequest, "product_variant_id and quantity required")
		return
	}
	variantID, err := uuid.Parse(req.ProductVariantID)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid product_variant_id")
		return
	}
	if err := h.CartService.AddItem(r.Context(), userID, variantID, req.Quantity, req.EngravingText); err != nil {
		Err(w, http.StatusBadRequest, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *CartHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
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
	cartItemID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Quantity      int32  `json:"quantity"`
		EngravingText string `json:"engraving_text"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Quantity <= 0 {
		req.Quantity = 1
	}
	if err := h.CartService.UpdateItem(r.Context(), userID, cartItemID, req.Quantity, req.EngravingText); err != nil {
		Err(w, http.StatusBadRequest, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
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
	cartItemID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.CartService.RemoveItem(r.Context(), userID, cartItemID); err != nil {
		Err(w, http.StatusBadRequest, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
