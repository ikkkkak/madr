package v1

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
)

type AddressesHandler struct {
	Store *store.Store
}

// CreateAddressRequest is the body for creating an address (city required; rest optional).
type CreateAddressRequest struct {
	City     string   `json:"city"`
	Quartier string   `json:"quartier"`
	Line1    string   `json:"line1"`    // optional street/landmark; may be empty
	Line2    string   `json:"line2"`    // optional extra detail
	Region   string   `json:"region"`
	PostalCode string `json:"postal_code"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
}

// List returns all addresses for the authenticated user.
func (h *AddressesHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	list, err := h.Store.ListAddressesByUserID(r.Context(), userID)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"addresses": list})
}

// Create creates a new address for the authenticated user.
func (h *AddressesHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req CreateAddressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.City == "" {
		Err(w, http.StatusBadRequest, "city required")
		return
	}
	var quartier, line2, region, postalCode *string
	if req.Quartier != "" {
		quartier = &req.Quartier
	}
	if req.Line2 != "" {
		line2 = &req.Line2
	}
	if req.Region != "" {
		region = &req.Region
	}
	if req.PostalCode != "" {
		postalCode = &req.PostalCode
	}
	addr, err := h.Store.CreateAddress(r.Context(), userID, req.Line1, req.City, quartier, line2, region, postalCode, req.Latitude, req.Longitude)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, map[string]interface{}{"address": addr})
}

// Get returns one address by id if it belongs to the user.
func (h *AddressesHandler) Get(w http.ResponseWriter, r *http.Request) {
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
	addressID, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	addr, err := h.Store.GetAddressByIDAndUserID(r.Context(), addressID, userID)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if addr == nil {
		Err(w, http.StatusNotFound, "address not found")
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"address": addr})
}
