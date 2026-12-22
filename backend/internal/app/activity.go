package app

import (
	"net/http"
	"time"

	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/jackc/pgx/v5/pgtype"
)

func timeNow() time.Time { return time.Now() }

func (h *Handler) logActivity(r *http.Request, userID pgtype.UUID, kind, entityType string, entityID pgtype.UUID, title string) {
	_, _ = h.pool.Exec(r.Context(), `
		INSERT INTO activity_events (user_id, kind, entity_type, entity_id, title)
		VALUES ($1, $2, $3, $4, $5)`, userID, kind, entityType, nullableUUID(entityID), title)
}

func (h *Handler) Activity(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT id, kind, entity_type, entity_id, title, created_at
		FROM activity_events
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 50`, user.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Could not load activity")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, entityID pgtype.UUID
		var kind, entityType, title string
		var created pgtype.Timestamptz
		if err := rows.Scan(&id, &kind, &entityType, &entityID, &title, &created); err != nil {
			continue
		}
		out = append(out, map[string]any{
			"id": ids.String(id), "kind": kind, "entity_type": entityType,
			"entity_id": ids.OptionalString(entityID), "title": title, "created_at": TimeString(created),
		})
	}
	httpx.JSON(w, http.StatusOK, out)
}
