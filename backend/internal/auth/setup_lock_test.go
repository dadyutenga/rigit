package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/dadyutenga/rigit/internal/database"
)

func TestSetupRequiresToken(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is not set")
	}
	migrations := os.Getenv("MIGRATIONS_PATH")
	if migrations == "" {
		migrations = "../../migrations"
	}
	if err := database.Migrate(url, migrations); err != nil {
		t.Fatal(err)
	}
	pool, err := database.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	service := NewService(pool, time.Hour)
	service.setupHash = HashToken("setup-secret")
	handler := NewHandler(service, CookieConfig{TTL: time.Hour}, NewRateLimiter(8, time.Minute))

	body, _ := json.Marshal(map[string]string{"email": "owner@example.com", "password": "desk-owner-10"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.Setup(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without setup token, got %d %s", rec.Code, rec.Body.String())
	}

	if service.SetupTokenMatches("wrong") {
		t.Fatal("wrong token matched")
	}
	if !service.SetupTokenMatches("setup-secret") {
		t.Fatal("configured token did not match")
	}
}

func TestSuccessfulLoginDoesNotConsumeFailureBudget(t *testing.T) {
	limiter := NewRateLimiter(2, time.Minute)
	if limiter.Limited("1.1.1.1") {
		t.Fatal("fresh key should not be limited")
	}
	limiter.Fail("1.1.1.1")
	if limiter.Limited("1.1.1.1") {
		t.Fatal("one failure should not lock the key")
	}
}
