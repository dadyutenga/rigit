package app

import (
	"net/http"
	"strings"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
)

type tagWrite struct {
	Name string `json:"name"`
}

func (h *Handler) ListTags(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	rows, err := h.q.ListTags(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list tags")
		return
	}
	httpx.JSON(w, http.StatusOK, mapTags(rows))
}

func (h *Handler) CreateTag(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req tagWrite
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 60 {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Tag name is required")
		return
	}
	if existing, err := h.q.GetTagByName(r.Context(), sqlcdb.GetTagByNameParams{UserID: user.ID, Name: name}); err == nil {
		httpx.JSON(w, http.StatusOK, tagView{ID: ids.String(existing.ID), Name: existing.Name})
		return
	}
	row, err := h.q.CreateTag(r.Context(), sqlcdb.CreateTagParams{UserID: user.ID, Name: name})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create tag")
		return
	}
	httpx.JSON(w, http.StatusCreated, tagView{ID: ids.String(row.ID), Name: row.Name})
}

func (h *Handler) DeleteTag(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.q.DeleteTag(r.Context(), sqlcdb.DeleteTagParams{ID: id, UserID: user.ID}); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete tag")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
