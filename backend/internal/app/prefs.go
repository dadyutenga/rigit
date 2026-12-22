package app

import (
	"net/http"
	"strings"
	"time"

	"github.com/dadyutenga/rigit/internal/auth"
	"github.com/dadyutenga/rigit/internal/httpx"
)

func (h *Handler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	row, err := h.q.GetUserByID(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load preferences")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"timezone":                 row.Timezone,
		"daily_digest_enabled":     row.DailyDigestEnabled,
		"daily_digest_time":        row.DailyDigestTime,
		"reminder_emails_enabled":  row.ReminderEmailsEnabled,
		"landing_page":             row.LandingPage,
		"calendar_feed_configured": row.CalendarFeedTokenHash != nil && *row.CalendarFeedTokenHash != "",
	})
}

func (h *Handler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Timezone              *string `json:"timezone"`
		DailyDigestEnabled    *bool   `json:"daily_digest_enabled"`
		DailyDigestTime       *string `json:"daily_digest_time"`
		ReminderEmailsEnabled *bool   `json:"reminder_emails_enabled"`
		LandingPage           *string `json:"landing_page"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if req.Timezone != nil {
		if _, err := time.LoadLocation(strings.TrimSpace(*req.Timezone)); err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "timezone is invalid")
			return
		}
	}
	if req.DailyDigestTime != nil {
		if _, err := time.Parse("15:04", strings.TrimSpace(*req.DailyDigestTime)); err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "daily_digest_time must be HH:MM")
			return
		}
	}
	if req.LandingPage != nil && *req.LandingPage != "today" && *req.LandingPage != "dashboard" {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "landing_page must be today or dashboard")
		return
	}
	_, err := h.pool.Exec(r.Context(), `
		UPDATE users SET
			timezone = COALESCE($2, timezone),
			daily_digest_enabled = COALESCE($3, daily_digest_enabled),
			daily_digest_time = COALESCE($4, daily_digest_time),
			reminder_emails_enabled = COALESCE($5, reminder_emails_enabled),
			landing_page = COALESCE($6, landing_page),
			updated_at = NOW()
		WHERE id = $1`, user.ID, trimPtr(req.Timezone), req.DailyDigestEnabled, trimPtr(req.DailyDigestTime), req.ReminderEmailsEnabled, trimPtr(req.LandingPage))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not save preferences")
		return
	}
	h.GetPreferences(w, r)
}

func (h *Handler) RotateCalendarFeed(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	raw, hash, err := auth.NewToken()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create calendar link")
		return
	}
	if _, err := h.pool.Exec(r.Context(), `UPDATE users SET calendar_feed_token_hash = $2, updated_at = NOW() WHERE id = $1`, user.ID, hash); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not save calendar link")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"token": raw})
}

func (h *Handler) RevokeCalendarFeed(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if _, err := h.pool.Exec(r.Context(), `UPDATE users SET calendar_feed_token_hash = NULL, updated_at = NOW() WHERE id = $1`, user.ID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not revoke calendar link")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) TestDigest(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if h.mail == nil || !h.mail.Ready() {
		httpx.Error(w, http.StatusServiceUnavailable, "mail_unavailable", "Email is not configured")
		return
	}
	row, err := h.q.GetUserByID(r.Context(), user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load preferences")
		return
	}
	loc, err := time.LoadLocation(row.Timezone)
	if err != nil {
		loc = time.UTC
	}
	today := time.Now().In(loc).Format("2006-01-02")
	scheduler := NewScheduler(h.pool, h.mail)
	body, err := scheduler.digestBody(r.Context(), user.ID, today)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not build digest")
		return
	}
	if _, err := h.mail.SendText(r.Context(), row.Email, "RigIT daily digest", body, ""); err != nil {
		httpx.Error(w, http.StatusBadGateway, "mail_failed", "Could not send the digest")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
