package app

import (
	"net/http"

	"github.com/dadi/rigit/internal/database/sqlcdb"
	"github.com/dadi/rigit/internal/httpx"
)

type archiveView struct {
	Tasks     []taskView      `json:"tasks"`
	Knowledge []knowledgeView `json:"knowledge"`
	Projects  []projectView   `json:"projects"`
}

func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	taskRows, err := h.q.ListTasks(r.Context(), sqlcdb.ListTasksParams{UserID: user.ID, ArchivedOnly: true})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
		return
	}
	knowledgeRows, err := h.q.ListKnowledge(r.Context(), sqlcdb.ListKnowledgeParams{
		UserID: user.ID, ArchivedOnly: true, Summary: true, PageLimit: 200, PageOffset: 0,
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
	taskViews, err := h.mapTaskList(r, user.ID, taskItemsFromList(taskRows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
		return
	}
	view.Tasks = taskViews
	knowledgeViews, err := h.mapKnowledgeList(r, user.ID, knowledgeItemsFromList(knowledgeRows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load archive")
		return
	}
	view.Knowledge = knowledgeViews
	for _, row := range projectRows {
		view.Projects = append(view.Projects, mapProject(row.ID, row.Name, row.Description, row.Status, row.CreatedAt, row.UpdatedAt))
	}
	httpx.JSON(w, http.StatusOK, view)
}
