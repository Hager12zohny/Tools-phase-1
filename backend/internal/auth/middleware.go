package auth

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"bostalite/internal/platform"
)

type ctxKey struct{}

type Middleware struct {
	Secret string
}

func (m Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || raw == "" {
			platform.WriteError(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		claims, err := platform.VerifyToken(m.Secret, raw)
		if err != nil {
			platform.WriteError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, claims)))
	})
}

func (m Middleware) RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return m.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !slices.Contains(roles, Caller(r).Role) {
				platform.WriteError(w, http.StatusForbidden, "you do not have access to this resource")
				return
			}
			next.ServeHTTP(w, r)
		}))
	}
}

func Caller(r *http.Request) platform.Claims {
	c, _ := r.Context().Value(ctxKey{}).(platform.Claims)
	return c
}
