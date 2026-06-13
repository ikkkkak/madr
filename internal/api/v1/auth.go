package v1

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/db"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
	"github.com/maison-adrar/maison-adrar-server/internal/pkg/appwrite"
	"github.com/maison-adrar/maison-adrar-server/internal/pkg/auth"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	Store      *store.Store
	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
	Appwrite   *appwrite.Client
}

type RegisterRequest struct {
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Password   string `json:"password" validate:"required,min=8"`
	DeviceID   string `json:"device_id"`
	DeviceType string `json:"device_type"`
}

type LoginRequest struct {
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Password   string `json:"password" validate:"required"`
	DeviceID   string `json:"device_id"`
	DeviceType string `json:"device_type"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// CheckIdentifierRequest is the body for checking if email or phone is already registered.
type CheckIdentifierRequest struct {
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	DeviceID   string `json:"device_id"`
	DeviceType string `json:"device_type"`
}

// CheckIdentifierResponse indicates whether the user exists.
type CheckIdentifierResponse struct {
	Exists bool `json:"exists"`
}

// CheckIdentifier returns whether a user exists for the given email or phone (one required).
func (h *AuthHandler) CheckIdentifier(w http.ResponseWriter, r *http.Request) {
	var req CheckIdentifierRequest
	if err := jsonDecode(r, &req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if req.Email == "" && req.Phone == "" {
		Err(w, http.StatusBadRequest, "email or phone required")
		return
	}
	if req.Email != "" && req.Phone != "" {
		Err(w, http.StatusBadRequest, "provide either email or phone, not both")
		return
	}
	var exists bool
	if req.Email != "" {
		u, err := h.Store.GetUserByEmail(r.Context(), req.Email)
		exists = err == nil && u != nil
		if !exists && h.Appwrite != nil {
			if ok, err := h.Appwrite.UserExistsByEmail(r.Context(), req.Email); err == nil && ok {
				exists = true
			}
		}
	} else {
		u, err := h.Store.GetUserByPhone(r.Context(), req.Phone)
		exists = err == nil && u != nil
		if !exists {
			for _, candidate := range appwrite.IdentifierCandidates("", req.Phone) {
				u, err := h.Store.GetUserByEmail(r.Context(), candidate)
				if err == nil && u != nil {
					exists = true
					break
				}
				if h.Appwrite != nil {
					if ok, err := h.Appwrite.UserExistsByEmail(r.Context(), candidate); err == nil && ok {
						exists = true
						break
					}
				}
			}
		}
	}
	JSON(w, http.StatusOK, CheckIdentifierResponse{Exists: exists})
}

// DeviceMeResponse returns the phone we know for a given device_id, if any.
type DeviceMeResponse struct {
	OK    bool    `json:"ok"`
	Phone *string `json:"phone,omitempty"`
}

// DeviceMe looks up the last user associated with a given device_id.
// Used by mobile apps to suggest "continue as +222 XX XX XX XX".
func (h *AuthHandler) DeviceMe(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("device_id")
	if deviceID == "" {
		Err(w, http.StatusBadRequest, "device_id required")
		return
	}
	phone, err := h.Store.GetUserPhoneByDeviceID(r.Context(), deviceID)
	if err != nil {
		log.Printf("[auth] devices.me: lookup failed for device_id=%q err=%v", deviceID, err)
		// Treat errors as "no device" to avoid leaking internal details
		JSON(w, http.StatusOK, DeviceMeResponse{OK: false})
		return
	}
	if phone == "" {
		log.Printf("[auth] devices.me: no user found for device_id=%q", deviceID)
		JSON(w, http.StatusOK, DeviceMeResponse{OK: false})
		return
	}
	p := phone
	log.Printf("[auth] devices.me: resolved device_id=%q to phone=%q", deviceID, phone)
	JSON(w, http.StatusOK, DeviceMeResponse{OK: true, Phone: &p})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := jsonDecode(r, &req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := validator.New().Struct(req); err != nil {
		Err(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Email == "" && req.Phone == "" {
		Err(w, http.StatusBadRequest, "email or phone required")
		return
	}
	var email, phone *string
	if req.Email != "" {
		email = &req.Email
	}
	if req.Phone != "" {
		phone = &req.Phone
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		Err(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	role, _ := h.Store.GetRoleByName(r.Context(), "customer")
	var roleID *uuid.UUID
	if role != nil {
		roleID = &role.ID
	}
	u, err := h.Store.CreateUser(r.Context(), email, phone, string(hash), roleID)
	if err != nil {
		Err(w, http.StatusConflict, "user already exists")
		return
	}
	if req.DeviceID != "" {
		deviceType := req.DeviceType
		if deviceType == "" {
			deviceType = "mobile"
		}
		if err := h.Store.UpsertUserDevice(r.Context(), u.ID, req.DeviceID, deviceType); err != nil {
			log.Printf("[auth] register: failed upserting user_device user_id=%s device_id=%q err=%v", u.ID, req.DeviceID, err)
		} else {
			log.Printf("[auth] register: upserted user_device user_id=%s device_id=%q type=%q", u.ID, req.DeviceID, deviceType)
		}
	}
	roleName := "customer"
	if u.RoleID != nil {
		if role, _ := h.Store.GetRoleByID(r.Context(), *u.RoleID); role != nil {
			roleName = role.Name
		}
	}
	access, _ := auth.IssueAccessToken(u.ID, roleName, h.JWTSecret, h.AccessTTL)
	refresh, _ := auth.IssueRefreshToken(u.ID, h.JWTSecret, h.RefreshTTL)
	refreshHash := sha256Hex(refresh)
	_ = h.Store.CreateRefreshToken(r.Context(), u.ID, refreshHash, time.Now().Add(h.RefreshTTL))
	JSON(w, http.StatusOK, TokenResponse{AccessToken: access, RefreshToken: refresh, ExpiresIn: int64(h.AccessTTL.Seconds())})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := jsonDecode(r, &req); err != nil {
		Err(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := validator.New().Struct(req); err != nil {
		Err(w, http.StatusBadRequest, "password required")
		return
	}
	if req.Email == "" && req.Phone == "" {
		Err(w, http.StatusBadRequest, "email or phone required")
		return
	}

	// 1) Local Postgres password (admin / legacy accounts).
	if user, ok := h.tryLocalLogin(r.Context(), req); ok {
		h.finishLogin(w, r, user, req)
		return
	}

	// 2) Appwrite email/password (mobile accounts often have no local password_hash).
	if h.Appwrite != nil {
		identifiers := []string{}
		if req.Email != "" {
			identifiers = append(identifiers, strings.TrimSpace(req.Email))
		} else {
			identifiers = appwrite.IdentifierCandidates("", req.Phone)
		}
		for _, identifier := range identifiers {
			aw, err := h.Appwrite.LoginWithEmailPassword(r.Context(), identifier, req.Password)
			if err != nil {
				continue
			}
			localUser, err := h.Store.GetOrCreateUserFromAppwrite(r.Context(), aw.UserID, aw.Email, nil, nil)
			if err != nil {
				log.Printf("[auth] login appwrite: sync local user failed appwrite_id=%s err=%v", aw.UserID, err)
				Err(w, http.StatusInternalServerError, "could not sync account")
				return
			}
			if hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost); err == nil {
				if err := h.Store.UpdateUserPassword(r.Context(), localUser.ID, string(hash)); err != nil {
					log.Printf("[auth] login appwrite: password sync failed user_id=%s err=%v", localUser.ID, err)
				}
			}
			h.finishLogin(w, r, localUser, req)
			return
		}
	}

	Err(w, http.StatusUnauthorized, "invalid credentials")
}

func (h *AuthHandler) tryLocalLogin(ctx context.Context, req LoginRequest) (*db.User, bool) {
	var u interface{}
	var err error
	if req.Email != "" {
		u, err = h.Store.GetUserByEmail(ctx, req.Email)
	} else if req.Phone != "" {
		u, err = h.Store.GetUserByPhone(ctx, req.Phone)
	} else {
		return nil, false
	}
	if err != nil || u == nil {
		return nil, false
	}
	user := u.(*db.User)
	if user.PasswordHash == nil {
		return nil, false
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, false
	}
	return user, true
}

func (h *AuthHandler) finishLogin(w http.ResponseWriter, r *http.Request, user *db.User, req LoginRequest) {
	if req.DeviceID != "" {
		deviceType := req.DeviceType
		if deviceType == "" {
			deviceType = "mobile"
		}
		if err := h.Store.UpsertUserDevice(r.Context(), user.ID, req.DeviceID, deviceType); err != nil {
			log.Printf("[auth] login: failed upserting user_device user_id=%s device_id=%q err=%v", user.ID, req.DeviceID, err)
		}
	}
	roleName := "customer"
	if user.RoleID != nil {
		if role, _ := h.Store.GetRoleByID(r.Context(), *user.RoleID); role != nil {
			roleName = role.Name
		}
	}
	access, _ := auth.IssueAccessToken(user.ID, roleName, h.JWTSecret, h.AccessTTL)
	refresh, _ := auth.IssueRefreshToken(user.ID, h.JWTSecret, h.RefreshTTL)
	refreshHash := sha256Hex(refresh)
	_ = h.Store.CreateRefreshToken(r.Context(), user.ID, refreshHash, time.Now().Add(h.RefreshTTL))
	JSON(w, http.StatusOK, TokenResponse{AccessToken: access, RefreshToken: refresh, ExpiresIn: int64(h.AccessTTL.Seconds())})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := jsonDecode(r, &req); err != nil || req.RefreshToken == "" {
		Err(w, http.StatusBadRequest, "refresh_token required")
		return
	}
	claims, err := auth.ParseRefreshToken(req.RefreshToken, h.JWTSecret)
	if err != nil {
		Err(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}
	userID, _ := uuid.Parse(claims.Subject)
	refreshHash := sha256Hex(req.RefreshToken)
	stored, err := h.Store.GetRefreshTokenByHash(r.Context(), refreshHash)
	if err != nil || stored == nil {
		Err(w, http.StatusUnauthorized, "refresh token not found or revoked")
		return
	}
	u, err := h.Store.GetUserByID(r.Context(), userID)
	if err != nil || u == nil {
		Err(w, http.StatusUnauthorized, "user not found")
		return
	}
	access, _ := auth.IssueAccessToken(userID, "customer", h.JWTSecret, h.AccessTTL)
	JSON(w, http.StatusOK, TokenResponse{AccessToken: access, ExpiresIn: int64(h.AccessTTL.Seconds())})
}

func (h *AuthHandler) OTPRequest(w http.ResponseWriter, r *http.Request) {
	// Placeholder: store OTP in Redis and send via SMS in real impl.
	JSON(w, http.StatusOK, map[string]string{"message": "OTP sent"})
}

func (h *AuthHandler) OTPVerify(w http.ResponseWriter, r *http.Request) {
	// Placeholder: verify OTP from Redis and issue tokens.
	Err(w, http.StatusNotImplemented, "OTP verify not implemented in MVP")
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func jsonDecode(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// TempResetAdmin is a temporary, unauthenticated endpoint to reset a password (and optionally promote to admin).
// Comment out the route in router.go after use.
func (h *AuthHandler) TempResetAdmin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NewPassword  string `json:"new_password"`
		Email        string `json:"email"`
		PromoteAdmin bool   `json:"promote_admin"`
	}
	if err := jsonDecode(r, &req); err != nil || req.NewPassword == "" {
		Err(w, http.StatusBadRequest, "invalid body or empty new_password")
		return
	}
	if len(req.NewPassword) < 8 {
		Err(w, http.StatusBadRequest, "new_password must be at least 8 characters")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		Err(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	var target *db.User
	email := strings.TrimSpace(req.Email)
	if email != "" {
		u, err := h.Store.GetUserByEmail(r.Context(), email)
		if err != nil || u == nil {
			Err(w, http.StatusNotFound, "user not found for email")
			return
		}
		target = u
	} else {
		admin, err := h.Store.GetAdminUser(r.Context())
		if err != nil {
			Err(w, http.StatusInternalServerError, "failed to find admin user: "+err.Error())
			return
		}
		if admin == nil {
			Err(w, http.StatusNotFound, "no admin user found in database")
			return
		}
		target = admin
	}

	if err := h.Store.UpdateUserPassword(r.Context(), target.ID, string(hash)); err != nil {
		Err(w, http.StatusInternalServerError, "failed to update password: "+err.Error())
		return
	}

	if req.PromoteAdmin {
		role, err := h.Store.GetRoleByName(r.Context(), "admin")
		if err != nil || role == nil {
			Err(w, http.StatusInternalServerError, "admin role not found")
			return
		}
		if err := h.Store.UpdateUserRole(r.Context(), target.ID, role.ID); err != nil {
			Err(w, http.StatusInternalServerError, "failed to promote user: "+err.Error())
			return
		}
	}

	identifier := email
	if identifier == "" {
		if target.Email != nil {
			identifier = *target.Email
		} else if target.Phone != nil {
			identifier = *target.Phone
		} else {
			identifier = "unknown"
		}
	}

	JSON(w, http.StatusOK, map[string]interface{}{
		"status":        "ok",
		"message":       "Password updated successfully",
		"identifier":    identifier,
		"promoted_admin": req.PromoteAdmin,
	})
}

