package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/maison-adrar/maison-adrar-server/internal/data/store"
	"github.com/maison-adrar/maison-adrar-server/internal/pkg/appwrite"
	"github.com/maison-adrar/maison-adrar-server/internal/pkg/auth"
)

type contextKey string

const UserIDKey contextKey = "user_id"
const RoleKey contextKey = "role"

// JWT validates Bearer token and sets user_id and role in context.
func JWT(secret string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authz := r.Header.Get("Authorization")
			if authz == "" || !strings.HasPrefix(authz, "Bearer ") {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			tokenString := strings.TrimPrefix(authz, "Bearer ")
			claims, err := auth.ParseAccessToken(tokenString, secret)
			if err != nil {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}
			userID, err := uuid.Parse(claims.UserID)
			if err != nil {
				http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, RoleKey, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// JWTOptional validates Bearer token if present and, when valid,
// sets user_id and role in context. If no token is provided (or token is invalid),
// it continues without authentication (useful for endpoints that can be called by guests).
func JWTOptional(secret string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authz := r.Header.Get("Authorization")
			if authz == "" || !strings.HasPrefix(authz, "Bearer ") {
				next.ServeHTTP(w, r)
				return
			}
			tokenString := strings.TrimPrefix(authz, "Bearer ")
			claims, err := auth.ParseAccessToken(tokenString, secret)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			userID, err := uuid.Parse(claims.UserID)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, RoleKey, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AppwriteJWT validates an Appwrite JWT in Authorization header by calling Appwrite
// and then finds/creates a local user tied to that Appwrite account.
func AppwriteJWT(s *store.Store, aw *appwrite.Client) func(next http.Handler) http.Handler {
	if aw == nil {
		aw = appwrite.NewClient("", "", "")
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			authz := r.Header.Get("Authorization")
			if authz == "" || !strings.HasPrefix(authz, "Bearer ") {
				log.Printf("[Appwrite][SERVER] CRITICAL path=%s | MISSING: no Authorization Bearer header", path)
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}
			jwtToken := strings.TrimPrefix(authz, "Bearer ")
			jwtLen := len(jwtToken)
			jwtPrefix := jwtToken
			if jwtLen > 50 {
				jwtPrefix = jwtToken[:50] + "..."
			}
			log.Printf("[Appwrite][SERVER] --- REQUEST --- path=%s | endpoint=%s/account | project=%s | JWT_len=%d | JWT_prefix=%s",
				path, aw.Endpoint, aw.ProjectID, jwtLen, jwtPrefix)

			acct, err := aw.ValidateJWT(r.Context(), jwtToken)
			if err != nil {
				log.Printf("[Appwrite][SERVER] CRITICAL path=%s | JWT validation failed: %v", path, err)
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			emailVal := "<nil>"
			if acct.Email != nil {
				emailVal = *acct.Email
			}
			phoneVal := "<nil>"
			if acct.Phone != nil {
				phoneVal = *acct.Phone
			}
			log.Printf("[Appwrite][SERVER] --- APPWRITE ACCOUNT --- path=%s | appwrite_id=%s | email=%s | phone=%s",
				path, acct.ID, emailVal, phoneVal)

			ctx := r.Context()
			localUser, err := s.GetOrCreateUserFromAppwrite(ctx, acct.ID, acct.Email, nil, acct.Phone)
			if err != nil {
				log.Printf("[Appwrite][SERVER] CRITICAL path=%s | FAILED: GetOrCreateUserFromAppwrite err=%v | appwrite_id=%s",
					path, err, acct.ID)
				http.Error(w, `{"error":"could not sync user account"}`, http.StatusInternalServerError)
				return
			}
			log.Printf("[Appwrite][SERVER] --- LOCAL USER --- path=%s | local_user_id=%s | appwrite_id=%s | OK",
				path, localUser.ID.String(), acct.ID)

			ctx = context.WithValue(ctx, UserIDKey, localUser.ID)
			ctx = context.WithValue(ctx, RoleKey, "customer")
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAdmin returns 403 if role is not admin.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, _ := r.Context().Value(RoleKey).(string)
		if role != "admin" && role != "fulfillment" {
			http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// UserID returns the authenticated user ID from context.
func UserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(UserIDKey).(uuid.UUID)
	return id, ok
}
