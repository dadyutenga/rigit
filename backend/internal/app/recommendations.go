package app

import (
	"net/http"

	"github.com/dadi/rigit/internal/database/sqlcdb"
	"github.com/dadi/rigit/internal/httpx"
	"github.com/dadi/rigit/internal/ids"
	"github.com/jackc/pgx/v5/pgtype"
)

type recommendationView struct {
	NextActions []taskView      `json:"next_actions"`
	Related     []knowledgeView `json:"related"`
	Untagged    []searchHit     `json:"untagged"`
	Notes       []string        `json:"notes"`
}

func (h *Handler) Recommendations(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}

	high, err := h.q.ListHighPriorityOpenTasks(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load recommendations")
		return
	}
	untagged, err := h.q.ListUntaggedTasks(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load recommendations")
		return
	}

	view := recommendationView{
		NextActions: make([]taskView, 0, len(high)),
		Related:     []knowledgeView{},
		Untagged:    make([]searchHit, 0, len(untagged)),
		Notes:       []string{},
	}

	var focusTask pgtype.UUID
	for _, row := range high {
		item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load recommendations")
			return
		}
		view.NextActions = append(view.NextActions, item)
		if !focusTask.Valid {
			focusTask = row.ID
		}
	}

	if focusTask.Valid {
		related, err := h.q.ListRelatedKnowledge(r.Context(), sqlcdb.ListRelatedKnowledgeParams{
			UserID:      user.ID,
			TaskID:      focusTask,
			KnowledgeID: pgtype.UUID{},
		})
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load recommendations")
			return
		}
		for _, row := range related {
			item, err := h.mapKnowledge(r, user.ID, row.ID, row.ProjectID, row.Type, row.Title, row.Content, row.SourceUrl, row.IsPinned, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
			if err != nil {
				httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load recommendations")
				return
			}
			view.Related = append(view.Related, item)
		}
	}

	for _, row := range untagged {
		view.Untagged = append(view.Untagged, searchHit{
			ID: ids.String(row.ID), Kind: "task", Title: row.Title, Status: row.Status, UpdatedAt: TimeString(row.UpdatedAt),
		})
	}

	if len(view.NextActions) > 0 {
		view.Notes = append(view.Notes, "Start with the highest-priority open task.")
	}
	if len(view.Untagged) > 0 {
		view.Notes = append(view.Notes, "Some open tasks have no tags yet.")
	}
	if len(view.Related) > 0 {
		view.Notes = append(view.Notes, "Related notes share tags with your current focus task.")
	}
	if len(view.Notes) == 0 {
		view.Notes = append(view.Notes, "Capture a task or note to get suggestions from your own workspace.")
	}

	httpx.JSON(w, http.StatusOK, view)
}
