package app

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (h *Handler) GetJournal(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	var id pgtype.UUID
	var content string
	var updated pgtype.Timestamptz
	err := h.pool.QueryRow(r.Context(), `
		SELECT id, content, updated_at FROM journal_entries
		WHERE user_id = $1 AND entry_date = $2`, user.ID, date).Scan(&id, &content, &updated)
	if err != nil {
		httpx.JSON(w, http.StatusOK, map[string]any{"date": date, "content": "", "id": nil})
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": ids.String(id), "date": date, "content": content, "updated_at": TimeString(updated)})
}

func (h *Handler) SaveJournal(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Date    string `json:"date"`
		Content string `json:"content"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if req.Date == "" {
		req.Date = time.Now().Format("2006-01-02")
	}
	var currentUpdated pgtype.Timestamptz
	_ = h.pool.QueryRow(r.Context(), `SELECT updated_at FROM journal_entries WHERE user_id = $1 AND entry_date = $2`, user.ID, req.Date).Scan(&currentUpdated)
	if currentUpdated.Valid && !preconditionMatches(w, r, currentUpdated) {
		return
	}
	var id pgtype.UUID
	err := h.pool.QueryRow(r.Context(), `
		INSERT INTO journal_entries (user_id, entry_date, content)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, entry_date)
		DO UPDATE SET content = EXCLUDED.content, updated_at = NOW()
		RETURNING id`, user.ID, req.Date, req.Content).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not save journal")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"id": ids.String(id), "date": req.Date, "content": req.Content})
}

func (h *Handler) ListReading(w http.ResponseWriter, r *http.Request) {
	h.listSimple(w, r, `
		SELECT id, kind, title, author, source_url, status, notes, created_at, updated_at
		FROM reading_items WHERE user_id = $1 ORDER BY updated_at DESC`,
		func(rows interface{ Scan(...any) error }) (map[string]any, error) {
			var id pgtype.UUID
			var kind, title, status string
			var author, source, notes *string
			var created, updated pgtype.Timestamptz
			if err := rows.Scan(&id, &kind, &title, &author, &source, &status, &notes, &created, &updated); err != nil {
				return nil, err
			}
			return map[string]any{
				"id": ids.String(id), "kind": kind, "title": title, "author": author, "source_url": source,
				"status": status, "notes": notes, "created_at": TimeString(created), "updated_at": TimeString(updated),
			}, nil
		})
}

func (h *Handler) CreateReading(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Kind      string  `json:"kind"`
		Title     string  `json:"title"`
		Author    *string `json:"author"`
		SourceURL *string `json:"source_url"`
		Notes     *string `json:"notes"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if !validStatus(req.Kind, "article", "book", "paper") || strings.TrimSpace(req.Title) == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Kind and title are required")
		return
	}
	var id pgtype.UUID
	err := h.pool.QueryRow(r.Context(), `
		INSERT INTO reading_items (user_id, kind, title, author, source_url, notes)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		user.ID, req.Kind, strings.TrimSpace(req.Title), trimPtr(req.Author), trimPtr(req.SourceURL), trimPtr(req.Notes)).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not add reading item")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": ids.String(id), "kind": req.Kind, "title": strings.TrimSpace(req.Title), "status": "queued"})
}

func (h *Handler) UpdateReading(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Status *string `json:"status"`
		Notes  *string `json:"notes"`
		Title  *string `json:"title"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if req.Status != nil && !validStatus(*req.Status, "queued", "reading", "finished") {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Status is invalid")
		return
	}
	_, err := h.pool.Exec(r.Context(), `
		UPDATE reading_items SET
			status = COALESCE($3, status),
			notes = CASE WHEN $4 THEN $5 ELSE notes END,
			title = COALESCE($6, title),
			updated_at = NOW()
		WHERE id = $1 AND user_id = $2`, id, user.ID, req.Status, req.Notes != nil, trimPtr(req.Notes), trimPtr(req.Title))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update reading item")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) DeleteReading(w http.ResponseWriter, r *http.Request) {
	h.deleteOwned(w, r, `DELETE FROM reading_items WHERE id = $1 AND user_id = $2`)
}

func (h *Handler) ListGoals(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, title, description, status, target_date, created_at
		FROM goals WHERE user_id = $1 ORDER BY created_at DESC`, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list goals")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id pgtype.UUID
		var title, status string
		var description *string
		var target pgtype.Date
		var created pgtype.Timestamptz
		if err := rows.Scan(&id, &title, &description, &status, &target, &created); err != nil {
			continue
		}
		milestones := h.goalMilestones(r, id)
		out = append(out, map[string]any{
			"id": ids.String(id), "title": title, "description": description, "status": status,
			"target_date": DatePtr(target), "created_at": TimeString(created), "milestones": milestones,
		})
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) goalMilestones(r *http.Request, goalID pgtype.UUID) []map[string]any {
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, title, is_done, position FROM goal_milestones WHERE goal_id = $1 ORDER BY position`, goalID)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id pgtype.UUID
		var title string
		var done bool
		var position int
		if err := rows.Scan(&id, &title, &done, &position); err == nil {
			out = append(out, map[string]any{"id": ids.String(id), "title": title, "is_done": done, "position": position})
		}
	}
	return out
}

func (h *Handler) CreateGoal(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Title       string  `json:"title"`
		Description *string `json:"description"`
		TargetDate  *string `json:"target_date"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Goal title is required")
		return
	}
	target, err := ParseDate(req.TargetDate)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "target_date must be YYYY-MM-DD")
		return
	}
	var id pgtype.UUID
	err = h.pool.QueryRow(r.Context(), `
		INSERT INTO goals (user_id, title, description, target_date)
		VALUES ($1, $2, $3, $4) RETURNING id`, user.ID, strings.TrimSpace(req.Title), trimPtr(req.Description), target).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create goal")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": ids.String(id), "title": strings.TrimSpace(req.Title), "status": "active", "milestones": []any{}})
}

func (h *Handler) UpdateGoal(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Title  *string `json:"title"`
		Status *string `json:"status"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if req.Status != nil && !validStatus(*req.Status, "active", "completed", "archived") {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Status is invalid")
		return
	}
	_, err := h.pool.Exec(r.Context(), `
		UPDATE goals SET title = COALESCE($3, title), status = COALESCE($4, status), updated_at = NOW()
		WHERE id = $1 AND user_id = $2`, id, user.ID, trimPtr(req.Title), req.Status)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update goal")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) AddMilestone(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Title string `json:"title"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	var milestoneID pgtype.UUID
	err := h.pool.QueryRow(r.Context(), `
		INSERT INTO goal_milestones (goal_id, title, position)
		SELECT $1, $2, COALESCE((SELECT MAX(position) + 1 FROM goal_milestones WHERE goal_id = $1), 0)
		WHERE EXISTS (SELECT 1 FROM goals WHERE id = $1 AND user_id = $3)
		RETURNING id`, id, strings.TrimSpace(req.Title), user.ID).Scan(&milestoneID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not add milestone")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": ids.String(milestoneID), "title": strings.TrimSpace(req.Title), "is_done": false})
}

func (h *Handler) UpdateMilestone(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	itemID, err := ids.Parse(chiURL(r, "itemId"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "Resource id is invalid")
		return
	}
	var req struct {
		IsDone *bool `json:"is_done"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	_, err = h.pool.Exec(r.Context(), `
		UPDATE goal_milestones m
		SET is_done = COALESCE($3, m.is_done)
		FROM goals g
		WHERE m.id = $1 AND m.goal_id = g.id AND g.user_id = $2`, itemID, user.ID, req.IsDone)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update milestone")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	h.listSimple(w, r, `
		SELECT id, kind, name, content, created_at FROM templates WHERE user_id = $1 ORDER BY name`,
		func(rows interface{ Scan(...any) error }) (map[string]any, error) {
			var id pgtype.UUID
			var kind, name, content string
			var created pgtype.Timestamptz
			if err := rows.Scan(&id, &kind, &name, &content, &created); err != nil {
				return nil, err
			}
			return map[string]any{"id": ids.String(id), "kind": kind, "name": name, "content": content, "created_at": TimeString(created)}, nil
		})
}

func (h *Handler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Kind    string `json:"kind"`
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if !validStatus(req.Kind, "note", "project", "task") || strings.TrimSpace(req.Name) == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Kind and name are required")
		return
	}
	var id pgtype.UUID
	err := h.pool.QueryRow(r.Context(), `
		INSERT INTO templates (user_id, kind, name, content) VALUES ($1, $2, $3, $4) RETURNING id`,
		user.ID, req.Kind, strings.TrimSpace(req.Name), req.Content).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create template")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": ids.String(id), "kind": req.Kind, "name": strings.TrimSpace(req.Name), "content": req.Content})
}

func (h *Handler) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	h.deleteOwned(w, r, `DELETE FROM templates WHERE id = $1 AND user_id = $2`)
}

func (h *Handler) ListReminders(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	dueOnly := r.URL.Query().Get("due") == "true"
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, task_id, title, remind_at, is_done, created_at, notified_at, snoozed_until, delivery_error
		FROM reminders
		WHERE user_id = $1 AND ($2 = FALSE OR (is_done = FALSE AND COALESCE(snoozed_until, remind_at) <= NOW()))
		ORDER BY remind_at`, user.ID, dueOnly)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list reminders")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, taskID pgtype.UUID
		var title string
		var remind pgtype.Timestamptz
		var done bool
		var created, notified, snoozed pgtype.Timestamptz
		var deliveryError *string
		if err := rows.Scan(&id, &taskID, &title, &remind, &done, &created, &notified, &snoozed, &deliveryError); err != nil {
			continue
		}
		out = append(out, map[string]any{
			"id": ids.String(id), "task_id": ids.OptionalString(taskID), "title": title,
			"remind_at": TimeString(remind), "is_done": done, "created_at": TimeString(created),
			"notified_at": TimePtr(notified), "snoozed_until": TimePtr(snoozed), "delivery_error": deliveryError,
		})
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) CreateReminder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Title    string  `json:"title"`
		RemindAt string  `json:"remind_at"`
		TaskID   *string `json:"task_id"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	when, err := time.Parse(time.RFC3339, req.RemindAt)
	if err != nil {
		when, err = time.Parse("2006-01-02T15:04", req.RemindAt)
	}
	if err != nil || strings.TrimSpace(req.Title) == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Title and remind_at are required")
		return
	}
	taskID, err := ids.Optional(req.TaskID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "task_id is invalid")
		return
	}
	if taskID.Valid {
		var owned int
		if err := h.pool.QueryRow(r.Context(), `SELECT 1 FROM tasks WHERE id = $1 AND user_id = $2`, taskID, user.ID).Scan(&owned); err != nil {
			httpx.Error(w, http.StatusNotFound, "not_found", "Task not found")
			return
		}
	}
	var id pgtype.UUID
	err = h.pool.QueryRow(r.Context(), `
		INSERT INTO reminders (user_id, task_id, title, remind_at)
		VALUES ($1, $2, $3, $4) RETURNING id`, user.ID, nullableUUID(taskID), strings.TrimSpace(req.Title), when).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create reminder")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": ids.String(id), "title": strings.TrimSpace(req.Title), "remind_at": when.UTC().Format(time.RFC3339), "is_done": false})
}

func (h *Handler) UpdateReminder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		IsDone       *bool   `json:"is_done"`
		SnoozeMinutes *int   `json:"snooze_minutes"`
		SnoozedUntil *string `json:"snoozed_until"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	var snooze any
	if req.SnoozeMinutes != nil && *req.SnoozeMinutes > 0 {
		snooze = time.Now().UTC().Add(time.Duration(*req.SnoozeMinutes) * time.Minute)
	} else if req.SnoozedUntil != nil && strings.TrimSpace(*req.SnoozedUntil) != "" {
		parsed, err := time.Parse(time.RFC3339, *req.SnoozedUntil)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "snoozed_until must be RFC3339")
			return
		}
		snooze = parsed
	}
	_, err := h.pool.Exec(r.Context(), `
		UPDATE reminders
		SET is_done = COALESCE($3, is_done),
		    snoozed_until = CASE WHEN $4 THEN $5 ELSE snoozed_until END,
		    notified_at = CASE WHEN $4 THEN NULL ELSE notified_at END
		WHERE id = $1 AND user_id = $2`, id, user.ID, req.IsDone, snooze != nil, snooze)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update reminder")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) DeleteReminder(w http.ResponseWriter, r *http.Request) {
	h.deleteOwned(w, r, `DELETE FROM reminders WHERE id = $1 AND user_id = $2`)
}

func (h *Handler) DeleteGoal(w http.ResponseWriter, r *http.Request) {
	h.deleteOwned(w, r, `DELETE FROM goals WHERE id = $1 AND user_id = $2`)
}

func (h *Handler) Trash(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	files, _ := h.listDeletedFiles(r, user.ID)
	httpx.JSON(w, http.StatusOK, map[string]any{"files": files})
}

func (h *Handler) listDeletedFiles(r *http.Request, userID pgtype.UUID) ([]fileView, error) {
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, folder_id, project_id, name, original_name, extension, mime_type, size_bytes,
		       description, width, height, duration_seconds, is_pinned, created_at, updated_at, deleted_at
		FROM files WHERE user_id = $1 AND deleted_at IS NOT NULL
		ORDER BY deleted_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []fileView{}
	for rows.Next() {
		item, err := scanFile(rows)
		if err == nil {
			out = append(out, item)
		}
	}
	return out, nil
}

func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var totalBytes int64
	var fileCount int
	_ = h.pool.QueryRow(r.Context(), `
		SELECT COALESCE(SUM(size_bytes), 0), COUNT(*) FROM files WHERE user_id = $1 AND deleted_at IS NULL`, user.ID).Scan(&totalBytes, &fileCount)
	rows, err := h.pool.Query(r.Context(), `
		SELECT extension, COUNT(*), COALESCE(SUM(size_bytes), 0)
		FROM files WHERE user_id = $1 AND deleted_at IS NULL
		GROUP BY extension ORDER BY SUM(size_bytes) DESC`, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load analytics")
		return
	}
	defer rows.Close()
	byExt := []map[string]any{}
	for rows.Next() {
		var ext string
		var count int
		var size int64
		if err := rows.Scan(&ext, &count, &size); err == nil {
			byExt = append(byExt, map[string]any{"extension": ext, "count": count, "size_bytes": size})
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"total_bytes": totalBytes, "file_count": fileCount, "by_extension": byExt})
}

func (h *Handler) StorageStatus(w http.ResponseWriter, r *http.Request) {
	if _, ok := currentUser(w, r); !ok {
		return
	}
	info := h.store.Info()
	reachable := h.store.Ping(r.Context()) == nil
	httpx.JSON(w, http.StatusOK, map[string]any{
		"backend":           info.Backend,
		"bucket":            info.Bucket,
		"endpoint":          info.Endpoint,
		"region":            info.Region,
		"path":              info.Path,
		"access_key_hint":   h.accessKeyHint,
		"secret_configured": h.secretSet,
		"quota_bytes":       h.quotaBytes,
		"reachable":         reachable,
	})
}

func (h *Handler) ImportWorkspace(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	contentType := r.Header.Get("Content-Type")
	created := 0
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(maxRequestBytes); err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "Import file is invalid")
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "file is required")
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "Could not read import")
			return
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(header.Filename), "."))
		switch ext {
		case "md", "markdown", "txt":
			if err := h.importNote(r, user.ID, strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename)), string(data)); err == nil {
				created++
			}
		case "json":
			n, err := h.importJSON(r, user.ID, data)
			if err != nil {
				httpx.Error(w, http.StatusBadRequest, "validation_error", err.Error())
				return
			}
			created += n
		case "zip":
			n, err := h.importZip(r, user.ID, data)
			if err != nil {
				httpx.Error(w, http.StatusBadRequest, "validation_error", err.Error())
				return
			}
			created += n
		default:
			httpx.Error(w, http.StatusBadRequest, "validation_error", "Import supports Markdown, JSON, and ZIP")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]any{"imported": created})
		return
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Could not read import")
		return
	}
	n, err := h.importJSON(r, user.ID, data)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"imported": n})
}

func (h *Handler) importNote(r *http.Request, userID pgtype.UUID, title, content string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		title = "Imported note"
	}
	_, err := h.pool.Exec(r.Context(), `
		INSERT INTO knowledge_items (user_id, type, title, content)
		VALUES ($1, 'note', $2, $3)`, userID, title, content)
	return err
}

func (h *Handler) importJSON(r *http.Request, userID pgtype.UUID, data []byte) (int, error) {
	var payload struct {
		Notes []struct {
			Title   string `json:"title"`
			Content string `json:"content"`
			Type    string `json:"type"`
		} `json:"notes"`
		Knowledge []struct {
			Title   string  `json:"title"`
			Content *string `json:"content"`
			Type    string  `json:"type"`
		} `json:"knowledge"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return 0, err
	}
	count := 0
	for _, note := range payload.Notes {
		itemType := note.Type
		if !validStatus(itemType, knowledgeTypes()...) {
			itemType = "note"
		}
		content := note.Content
		if err := h.importTyped(r, userID, itemType, note.Title, &content); err == nil {
			count++
		}
	}
	for _, item := range payload.Knowledge {
		itemType := item.Type
		if !validStatus(itemType, knowledgeTypes()...) {
			itemType = "note"
		}
		if err := h.importTyped(r, userID, itemType, item.Title, item.Content); err == nil {
			count++
		}
	}
	return count, nil
}

func (h *Handler) importTyped(r *http.Request, userID pgtype.UUID, itemType, title string, content *string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return io.EOF
	}
	_, err := h.pool.Exec(r.Context(), `
		INSERT INTO knowledge_items (user_id, type, title, content)
		VALUES ($1, $2, $3, $4)`, userID, itemType, title, content)
	return err
}

func (h *Handler) importZip(r *http.Request, userID pgtype.UUID, data []byte) (int, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return 0, err
	}
	count := 0
	for _, file := range reader.File {
		if file.FileInfo().IsDir() || count >= 200 {
			continue
		}
		name := filepath.Base(file.Name)
		if name == "" || strings.HasPrefix(name, ".") {
			continue
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
		if ext != "md" && ext != "markdown" && ext != "txt" && ext != "json" {
			continue
		}
		src, err := file.Open()
		if err != nil {
			continue
		}
		body, err := io.ReadAll(io.LimitReader(src, 2<<20))
		src.Close()
		if err != nil {
			continue
		}
		if ext == "json" {
			n, err := h.importJSON(r, userID, body)
			if err == nil {
				count += n
			}
			continue
		}
		if err := h.importNote(r, userID, strings.TrimSuffix(name, filepath.Ext(name)), string(body)); err == nil {
			count++
		}
	}
	return count, nil
}

func (h *Handler) listSimple(w http.ResponseWriter, r *http.Request, query string, scan func(interface{ Scan(...any) error }) (map[string]any, error)) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	rows, err := h.pool.Query(r.Context(), query, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load items")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load items")
			return
		}
		out = append(out, item)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) deleteOwned(w http.ResponseWriter, r *http.Request, query string) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := h.pool.Exec(r.Context(), query, id, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete item")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func chiURL(r *http.Request, key string) string {
	return chi.URLParam(r, key)
}
