package app

import (
	"net/http"
	"strings"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/jackc/pgx/v5/pgtype"
)

type taskView struct {
	ID          string    `json:"id"`
	ProjectID   *string   `json:"project_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	DueDate     *string   `json:"due_date"`
	ParentID    *string   `json:"parent_id"`
	DueAt       *string   `json:"due_at"`
	Recurrence  string    `json:"recurrence"`
	CompletedAt *string   `json:"completed_at"`
	CreatedAt   string    `json:"created_at"`
	UpdatedAt   string    `json:"updated_at"`
	ArchivedAt  *string   `json:"archived_at"`
	Tags        []tagView `json:"tags"`
}

type taskWrite struct {
	ProjectID      *string  `json:"project_id"`
	Title          *string  `json:"title"`
	Description    *string  `json:"description"`
	Status         *string  `json:"status"`
	Priority       *string  `json:"priority"`
	DueDate        *string  `json:"due_date"`
	TagIDs         []string `json:"tag_ids"`
	Archived       *bool    `json:"archived"`
	ParentID       *string  `json:"parent_id"`
	DueAt          *string  `json:"due_at"`
	Recurrence     *string  `json:"recurrence"`
	RecurrenceRule *string  `json:"recurrence_rule"`
}

func (h *Handler) mapTask(r *http.Request, userID pgtype.UUID, id, projectID pgtype.UUID, title string, description *string, status, priority string, due pgtype.Date, completed, created, updated, archived pgtype.Timestamptz) (taskView, error) {
	tags, err := h.q.ListTagsForTask(r.Context(), sqlcdb.ListTagsForTaskParams{TaskID: id, UserID: userID})
	if err != nil {
		return taskView{}, err
	}
	view := taskView{
		ID:          ids.String(id),
		ProjectID:   ids.OptionalString(projectID),
		Title:       title,
		Description: description,
		Status:      status,
		Priority:    priority,
		DueDate:     DatePtr(due),
		Recurrence:  "none",
		CompletedAt: TimePtr(completed),
		CreatedAt:   TimeString(created),
		UpdatedAt:   TimeString(updated),
		ArchivedAt:  TimePtr(archived),
		Tags:        mapTags(tags),
	}
	h.attachTaskMeta(r, id, &view)
	return view, nil
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	projectID, err := optionalQueryUUID(r, "project_id")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "project_id is invalid")
		return
	}
	tagID, err := optionalQueryUUID(r, "tag_id")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "tag_id is invalid")
		return
	}
	dueOn, err := optionalQueryDate(r, "due_on")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "due_on must be YYYY-MM-DD")
		return
	}
	dueBefore, err := optionalQueryDate(r, "due_before")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "due_before must be YYYY-MM-DD")
		return
	}
	dueAfter, err := optionalQueryDate(r, "due_after")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "due_after must be YYYY-MM-DD")
		return
	}

	rows, err := h.q.ListTasks(r.Context(), sqlcdb.ListTasksParams{
		UserID:       user.ID,
		ArchivedOnly: r.URL.Query().Get("archived") == "true",
		Status:       optionalQuery(r, "status"),
		ProjectID:    projectID,
		Priority:     optionalQuery(r, "priority"),
		TagID:        tagID,
		DueOn:        dueOn,
		DueBefore:    dueBefore,
		DueAfter:     dueAfter,
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list tasks")
		return
	}
	out, err := h.mapTaskList(r, user.ID, taskItemsFromList(rows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list tasks")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req taskWrite
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	title := ""
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
	}
	if title == "" || len(title) > 250 {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Task title is required")
		return
	}
	status := "todo"
	if req.Status != nil {
		status = *req.Status
	}
	priority := "medium"
	if req.Priority != nil {
		priority = *req.Priority
	}
	if !validStatus(status, "todo", "in_progress", "done") || !validStatus(priority, "low", "medium", "high", "urgent") {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Task status or priority is invalid")
		return
	}
	projectID, err := ids.Optional(req.ProjectID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "project_id is invalid")
		return
	}
	if err := h.ensureProject(r.Context(), user.ID, projectID); err != nil {
		notFoundOrError(w, err, "Project not found", "Could not validate project")
		return
	}
	due, err := ParseDate(req.DueDate)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "due_date must be YYYY-MM-DD")
		return
	}
	tagIDs, err := h.ensureTags(r.Context(), user.ID, req.TagIDs)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "One or more tags are invalid")
		return
	}
	if req.ParentID != nil && strings.TrimSpace(*req.ParentID) != "" {
		parentID, err := ids.Parse(*req.ParentID)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "parent_id is invalid")
			return
		}
		if _, err := h.q.GetTask(r.Context(), sqlcdb.GetTaskParams{ID: parentID, UserID: user.ID}); err != nil {
			notFoundOrError(w, err, "Parent task not found", "Could not validate parent task")
			return
		}
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create task")
		return
	}
	defer tx.Rollback(r.Context())
	q := h.q.WithTx(tx)
	row, err := q.CreateTask(r.Context(), sqlcdb.CreateTaskParams{
		UserID:      user.ID,
		ProjectID:   projectID,
		Title:       title,
		Description: trimPtr(req.Description),
		Status:      status,
		Priority:    priority,
		DueDate:     due,
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create task")
		return
	}
	for _, tagID := range tagIDs {
		if err := q.AddTaskTag(r.Context(), sqlcdb.AddTaskTagParams{TaskID: row.ID, TagID: tagID}); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not attach tags")
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create task")
		return
	}
	h.applyTaskMeta(r, user.ID, row.ID, req)
	h.logTaskEvent(r, user.ID, row.ID, "created", row.Title)
	h.logActivity(r, user.ID, "created", "task", row.ID, row.Title)
	item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create task")
		return
	}
	httpx.JSON(w, http.StatusCreated, item)
}

func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	row, err := h.q.GetTask(r.Context(), sqlcdb.GetTaskParams{ID: id, UserID: user.ID})
	if err != nil {
		notFoundOrError(w, err, "Task not found", "Could not load task")
		return
	}
	item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load task")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req taskWrite
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" || len(title) > 250 {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "Task title is required")
			return
		}
		req.Title = &title
	}
	if req.Status != nil && !validStatus(*req.Status, "todo", "in_progress", "done") {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Task status is invalid")
		return
	}
	if req.Priority != nil && !validStatus(*req.Priority, "low", "medium", "high", "urgent") {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Task priority is invalid")
		return
	}

	params := sqlcdb.UpdateTaskParams{ID: id, UserID: user.ID, Title: req.Title, Status: req.Status, Priority: req.Priority, Archived: req.Archived}
	if req.ProjectID != nil {
		projectID, err := ids.Optional(req.ProjectID)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "project_id is invalid")
			return
		}
		if err := h.ensureProject(r.Context(), user.ID, projectID); err != nil {
			notFoundOrError(w, err, "Project not found", "Could not validate project")
			return
		}
		params.SetProject = true
		params.ProjectID = projectID
	}
	if req.Description != nil {
		params.SetDescription = true
		params.Description = trimPtr(req.Description)
	}
	if req.DueDate != nil {
		due, err := ParseDate(req.DueDate)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "due_date must be YYYY-MM-DD")
			return
		}
		params.SetDueDate = true
		params.DueDate = due
	}

	previous, err := h.q.GetTask(r.Context(), sqlcdb.GetTaskParams{ID: id, UserID: user.ID})
	if err != nil {
		notFoundOrError(w, err, "Task not found", "Could not update task")
		return
	}
	if !preconditionMatches(w, r, previous.UpdatedAt) {
		return
	}
	if req.ParentID != nil && strings.TrimSpace(*req.ParentID) != "" {
		parentID, err := ids.Parse(*req.ParentID)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "parent_id is invalid")
			return
		}
		if _, err := h.q.GetTask(r.Context(), sqlcdb.GetTaskParams{ID: parentID, UserID: user.ID}); err != nil {
			notFoundOrError(w, err, "Parent task not found", "Could not validate parent task")
			return
		}
	}
	if req.Recurrence != nil && !validStatus(*req.Recurrence, "none", "daily", "weekly", "monthly", "custom") {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Recurrence is invalid")
		return
	}
	if req.Recurrence != nil && *req.Recurrence == "custom" {
		rule := ""
		if req.RecurrenceRule != nil {
			rule = *req.RecurrenceRule
		}
		if _, _, err := parseCustomRule(rule); err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "Custom recurrence needs every:N:days, every:N:weeks, or every:N:months")
			return
		}
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update task")
		return
	}
	defer tx.Rollback(r.Context())
	q := h.q.WithTx(tx)
	row, err := q.UpdateTask(r.Context(), params)
	if err != nil {
		notFoundOrError(w, err, "Task not found", "Could not update task")
		return
	}
	if req.TagIDs != nil {
		tagIDs, err := h.ensureTags(r.Context(), user.ID, req.TagIDs)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "One or more tags are invalid")
			return
		}
		if err := q.DeleteTaskTags(r.Context(), id); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update tags")
			return
		}
		for _, tagID := range tagIDs {
			if err := q.AddTaskTag(r.Context(), sqlcdb.AddTaskTagParams{TaskID: id, TagID: tagID}); err != nil {
				httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update tags")
				return
			}
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update task")
		return
	}
	h.applyTaskMeta(r, user.ID, row.ID, req)
	if req.Status != nil && *req.Status == "done" && previous.Status != "done" {
		h.spawnRecurrence(r, user.ID, row.ID)
		h.logTaskEvent(r, user.ID, row.ID, "completed", row.Title)
	} else if req.Status != nil {
		h.logTaskEvent(r, user.ID, row.ID, "updated", *req.Status)
	}
	item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update task")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("permanent") == "true" {
		if err := h.q.DeleteTask(r.Context(), sqlcdb.DeleteTaskParams{ID: id, UserID: user.ID}); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete task")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	row, err := h.q.ArchiveTask(r.Context(), sqlcdb.ArchiveTaskParams{ID: id, UserID: user.ID})
	if err != nil {
		notFoundOrError(w, err, "Task not found", "Could not archive task")
		return
	}
	item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not archive task")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) RestoreTask(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	row, err := h.q.RestoreTask(r.Context(), sqlcdb.RestoreTaskParams{ID: id, UserID: user.ID})
	if err != nil {
		notFoundOrError(w, err, "Task not found", "Could not restore task")
		return
	}
	item, err := h.mapTask(r, user.ID, row.ID, row.ProjectID, row.Title, row.Description, row.Status, row.Priority, row.DueDate, row.CompletedAt, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not restore task")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}
