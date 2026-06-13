package v1

import (
	"encoding/json"
	"net/http"

	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/biz"
)

type CheckoutHandler struct {
	OrderService *biz.OrderService
}

func (h *CheckoutHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req biz.CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.ShippingCity == "" || req.ShippingAddressLine1 == "" {
		Err(w, http.StatusBadRequest, "shipping_city and shipping_address_line1 required")
		return
	}
	if req.PaymentMethod == "" {
		req.PaymentMethod = "mock"
	}
	result, err := h.OrderService.Checkout(r.Context(), userID, req)
	if err != nil {
		Err(w, http.StatusBadRequest, err.Error())
		return
	}
	out := map[string]interface{}{
		"order": result.Order,
	}
	if result.PaymentIntent != nil {
		out["payment_intent"] = result.PaymentIntent
	}
	JSON(w, http.StatusOK, out)
}
