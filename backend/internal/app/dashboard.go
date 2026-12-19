package app

import (
	"net/http"

	"github.com/dadi/rigit/internal/database/sqlcdb"
	"github.com/dadi/rigit/internal/httpx"
)

type dashboardView struct {
	TodayTasks     []taskView      `json:"today_tasks"`
	OverdueTasks   []taskView      `json:"overdue_tasks"`
	ActiveProjects []projectView   `json:"active_projects"`
	RecentItems    []knowledgeView `json:"recent_items"`
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	today, err := optionalQueryDate(r, "today")
	if err != nil || !today.Valid {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "today must be YYYY-MM-DD")
		return
	}

	todayRows, err := h.q.ListTasks(r.Context(), sqlcdb.ListTasksParams{UserID: user.ID, DueOn: today})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
		return
	}
	overdueRows, err := h.q.ListTasks(r.Context(), sqlcdb.ListTasksParams{UserID: user.ID, DueBefore: today})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
		return
	}
	status := "active"
	projectRows, err := h.q.ListProjects(r.Context(), sqlcdb.ListProjectsParams{UserID: user.ID, Status: &status})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
		return
	}
	recentRows, err := h.q.RecentKnowledge(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
		return
	}

	view := dashboardView{
		TodayTasks:     make([]taskView, 0, len(todayRows)),
		OverdueTasks:   make([]taskView, 0, len(overdueRows)),
		ActiveProjects: make([]projectView, 0, len(projectRows)),
		RecentItems:    make([]knowledgeView, 0, len(recentRows)),
	}
	for _, row := range todayRows {
		item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
			return
		}
		view.TodayTasks = append(view.TodayTasks, item)
	}
	for _, row := range overdueRows {
		item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
			return
		}
		view.OverdueTasks = append(view.OverdueTasks, item)
	}
	for _, row := range projectRows {
		view.ActiveProjects = append(view.ActiveProjects, mapProject(row))
	}
	for _, row := range recentRows {
		item, err := h.mapKnowledge(r, user.ID, row.ID, row.ProjectID, row.Type, row.Title, row.Content, row.SourceUrl, row.IsPinned, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
			return
		}
		view.RecentItems = append(view.RecentItems, item)
	}
	httpx.JSON(w, http.StatusOK, view)
}
