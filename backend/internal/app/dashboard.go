package app

import (
	"net/http"
	"time"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/jackc/pgx/v5/pgtype"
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
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "today must be YYYY-MM-DD")
		return
	}
	if !today.Valid {
		today = pgtype.Date{Time: time.Now(), Valid: true}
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
	todayTasks, err := h.mapTaskList(r, user.ID, taskItemsFromList(todayRows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
		return
	}
	overdueTasks, err := h.mapTaskList(r, user.ID, taskItemsFromList(overdueRows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
		return
	}
	recentItems, err := h.mapKnowledgeList(r, user.ID, knowledgeItemsFromRecent(recentRows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load dashboard")
		return
	}
	view.TodayTasks = todayTasks
	view.OverdueTasks = overdueTasks
	view.RecentItems = recentItems
	for _, row := range projectRows {
		view.ActiveProjects = append(view.ActiveProjects, mapProject(row.ID, row.Name, row.Description, row.Status, row.CreatedAt, row.UpdatedAt))
	}
	httpx.JSON(w, http.StatusOK, view)
}
