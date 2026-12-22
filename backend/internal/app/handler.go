package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/dadyutenga/rigit/internal/auth"
	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	"github.com/dadyutenga/rigit/internal/httpx"
	"github.com/dadyutenga/rigit/internal/ids"
	njiwamail "github.com/dadyutenga/rigit/internal/mail"
	"github.com/dadyutenga/rigit/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errQuotaExceeded = errors.New("storage quota exceeded")

type Handler struct {
	pool          *pgxpool.Pool
	q             *sqlcdb.Queries
	store         storage.Store
	scanner       *fileScanner
	quotaBytes    int64
	accessKeyHint string
	secretSet     bool
	mail          *njiwamail.Client
}

type Options struct {
	QuotaBytes      int64
	ClamdAddr       string
	ClamAVEnabled   bool
	AccessKeyID     string
	SecretAccessKey string
	Mail            *njiwamail.Client
}

func NewHandler(pool *pgxpool.Pool, store storage.Store, opts Options) *Handler {
	if opts.QuotaBytes <= 0 {
		opts.QuotaBytes = defaultQuotaBytes
	}
	return &Handler{
		pool:          pool,
		q:             sqlcdb.New(pool),
		store:         store,
		scanner:       newFileScanner(opts.ClamdAddr, opts.ClamAVEnabled),
		quotaBytes:    opts.QuotaBytes,
		accessKeyHint: maskAccessKey(opts.AccessKeyID),
		secretSet:     strings.TrimSpace(opts.SecretAccessKey) != "",
		mail:          opts.Mail,
	}
}

func maskAccessKey(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if len(value) <= 4 {
		return "••••"
	}
	return "••••" + value[len(value)-4:]
}

func (h *Handler) ensureQuota(r *http.Request, userID pgtype.UUID, incoming int64) error {
	var used int64
	if err := h.pool.QueryRow(r.Context(), `SELECT COALESCE(SUM(size_bytes), 0) FROM files WHERE user_id = $1`, userID).Scan(&used); err != nil {
		return fmt.Errorf("could not check storage quota")
	}
	if used+incoming > h.quotaBytes {
		return errQuotaExceeded
	}
	return nil
}

type tagView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func currentUser(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
		return auth.User{}, false
	}
	return user, true
}

func pathID(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	id, err := ids.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_id", "Resource id is invalid")
		return pgtype.UUID{}, false
	}
	return id, true
}

func optionalQuery(r *http.Request, key string) *string {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return nil
	}
	return &value
}

func optionalQueryUUID(r *http.Request, key string) (pgtype.UUID, error) {
	value := strings.TrimSpace(r.URL.Query().Get(key))
	if value == "" {
		return pgtype.UUID{}, nil
	}
	return ids.Parse(value)
}

func optionalQueryDate(r *http.Request, key string) (pgtype.Date, error) {
	return ParseDateValue(strings.TrimSpace(r.URL.Query().Get(key)))
}

func notFoundOrError(w http.ResponseWriter, err error, missing, failed string) {
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "not_found", missing)
		return
	}
	httpx.Error(w, http.StatusInternalServerError, "internal_error", failed)
}

func (h *Handler) ensureProject(ctx context.Context, userID, projectID pgtype.UUID) error {
	if !projectID.Valid {
		return nil
	}
	_, err := h.q.GetProject(ctx, sqlcdb.GetProjectParams{ID: projectID, UserID: userID})
	return err
}

func (h *Handler) ensureTags(ctx context.Context, userID pgtype.UUID, tagIDs []string) ([]pgtype.UUID, error) {
	idsOut := make([]pgtype.UUID, 0, len(tagIDs))
	seen := map[string]struct{}{}
	for _, raw := range tagIDs {
		if _, ok := seen[raw]; ok {
			continue
		}
		seen[raw] = struct{}{}
		id, err := ids.Parse(raw)
		if err != nil {
			return nil, err
		}
		if _, err := h.q.GetTag(ctx, sqlcdb.GetTagParams{ID: id, UserID: userID}); err != nil {
			return nil, err
		}
		idsOut = append(idsOut, id)
	}
	return idsOut, nil
}

func mapTags(rows []sqlcdb.Tag) []tagView {
	out := make([]tagView, 0, len(rows))
	for _, row := range rows {
		out = append(out, tagView{ID: ids.String(row.ID), Name: row.Name})
	}
	return out
}

func trimPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func validStatus(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}
