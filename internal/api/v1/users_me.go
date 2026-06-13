package v1

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
)

type UsersMeHandler struct {
	Store *store.Store
}

// GetMe returns the authenticated user's profile.
func (h *UsersMeHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	user, err := h.Store.GetUserByID(r.Context(), userID)
	if err != nil || user == nil {
		Err(w, http.StatusInternalServerError, "user not found")
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{
		"id":                   user.ID,
		"email":                user.Email,
		"phone":                user.Phone,
		"notification_enabled": user.NotificationEnabled,
		"expo_push_token":      user.ExpoPushToken,
	})
}

// PatchMeRequest allows updating the current user's profile (e.g. notification_enabled).
type PatchMeRequest struct {
	NotificationEnabled *bool   `json:"notification_enabled"`
	ExpoPushToken       *string `json:"expo_push_token"`
}

// PatchMe updates the authenticated user's profile.
func (h *UsersMeHandler) PatchMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req PatchMeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.NotificationEnabled != nil {
		if err := h.Store.UpdateUserNotificationEnabled(r.Context(), userID, *req.NotificationEnabled); err != nil {
			Err(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if req.ExpoPushToken != nil {
		if err := h.Store.UpdateUserExpoPushToken(r.Context(), userID, req.ExpoPushToken); err != nil {
			Err(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	user, err := h.Store.GetUserByID(r.Context(), userID)
	if err != nil || user == nil {
		Err(w, http.StatusInternalServerError, "user not found")
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{
		"id":                    user.ID,
		"email":                 user.Email,
		"phone":                 user.Phone,
		"notification_enabled":  user.NotificationEnabled,
		"expo_push_token":       user.ExpoPushToken,
	})
}

// DeleteMe permanently closes the storefront account (soft-delete in DB, PII cleared, sessions revoked).
func (h *UsersMeHandler) DeleteMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		Err(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := h.Store.SoftDeleteUserAccount(r.Context(), userID); err != nil {
		if errors.Is(err, store.ErrUserAlreadyDeleted) {
			Err(w, http.StatusNotFound, "account not found")
			return
		}
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"ok": true, "deleted": true})
}
