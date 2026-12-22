package app

import (
	"net/http"
	"strings"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/jackc/pgx/v5/pgtype"
)

type knowledgeView struct {
	ID          string          `json:"id"`
	ProjectID   *string         `json:"project_id"`
	Type        string          `json:"type"`
	Title       string          `json:"title"`
	Content     *string         `json:"content"`
	SourceURL   *string         `json:"source_url"`
	IsPinned    bool            `json:"is_pinned"`
	FolderID    *string         `json:"folder_id"`
	Category    *string         `json:"category"`
	IsFavorite  bool            `json:"is_favorite"`
	CoverFileID *string         `json:"cover_file_id"`
	WordCount   int             `json:"word_count"`
	ReadingMin  int             `json:"reading_minutes"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
	ArchivedAt  *string         `json:"archived_at"`
	Tags        []tagView       `json:"tags"`
	VoiceNotes  []voiceNoteView `json:"voice_notes"`
}

type knowledgeWrite struct {
	ProjectID   *string  `json:"project_id"`
	Type        *string  `json:"type"`
	Title       *string  `json:"title"`
	Content     *string  `json:"content"`
	SourceURL   *string  `json:"source_url"`
	IsPinned    *bool    `json:"is_pinned"`
	TagIDs      []string `json:"tag_ids"`
	Archived    *bool    `json:"archived"`
	FolderID    *string  `json:"folder_id"`
	Category    *string  `json:"category"`
	IsFavorite  *bool    `json:"is_favorite"`
	CoverFileID *string  `json:"cover_file_id"`
}

func (h *Handler) mapKnowledge(r *http.Request, userID, id, projectID pgtype.UUID, itemType, title string, content, sourceURL *string, pinned bool, created, updated, archived pgtype.Timestamptz) (knowledgeView, error) {
	tags, err := h.q.ListTagsForKnowledge(r.Context(), sqlcdb.ListTagsForKnowledgeParams{KnowledgeItemID: id, UserID: userID})
	if err != nil {
		return knowledgeView{}, err
	}
	view := knowledgeView{
		ID:         ids.String(id),
		ProjectID:  ids.OptionalString(projectID),
		Type:       itemType,
		Title:      title,
		Content:    content,
		SourceURL:  sourceURL,
		IsPinned:   pinned,
		WordCount:  wordCount(content),
		ReadingMin: readingMinutes(content),
		CreatedAt:  TimeString(created),
		UpdatedAt:  TimeString(updated),
		ArchivedAt: TimePtr(archived),
		Tags:       mapTags(tags),
		VoiceNotes: []voiceNoteView{},
	}
	h.attachKnowledgeMeta(r, id, &view)
	notes, err := h.loadVoiceNotes(r.Context(), userID, []pgtype.UUID{id})
	if err != nil {
		return knowledgeView{}, err
	}
	if clips := notes[ids.String(id)]; clips != nil {
		view.VoiceNotes = clips
	}
	return view, nil
}

func (h *Handler) ListKnowledge(w http.ResponseWriter, r *http.Request) {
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
	folderID, err := optionalQueryUUID(r, "folder_id")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "folder_id is invalid")
		return
	}
	limit, offset := pageParams(r, 50, 200)
	rows, err := h.q.ListKnowledge(r.Context(), sqlcdb.ListKnowledgeParams{
		UserID:       user.ID,
		ArchivedOnly: r.URL.Query().Get("archived") == "true",
		Type:         optionalQuery(r, "type"),
		ProjectID:    projectID,
		FolderID:     folderID,
		TagID:        tagID,
		Summary:      r.URL.Query().Get("summary") == "true",
		PageLimit:    limit,
		PageOffset:   offset,
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list knowledge")
		return
	}
	out, err := h.mapKnowledgeList(r, user.ID, knowledgeItemsFromList(rows))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list knowledge")
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) CreateKnowledge(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req knowledgeWrite
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	title := ""
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
	}
	itemType := "note"
	if req.Type != nil {
		itemType = *req.Type
	}
	if title == "" || len(title) > 250 || !validStatus(itemType, knowledgeTypes()...) {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Title and a valid type are required")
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
	tagIDs, err := h.ensureTags(r.Context(), user.ID, req.TagIDs)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "One or more tags are invalid")
		return
	}
	pinned := false
	if req.IsPinned != nil {
		pinned = *req.IsPinned
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create item")
		return
	}
	defer tx.Rollback(r.Context())
	q := h.q.WithTx(tx)
	row, err := q.CreateKnowledge(r.Context(), sqlcdb.CreateKnowledgeParams{
		UserID:    user.ID,
		ProjectID: projectID,
		Type:      itemType,
		Title:     title,
		Content:   trimPtr(req.Content),
		SourceUrl: trimPtr(req.SourceURL),
		IsPinned:  pinned,
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create item")
		return
	}
	for _, tagID := range tagIDs {
		if err := q.AddKnowledgeTag(r.Context(), sqlcdb.AddKnowledgeTagParams{KnowledgeItemID: row.ID, TagID: tagID}); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not attach tags")
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create item")
		return
	}
	h.applyKnowledgeMeta(r, user.ID, row.ID, req)
	h.snapshotKnowledge(r, user.ID, row.ID, row.Title, row.Content)
	h.syncKnowledgeLinks(r, user.ID, row.ID, row.Content)
	h.logActivity(r, user.ID, "created", "knowledge", row.ID, row.Title)
	item, err := h.mapKnowledge(r, user.ID, row.ID, row.ProjectID, row.Type, row.Title, row.Content, row.SourceUrl, row.IsPinned, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create item")
		return
	}
	httpx.JSON(w, http.StatusCreated, item)
}

func (h *Handler) GetKnowledge(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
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

func (h *Handler) UpdateKnowledge(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req knowledgeWrite
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" || len(title) > 250 {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "Title is required")
			return
		}
		req.Title = &title
	}
	if req.Type != nil && !validStatus(*req.Type, knowledgeTypes()...) {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Type is invalid")
		return
	}
	current, err := h.q.GetKnowledge(r.Context(), sqlcdb.GetKnowledgeParams{ID: id, UserID: user.ID})
	if err != nil {
		notFoundOrError(w, err, "Note not found", "Could not update note")
		return
	}
	if !preconditionMatches(w, r, current.UpdatedAt) {
		return
	}
	params := sqlcdb.UpdateKnowledgeParams{
		ID: id, UserID: user.ID, Type: req.Type, Title: req.Title, IsPinned: req.IsPinned, Archived: req.Archived,
	}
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
	if req.Content != nil {
		params.SetContent = true
		params.Content = trimPtr(req.Content)
	}
	if req.SourceURL != nil {
		params.SetSourceUrl = true
		params.SourceUrl = trimPtr(req.SourceURL)
	}

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update item")
		return
	}
	defer tx.Rollback(r.Context())
	q := h.q.WithTx(tx)
	row, err := q.UpdateKnowledge(r.Context(), params)
	if err != nil {
		notFoundOrError(w, err, "Item not found", "Could not update item")
		return
	}
	if req.TagIDs != nil {
		tagIDs, err := h.ensureTags(r.Context(), user.ID, req.TagIDs)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "One or more tags are invalid")
			return
		}
		if err := q.DeleteKnowledgeTags(r.Context(), id); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update tags")
			return
		}
		for _, tagID := range tagIDs {
			if err := q.AddKnowledgeTag(r.Context(), sqlcdb.AddKnowledgeTagParams{KnowledgeItemID: id, TagID: tagID}); err != nil {
				httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update tags")
				return
			}
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update item")
		return
	}
	h.applyKnowledgeMeta(r, user.ID, row.ID, req)
	if req.Title != nil || req.Content != nil {
		h.snapshotKnowledge(r, user.ID, row.ID, row.Title, row.Content)
		h.syncKnowledgeLinks(r, user.ID, row.ID, row.Content)
	}
	item, err := h.mapKnowledge(r, user.ID, row.ID, row.ProjectID, row.Type, row.Title, row.Content, row.SourceUrl, row.IsPinned, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update item")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteKnowledge(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("permanent") == "true" {
		if err := h.deleteKnowledgePermanent(r.Context(), user.ID, id); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete item")
			return
		}
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	row, err := h.q.ArchiveKnowledge(r.Context(), sqlcdb.ArchiveKnowledgeParams{ID: id, UserID: user.ID})
	if err != nil {
		notFoundOrError(w, err, "Item not found", "Could not archive item")
		return
	}
	item, err := h.mapKnowledge(r, user.ID, row.ID, row.ProjectID, row.Type, row.Title, row.Content, row.SourceUrl, row.IsPinned, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not archive item")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) RestoreKnowledge(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	row, err := h.q.RestoreKnowledge(r.Context(), sqlcdb.RestoreKnowledgeParams{ID: id, UserID: user.ID})
	if err != nil {
		notFoundOrError(w, err, "Item not found", "Could not restore item")
		return
	}
	item, err := h.mapKnowledge(r, user.ID, row.ID, row.ProjectID, row.Type, row.Title, row.Content, row.SourceUrl, row.IsPinned, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not restore item")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}
