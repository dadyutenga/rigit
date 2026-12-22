package app

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/ledongthuc/pdf"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

type fileView struct {
	ID              string    `json:"id"`
	FolderID        *string   `json:"folder_id"`
	ProjectID       *string   `json:"project_id"`
	Name            string    `json:"name"`
	OriginalName    string    `json:"original_name"`
	Extension       string    `json:"extension"`
	MimeType        string    `json:"mime_type"`
	SizeBytes       int64     `json:"size_bytes"`
	Description     *string   `json:"description"`
	Width           *int      `json:"width"`
	Height          *int      `json:"height"`
	DurationSeconds *int      `json:"duration_seconds"`
	IsPinned        bool      `json:"is_pinned"`
	Kind            string    `json:"kind"`
	CreatedAt       string    `json:"created_at"`
	UpdatedAt       string    `json:"updated_at"`
	DeletedAt       *string   `json:"deleted_at"`
	Tags            []tagView `json:"tags"`
}

type folderView struct {
	ID       string  `json:"id"`
	ParentID *string `json:"parent_id"`
	Scope    string  `json:"scope"`
	Name     string  `json:"name"`
}

func fileKind(ext, mime string) string {
	if strings.HasPrefix(stripMIMEParams(mime), "audio/") {
		return "audio"
	}
	switch ext {
	case "png", "jpg", "jpeg", "webp", "gif", "svg":
		return "image"
	case "mp4", "webm", "mov":
		return "video"
	case "mp3", "wav", "ogg", "m4a", "weba":
		return "audio"
	case "md", "mdx":
		return "markdown"
	case "pdf", "doc", "docx", "txt", "rtf":
		return "document"
	case "xls", "xlsx", "csv", "ods":
		return "spreadsheet"
	case "ppt", "pptx", "odp":
		return "presentation"
	case "zip", "tar", "gz":
		return "archive"
	case "go", "rs", "py", "js", "ts", "sql", "json", "yaml", "yml", "xml":
		return "code"
	default:
		if strings.HasPrefix(mime, "image/") {
			return "image"
		}
		return "other"
	}
}

func (h *Handler) ListFolders(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	scope := r.URL.Query().Get("scope")
	if scope == "" {
		scope = "files"
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, parent_id, scope, name
		FROM folders
		WHERE user_id = $1 AND scope = $2 AND deleted_at IS NULL
		ORDER BY name`, user.ID, scope)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list folders")
		return
	}
	defer rows.Close()
	out := []folderView{}
	for rows.Next() {
		var id, parent pgtype.UUID
		var item folderView
		if err := rows.Scan(&id, &parent, &item.Scope, &item.Name); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list folders")
			return
		}
		item.ID = ids.String(id)
		item.ParentID = ids.OptionalString(parent)
		out = append(out, item)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Name     string  `json:"name"`
		ParentID *string `json:"parent_id"`
		Scope    string  `json:"scope"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Folder name is required")
		return
	}
	if req.Scope == "" {
		req.Scope = "files"
	}
	parentID, err := ids.Optional(req.ParentID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "parent_id is invalid")
		return
	}
	if err := h.ensureFolder(r.Context(), user.ID, parentID); err != nil {
		notFoundOrError(w, err, "Parent folder not found", "Could not validate parent folder")
		return
	}
	var id pgtype.UUID
	err = h.pool.QueryRow(r.Context(), `
		INSERT INTO folders (user_id, parent_id, scope, name)
		VALUES ($1, $2, $3, $4)
		RETURNING id`, user.ID, parentID, req.Scope, name).Scan(&id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not create folder")
		return
	}
	httpx.JSON(w, http.StatusCreated, folderView{ID: ids.String(id), ParentID: ids.OptionalString(parentID), Scope: req.Scope, Name: name})
}

func (h *Handler) UpdateFolder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Name     *string `json:"name"`
		ParentID *string `json:"parent_id"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	parentID, err := ids.Optional(req.ParentID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "parent_id is invalid")
		return
	}
	_, err = h.pool.Exec(r.Context(), `
		UPDATE folders
		SET name = COALESCE($3, name),
		    parent_id = CASE WHEN $4 THEN $5 ELSE parent_id END,
		    updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		id, user.ID, trimPtr(req.Name), req.ParentID != nil, parentID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update folder")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var parentID pgtype.UUID
	err := h.pool.QueryRow(r.Context(), `SELECT parent_id FROM folders WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`, id, user.ID).Scan(&parentID)
	if err != nil {
		notFoundOrError(w, err, "Folder not found", "Could not delete folder")
		return
	}
	if _, err := h.pool.Exec(r.Context(), `UPDATE files SET folder_id = $3, updated_at = NOW() WHERE folder_id = $1 AND user_id = $2`, id, user.ID, parentID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete folder")
		return
	}
	if _, err := h.pool.Exec(r.Context(), `UPDATE folders SET parent_id = $3, updated_at = NOW() WHERE parent_id = $1 AND user_id = $2 AND deleted_at IS NULL`, id, user.ID, parentID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete folder")
		return
	}
	_, err = h.pool.Exec(r.Context(), `UPDATE folders SET deleted_at = NOW() WHERE id = $1 AND user_id = $2`, id, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete folder")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) ListFiles(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	folderID, err := optionalQueryUUID(r, "folder_id")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "folder_id is invalid")
		return
	}
	kind := r.URL.Query().Get("kind")
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	recent := r.URL.Query().Get("recent") == "true"
	deleted := r.URL.Query().Get("deleted") == "true"
	rootOnly := r.URL.Query().Get("root") == "true" && !folderID.Valid

	rows, err := h.pool.Query(r.Context(), `
		SELECT id, folder_id, project_id, name, original_name, extension, mime_type, size_bytes,
		       description, width, height, duration_seconds, is_pinned, created_at, updated_at, deleted_at
		FROM files
		WHERE user_id = $1
		  AND (($2 AND deleted_at IS NOT NULL) OR (NOT $2 AND deleted_at IS NULL))
		  AND ($3::uuid IS NULL OR folder_id = $3)
		  AND (NOT $6 OR folder_id IS NULL)
		  AND ($4 = '' OR name ILIKE '%' || $4 || '%' OR coalesce(description, '') ILIKE '%' || $4 || '%' OR coalesce(extracted_text, '') ILIKE '%' || $4 || '%')
		ORDER BY is_pinned DESC, created_at DESC
		LIMIT CASE WHEN $5 THEN 12 ELSE 200 END`,
		user.ID, deleted, nullableUUID(folderID), query, recent, rootOnly)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list files")
		return
	}
	defer rows.Close()
	out := []fileView{}
	for rows.Next() {
		item, err := scanFile(rows)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not list files")
			return
		}
		if kind != "" && item.Kind != kind {
			continue
		}
		item.Tags = h.fileTags(r, item.ID, user.ID)
		out = append(out, item)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) UploadFiles(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	if err := r.ParseMultipartForm(maxRequestBytes); err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Upload is too large or invalid")
		return
	}
	folderID, err := ids.Optional(optionalString(optionalForm(r, "folder_id")))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "folder_id is invalid")
		return
	}
	projectID, err := ids.Optional(optionalString(optionalForm(r, "project_id")))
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
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		files = r.MultipartForm.File["file"]
	}
	if len(files) == 0 {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "No files uploaded")
		return
	}
	created := []fileView{}
	for _, header := range files {
		src, err := header.Open()
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "Could not read upload")
			return
		}
		data, err := io.ReadAll(src)
		src.Close()
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "Could not read upload")
			return
		}
		item, err := h.storeFile(r, user.ID, folderID, projectID, header.Filename, data)
		if err != nil {
			status := http.StatusBadRequest
			code := "validation_error"
			if errors.Is(err, errQuotaExceeded) {
				status = http.StatusInsufficientStorage
				code = "quota_exceeded"
			}
			httpx.Error(w, status, code, err.Error())
			return
		}
		created = append(created, item)
	}
	httpx.JSON(w, http.StatusCreated, created)
}

func (h *Handler) GetFile(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	item, err := h.loadFile(r, user.ID, chi.URLParam(r, "id"))
	if err != nil {
		notFoundOrError(w, err, "File not found", "Could not load file")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) UpdateFile(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Name        *string  `json:"name"`
		Description *string  `json:"description"`
		FolderID    *string  `json:"folder_id"`
		ProjectID   *string  `json:"project_id"`
		IsPinned    *bool    `json:"is_pinned"`
		TagIDs      []string `json:"tag_ids"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	folderID, err := ids.Optional(req.FolderID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "folder_id is invalid")
		return
	}
	projectID, err := ids.Optional(req.ProjectID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "project_id is invalid")
		return
	}
	if req.FolderID != nil {
		if err := h.ensureFolder(r.Context(), user.ID, folderID); err != nil {
			notFoundOrError(w, err, "Folder not found", "Could not validate folder")
			return
		}
	}
	if req.ProjectID != nil {
		if err := h.ensureProject(r.Context(), user.ID, projectID); err != nil {
			notFoundOrError(w, err, "Project not found", "Could not validate project")
			return
		}
	}
	if req.TagIDs != nil {
		if _, err := h.ensureTags(r.Context(), user.ID, req.TagIDs); err != nil {
			httpx.Error(w, http.StatusBadRequest, "validation_error", "One or more tags are invalid")
			return
		}
	}
	_, err = h.pool.Exec(r.Context(), `
		UPDATE files SET
			name = COALESCE($3, name),
			description = CASE WHEN $4 THEN $5 ELSE description END,
			folder_id = CASE WHEN $6 THEN $7 ELSE folder_id END,
			project_id = CASE WHEN $8 THEN $9 ELSE project_id END,
			is_pinned = COALESCE($10, is_pinned),
			updated_at = NOW()
		WHERE id = $1 AND user_id = $2`,
		id, user.ID, trimPtr(req.Name), req.Description != nil, trimPtr(req.Description),
		req.FolderID != nil, folderID, req.ProjectID != nil, projectID, req.IsPinned)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not update file")
		return
	}
	if req.TagIDs != nil {
		_, _ = h.pool.Exec(r.Context(), `DELETE FROM file_tags WHERE file_id = $1`, id)
		for _, raw := range req.TagIDs {
			tagID, err := ids.Parse(raw)
			if err != nil {
				continue
			}
			_, _ = h.pool.Exec(r.Context(), `INSERT INTO file_tags (file_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, tagID)
		}
	}
	item, err := h.loadFile(r, user.ID, ids.String(id))
	if err != nil {
		notFoundOrError(w, err, "File not found", "Could not load file")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("permanent") == "true" {
		var key string
		err := h.pool.QueryRow(r.Context(), `DELETE FROM files WHERE id = $1 AND user_id = $2 RETURNING storage_key`, id, user.ID).Scan(&key)
		if err != nil {
			notFoundOrError(w, err, "File not found", "Could not delete file")
			return
		}
		_ = h.store.Delete(r.Context(), key)
		_ = h.store.Delete(r.Context(), key+".thumb.jpg")
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	_, err := h.pool.Exec(r.Context(), `UPDATE files SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND user_id = $2`, id, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not delete file")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) RestoreFile(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	_, err := h.pool.Exec(r.Context(), `UPDATE files SET deleted_at = NULL, updated_at = NOW() WHERE id = $1 AND user_id = $2`, id, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not restore file")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) DownloadFile(w http.ResponseWriter, r *http.Request) {
	h.serveStoredFile(w, r, false, false)
}

func (h *Handler) PreviewFile(w http.ResponseWriter, r *http.Request) {
	h.serveStoredFile(w, r, true, false)
}

func (h *Handler) ThumbFile(w http.ResponseWriter, r *http.Request) {
	h.serveStoredFile(w, r, true, true)
}

func (h *Handler) FileText(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var text *string
	var name, ext string
	err := h.pool.QueryRow(r.Context(), `
		SELECT name, extension, extracted_text FROM files
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`, id, user.ID).Scan(&name, &ext, &text)
	if err != nil {
		notFoundOrError(w, err, "File not found", "Could not read file")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"name": name, "extension": ext, "content": text})
}

func (h *Handler) LinkFile(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		KnowledgeID *string `json:"knowledge_id"`
		ProjectID   *string `json:"project_id"`
		TaskID      *string `json:"task_id"`
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON")
		return
	}
	knowledgeID, err := ids.Optional(req.KnowledgeID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "knowledge_id is invalid")
		return
	}
	projectID, err := ids.Optional(req.ProjectID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "project_id is invalid")
		return
	}
	taskID, err := ids.Optional(req.TaskID)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "task_id is invalid")
		return
	}
	targets := 0
	if knowledgeID.Valid {
		targets++
	}
	if projectID.Valid {
		targets++
	}
	if taskID.Valid {
		targets++
	}
	if targets != 1 {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "Link exactly one note, project, or task")
		return
	}
	if err := h.ensureLinkTarget(r, user.ID, knowledgeID, projectID, taskID); err != nil {
		notFoundOrError(w, err, "Link target not found", "Could not validate link target")
		return
	}
	tag, err := h.pool.Exec(r.Context(), `
		INSERT INTO file_links (file_id, knowledge_item_id, project_id, task_id)
		SELECT $1, $2, $3, $4
		WHERE EXISTS (SELECT 1 FROM files WHERE id = $1 AND user_id = $5 AND deleted_at IS NULL)`,
		id, nullableUUID(knowledgeID), nullableUUID(projectID), nullableUUID(taskID), user.ID)
	if isUniqueViolation(err) {
		httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not link file")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "not_found", "File not found")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) ensureLinkTarget(r *http.Request, userID, knowledgeID, projectID, taskID pgtype.UUID) error {
	switch {
	case knowledgeID.Valid:
		_, err := h.q.GetKnowledge(r.Context(), sqlcdb.GetKnowledgeParams{ID: knowledgeID, UserID: userID})
		return err
	case projectID.Valid:
		return h.ensureProject(r.Context(), userID, projectID)
	case taskID.Valid:
		_, err := h.q.GetTask(r.Context(), sqlcdb.GetTaskParams{ID: taskID, UserID: userID})
		return err
	default:
		return pgx.ErrNoRows
	}
}

func (h *Handler) serveStoredFile(w http.ResponseWriter, r *http.Request, inline, thumb bool) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var key, name, storedMIME string
	err := h.pool.QueryRow(r.Context(), `
		SELECT storage_key, original_name, mime_type FROM files
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`, id, user.ID).Scan(&key, &name, &storedMIME)
	if err != nil {
		notFoundOrError(w, err, "File not found", "Could not open file")
		return
	}
	objectKey := key
	if thumb {
		if ok, err := h.store.Exists(r.Context(), key+".thumb.jpg"); err == nil && ok {
			objectKey = key + ".thumb.jpg"
			name = name + ".jpg"
		}
	}
	object, err := h.store.Open(r.Context(), objectKey)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "not_found", "Stored file is missing")
		return
	}
	defer object.Body.Close()
	tmp, err := os.CreateTemp("", "rigit-file-*")
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not open file")
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err := io.Copy(tmp, object.Body); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not read file")
		return
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not read file")
		return
	}
	header := make([]byte, 512)
	n, _ := tmp.Read(header)
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not read file")
		return
	}
	servedMIME, allowInline := chooseServeMIME(storedMIME, header[:n], inline, thumb)
	w.Header().Set("Content-Type", servedMIME)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Content-Disposition", contentDisposition(allowInline, name))
	http.ServeContent(w, r, name, object.ModTime, tmp)
}

func (h *Handler) storeFile(r *http.Request, userID, folderID, projectID pgtype.UUID, original string, data []byte) (fileView, error) {
	original, mime, err := inspectUpload(original, data)
	if err != nil {
		return fileView{}, err
	}
	if err := h.scanner.scan(data); err != nil {
		return fileView{}, err
	}
	if err := h.ensureQuota(r, userID, int64(len(data))); err != nil {
		return fileView{}, err
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(original), "."))
	key := "files/" + uuid.NewString()
	if err := h.store.Put(r.Context(), key, mime, data); err != nil {
		return fileView{}, fmt.Errorf("could not store file")
	}
	extracted := extractText(ext, data)
	width, height := imageSize(ext, data)
	if width > 0 {
		if thumb, err := makeThumb(data); err == nil {
			_ = h.store.Put(r.Context(), key+".thumb.jpg", "image/jpeg", thumb)
		}
	}
	var id pgtype.UUID
	var created, updated pgtype.Timestamptz
	err = h.pool.QueryRow(r.Context(), `
		INSERT INTO files (user_id, folder_id, project_id, name, original_name, extension, mime_type, size_bytes, storage_key, extracted_text, width, height)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at`,
		userID, nullableUUID(folderID), nullableUUID(projectID), original, original, ext, mime, len(data), key, extracted, nullableInt(width), nullableInt(height),
	).Scan(&id, &created, &updated)
	if err != nil {
		_ = h.store.Delete(r.Context(), key)
		_ = h.store.Delete(r.Context(), key+".thumb.jpg")
		return fileView{}, err
	}
	h.logActivity(r, userID, "uploaded", "file", id, original)
	return fileView{
		ID: ids.String(id), FolderID: ids.OptionalString(folderID), ProjectID: ids.OptionalString(projectID),
		Name: original, OriginalName: original, Extension: ext, MimeType: mime, SizeBytes: int64(len(data)),
		Width: intPtr(width), Height: intPtr(height), Kind: fileKind(ext, mime),
		CreatedAt: TimeString(created), UpdatedAt: TimeString(updated), Tags: []tagView{},
	}, nil
}

func (h *Handler) loadFile(r *http.Request, userID pgtype.UUID, rawID string) (fileView, error) {
	id, err := ids.Parse(rawID)
	if err != nil {
		return fileView{}, pgx.ErrNoRows
	}
	row := h.pool.QueryRow(r.Context(), `
		SELECT id, folder_id, project_id, name, original_name, extension, mime_type, size_bytes,
		       description, width, height, duration_seconds, is_pinned, created_at, updated_at, deleted_at
		FROM files WHERE id = $1 AND user_id = $2`, id, userID)
	item, err := scanFile(row)
	if err != nil {
		return fileView{}, err
	}
	item.Tags = h.fileTags(r, item.ID, userID)
	return item, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanFile(row scanner) (fileView, error) {
	var id, folderID, projectID pgtype.UUID
	var item fileView
	var created, updated, deleted pgtype.Timestamptz
	var width, height, duration *int
	err := row.Scan(&id, &folderID, &projectID, &item.Name, &item.OriginalName, &item.Extension, &item.MimeType, &item.SizeBytes,
		&item.Description, &width, &height, &duration, &item.IsPinned, &created, &updated, &deleted)
	if err != nil {
		return fileView{}, err
	}
	item.ID = ids.String(id)
	item.FolderID = ids.OptionalString(folderID)
	item.ProjectID = ids.OptionalString(projectID)
	item.Width = width
	item.Height = height
	item.DurationSeconds = duration
	item.Kind = fileKind(item.Extension, item.MimeType)
	item.CreatedAt = TimeString(created)
	item.UpdatedAt = TimeString(updated)
	item.DeletedAt = TimePtr(deleted)
	item.Tags = []tagView{}
	return item, nil
}

func (h *Handler) fileTags(r *http.Request, fileID string, userID pgtype.UUID) []tagView {
	id, err := ids.Parse(fileID)
	if err != nil {
		return []tagView{}
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT t.id, t.name FROM tags t
		JOIN file_tags ft ON ft.tag_id = t.id
		WHERE ft.file_id = $1 AND t.user_id = $2
		ORDER BY t.name`, id, userID)
	if err != nil {
		return []tagView{}
	}
	defer rows.Close()
	out := []tagView{}
	for rows.Next() {
		var tagID pgtype.UUID
		var name string
		if err := rows.Scan(&tagID, &name); err == nil {
			out = append(out, tagView{ID: ids.String(tagID), Name: name})
		}
	}
	return out
}

func extractText(ext string, data []byte) *string {
	switch ext {
	case "txt", "md", "mdx", "csv", "json", "yaml", "yml", "xml", "go", "rs", "py", "js", "ts", "sql", "html":
		if utf8.Valid(data) {
			text := string(data)
			if len(text) > 200000 {
				text = text[:200000]
			}
			return &text
		}
	case "pdf":
		reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil
		}
		var b strings.Builder
		for i := 1; i <= reader.NumPage(); i++ {
			page := reader.Page(i)
			if page.V.IsNull() {
				continue
			}
			text, err := page.GetPlainText(nil)
			if err == nil {
				b.WriteString(text)
				b.WriteByte('\n')
			}
			if b.Len() > 200000 {
				break
			}
		}
		text := b.String()
		if strings.TrimSpace(text) == "" {
			return nil
		}
		return &text
	}
	return nil
}

func imageSize(ext string, data []byte) (int, int) {
	if ext == "svg" {
		return 0, 0
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

func makeThumb(data []byte) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	bounds := src.Bounds()
	width := 360
	height := bounds.Dy() * width / max(bounds.Dx(), 1)
	dst := image.NewRGBA(image.Rect(0, 0, width, max(height, 1)))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func knowledgeTypes() []string {
	return []string{
		"note", "inspiration", "bookmark",
		"quote", "person", "book", "paper", "website", "video",
		"article", "product", "technology", "idea",
	}
}

func optionalString(value *string) *string {
	return value
}

func optionalForm(r *http.Request, key string) *string {
	value := strings.TrimSpace(r.FormValue(key))
	if value == "" {
		return nil
	}
	return &value
}

func nullableUUID(id pgtype.UUID) any {
	if !id.Valid {
		return nil
	}
	return id
}

func nullableInt(value int) any {
	if value == 0 {
		return nil
	}
	return value
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func intPtr(value int) *int {
	if value == 0 {
		return nil
	}
	return &value
}
