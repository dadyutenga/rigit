package auth

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"github.com/dadyutenga/rigit/internal/httpx"
)

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}

func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}

		if bearerToken(r) != "" {
			next.ServeHTTP(w, r)
			return
		}

		cookie, err := r.Cookie(CSRFCookieName)
		header := r.Header.Get(CSRFHeaderName)
		if err != nil || cookie.Value == "" || header == "" || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(header)) != 1 {
			httpx.Error(w, http.StatusForbidden, "csrf_invalid", "CSRF token is missing or invalid")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func OptionalAuth(service *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if raw := bearerToken(r); raw != "" {
				user, err := service.UserFromAPIToken(r.Context(), raw)
				if err == nil && user.Allows("read") {
					next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
					return
				}
			}
			if cookie, err := r.Cookie(SessionCookieName); err == nil {
				if user, err := service.UserFromSession(r.Context(), cookie.Value); err == nil {
					next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RequireAuth(service *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if raw := bearerToken(r); raw != "" {
				user, err := service.UserFromAPIToken(r.Context(), raw)
				if err != nil {
					writeAuthError(w, err)
					return
				}
				if !tokenAllows(user, r) {
					httpx.Error(w, http.StatusForbidden, "insufficient_scope", "This token cannot perform that action")
					return
				}
				next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
				return
			}

			cookie, err := r.Cookie(SessionCookieName)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
				return
			}
			user, err := service.UserFromSession(r.Context(), cookie.Value)
			if err != nil {
				writeAuthError(w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
		})
	}
}

func tokenAllows(user User, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return user.Allows("read")
	}
	if r.Method == http.MethodPost && (r.URL.Path == "/api/v1/knowledge" || strings.HasPrefix(r.URL.Path, "/api/v1/knowledge/")) {
		return user.Allows("capture:write") || user.Allows("write")
	}
	return user.Allows("write")
}

func writeAuthError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrInvalidCredentials) {
		httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
		return
	}
	httpx.Error(w, http.StatusServiceUnavailable, "unavailable", "Authentication is temporarily unavailable")
}
