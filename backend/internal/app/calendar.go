package app

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dadyutenga/rigit/internal/auth"
	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/jackc/pgx/v5/pgtype"
)

func authUserOrFeed(h *Handler, w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	if user, ok := auth.UserFromContext(r.Context()); ok {
		return user, true
	}
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if token == "" {
		httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
		return auth.User{}, false
	}
	var user auth.User
	err := h.pool.QueryRow(r.Context(), `
		SELECT id, email FROM users WHERE calendar_feed_token_hash = $1`, auth.HashToken(token)).Scan(&user.ID, &user.Email)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
		return auth.User{}, false
	}
	return user, true
}

func (h *Handler) Calendar(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	month := strings.TrimSpace(r.URL.Query().Get("month"))
	if month == "" {
		month = time.Now().UTC().Format("2006-01")
	}
	start, err := time.Parse("2006-01", month)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "month must be YYYY-MM")
		return
	}
	end := start.AddDate(0, 1, 0)
	rows, err := h.q.ListTasksInRange(r.Context(), sqlcdb.ListTasksInRangeParams{
		UserID:    user.ID,
		StartDate: pgtype.Date{Time: start, Valid: true},
		EndDate:   pgtype.Date{Time: end, Valid: true},
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load calendar")
		return
	}
	out, err := h.mapTaskList(r, user.ID, taskItemsFromRange(rows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load calendar")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"month": month,
		"tasks": out,
	})
}

func (h *Handler) CalendarICS(w http.ResponseWriter, r *http.Request) {
	user, ok := authUserOrFeed(h, w, r)
	if !ok {
		return
	}
	rows, err := h.q.ListOpenTasksForCalendar(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not export calendar")
		return
	}
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//RigIT//EN\r\nCALSCALE:GREGORIAN\r\n")
	for _, row := range rows {
		if !row.DueDate.Valid {
			continue
		}
		stamp := row.UpdatedAt.Time.UTC().Format("20060102T150405Z")
		day := row.DueDate.Time.Format("20060102")
		fmt.Fprintf(&b, "BEGIN:VEVENT\r\nUID:%s@rigit\r\nDTSTAMP:%s\r\nDTSTART;VALUE=DATE:%s\r\nSUMMARY:%s\r\nSTATUS:%s\r\nEND:VEVENT\r\n",
			idsSafe(row.ID), stamp, day, icsEscape(row.Title), icsStatus(row.Status))
	}
	reminderRows, err := h.pool.Query(r.Context(), `
		SELECT id, title, remind_at, created_at
		FROM reminders
		WHERE user_id = $1 AND is_done = FALSE
		ORDER BY remind_at`, user.ID)
	if err == nil {
		defer reminderRows.Close()
		for reminderRows.Next() {
			var id pgtype.UUID
			var title string
			var remind, updated pgtype.Timestamptz
			if err := reminderRows.Scan(&id, &title, &remind, &updated); err != nil {
				continue
			}
			stamp := updated.Time.UTC().Format("20060102T150405Z")
			start := remind.Time.UTC().Format("20060102T150405Z")
			fmt.Fprintf(&b, "BEGIN:VEVENT\r\nUID:reminder-%s@rigit\r\nDTSTAMP:%s\r\nDTSTART:%s\r\nSUMMARY:%s\r\nEND:VEVENT\r\n",
				idsSafe(id), stamp, start, icsEscape(title))
		}
	}
	b.WriteString("END:VCALENDAR\r\n")
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="rigit.ics"`)
	_, _ = w.Write([]byte(b.String()))
}

func icsEscape(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, ";", `\;`)
	value = strings.ReplaceAll(value, ",", `\,`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	return value
}

func icsStatus(status string) string {
	if status == "done" {
		return "COMPLETED"
	}
	return "CONFIRMED"
}
