// Package middleware provides structured logging, auth, and RBAC. RequestID/Recoverer reuse chi.
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"warehouse/internal/response"
	"warehouse/internal/service"
)

type ctxKey int

const userKey ctxKey = iota

// User is the authenticated principal stored in the request context.
type User struct {
	ID       string
	Username string
	Role     string
}

// Logger logs each request as a structured line (method, path, status, latency, request_id).
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()
		next.ServeHTTP(ww, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"ms", time.Since(start).Milliseconds(),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}

// Auth requires a valid Bearer token and injects the User into context.
func Auth(auth *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if token == "" || token == r.Header.Get("Authorization") {
				response.Error(w, http.StatusUnauthorized, "missing or invalid authorization header")
				return
			}
			claims, err := auth.Parse(token)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			u := User{ID: claims.Subject, Username: claims.Username, Role: claims.Role}
			ctx := context.WithValue(r.Context(), userKey, u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole blocks users whose role is not in the allowed set.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := UserFrom(r.Context())
			for _, role := range roles {
				if u.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			response.Error(w, http.StatusForbidden, "insufficient permissions")
		})
	}
}

// UserFrom returns the authenticated user (zero value if unauthenticated).
func UserFrom(ctx context.Context) User {
	u, _ := ctx.Value(userKey).(User)
	return u
}
