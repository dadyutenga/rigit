package app

import (
	"net/http"
	"strings"

	"github.com/dadi/rigit/internal/auth"
	"github.com/dadi/rigit/internal/database/sqlcdb"
	"github.com/dadi/rigit/internal/httpx"
	"github.com/dadi/rigit/internal/ids"
)

type tokenView struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt *string `json:"last_used_at"`
	Token      string  `json:"token,omitempty"`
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
		Name string `json:"name"`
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
	row, err := h.q.CreateAPIToken(r.Context(), sqlcdb.CreateAPITokenParams{
		UserID:    user.ID,
		Name:      name,
		TokenHash: hash,
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create token")
		return
	}
	httpx.JSON(w, http.StatusCreated, tokenView{
		ID:        ids.String(row.ID),
		Name:      row.Name,
		CreatedAt: TimeString(row.CreatedAt),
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
