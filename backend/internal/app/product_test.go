package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/dadyutenga/rigit/internal/auth"
	"github.com/dadyutenga/rigit/internal/database"
	"github.com/dadyutenga/rigit/internal/ids"
	"github.com/dadyutenga/rigit/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestParseCustomRule(t *testing.T) {
	n, unit, err := parseCustomRule("every:2:weeks")
	if err != nil || n != 2 || unit != "weeks" {
		t.Fatalf("got %d %s %v", n, unit, err)
	}
	if _, _, err := parseCustomRule("weekly"); err == nil {
		t.Fatal("expected invalid rule")
	}
}

func TestScannerFailsClosedWhenEnabled(t *testing.T) {
	scanner := newFileScanner("", true)
	if err := scanner.scan([]byte("hello")); err == nil {
		t.Fatal("expected enabled scanner without an address to fail closed")
	}
	if err := newFileScanner("127.0.0.1:1", false).scan([]byte("hello")); err != nil {
		t.Fatalf("disabled scanner should skip: %v", err)
	}
}

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is not set")
	}
	migrations := os.Getenv("MIGRATIONS_PATH")
	if migrations == "" {
		migrations = "../../migrations"
	}
	if err := database.Migrate(url, migrations); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := database.Connect(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func insertUser(t *testing.T, pool *pgxpool.Pool, email string) pgtype.UUID {
	t.Helper()
	hash, err := auth.HashPassword("desk-owner-10")
	if err != nil {
		t.Fatal(err)
	}
	var id pgtype.UUID
	err = pool.QueryRow(context.Background(), `
		INSERT INTO users (email, password_hash) VALUES ($1, $2)
		ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash
		RETURNING id`, email, hash).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func authed(user auth.User, req *http.Request) *http.Request {
	return req.WithContext(auth.WithUser(req.Context(), user))
}

func withID(req *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func decodeData(t *testing.T, rec *httptest.ResponseRecorder, dest any) {
	t.Helper()
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode envelope: %v body %s", err, rec.Body.String())
	}
	if err := json.Unmarshal(envelope.Data, dest); err != nil {
		t.Fatalf("decode data: %v body %s", err, rec.Body.String())
	}
}

func TestProductFlows(t *testing.T) {
	pool := testPool(t)
	ownerEmail := "product-owner@example.com"
	otherEmail := "product-other@example.com"
	ownerID := insertUser(t, pool, ownerEmail)
	otherID := insertUser(t, pool, otherEmail)
	owner := auth.User{ID: ownerID, Email: ownerEmail}
	if _, err := pool.Exec(context.Background(), `DELETE FROM tasks WHERE user_id = $1`, ownerID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), `DELETE FROM reminders WHERE user_id = $1`, ownerID); err != nil {
		t.Fatal(err)
	}

	store, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(pool, store, Options{})

	var foreignFolder pgtype.UUID
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO folders (user_id, scope, name) VALUES ($1, 'files', 'secret') RETURNING id`, otherID).Scan(&foreignFolder); err != nil {
		t.Fatal(err)
	}
	folderBody, _ := json.Marshal(map[string]any{"name": "child", "parent_id": ids.String(foreignFolder)})
	folderReq := authed(owner, httptest.NewRequest(http.MethodPost, "/api/v1/folders", bytes.NewReader(folderBody)))
	folderReq.Header.Set("Content-Type", "application/json")
	folderRec := httptest.NewRecorder()
	handler.CreateFolder(folderRec, folderReq)
	if folderRec.Code != http.StatusNotFound {
		t.Fatalf("foreign parent folder status %d body %s", folderRec.Code, folderRec.Body.String())
	}

	var foreignTask pgtype.UUID
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO tasks (user_id, title, status, priority) VALUES ($1, 'foreign', 'todo', 'medium') RETURNING id`, otherID).Scan(&foreignTask); err != nil {
		t.Fatal(err)
	}
	reminderBody, _ := json.Marshal(map[string]any{
		"title": "nope", "remind_at": time.Now().UTC().Format(time.RFC3339), "task_id": ids.String(foreignTask),
	})
	reminderReq := authed(owner, httptest.NewRequest(http.MethodPost, "/api/v1/reminders", bytes.NewReader(reminderBody)))
	reminderReq.Header.Set("Content-Type", "application/json")
	reminderRec := httptest.NewRecorder()
	handler.CreateReminder(reminderRec, reminderReq)
	if reminderRec.Code != http.StatusNotFound {
		t.Fatalf("foreign reminder task status %d body %s", reminderRec.Code, reminderRec.Body.String())
	}

	createBody, _ := json.Marshal(map[string]any{
		"title": "repeat me", "recurrence": "daily", "due_date": time.Now().UTC().Format("2006-01-02"),
	})
	createReq := authed(owner, httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(createBody)))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	handler.CreateTask(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create task %d %s", createRec.Code, createRec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	decodeData(t, createRec, &created)

	doneBody, _ := json.Marshal(map[string]any{"status": "done"})
	doneReq := withID(authed(owner, httptest.NewRequest(http.MethodPatch, "/api/v1/tasks/"+created.ID, bytes.NewReader(doneBody))), created.ID)
	doneReq.Header.Set("Content-Type", "application/json")
	doneRec := httptest.NewRecorder()
	handler.UpdateTask(doneRec, doneReq)
	if doneRec.Code != http.StatusOK {
		t.Fatalf("complete task %d %s", doneRec.Code, doneRec.Body.String())
	}

	againBody, _ := json.Marshal(map[string]any{"status": "done", "title": "repeat me"})
	againReq := withID(authed(owner, httptest.NewRequest(http.MethodPatch, "/api/v1/tasks/"+created.ID, bytes.NewReader(againBody))), created.ID)
	againReq.Header.Set("Content-Type", "application/json")
	againRec := httptest.NewRecorder()
	handler.UpdateTask(againRec, againReq)
	if againRec.Code != http.StatusOK {
		t.Fatalf("second complete %d %s", againRec.Code, againRec.Body.String())
	}
	var spawned int
	if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM tasks WHERE user_id = $1 AND title = 'repeat me' AND status = 'todo'`, ownerID).Scan(&spawned); err != nil {
		t.Fatal(err)
	}
	if spawned != 1 {
		t.Fatalf("expected one spawned occurrence, got %d", spawned)
	}

	if _, err := pool.Exec(context.Background(), `
		INSERT INTO journal_entries (user_id, entry_date, content) VALUES ($1, CURRENT_DATE, 'searchable journal phrase')
		ON CONFLICT (user_id, entry_date) DO UPDATE SET content = EXCLUDED.content`, ownerID); err != nil {
		t.Fatal(err)
	}
	searchReq := authed(owner, httptest.NewRequest(http.MethodGet, "/api/v1/search?q=searchable", nil))
	searchRec := httptest.NewRecorder()
	handler.Search(searchRec, searchReq)
	if searchRec.Code != http.StatusOK || !strings.Contains(searchRec.Body.String(), "journal") {
		t.Fatalf("search %d %s", searchRec.Code, searchRec.Body.String())
	}

	todayReq := authed(owner, httptest.NewRequest(http.MethodGet, "/api/v1/today?date="+time.Now().UTC().Format("2006-01-02"), nil))
	todayRec := httptest.NewRecorder()
	handler.Today(todayRec, todayReq)
	if todayRec.Code != http.StatusOK || !strings.Contains(todayRec.Body.String(), "due_tasks") {
		t.Fatalf("today %d %s", todayRec.Code, todayRec.Body.String())
	}

	feedReq := authed(owner, httptest.NewRequest(http.MethodPost, "/api/v1/calendar-feed", bytes.NewReader([]byte("{}"))))
	feedReq.Header.Set("Content-Type", "application/json")
	feedRec := httptest.NewRecorder()
	handler.RotateCalendarFeed(feedRec, feedReq)
	if feedRec.Code != http.StatusOK {
		t.Fatalf("rotate feed %d %s", feedRec.Code, feedRec.Body.String())
	}
	var feed struct {
		Token string `json:"token"`
	}
	decodeData(t, feedRec, &feed)
	icsReq := httptest.NewRequest(http.MethodGet, "/api/v1/calendar.ics?token="+feed.Token, nil)
	icsRec := httptest.NewRecorder()
	handler.CalendarICS(icsRec, icsReq)
	if icsRec.Code != http.StatusOK || !strings.Contains(icsRec.Body.String(), "BEGIN:VCALENDAR") {
		t.Fatalf("ics %d %s", icsRec.Code, icsRec.Body.String())
	}
	deniedReq := httptest.NewRequest(http.MethodGet, "/api/v1/calendar.ics?token=wrong", nil)
	deniedRec := httptest.NewRecorder()
	handler.CalendarICS(deniedRec, deniedReq)
	if deniedRec.Code != http.StatusUnauthorized {
		t.Fatalf("bad token status %d", deniedRec.Code)
	}

	var reminderID pgtype.UUID
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO reminders (user_id, title, remind_at) VALUES ($1, 'call', NOW() - INTERVAL '1 minute') RETURNING id`, ownerID).Scan(&reminderID); err != nil {
		t.Fatal(err)
	}
	scheduler := NewScheduler(pool, nil)
	if err := scheduler.deliverReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	var notified pgtype.Timestamptz
	if err := pool.QueryRow(context.Background(), `SELECT notified_at FROM reminders WHERE id = $1`, reminderID).Scan(&notified); err != nil {
		t.Fatal(err)
	}
	if !notified.Valid {
		t.Fatal("reminder was not marked notified")
	}
	first := notified.Time
	if err := scheduler.deliverReminders(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(context.Background(), `SELECT notified_at FROM reminders WHERE id = $1`, reminderID).Scan(&notified); err != nil {
		t.Fatal(err)
	}
	if !notified.Time.Equal(first) {
		t.Fatal("reminder fired twice")
	}

	if _, err := pool.Exec(context.Background(), `
		UPDATE users SET daily_digest_enabled = TRUE, daily_digest_time = '00:00', last_digest_sent_date = NULL WHERE id = $1`, ownerID); err != nil {
		t.Fatal(err)
	}
	if err := scheduler.deliverDigests(context.Background(), time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	var last pgtype.Date
	if err := pool.QueryRow(context.Background(), `SELECT last_digest_sent_date FROM users WHERE id = $1`, ownerID).Scan(&last); err != nil {
		t.Fatal(err)
	}
	if !last.Valid {
		t.Fatal("digest date was not recorded")
	}
	stamp := last.Time
	if err := scheduler.deliverDigests(context.Background(), time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(context.Background(), `SELECT last_digest_sent_date FROM users WHERE id = $1`, ownerID).Scan(&last); err != nil {
		t.Fatal(err)
	}
	if !last.Time.Equal(stamp) {
		t.Fatal("digest sent twice")
	}
}
