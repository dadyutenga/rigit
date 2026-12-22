package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type Handler struct {
	service *Service
	cookies CookieConfig
	limiter *RateLimiter
}

func NewHandler(service *Service, cookies CookieConfig, limiter *RateLimiter) *Handler {
	return &Handler{service: service, cookies: cookies, limiter: limiter}
}

type credentialsRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	SetupToken string `json:"setup_token"`
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type userResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

func (h *Handler) CSRF(w http.ResponseWriter, r *http.Request) {
	token, _, err := NewToken()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create CSRF token")
		return
	}
	SetCSRFCookie(w, h.cookies, token)
	httpx.JSON(w, http.StatusOK, map[string]string{"csrf_token": token})
}

func (h *Handler) SetupStatus(w http.ResponseWriter, r *http.Request) {
	needsSetup, err := h.service.NeedsSetup(r.Context())
	if err != nil {
		slog.Error("setup status", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not check setup status")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"needs_setup": needsSetup})
}

func (h *Handler) Setup(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}

	if !h.service.SetupTokenMatches(req.SetupToken) {
		httpx.Error(w, http.StatusForbidden, "setup_token_required", "A valid setup token is required")
		return
	}

	user, err := h.service.CreateOwner(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrSetupComplete):
			httpx.Error(w, http.StatusConflict, "setup_complete", "The owner account already exists")
		case errors.Is(err, ErrValidation):
			httpx.Error(w, http.StatusBadRequest, "validation_error", strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
		default:
			slog.Error("setup owner", "err", err)
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create the owner account")
		}
		return
	}

	if err := h.issueSession(w, r, req.Email, req.Password); err != nil {
		slog.Error("setup login", "err", err)
		httpx.JSON(w, http.StatusCreated, userResponse{ID: uuidString(user.ID), Email: user.Email})
		return
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if h.limiter.Limited(ClientIP(r)) {
		httpx.Error(w, http.StatusTooManyRequests, "rate_limited", "Too many login attempts. Try again later.")
		return
	}

	var req credentialsRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}

	if err := h.issueSession(w, r, req.Email, req.Password); err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			h.limiter.Fail(ClientIP(r))
			httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect")
			return
		}
		slog.Error("login", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not log in")
	}
}

func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	if !h.limiter.Allow("reset:" + ClientIP(r)) {
		httpx.Error(w, http.StatusTooManyRequests, "rate_limited", "Too many reset attempts. Try again later.")
		return
	}

	var req forgotPasswordRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}

	if err := h.service.RequestPasswordReset(r.Context(), req.Email); err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			httpx.Error(w, http.StatusBadRequest, "validation_error", strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
		case errors.Is(err, ErrResetUnavailable):
			httpx.Error(w, http.StatusServiceUnavailable, "reset_unavailable", "Password reset email is not configured")
		default:
			slog.Error("password reset request", "err", err)
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not send the reset email")
		}
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]string{
		"message": "If that email has an account, a reset link is on its way.",
	})
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	if !h.limiter.Allow("reset:" + ClientIP(r)) {
		httpx.Error(w, http.StatusTooManyRequests, "rate_limited", "Too many reset attempts. Try again later.")
		return
	}

	var req resetPasswordRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}

	if err := h.service.ResetPassword(r.Context(), req.Token, req.Password); err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			httpx.Error(w, http.StatusBadRequest, "validation_error", strings.TrimPrefix(err.Error(), ErrValidation.Error()+": "))
		case errors.Is(err, ErrInvalidResetToken):
			httpx.Error(w, http.StatusBadRequest, "invalid_reset_token", "This reset link is invalid or has expired")
		default:
			slog.Error("password reset", "err", err)
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not reset the password")
		}
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(SessionCookieName)
	if err == nil {
		if err := h.service.Logout(r.Context(), cookie.Value); err != nil {
			slog.Error("logout", "err", err)
		}
	}
	ClearSessionCookie(w, h.cookies)
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
		return
	}
	httpx.JSON(w, http.StatusOK, userResponse{ID: uuidString(user.ID), Email: user.Email})
}

func (h *Handler) issueSession(w http.ResponseWriter, r *http.Request, email, password string) error {
	user, token, _, err := h.service.Login(r.Context(), email, password)
	if err != nil {
		return err
	}
	SetSessionCookie(w, h.cookies, token)
	httpx.JSON(w, http.StatusOK, userResponse{ID: uuidString(user.ID), Email: user.Email})
	return nil
}

func uuidString(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return uuid.UUID(id.Bytes).String()
}
