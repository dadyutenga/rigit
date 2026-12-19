package app

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/dadi/rigit/internal/database/sqlcdb"
	"github.com/dadi/rigit/internal/httpx"
	"github.com/jackc/pgx/v5/pgtype"
)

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
	out := make([]taskView, 0, len(rows))
	for _, row := range rows {
		item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load calendar")
			return
		}
		out = append(out, item)
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"month": month,
		"tasks": out,
	})
}

func (h *Handler) CalendarICS(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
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
