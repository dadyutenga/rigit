package app

import (
	"net/http"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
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

	nextActions, err := h.mapTaskList(r, user.ID, taskItemsFromPriority(high))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load recommendations")
		return
	}
	view.NextActions = nextActions
	var focusTask pgtype.UUID
	if len(high) > 0 {
		focusTask = high[0].ID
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
		relatedViews, err := h.mapKnowledgeList(r, user.ID, knowledgeItemsFromRelated(related))
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load recommendations")
			return
		}
		if err := h.attachKnowledgeMetaBatch(r, user.ID, relatedViews); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load recommendations")
			return
		}
		view.Related = relatedViews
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
