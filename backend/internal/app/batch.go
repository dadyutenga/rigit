package app

import (
	"net/http"
	"strconv"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/jackc/pgx/v5/pgtype"
)

type knowledgeListItem struct {
	ID          pgtype.UUID
	ProjectID   pgtype.UUID
	Type        string
	Title       string
	Content     *string
	SourceURL   *string
	IsPinned    bool
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
	ArchivedAt  pgtype.Timestamptz
	FolderID    pgtype.UUID
	Category    *string
	IsFavorite  bool
	CoverFileID pgtype.UUID
}

type taskListItem struct {
	ID          pgtype.UUID
	ProjectID   pgtype.UUID
	Title       string
	Description *string
	Status      string
	Priority    string
	DueDate     pgtype.Date
	CompletedAt pgtype.Timestamptz
	CreatedAt   pgtype.Timestamptz
	UpdatedAt   pgtype.Timestamptz
	ArchivedAt  pgtype.Timestamptz
}

func contentPtr(value any) *string {
	switch typed := value.(type) {
	case nil:
		return nil
	case string:
		if typed == "" {
			return nil
		}
		text := typed
		return &text
	case *string:
		return typed
	case []byte:
		if len(typed) == 0 {
			return nil
		}
		text := string(typed)
		return &text
	default:
		return nil
	}
}

func pageParams(r *http.Request, defaultLimit, maxLimit int32) (int32, int32) {
	limit := defaultLimit
	offset := int32(0)
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = int32(parsed)
		}
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			offset = int32(parsed)
		}
	}
	return limit, offset
}

func (h *Handler) mapKnowledgeList(r *http.Request, userID pgtype.UUID, rows []knowledgeListItem) ([]knowledgeView, error) {
	out := make([]knowledgeView, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	idsForTags := make([]pgtype.UUID, 0, len(rows))
	for _, row := range rows {
		idsForTags = append(idsForTags, row.ID)
	}
	tagRows, err := h.q.ListTagsForKnowledgeIDs(r.Context(), sqlcdb.ListTagsForKnowledgeIDsParams{
		UserID:       userID,
		KnowledgeIds: idsForTags,
	})
	if err != nil {
		return nil, err
	}
	tagsByItem := make(map[string][]tagView, len(rows))
	for _, tag := range tagRows {
		key := ids.String(tag.KnowledgeItemID)
		tagsByItem[key] = append(tagsByItem[key], tagView{ID: ids.String(tag.ID), Name: tag.Name})
	}
	for _, row := range rows {
		key := ids.String(row.ID)
		tags := tagsByItem[key]
		if tags == nil {
			tags = []tagView{}
		}
		out = append(out, knowledgeView{
			ID:          key,
			ProjectID:   ids.OptionalString(row.ProjectID),
			Type:        row.Type,
			Title:       row.Title,
			Content:     row.Content,
			SourceURL:   row.SourceURL,
			IsPinned:    row.IsPinned,
			FolderID:    ids.OptionalString(row.FolderID),
			Category:    row.Category,
			IsFavorite:  row.IsFavorite,
			CoverFileID: ids.OptionalString(row.CoverFileID),
			WordCount:   wordCount(row.Content),
			ReadingMin:  readingMinutes(row.Content),
			CreatedAt:   TimeString(row.CreatedAt),
			UpdatedAt:   TimeString(row.UpdatedAt),
			ArchivedAt:  TimePtr(row.ArchivedAt),
			Tags:        tags,
			VoiceNotes:  []voiceNoteView{},
		})
	}
	notes, err := h.loadVoiceNotes(r.Context(), userID, idsForTags)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if clips := notes[out[i].ID]; clips != nil {
			out[i].VoiceNotes = clips
		}
	}
	return out, nil
}

func knowledgeItemsFromList(rows []sqlcdb.ListKnowledgeRow) []knowledgeListItem {
	out := make([]knowledgeListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, knowledgeListItem{
			ID: row.ID, ProjectID: row.ProjectID, Type: row.Type, Title: row.Title, Content: contentPtr(row.Content),
			SourceURL: row.SourceUrl, IsPinned: row.IsPinned, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ArchivedAt: row.ArchivedAt,
			FolderID: row.FolderID, Category: row.Category, IsFavorite: row.IsFavorite, CoverFileID: row.CoverFileID,
		})
	}
	return out
}

func knowledgeItemsFromRecent(rows []sqlcdb.RecentKnowledgeRow) []knowledgeListItem {
	out := make([]knowledgeListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, knowledgeListItem{
			ID: row.ID, ProjectID: row.ProjectID, Type: row.Type, Title: row.Title, Content: contentPtr(row.Content),
			SourceURL: row.SourceUrl, IsPinned: row.IsPinned, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ArchivedAt: row.ArchivedAt,
			FolderID: row.FolderID, Category: row.Category, IsFavorite: row.IsFavorite, CoverFileID: row.CoverFileID,
		})
	}
	return out
}

func knowledgeItemsFromExport(rows []sqlcdb.ListAllKnowledgeForExportRow) []knowledgeListItem {
	out := make([]knowledgeListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, knowledgeListItem{
			ID: row.ID, ProjectID: row.ProjectID, Type: row.Type, Title: row.Title, Content: row.Content,
			SourceURL: row.SourceUrl, IsPinned: row.IsPinned, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ArchivedAt: row.ArchivedAt,
			FolderID: row.FolderID, Category: row.Category, IsFavorite: row.IsFavorite, CoverFileID: row.CoverFileID,
		})
	}
	return out
}

func (h *Handler) mapTaskList(r *http.Request, userID pgtype.UUID, rows []taskListItem) ([]taskView, error) {
	out := make([]taskView, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	taskIDs := make([]pgtype.UUID, 0, len(rows))
	for _, row := range rows {
		taskIDs = append(taskIDs, row.ID)
	}
	tagRows, err := h.q.ListTagsForTaskIDs(r.Context(), sqlcdb.ListTagsForTaskIDsParams{UserID: userID, TaskIds: taskIDs})
	if err != nil {
		return nil, err
	}
	tagsByTask := make(map[string][]tagView, len(rows))
	for _, tag := range tagRows {
		key := ids.String(tag.TaskID)
		tagsByTask[key] = append(tagsByTask[key], tagView{ID: ids.String(tag.ID), Name: tag.Name})
	}

	metaRows, err := h.pool.Query(r.Context(), `
		SELECT id, parent_id, due_at, recurrence
		FROM tasks
		WHERE user_id = $1 AND id = ANY($2)`, userID, taskIDs)
	if err != nil {
		return nil, err
	}
	defer metaRows.Close()
	type taskMeta struct {
		parent     pgtype.UUID
		dueAt      pgtype.Timestamptz
		recurrence string
	}
	metaByTask := make(map[string]taskMeta, len(rows))
	for metaRows.Next() {
		var id pgtype.UUID
		var meta taskMeta
		if err := metaRows.Scan(&id, &meta.parent, &meta.dueAt, &meta.recurrence); err != nil {
			return nil, err
		}
		metaByTask[ids.String(id)] = meta
	}
	if err := metaRows.Err(); err != nil {
		return nil, err
	}

	for _, row := range rows {
		key := ids.String(row.ID)
		tags := tagsByTask[key]
		if tags == nil {
			tags = []tagView{}
		}
		view := taskView{
			ID:          key,
			ProjectID:   ids.OptionalString(row.ProjectID),
			Title:       row.Title,
			Description: row.Description,
			Status:      row.Status,
			Priority:    row.Priority,
			DueDate:     DatePtr(row.DueDate),
			Recurrence:  "none",
			CompletedAt: TimePtr(row.CompletedAt),
			CreatedAt:   TimeString(row.CreatedAt),
			UpdatedAt:   TimeString(row.UpdatedAt),
			ArchivedAt:  TimePtr(row.ArchivedAt),
			Tags:        tags,
		}
		if meta, ok := metaByTask[key]; ok {
			view.ParentID = ids.OptionalString(meta.parent)
			view.DueAt = TimePtr(meta.dueAt)
			if meta.recurrence != "" {
				view.Recurrence = meta.recurrence
			}
		}
		out = append(out, view)
	}
	return out, nil
}

func taskItemsFromList(rows []sqlcdb.ListTasksRow) []taskListItem {
	out := make([]taskListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, taskListItem{
			ID: row.ID, ProjectID: row.ProjectID, Title: row.Title, Description: row.Description, Status: row.Status, Priority: row.Priority,
			DueDate: row.DueDate, CompletedAt: row.CompletedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ArchivedAt: row.ArchivedAt,
		})
	}
	return out
}

func taskItemsFromExport(rows []sqlcdb.ListAllTasksForExportRow) []taskListItem {
	out := make([]taskListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, taskListItem{
			ID: row.ID, ProjectID: row.ProjectID, Title: row.Title, Description: row.Description, Status: row.Status, Priority: row.Priority,
			DueDate: row.DueDate, CompletedAt: row.CompletedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ArchivedAt: row.ArchivedAt,
		})
	}
	return out
}

func taskItemsFromRange(rows []sqlcdb.ListTasksInRangeRow) []taskListItem {
	out := make([]taskListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, taskListItem{
			ID: row.ID, ProjectID: row.ProjectID, Title: row.Title, Description: row.Description, Status: row.Status, Priority: row.Priority,
			DueDate: row.DueDate, CompletedAt: row.CompletedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ArchivedAt: row.ArchivedAt,
		})
	}
	return out
}

func taskItemsFromPriority(rows []sqlcdb.ListHighPriorityOpenTasksRow) []taskListItem {
	out := make([]taskListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, taskListItem{
			ID: row.ID, ProjectID: row.ProjectID, Title: row.Title, Description: row.Description, Status: row.Status, Priority: row.Priority,
			DueDate: row.DueDate, CompletedAt: row.CompletedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ArchivedAt: row.ArchivedAt,
		})
	}
	return out
}

func knowledgeItemsFromRelated(rows []sqlcdb.ListRelatedKnowledgeRow) []knowledgeListItem {
	out := make([]knowledgeListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, knowledgeListItem{
			ID: row.ID, ProjectID: row.ProjectID, Type: row.Type, Title: row.Title, Content: row.Content,
			SourceURL: row.SourceUrl, IsPinned: row.IsPinned, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ArchivedAt: row.ArchivedAt,
		})
	}
	return out
}

func (h *Handler) attachKnowledgeMetaBatch(r *http.Request, userID pgtype.UUID, views []knowledgeView) error {
	if len(views) == 0 {
		return nil
	}
	itemIDs := make([]pgtype.UUID, 0, len(views))
	for _, view := range views {
		id, err := ids.Parse(view.ID)
		if err != nil {
			return err
		}
		itemIDs = append(itemIDs, id)
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, folder_id, category, is_favorite, cover_file_id
		FROM knowledge_items
		WHERE user_id = $1 AND id = ANY($2)`, userID, itemIDs)
	if err != nil {
		return err
	}
	defer rows.Close()
	type meta struct {
		folder   pgtype.UUID
		category *string
		favorite bool
		cover    pgtype.UUID
	}
	byID := make(map[string]meta, len(views))
	for rows.Next() {
		var id pgtype.UUID
		var item meta
		if err := rows.Scan(&id, &item.folder, &item.category, &item.favorite, &item.cover); err != nil {
			return err
		}
		byID[ids.String(id)] = item
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range views {
		if item, ok := byID[views[i].ID]; ok {
			views[i].FolderID = ids.OptionalString(item.folder)
			views[i].Category = item.category
			views[i].IsFavorite = item.favorite
			views[i].CoverFileID = ids.OptionalString(item.cover)
		}
	}
	return nil
}
