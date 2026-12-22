package app

import (
	"errors"
	"net/http"
	"strings"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type projectView struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type projectWrite struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
}

func mapProject(id pgtype.UUID, name string, description *string, status string, created, updated pgtype.Timestamptz) projectView {
	return projectView{
		ID:          ids.String(id),
		Name:        name,
		Description: description,
		Status:      status,
		CreatedAt:   TimeString(created),
		UpdatedAt:   TimeString(updated),
	}
}

func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	rows, err := h.q.ListProjects(r.Context(), sqlcdb.ListProjectsParams{
		UserID: user.ID,
		Status: optionalQuery(r, "status"),
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list projects")
		return
	}
	out := make([]projectView, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapProject(row.ID, row.Name, row.Description, row.Status, row.CreatedAt, row.UpdatedAt))
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req projectWrite
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if name == "" || len(name) > 150 {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Project name is required")
		return
	}
	status := "active"
	if req.Status != nil {
		status = *req.Status
	}
	if !validStatus(status, "active", "completed", "archived") {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Project status is invalid")
		return
	}
	row, err := h.q.CreateProject(r.Context(), sqlcdb.CreateProjectParams{
		UserID:      user.ID,
		Name:        name,
		Description: trimPtr(req.Description),
		Status:      status,
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create project")
		return
	}
	httpx.JSON(w, http.StatusCreated, mapProject(row.ID, row.Name, row.Description, row.Status, row.CreatedAt, row.UpdatedAt))
}

func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	row, err := h.q.GetProject(r.Context(), sqlcdb.GetProjectParams{ID: id, UserID: user.ID})
	if err != nil {
		notFoundOrError(w, err, "Project not found", "Could not load project")
		return
	}
	httpx.JSON(w, http.StatusOK, mapProject(row.ID, row.Name, row.Description, row.Status, row.CreatedAt, row.UpdatedAt))
}

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req projectWrite
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || len(name) > 150 {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "Project name is required")
			return
		}
		req.Name = &name
	}
	if req.Status != nil && !validStatus(*req.Status, "active", "completed", "archived") {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Project status is invalid")
		return
	}
	row, err := h.q.UpdateProject(r.Context(), sqlcdb.UpdateProjectParams{
		Name:        req.Name,
		Description: trimPtr(req.Description),
		Status:      req.Status,
		ID:          id,
		UserID:      user.ID,
	})
	if err != nil {
		notFoundOrError(w, err, "Project not found", "Could not update project")
		return
	}
	httpx.JSON(w, http.StatusOK, mapProject(row.ID, row.Name, row.Description, row.Status, row.CreatedAt, row.UpdatedAt))
}

func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("permanent") == "true" {
		if err := h.q.DeleteProject(r.Context(), sqlcdb.DeleteProjectParams{ID: id, UserID: user.ID}); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete project")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	status := "archived"
	row, err := h.q.UpdateProject(r.Context(), sqlcdb.UpdateProjectParams{
		Status: &status,
		ID:     id,
		UserID: user.ID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.Error(w, http.StatusNotFound, "not_found", "Project not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not archive project")
		return
	}
	httpx.JSON(w, http.StatusOK, mapProject(row.ID, row.Name, row.Description, row.Status, row.CreatedAt, row.UpdatedAt))
}

func (h *Handler) RestoreProject(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	status := "active"
	row, err := h.q.UpdateProject(r.Context(), sqlcdb.UpdateProjectParams{
		Status: &status,
		ID:     id,
		UserID: user.ID,
	})
	if err != nil {
		notFoundOrError(w, err, "Project not found", "Could not restore project")
		return
	}
	httpx.JSON(w, http.StatusOK, mapProject(row.ID, row.Name, row.Description, row.Status, row.CreatedAt, row.UpdatedAt))
}
