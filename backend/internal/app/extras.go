package app

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var wikiLink = regexp.MustCompile(`\[\[([^\]]+)\]\]`)

func wordCount(content *string) int {
	if content == nil {
		return 0
	}
	return len(strings.Fields(*content))
}

func readingMinutes(content *string) int {
	words := wordCount(content)
	if words == 0 {
		return 0
	}
	minutes := words / 200
	if minutes < 1 {
		return 1
	}
	return minutes
}

func (h *Handler) attachKnowledgeMeta(r *http.Request, id pgtype.UUID, view *knowledgeView) {
	var folderID, coverID pgtype.UUID
	var category *string
	var favorite bool
	err := h.pool.QueryRow(r.Context(), `
		SELECT folder_id, category, is_favorite, cover_file_id
		FROM knowledge_items WHERE id = $1`, id).Scan(&folderID, &category, &favorite, &coverID)
	if err != nil {
		return
	}
	view.FolderID = ids.OptionalString(folderID)
	view.Category = category
	view.IsFavorite = favorite
	view.CoverFileID = ids.OptionalString(coverID)
}

func (h *Handler) applyKnowledgeMeta(r *http.Request, userID, id pgtype.UUID, req knowledgeWrite) {
	if req.FolderID == nil && req.Category == nil && req.IsFavorite == nil && req.CoverFileID == nil {
		return
	}
	folderID, _ := ids.Optional(req.FolderID)
	coverID, _ := ids.Optional(req.CoverFileID)
	_, _ = h.pool.Exec(r.Context(), `
		UPDATE knowledge_items SET
			folder_id = CASE WHEN $3 THEN $4 ELSE folder_id END,
			category = CASE WHEN $5 THEN $6 ELSE category END,
			is_favorite = COALESCE($7, is_favorite),
			cover_file_id = CASE WHEN $8 THEN $9 ELSE cover_file_id END,
			updated_at = NOW()
		WHERE id = $1 AND user_id = $2`,
		id, userID, req.FolderID != nil, nullableUUID(folderID), req.Category != nil, trimPtr(req.Category), req.IsFavorite, req.CoverFileID != nil, nullableUUID(coverID))
}

func (h *Handler) snapshotKnowledge(r *http.Request, userID, id pgtype.UUID, title string, content *string) {
	tag, err := h.pool.Exec(r.Context(), `
		UPDATE knowledge_versions
		SET title = $2, content = $3, created_at = NOW()
		WHERE id = (
			SELECT id FROM knowledge_versions
			WHERE knowledge_item_id = $1
			ORDER BY created_at DESC
			LIMIT 1
		)
		AND created_at > NOW() - INTERVAL '20 seconds'`, id, title, content)
	if err == nil && tag.RowsAffected() > 0 {
		return
	}
	_, _ = h.pool.Exec(r.Context(), `
		INSERT INTO knowledge_versions (knowledge_item_id, user_id, title, content)
		VALUES ($1, $2, $3, $4)`, id, userID, title, content)
	_, _ = h.pool.Exec(r.Context(), `
		DELETE FROM knowledge_versions
		WHERE knowledge_item_id = $1
		  AND id NOT IN (
			SELECT id FROM knowledge_versions WHERE knowledge_item_id = $1 ORDER BY created_at DESC LIMIT 30
		  )`, id)
}

func (h *Handler) syncKnowledgeLinks(r *http.Request, userID, sourceID pgtype.UUID, content *string) {
	_, _ = h.pool.Exec(r.Context(), `DELETE FROM knowledge_links WHERE source_id = $1`, sourceID)
	if content == nil {
		return
	}
	seen := map[string]struct{}{}
	for _, match := range wikiLink.FindAllStringSubmatch(*content, -1) {
		title := strings.TrimSpace(match[1])
		if title == "" {
			continue
		}
		if _, ok := seen[strings.ToLower(title)]; ok {
			continue
		}
		seen[strings.ToLower(title)] = struct{}{}
		var target pgtype.UUID
		err := h.pool.QueryRow(r.Context(), `
			SELECT id FROM knowledge_items
			WHERE user_id = $1 AND lower(title) = lower($2) AND archived_at IS NULL
			LIMIT 1`, userID, title).Scan(&target)
		if err != nil || !target.Valid || target == sourceID {
			continue
		}
		_, _ = h.pool.Exec(r.Context(), `
			INSERT INTO knowledge_links (source_id, target_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`, sourceID, target)
	}
}

func (h *Handler) KnowledgeVersions(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT v.id, v.title, v.content, v.created_at
		FROM knowledge_versions v
		JOIN knowledge_items k ON k.id = v.knowledge_item_id
		WHERE v.knowledge_item_id = $1 AND k.user_id = $2
		ORDER BY v.created_at DESC
		LIMIT 30`, id, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load versions")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var versionID pgtype.UUID
		var title string
		var content *string
		var created pgtype.Timestamptz
		if err := rows.Scan(&versionID, &title, &content, &created); err != nil {
			continue
		}
		out = append(out, map[string]any{
			"id": ids.String(versionID), "title": title, "content": content, "created_at": TimeString(created),
		})
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) RestoreKnowledgeVersion(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		VersionID string `json:"version_id"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	versionID, err := ids.Parse(req.VersionID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "version_id is invalid")
		return
	}
	var title string
	var content *string
	err = h.pool.QueryRow(r.Context(), `
		SELECT v.title, v.content
		FROM knowledge_versions v
		JOIN knowledge_items k ON k.id = v.knowledge_item_id
		WHERE v.id = $1 AND v.knowledge_item_id = $2 AND k.user_id = $3`, versionID, id, user.ID).Scan(&title, &content)
	if err != nil {
		notFoundOrError(w, err, "Version not found", "Could not restore version")
		return
	}
	_, err = h.pool.Exec(r.Context(), `
		UPDATE knowledge_items SET title = $3, content = $4, updated_at = NOW()
		WHERE id = $1 AND user_id = $2`, id, user.ID, title, content)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not restore version")
		return
	}
	h.snapshotKnowledge(r, user.ID, id, title, content)
	h.syncKnowledgeLinks(r, user.ID, id, content)
	row, err := h.q.GetKnowledge(r.Context(), sqlcdb.GetKnowledgeParams{ID: id, UserID: user.ID})
	if err != nil {
		notFoundOrError(w, err, "Item not found", "Could not load item")
		return
	}
	item, err := h.mapKnowledge(r, user.ID, row.ID, row.ProjectID, row.Type, row.Title, row.Content, row.SourceUrl, row.IsPinned, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load item")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) KnowledgeLinks(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	outgoing := h.linkedKnowledge(r, user.ID, `
		SELECT k.id, k.title, k.type
		FROM knowledge_links l
		JOIN knowledge_items k ON k.id = l.target_id
		WHERE l.source_id = $1 AND k.user_id = $2`, id)
	backlinks := h.linkedKnowledge(r, user.ID, `
		SELECT k.id, k.title, k.type
		FROM knowledge_links l
		JOIN knowledge_items k ON k.id = l.source_id
		WHERE l.target_id = $1 AND k.user_id = $2`, id)
	related := h.linkedKnowledge(r, user.ID, `
		SELECT DISTINCT k.id, k.title, k.type
		FROM knowledge_items current
		JOIN knowledge_items k ON k.user_id = current.user_id AND k.id <> current.id AND k.archived_at IS NULL
		LEFT JOIN knowledge_item_tags a ON a.knowledge_item_id = current.id
		LEFT JOIN knowledge_item_tags b ON b.knowledge_item_id = k.id AND b.tag_id = a.tag_id
		WHERE current.id = $1 AND current.user_id = $2
		  AND (k.project_id = current.project_id AND current.project_id IS NOT NULL OR b.tag_id IS NOT NULL)
		LIMIT 8`, id)
	httpx.JSON(w, http.StatusOK, map[string]any{
		"outgoing":  outgoing,
		"backlinks": backlinks,
		"related":   related,
	})
}

func (h *Handler) linkedKnowledge(r *http.Request, userID pgtype.UUID, query string, id pgtype.UUID) []map[string]string {
	rows, err := h.pool.Query(r.Context(), query, id, userID)
	if err != nil {
		return []map[string]string{}
	}
	defer rows.Close()
	out := []map[string]string{}
	for rows.Next() {
		var itemID pgtype.UUID
		var title, itemType string
		if err := rows.Scan(&itemID, &title, &itemType); err != nil {
			continue
		}
		out = append(out, map[string]string{"id": ids.String(itemID), "title": title, "type": itemType})
	}
	return out
}

func (h *Handler) attachTaskMeta(r *http.Request, id pgtype.UUID, view *taskView) {
	var parent pgtype.UUID
	var dueAt pgtype.Timestamptz
	var recurrence string
	err := h.pool.QueryRow(r.Context(), `
		SELECT parent_id, due_at, recurrence FROM tasks WHERE id = $1`, id).Scan(&parent, &dueAt, &recurrence)
	if err != nil {
		return
	}
	view.ParentID = ids.OptionalString(parent)
	view.DueAt = TimePtr(dueAt)
	if recurrence != "" {
		view.Recurrence = recurrence
	}
}

func (h *Handler) applyTaskMeta(r *http.Request, userID, id pgtype.UUID, req taskWrite) {
	if req.ParentID == nil && req.DueAt == nil && req.Recurrence == nil && req.RecurrenceRule == nil {
		return
	}
	parentID, err := ids.Optional(req.ParentID)
	if err != nil {
		return
	}
	if parentID.Valid {
		var owned int
		if err := h.pool.QueryRow(r.Context(), `SELECT 1 FROM tasks WHERE id = $1 AND user_id = $2`, parentID, userID).Scan(&owned); err != nil {
			return
		}
	}
	var dueAt any
	if req.DueAt != nil && strings.TrimSpace(*req.DueAt) != "" {
		parsed, err := time.Parse(time.RFC3339, *req.DueAt)
		if err != nil {
			parsed, err = time.Parse("2006-01-02T15:04", *req.DueAt)
		}
		if err == nil {
			dueAt = parsed
		}
	}
	recurrence := req.Recurrence
	if recurrence != nil && !validStatus(*recurrence, "none", "daily", "weekly", "monthly", "custom") {
		recurrence = nil
	}
	_, _ = h.pool.Exec(r.Context(), `
		UPDATE tasks SET
			parent_id = CASE WHEN $3 THEN $4 ELSE parent_id END,
			due_at = CASE WHEN $5 THEN $6 ELSE due_at END,
			recurrence = COALESCE($7, recurrence),
			recurrence_rule = CASE WHEN $8 THEN $9 ELSE recurrence_rule END,
			updated_at = NOW()
		WHERE id = $1 AND user_id = $2`,
		id, userID, req.ParentID != nil, nullableUUID(parentID), req.DueAt != nil, dueAt, recurrence, req.RecurrenceRule != nil, trimPtr(req.RecurrenceRule))
}

func (h *Handler) logTaskEvent(r *http.Request, userID, taskID pgtype.UUID, kind, detail string) {
	_, _ = h.pool.Exec(r.Context(), `
		INSERT INTO task_events (task_id, user_id, kind, detail)
		VALUES ($1, $2, $3, $4)`, taskID, userID, kind, detail)
}

func parseCustomRule(rule string) (int, string, error) {
	parts := strings.Split(strings.TrimSpace(rule), ":")
	if len(parts) != 3 || parts[0] != "every" {
		return 0, "", fmt.Errorf("invalid rule")
	}
	n, err := strconv.Atoi(parts[1])
	if err != nil || n < 1 || n > 365 {
		return 0, "", fmt.Errorf("invalid interval")
	}
	switch parts[2] {
	case "days", "weeks", "months":
		return n, parts[2], nil
	default:
		return 0, "", fmt.Errorf("invalid unit")
	}
}

func (h *Handler) spawnRecurrence(r *http.Request, userID, taskID pgtype.UUID) {
	var title string
	var description *string
	var projectID pgtype.UUID
	var priority, recurrence string
	var rule *string
	var due pgtype.Date
	err := h.pool.QueryRow(r.Context(), `
		SELECT title, description, project_id, priority, recurrence, recurrence_rule, due_date
		FROM tasks WHERE id = $1 AND user_id = $2`, taskID, userID).Scan(&title, &description, &projectID, &priority, &recurrence, &rule, &due)
	if err != nil || recurrence == "none" {
		return
	}
	next := time.Now()
	if due.Valid {
		next = due.Time
	}
	switch recurrence {
	case "daily":
		next = next.AddDate(0, 0, 1)
	case "weekly":
		next = next.AddDate(0, 0, 7)
	case "monthly":
		next = next.AddDate(0, 1, 0)
	case "custom":
		raw := ""
		if rule != nil {
			raw = *rule
		}
		n, unit, err := parseCustomRule(raw)
		if err != nil {
			return
		}
		switch unit {
		case "days":
			next = next.AddDate(0, 0, n)
		case "weeks":
			next = next.AddDate(0, 0, 7*n)
		case "months":
			next = next.AddDate(0, n, 0)
		}
	default:
		return
	}
	var spawned pgtype.UUID
	err = h.pool.QueryRow(r.Context(), `
		INSERT INTO tasks (user_id, project_id, title, description, status, priority, due_date, recurrence, recurrence_rule)
		VALUES ($1, $2, $3, $4, 'todo', $5, $6, $7, $8)
		RETURNING id`,
		userID, nullableUUID(projectID), title, description, priority, next, recurrence, rule).Scan(&spawned)
	if err != nil {
		return
	}
	_, _ = h.pool.Exec(r.Context(), `
		INSERT INTO task_tags (task_id, tag_id)
		SELECT $1, tag_id FROM task_tags WHERE task_id = $2`, spawned, taskID)
	_, _ = h.pool.Exec(r.Context(), `
		INSERT INTO task_checklist_items (task_id, title, is_done, position)
		SELECT $1, title, FALSE, position FROM task_checklist_items WHERE task_id = $2`, spawned, taskID)
}

func (h *Handler) ListChecklist(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT c.id, c.title, c.is_done, c.position
		FROM task_checklist_items c
		JOIN tasks t ON t.id = c.task_id
		WHERE c.task_id = $1 AND t.user_id = $2
		ORDER BY c.position, c.created_at`, id, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load checklist")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var itemID pgtype.UUID
		var title string
		var done bool
		var position int
		if err := rows.Scan(&itemID, &title, &done, &position); err != nil {
			continue
		}
		out = append(out, map[string]any{"id": ids.String(itemID), "title": title, "is_done": done, "position": position})
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) AddChecklistItem(w http.ResponseWriter, r *http.Request) {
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
	title := strings.TrimSpace(req.Title)
	if title == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Checklist title is required")
		return
	}
	var itemID pgtype.UUID
	err := h.pool.QueryRow(r.Context(), `
		INSERT INTO task_checklist_items (task_id, title, position)
		SELECT $1, $2, COALESCE((SELECT MAX(position) + 1 FROM task_checklist_items WHERE task_id = $1), 0)
		WHERE EXISTS (SELECT 1 FROM tasks WHERE id = $1 AND user_id = $3)
		RETURNING id`, id, title, user.ID).Scan(&itemID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not add checklist item")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"id": ids.String(itemID), "title": title, "is_done": false})
}

func (h *Handler) UpdateChecklistItem(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	itemID, err := ids.Parse(chi.URLParam(r, "itemId"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "Resource id is invalid")
		return
	}
	var req struct {
		Title  *string `json:"title"`
		IsDone *bool   `json:"is_done"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	_, err = h.pool.Exec(r.Context(), `
		UPDATE task_checklist_items c
		SET title = COALESCE($3, c.title), is_done = COALESCE($4, c.is_done)
		FROM tasks t
		WHERE c.id = $1 AND c.task_id = t.id AND t.user_id = $2`, itemID, user.ID, trimPtr(req.Title), req.IsDone)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update checklist item")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) DeleteChecklistItem(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	itemID, err := ids.Parse(chi.URLParam(r, "itemId"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "Resource id is invalid")
		return
	}
	_, err = h.pool.Exec(r.Context(), `
		DELETE FROM task_checklist_items c
		USING tasks t
		WHERE c.id = $1 AND c.task_id = t.id AND t.user_id = $2`, itemID, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete checklist item")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) TaskEvents(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT e.id, e.kind, e.detail, e.created_at
		FROM task_events e
		JOIN tasks t ON t.id = e.task_id
		WHERE e.task_id = $1 AND t.user_id = $2
		ORDER BY e.created_at DESC
		LIMIT 40`, id, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load task history")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var eventID pgtype.UUID
		var kind string
		var detail *string
		var created pgtype.Timestamptz
		if err := rows.Scan(&eventID, &kind, &detail, &created); err != nil {
			continue
		}
		out = append(out, map[string]any{"id": ids.String(eventID), "kind": kind, "detail": detail, "created_at": TimeString(created)})
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) ListSubtasks(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := h.q.GetTask(r.Context(), sqlcdb.GetTaskParams{ID: id, UserID: user.ID}); err != nil {
		notFoundOrError(w, err, "Task not found", "Could not load subtasks")
		return
	}
	rows, err := h.q.ListSubtasks(r.Context(), sqlcdb.ListSubtasksParams{UserID: user.ID, ParentID: id})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load subtasks")
		return
	}
	items := make([]taskListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, taskListItem{
			ID: row.ID, ProjectID: row.ProjectID, Title: row.Title, Description: row.Description, Status: row.Status, Priority: row.Priority,
			DueDate: row.DueDate, CompletedAt: row.CompletedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ArchivedAt: row.ArchivedAt,
		})
	}
	mapped, err := h.mapTaskList(r, user.ID, items)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load subtasks")
		return
	}
	httpx.JSON(w, http.StatusOK, mapped)
}

var _ = unicode.IsSpace
