package v1

import (
	"encoding/json"
	"net/http"

	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
)

type PaymentMethodsHandler struct {
	Store *store.Store
}

// List returns active payment methods (JWT required).
func (h *PaymentMethodsHandler) List(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	list, err := h.Store.ListPaymentMethods(r.Context(), false)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"payment_methods": list})
}

// Admin list/create
func (h *PaymentMethodsHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListPaymentMethods(r.Context(), true)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"payment_methods": list})
}

type CreatePaymentMethodRequest struct {
	BankName     string  `json:"bank_name"`
	LogoURL      *string `json:"logo_url"`
	AccountName  string  `json:"account_name"`
	AccountPhone string  `json:"account_phone"`
	IsActive     *bool   `json:"is_active"`
}

func (h *PaymentMethodsHandler) AdminCreate(w http.ResponseWriter, r *http.Request) {
	var req CreatePaymentMethodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.BankName == "" || req.AccountName == "" || req.AccountPhone == "" {
		Err(w, http.StatusBadRequest, "bank_name, account_name, account_phone required")
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	pm, err := h.Store.CreatePaymentMethod(r.Context(), req.BankName, req.LogoURL, req.AccountName, req.AccountPhone, active)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, map[string]interface{}{"payment_method": pm})
}

