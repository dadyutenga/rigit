package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	minVoiceDurationSeconds = 1
	maxVoiceDurationSeconds = 900
	maxKnowledgeTitleRunes  = 250
)

var (
	errNotAudio   = errors.New("file must be an audio clip")
	errVoiceStore = errors.New("could not save voice note")
)

type voiceNoteView struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	MimeType        string `json:"mime_type"`
	DurationSeconds int    `json:"duration_seconds"`
	CreatedAt       string `json:"created_at"`
}

type voiceClipInput struct {
	KnowledgeID pgtype.UUID
	CreateNote  bool
	Title       string
	Content     *string
	FolderID    pgtype.UUID
	ProjectID   pgtype.UUID
	Filename    string
	Data        []byte
	Duration    int
}

type voiceClipResult struct {
	KnowledgeID pgtype.UUID
	FileID      pgtype.UUID
	Clip        voiceNoteView
}

func clampDurationSeconds(value int) int {
	if value < minVoiceDurationSeconds {
		return minVoiceDurationSeconds
	}
	if value > maxVoiceDurationSeconds {
		return maxVoiceDurationSeconds
	}
	return value
}

func parseDurationSeconds(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return clampDurationSeconds(0), nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("duration_seconds must be an integer")
	}
	return clampDurationSeconds(value), nil
}

func voiceNoteTitle(now time.Time) string {
	return now.UTC().Format("Voice note · 2 Jan 15:04")
}

func voiceNoteTitleFrom(raw string, now time.Time) string {
	title := strings.TrimSpace(raw)
	if title == "" {
		title = voiceNoteTitle(now)
	}
	if utf8.RuneCountInString(title) > maxKnowledgeTitleRunes {
		title = strings.TrimSpace(string([]rune(title)[:maxKnowledgeTitleRunes]))
	}
	if title == "" {
		title = voiceNoteTitle(now)
	}
	return title
}

func voiceStoreErr(err error) error {
	slog.Error("save voice clip", "err", err)
	return errVoiceStore
}

func writeVoiceSaveError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errQuotaExceeded):
		httpx.Error(w, http.StatusInsufficientStorage, "quota_exceeded", err.Error())
	case errors.Is(err, pgx.ErrNoRows):
		httpx.Error(w, http.StatusNotFound, "not_found", "Item not found")
	case errors.Is(err, errVoiceStore):
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not save voice note")
	default:
		httpx.Error(w, http.StatusBadRequest, "validation_error", err.Error())
	}
}

func (h *Handler) loadVoiceNotes(ctx context.Context, userID pgtype.UUID, knowledgeIDs []pgtype.UUID) (map[string][]voiceNoteView, error) {
	grouped := map[string][]voiceNoteView{}
	if len(knowledgeIDs) == 0 {
		return grouped, nil
	}
	rows, err := h.pool.Query(ctx, `
		SELECT fl.knowledge_item_id, f.id, f.name, f.mime_type, f.duration_seconds, f.created_at
		FROM file_links fl
		JOIN files f ON f.id = fl.file_id
		WHERE fl.knowledge_item_id = ANY($1)
		  AND f.user_id = $2
		  AND f.deleted_at IS NULL
		  AND f.mime_type LIKE 'audio/%'
		ORDER BY f.created_at ASC`, knowledgeIDs, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var knowledgeID, fileID pgtype.UUID
		var name, mime string
		var duration *int
		var created pgtype.Timestamptz
		if err := rows.Scan(&knowledgeID, &fileID, &name, &mime, &duration, &created); err != nil {
			return nil, err
		}
		seconds := 0
		if duration != nil {
			seconds = *duration
		}
		key := ids.String(knowledgeID)
		grouped[key] = append(grouped[key], voiceNoteView{
			ID:              ids.String(fileID),
			Name:            name,
			MimeType:        mime,
			DurationSeconds: seconds,
			CreatedAt:       TimeString(created),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return grouped, nil
}

func (h *Handler) CreateKnowledgeVoice(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	filename, data, ok := readVoiceUpload(w, r)
	if !ok {
		return
	}
	duration, err := parseDurationSeconds(r.FormValue("duration_seconds"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	folderID, err := ids.Optional(optionalForm(r, "folder_id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "folder_id is invalid")
		return
	}
	projectID, err := ids.Optional(optionalForm(r, "project_id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "project_id is invalid")
		return
	}
	if err := h.ensureFolder(r.Context(), user.ID, folderID); err != nil {
		notFoundOrError(w, err, "Folder not found", "Could not validate folder")
		return
	}
	if err := h.ensureProject(r.Context(), user.ID, projectID); err != nil {
		notFoundOrError(w, err, "Project not found", "Could not validate project")
		return
	}
	title := voiceNoteTitleFrom(r.FormValue("title"), time.Now())
	result, err := h.saveVoiceClip(r, user.ID, voiceClipInput{
		CreateNote: true,
		Title:      title,
		Content:    trimPtr(optionalForm(r, "content")),
		FolderID:   folderID,
		ProjectID:  projectID,
		Filename:   filename,
		Data:       data,
		Duration:   duration,
	})
	if err != nil {
		writeVoiceSaveError(w, err)
		return
	}
	row, err := h.q.GetKnowledge(r.Context(), sqlcdb.GetKnowledgeParams{ID: result.KnowledgeID, UserID: user.ID})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not save voice note")
		return
	}
	h.snapshotKnowledge(r, user.ID, row.ID, row.Title, row.Content)
	h.syncKnowledgeLinks(r, user.ID, row.ID, row.Content)
	h.logActivity(r, user.ID, "created", "knowledge", row.ID, row.Title)
	h.logActivity(r, user.ID, "uploaded", "file", result.FileID, result.Clip.Name)
	item, err := h.mapKnowledge(r, user.ID, row.ID, row.ProjectID, row.Type, row.Title, row.Content, row.SourceUrl, row.IsPinned, row.CreatedAt, row.UpdatedAt, row.ArchivedAt)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not save voice note")
		return
	}
	httpx.JSON(w, http.StatusCreated, item)
}

func (h *Handler) AddKnowledgeVoice(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	noteID, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := h.q.GetKnowledge(r.Context(), sqlcdb.GetKnowledgeParams{ID: noteID, UserID: user.ID}); err != nil {
		notFoundOrError(w, err, "Item not found", "Could not load item")
		return
	}
	filename, data, ok := readVoiceUpload(w, r)
	if !ok {
		return
	}
	duration, err := parseDurationSeconds(r.FormValue("duration_seconds"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	result, err := h.saveVoiceClip(r, user.ID, voiceClipInput{
		KnowledgeID: noteID,
		Filename:    filename,
		Data:        data,
		Duration:    duration,
	})
	if err != nil {
		writeVoiceSaveError(w, err)
		return
	}
	h.logActivity(r, user.ID, "uploaded", "file", result.FileID, result.Clip.Name)
	httpx.JSON(w, http.StatusCreated, result.Clip)
}

func (h *Handler) DeleteKnowledgeVoice(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	noteID, ok := pathID(w, r)
	if !ok {
		return
	}
	fileID, err := ids.Parse(chi.URLParam(r, "fileId"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "Resource id is invalid")
		return
	}
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete voice note")
		return
	}
	defer tx.Rollback(r.Context())

	var one int
	err = tx.QueryRow(r.Context(), `
		SELECT 1 FROM knowledge_items WHERE id = $1 AND user_id = $2`, noteID, user.ID).Scan(&one)
	if err != nil {
		notFoundOrError(w, err, "Item not found", "Could not delete voice note")
		return
	}
	err = tx.QueryRow(r.Context(), `
		SELECT 1 FROM files WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`, fileID, user.ID).Scan(&one)
	if err != nil {
		notFoundOrError(w, err, "File not found", "Could not delete voice note")
		return
	}
	tag, err := tx.Exec(r.Context(), `
		DELETE FROM file_links
		WHERE file_id = $1 AND knowledge_item_id = $2`, fileID, noteID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete voice note")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "File not found")
		return
	}
	if err := softDeleteOrphanFiles(r.Context(), tx, user.ID, []pgtype.UUID{fileID}); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete voice note")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete voice note")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) saveVoiceClip(r *http.Request, userID pgtype.UUID, in voiceClipInput) (voiceClipResult, error) {
	name, mime, err := inspectUpload(in.Filename, in.Data)
	if err != nil {
		return voiceClipResult{}, err
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if fileKind(ext, mime) != "audio" {
		return voiceClipResult{}, errNotAudio
	}
	if err := h.scanner.scan(in.Data); err != nil {
		return voiceClipResult{}, err
	}
	if err := h.ensureQuota(r, userID, int64(len(in.Data))); err != nil {
		return voiceClipResult{}, err
	}

	key := "files/" + uuid.NewString()
	if err := h.store.Put(r.Context(), key, mime, in.Data); err != nil {
		return voiceClipResult{}, voiceStoreErr(err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = h.store.Delete(r.Context(), key)
		}
	}()

	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		return voiceClipResult{}, voiceStoreErr(err)
	}
	defer tx.Rollback(r.Context())

	knowledgeID := in.KnowledgeID
	if in.CreateNote {
		err = tx.QueryRow(r.Context(), `
			INSERT INTO knowledge_items (user_id, project_id, folder_id, type, title, content, is_pinned)
			VALUES ($1, $2, $3, 'note', $4, $5, FALSE)
			RETURNING id`,
			userID, nullableUUID(in.ProjectID), nullableUUID(in.FolderID), in.Title, in.Content,
		).Scan(&knowledgeID)
		if err != nil {
			return voiceClipResult{}, voiceStoreErr(err)
		}
	} else {
		var one int
		err = tx.QueryRow(r.Context(), `
			SELECT 1 FROM knowledge_items WHERE id = $1 AND user_id = $2`, knowledgeID, userID).Scan(&one)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return voiceClipResult{}, err
			}
			return voiceClipResult{}, voiceStoreErr(err)
		}
	}

	var fileID pgtype.UUID
	var created pgtype.Timestamptz
	err = tx.QueryRow(r.Context(), `
		INSERT INTO files (
			user_id, name, original_name, extension, mime_type, size_bytes, storage_key, duration_seconds
		) VALUES ($1, $2, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at`,
		userID, name, ext, mime, len(in.Data), key, in.Duration,
	).Scan(&fileID, &created)
	if err != nil {
		return voiceClipResult{}, voiceStoreErr(err)
	}
	if _, err := tx.Exec(r.Context(), `
		INSERT INTO file_links (file_id, knowledge_item_id)
		VALUES ($1, $2)
		ON CONFLICT (file_id, knowledge_item_id) WHERE knowledge_item_id IS NOT NULL
		DO NOTHING`, fileID, knowledgeID); err != nil {
		return voiceClipResult{}, voiceStoreErr(err)
	}
	if err := tx.Commit(r.Context()); err != nil {
		return voiceClipResult{}, voiceStoreErr(err)
	}
	cleanup = false
	return voiceClipResult{
		KnowledgeID: knowledgeID,
		FileID:      fileID,
		Clip: voiceNoteView{
			ID:              ids.String(fileID),
			Name:            name,
			MimeType:        mime,
			DurationSeconds: in.Duration,
			CreatedAt:       TimeString(created),
		},
	}, nil
}

func (h *Handler) deleteKnowledgePermanent(ctx context.Context, userID, id pgtype.UUID) error {
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT f.id
		FROM files f
		JOIN file_links fl ON fl.file_id = f.id
		WHERE fl.knowledge_item_id = $1
		  AND f.user_id = $2
		  AND f.folder_id IS NULL
		  AND f.project_id IS NULL
		  AND f.deleted_at IS NULL`, id, userID)
	if err != nil {
		return err
	}
	fileIDs := []pgtype.UUID{}
	for rows.Next() {
		var fileID pgtype.UUID
		if err := rows.Scan(&fileID); err != nil {
			rows.Close()
			return err
		}
		fileIDs = append(fileIDs, fileID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	if err := h.q.WithTx(tx).DeleteKnowledge(ctx, sqlcdb.DeleteKnowledgeParams{ID: id, UserID: userID}); err != nil {
		return err
	}
	if err := softDeleteOrphanFiles(ctx, tx, userID, fileIDs); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func softDeleteOrphanFiles(ctx context.Context, tx pgx.Tx, userID pgtype.UUID, fileIDs []pgtype.UUID) error {
	if len(fileIDs) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `
		UPDATE files
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE id = ANY($1)
		  AND user_id = $2
		  AND folder_id IS NULL
		  AND project_id IS NULL
		  AND deleted_at IS NULL
		  AND NOT EXISTS (
		      SELECT 1 FROM file_links fl WHERE fl.file_id = files.id
		  )`, fileIDs, userID)
	return err
}

func (h *Handler) ensureFolder(ctx context.Context, userID, folderID pgtype.UUID) error {
	if !folderID.Valid {
		return nil
	}
	var one int
	return h.pool.QueryRow(ctx, `
		SELECT 1 FROM folders
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`, folderID, userID).Scan(&one)
}

func readVoiceUpload(w http.ResponseWriter, r *http.Request) (string, []byte, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	if err := r.ParseMultipartForm(maxRequestBytes); err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Upload is too large or invalid")
		return "", nil, false
	}
	headers := r.MultipartForm.File["file"]
	if len(headers) == 0 {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "file is required")
		return "", nil, false
	}
	src, err := headers[0].Open()
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Could not read upload")
		return "", nil, false
	}
	defer src.Close()
	data, err := io.ReadAll(src)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Could not read upload")
		return "", nil, false
	}
	return headers[0].Filename, data, true
}
