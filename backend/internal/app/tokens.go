package app

import (
	"net/http"
	"strings"
	"time"

	"github.com/dadyutenga/rigit/internal/auth"
	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/jackc/pgx/v5/pgtype"
)

type tokenView struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	CreatedAt  string   `json:"created_at"`
	LastUsedAt *string  `json:"last_used_at"`
	ExpiresAt  *string  `json:"expires_at"`
	Scopes     []string `json:"scopes"`
	Token      string   `json:"token,omitempty"`
}

func normalizeScopes(scopes []string) []string {
	if len(scopes) == 0 {
		return []string{"read", "capture:write"}
	}
	out := make([]string, 0, len(scopes))
	seen := map[string]struct{}{}
	for _, scope := range scopes {
		scope = strings.TrimSpace(scope)
		if scope != "read" && scope != "capture:write" && scope != "write" {
			continue
		}
		if _, ok := seen[scope]; ok {
			continue
		}
		seen[scope] = struct{}{}
		out = append(out, scope)
	}
	if len(out) == 0 {
		return []string{"read", "capture:write"}
	}
	return out
}

func (h *Handler) ListTokens(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	rows, err := h.q.ListAPITokens(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list tokens")
		return
	}
	out := make([]tokenView, 0, len(rows))
	for _, row := range rows {
		out = append(out, tokenView{
			ID:         ids.String(row.ID),
			Name:       row.Name,
			CreatedAt:  TimeString(row.CreatedAt),
			LastUsedAt: TimePtr(row.LastUsedAt),
			ExpiresAt:  TimePtr(row.ExpiresAt),
			Scopes:     row.Scopes,
		})
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) CreateToken(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Name      string   `json:"name"`
		Scopes    []string `json:"scopes"`
		ExpiresIn *int     `json:"expires_in_days"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "Browser extension"
	}
	raw, hash, err := auth.NewToken()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create token")
		return
	}
	scopes := normalizeScopes(req.Scopes)
	days := 90
	if req.ExpiresIn != nil {
		days = *req.ExpiresIn
	}
	if days < 1 || days > 365 {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "expires_in_days must be between 1 and 365")
		return
	}
	expires := time.Now().UTC().Add(time.Duration(days) * 24 * time.Hour)
	row, err := h.q.CreateAPIToken(r.Context(), sqlcdb.CreateAPITokenParams{
		UserID:    user.ID,
		Name:      name,
		TokenHash: hash,
		ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
		Scopes:    scopes,
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create token")
		return
	}
	httpx.JSON(w, http.StatusCreated, tokenView{
		ID:        ids.String(row.ID),
		Name:      row.Name,
		CreatedAt: TimeString(row.CreatedAt),
		ExpiresAt: TimePtr(row.ExpiresAt),
		Scopes:    row.Scopes,
		Token:     raw,
	})
}

func (h *Handler) DeleteToken(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.q.DeleteAPIToken(r.Context(), sqlcdb.DeleteAPITokenParams{ID: id, UserID: user.ID}); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete token")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
