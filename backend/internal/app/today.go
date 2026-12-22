package app

import (
	"net/http"
	"strings"
	"time"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/jackc/pgx/v5/pgtype"
)

func (h *Handler) Today(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	prefs, err := h.q.GetUserByID(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load preferences")
		return
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date == "" {
		loc, err := time.LoadLocation(prefs.Timezone)
		if err != nil {
			loc = time.UTC
		}
		date = time.Now().In(loc).Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "date must be YYYY-MM-DD")
		return
	}

	dueRows, err := h.q.ListTasks(r.Context(), sqlcdb.ListTasksParams{UserID: user.ID, DueOn: mustDate(date)})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load today")
		return
	}
	overdueRows, err := h.q.ListTasks(r.Context(), sqlcdb.ListTasksParams{UserID: user.ID, DueBefore: mustDate(date)})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load today")
		return
	}
	openDue := dueRows[:0]
	for _, row := range dueRows {
		if row.Status != "done" {
			openDue = append(openDue, row)
		}
	}
	dueTasks, err := h.mapTaskList(r, user.ID, taskItemsFromList(openDue))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load today")
		return
	}
	overdue, err := h.mapTaskList(r, user.ID, taskItemsFromList(overdueRows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load today")
		return
	}

	reminders := []map[string]any{}
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, task_id, title, remind_at, is_done, snoozed_until
		FROM reminders
		WHERE user_id = $1 AND is_done = FALSE
		  AND COALESCE(snoozed_until, remind_at) <= NOW()
		  AND COALESCE(snoozed_until, remind_at)::date <= $2::date
		ORDER BY COALESCE(snoozed_until, remind_at)`, user.ID, date)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load reminders")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, taskID pgtype.UUID
		var title string
		var remind, snoozed pgtype.Timestamptz
		var done bool
		if err := rows.Scan(&id, &taskID, &title, &remind, &done, &snoozed); err != nil {
			continue
		}
		reminders = append(reminders, map[string]any{
			"id": ids.String(id), "task_id": ids.OptionalString(taskID), "title": title,
			"remind_at": TimeString(remind), "is_done": done, "snoozed_until": TimePtr(snoozed),
			"due": !remind.Time.After(time.Now()) && (!snoozed.Valid || !snoozed.Time.After(time.Now())),
		})
	}

	goals := []map[string]any{}
	goalRows, err := h.pool.Query(r.Context(), `
		SELECT g.id, g.title, g.target_date,
		       COUNT(m.id) FILTER (WHERE m.is_done) AS done_count,
		       COUNT(m.id) AS total_count
		FROM goals g
		LEFT JOIN goal_milestones m ON m.goal_id = g.id
		WHERE g.user_id = $1 AND g.status = 'active'
		GROUP BY g.id
		ORDER BY g.target_date NULLS LAST, g.created_at
		LIMIT 12`, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load goals")
		return
	}
	defer goalRows.Close()
	for goalRows.Next() {
		var id pgtype.UUID
		var title string
		var target pgtype.Date
		var doneCount, total int
		if err := goalRows.Scan(&id, &title, &target, &doneCount, &total); err != nil {
			continue
		}
		goals = append(goals, map[string]any{
			"id": ids.String(id), "title": title, "target_date": DatePtr(target),
			"done_count": doneCount, "total_count": total,
		})
	}

	journal := map[string]any{"date": date, "content": "", "id": nil, "prompt": "What matters today?"}
	var journalID pgtype.UUID
	var content string
	var updated pgtype.Timestamptz
	if err := h.pool.QueryRow(r.Context(), `
		SELECT id, content, updated_at FROM journal_entries WHERE user_id = $1 AND entry_date = $2`, user.ID, date).Scan(&journalID, &content, &updated); err == nil {
		journal = map[string]any{"id": ids.String(journalID), "date": date, "content": content, "updated_at": TimeString(updated)}
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"date": date, "due_tasks": dueTasks, "overdue_tasks": overdue,
		"reminders": reminders, "goals": goals, "journal": journal,
	})
}

func mustDate(value string) pgtype.Date {
	parsed, _ := time.Parse("2006-01-02", value)
	return pgtype.Date{Time: parsed, Valid: true}
}
