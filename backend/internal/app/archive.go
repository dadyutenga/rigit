package app

import (
	"net/http"
	"strconv"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
)

type archiveView struct {
	Tasks      []taskView      `json:"tasks"`
	Knowledge  []knowledgeView `json:"knowledge"`
	Projects   []projectView   `json:"projects"`
	Limit      int             `json:"limit"`
	Offset     int             `json:"offset"`
	NextOffset *int            `json:"next_offset"`
}

func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	limit, offset, ok := archivePage(w, r)
	if !ok {
		return
	}
	var archivedTaskCount int
	if err := h.pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM tasks WHERE user_id = $1 AND archived_at IS NOT NULL`, user.ID).Scan(&archivedTaskCount); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
		return
	}
	taskRows := []taskListItem{}
	taskQuery, err := h.pool.Query(r.Context(), `
		SELECT id, project_id, title, description, status, priority, due_date, completed_at, created_at, updated_at, archived_at
		FROM tasks
		WHERE user_id = $1 AND archived_at IS NOT NULL
		ORDER BY updated_at DESC
		LIMIT $2 OFFSET $3`, user.ID, limit, offset)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
		return
	}
	defer taskQuery.Close()
	for taskQuery.Next() {
		var item taskListItem
		if err := taskQuery.Scan(&item.ID, &item.ProjectID, &item.Title, &item.Description, &item.Status, &item.Priority, &item.DueDate, &item.CompletedAt, &item.CreatedAt, &item.UpdatedAt, &item.ArchivedAt); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
			return
		}
		taskRows = append(taskRows, item)
	}
	knowledgeRows, err := h.q.ListKnowledge(r.Context(), sqlcdb.ListKnowledgeParams{
		UserID: user.ID, ArchivedOnly: true, Summary: true, PageLimit: int32(limit), PageOffset: int32(offset),
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
		return
	}
	status := "archived"
	projectRows, err := h.q.ListProjects(r.Context(), sqlcdb.ListProjectsParams{UserID: user.ID, Status: &status})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
		return
	}

	view := archiveView{
		Tasks:     make([]taskView, 0, len(taskRows)),
		Knowledge: make([]knowledgeView, 0, len(knowledgeRows)),
		Projects:  make([]projectView, 0, len(projectRows)),
	}
	taskViews, err := h.mapTaskList(r, user.ID, taskRows)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
		return
	}
	view.Tasks = taskViews
	view.Limit = limit
	view.Offset = offset
	knowledgeViews, err := h.mapKnowledgeList(r, user.ID, knowledgeItemsFromList(knowledgeRows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
		return
	}
	view.Knowledge = knowledgeViews
	for _, row := range projectRows {
		view.Projects = append(view.Projects, mapProject(row.ID, row.Name, row.Description, row.Status, row.CreatedAt, row.UpdatedAt))
	}
	view.Projects = slicePage(view.Projects, offset, limit)
	if offset+limit < archivedTaskCount || len(knowledgeRows) == limit || offset+limit < len(projectRows) {
		next := offset + limit
		view.NextOffset = &next
	}
	httpx.JSON(w, http.StatusOK, view)
}

func archivePage(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	limit := 50
	offset := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "limit must be between 1 and 200")
			return 0, 0, false
		}
		limit = parsed
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "offset must be zero or greater")
			return 0, 0, false
		}
		offset = parsed
	}
	return limit, offset, true
}

func slicePage[T any](items []T, offset, limit int) []T {
	if offset >= len(items) {
		return []T{}
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end]
}
