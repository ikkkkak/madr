package v1

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
)

// GET /v1/admin/delivery-cities
func (h *AdminHandler) ListDeliveryCitiesAdmin(w http.ResponseWriter, r *http.Request) {
	cities, err := h.Store.ListCityZonesCities(r.Context())
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	type q struct {
		ID                 string `json:"id"`
		Name               string `json:"name"`
		DeliveryFeeCents   int32  `json:"delivery_fee_cents"`
		SortOrder          int32  `json:"sort_order"`
	}
	type c struct {
		ID                      string `json:"id"`
		Name                    string `json:"name"`
		DefaultShippingFeeCents int32  `json:"default_shipping_fee_cents"`
		Quartiers               []q    `json:"quartiers"`
	}
	out := make([]c, 0, len(cities))
	for _, city := range cities {
		qs, err := h.Store.ListDeliveryQuartiersByCityZoneID(r.Context(), city.ID)
		if err != nil {
			if !store.IsUndefinedTable(err) {
				Err(w, http.StatusInternalServerError, err.Error())
				return
			}
			qs = nil
		}
		ql := make([]q, 0, len(qs))
		for _, x := range qs {
			ql = append(ql, q{ID: x.ID.String(), Name: x.Name, DeliveryFeeCents: x.DeliveryFeeCents, SortOrder: x.SortOrder})
		}
		out = append(out, c{
			ID:                      city.ID.String(),
			Name:                    city.Name,
			DefaultShippingFeeCents: city.DefaultShippingFeeCents,
			Quartiers:               ql,
		})
	}
	JSON(w, http.StatusOK, map[string]any{"cities": out})
}

func (h *AdminHandler) CreateDeliveryCityAdmin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name                    string `json:"name"`
		DefaultShippingFeeCents int32  `json:"default_shipping_fee_cents"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	cz, err := h.Store.AdminCreateCityZone(r.Context(), req.Name, "city", req.DefaultShippingFeeCents)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, map[string]any{"city": cz})
}

func (h *AdminHandler) UpdateDeliveryCityAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Name                    string `json:"name"`
		DefaultShippingFeeCents int32  `json:"default_shipping_fee_cents"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	cz, err := h.Store.AdminUpdateCityZone(r.Context(), id, req.Name, req.DefaultShippingFeeCents)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if cz == nil {
		Err(w, http.StatusNotFound, "city not found")
		return
	}
	JSON(w, http.StatusOK, map[string]any{"city": cz})
}

func (h *AdminHandler) DeleteDeliveryCityAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.AdminDeleteCityZone(r.Context(), id); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *AdminHandler) CreateDeliveryQuartierAdmin(w http.ResponseWriter, r *http.Request) {
	cityIDStr := chi.URLParam(r, "cityId")
	cityID, err := uuid.Parse(cityIDStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid city id")
		return
	}
	var req struct {
		Name               string `json:"name"`
		DeliveryFeeCents   int32  `json:"delivery_fee_cents"`
		SortOrder          int32  `json:"sort_order"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	q, err := h.Store.AdminCreateDeliveryQuartier(r.Context(), cityID, req.Name, req.DeliveryFeeCents, req.SortOrder)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusCreated, map[string]any{"quartier": q})
}

func (h *AdminHandler) UpdateDeliveryQuartierAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req struct {
		Name               string `json:"name"`
		DeliveryFeeCents   int32  `json:"delivery_fee_cents"`
		SortOrder          int32  `json:"sort_order"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	q, err := h.Store.AdminUpdateDeliveryQuartier(r.Context(), id, req.Name, req.DeliveryFeeCents, req.SortOrder)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	if q == nil {
		Err(w, http.StatusNotFound, "quartier not found")
		return
	}
	JSON(w, http.StatusOK, map[string]any{"quartier": q})
}

func (h *AdminHandler) DeleteDeliveryQuartierAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.Store.AdminDeleteDeliveryQuartier(r.Context(), id); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}
