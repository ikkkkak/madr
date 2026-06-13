package v1

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/api/middleware"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
)

type NotificationSubsHandler struct {
	Store *store.Store
}

// GET /v1/notification-subscriptions/me
// Checks whether there is an active subscription for the *current* user.
// When X-Expo-Push-Token is sent (typical from the app), require both user_id and token to match
// so a new account on the same device is not treated as already subscribed.
func (h *NotificationSubsHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("X-Expo-Push-Token")
	userID, hasUser := middleware.UserID(r.Context())

	has := false
	var err error
	if token != "" && hasUser {
		has, err = h.Store.HasActiveSubscriptionByUserAndToken(r.Context(), userID, token)
	} else if token != "" {
		has, err = h.Store.HasActiveSubscriptionByToken(r.Context(), token)
	} else if hasUser {
		has, err = h.Store.HasActiveSubscriptionByUserID(r.Context(), userID)
	}
	if err != nil {
		Err(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]bool{"has_active": has})
}

// POST /v1/notification-subscriptions
// Upserts a subscription row for the current device.
func (h *NotificationSubsHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	userID, hasUser := middleware.UserID(r.Context())
	var req struct {
		PushToken   string          `json:"push_token"`
		Platform    string          `json:"platform"`
		PhoneNumber *string         `json:"phone_number"`
		DeviceInfo  *string         `json:"device_info"`
		Metadata    json.RawMessage `json:"metadata_json"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PushToken == "" || req.Platform == "" {
		Err(w, http.StatusBadRequest, "push_token and platform required")
		return
	}

	var userIDPtr *uuid.UUID
	if hasUser {
		userIDPtr = &userID
	}

	params := store.UpsertNotificationSubscriptionParams{
		UserID:       userIDPtr,
		PhoneNumber:  req.PhoneNumber,
		PushToken:    req.PushToken,
		DeviceInfo:   req.DeviceInfo,
		Platform:     req.Platform,
		MetadataJSON: []byte(req.Metadata),
	}
	sub, err := h.Store.UpsertNotificationSubscription(r.Context(), params)
	if err != nil {
		Err(w, http.StatusBadRequest, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"subscription": sub})
}

