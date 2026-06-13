package v1

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
)

type FavoritesHandler struct {
	Store *store.Store
}

// List returns the authenticated user's saved product IDs.
func (h *FavoritesHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	list, err := h.Store.ListFavorites(r.Context(), userID)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	ids := make([]string, 0, len(list))
	for _, row := range list {
		ids = append(ids, row.ProductID.String())
	}
	JSON(w, http.StatusOK, map[string]interface{}{"product_ids": ids})
}

// AddRequest body for adding a favorite.
type AddFavoriteRequest struct {
	ProductID string `json:"product_id"`
}

// Add adds a product to the user's favorites.
func (h *FavoritesHandler) Add(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req AddFavoriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductID == "" {
		Err(w, http.StatusBadRequest, "product_id required")
		return
	}
	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid product_id")
		return
	}
	_, err = h.Store.AddFavorite(r.Context(), userID, productID)
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Remove removes a product from the user's favorites. Product ID in URL path.
func (h *FavoritesHandler) Remove(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	productIDStr := chi.URLParam(r, "product_id")
	if productIDStr == "" {
		Err(w, http.StatusBadRequest, "product_id required")
		return
	}
	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		Err(w, http.StatusBadRequest, "invalid product_id")
		return
	}
	if err := h.Store.RemoveFavorite(r.Context(), userID, productID); err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
