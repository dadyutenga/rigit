package app

import (
	"net/http"
	"strings"
	"time"

	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/jackc/pgx/v5/pgtype"
)

func preconditionMatches(w http.ResponseWriter, r *http.Request, updated pgtype.Timestamptz) bool {
	match := strings.TrimSpace(r.Header.Get("If-Match"))
	if match == "" || !updated.Valid {
		return true
	}
	match = strings.Trim(match, `"`)
	current := updated.Time.UTC().Format(time.RFC3339Nano)
	currentShort := updated.Time.UTC().Format(time.RFC3339)
	if match == current || match == currentShort || match == TimeString(updated) {
		return true
	}
	httpx.Error(w, http.StatusPreconditionFailed, "conflict", "This item changed on another device. Reload before saving.")
	return false
}
