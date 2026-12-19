package app

import (
	"net/http"
	"strings"

	"github.com/dadi/rigit/internal/database/sqlcdb"
	"github.com/dadi/rigit/internal/httpx"
	"github.com/dadi/rigit/internal/ids"
	"github.com/jackc/pgx/v5/pgtype"
)

type searchHit struct {
	ID        string  `json:"id"`
	Kind      string  `json:"kind"`
	Type      string  `json:"type,omitempty"`
	Title     string  `json:"title"`
	Snippet   *string `json:"snippet,omitempty"`
	Status    string  `json:"status,omitempty"`
	UpdatedAt string  `json:"updated_at"`
}

func snippet(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return nil
	}
	if len(text) > 180 {
		text = text[:180] + "…"
	}
	return &text
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		httpx.JSON(w, http.StatusOK, []searchHit{})
		return
	}
	tagID, err := optionalQueryUUID(r, "tag_id")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "tag_id is invalid")
		return
	}
	kind := strings.TrimSpace(r.URL.Query().Get("type"))
	hits := make([]searchHit, 0)

	if kind == "" || kind == "task" {
		rows, err := h.q.SearchTasks(r.Context(), sqlcdb.SearchTasksParams{UserID: user.ID, Query: query, TagID: tagID})
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Search failed")
			return
		}
		for _, row := range rows {
			hits = append(hits, searchHit{
				ID: ids.String(row.ID), Kind: "task", Title: row.Title, Snippet: snippet(row.Description), Status: row.Status, UpdatedAt: TimeString(row.UpdatedAt),
			})
		}
	}

	if kind == "" || kind == "project" {
		rows, err := h.q.SearchProjects(r.Context(), sqlcdb.SearchProjectsParams{UserID: user.ID, Query: &query})
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Search failed")
			return
		}
		for _, row := range rows {
			hits = append(hits, searchHit{
				ID: ids.String(row.ID), Kind: "project", Title: row.Name, Snippet: snippet(row.Description), Status: row.Status, UpdatedAt: TimeString(row.UpdatedAt),
			})
		}
	}

	if kind == "" || kind == "note" || kind == "inspiration" || kind == "bookmark" || kind == "knowledge" || validStatus(kind, knowledgeTypes()...) {
		var typeFilter *string
		if kind != "" && kind != "knowledge" {
			typeFilter = &kind
		}
		rows, err := h.q.SearchKnowledge(r.Context(), sqlcdb.SearchKnowledgeParams{UserID: user.ID, Type: typeFilter, Query: query, TagID: tagID})
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Search failed")
			return
		}
		for _, row := range rows {
			hits = append(hits, searchHit{
				ID: ids.String(row.ID), Kind: "knowledge", Type: row.Type, Title: row.Title, Snippet: snippet(row.Content), UpdatedAt: TimeString(row.UpdatedAt),
			})
		}
	}

	if kind == "" || kind == "file" {
		extension := strings.TrimSpace(r.URL.Query().Get("extension"))
		rows, err := h.pool.Query(r.Context(), `
			SELECT id, name, description, extension, updated_at
			FROM files
			WHERE user_id = $1 AND deleted_at IS NULL
			  AND ($3 = '' OR extension = $3)
			  AND (
				search_vector @@ plainto_tsquery('english', $2)
				OR name ILIKE '%' || $2 || '%'
				OR coalesce(description, '') ILIKE '%' || $2 || '%'
			  )
			ORDER BY updated_at DESC
			LIMIT 30`, user.ID, query, extension)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error", "Search failed")
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id pgtype.UUID
			var title, ext string
			var description *string
			var updated pgtype.Timestamptz
			if err := rows.Scan(&id, &title, &description, &ext, &updated); err != nil {
				continue
			}
			hits = append(hits, searchHit{
				ID: ids.String(id), Kind: "file", Type: ext, Title: title, Snippet: snippet(description), UpdatedAt: TimeString(updated),
			})
		}
	}

	httpx.JSON(w, http.StatusOK, hits)
}
