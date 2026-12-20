package mail

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendPasswordReset(t *testing.T) {
	var gotAuth, gotIdem, gotTemplate, gotTo string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/emails" {
			t.Fatalf("path %s", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		gotIdem = r.Header.Get("Idempotency-Key")
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		gotTemplate, _ = body["template"].(string)
		gotTo, _ = body["to"].(string)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"id":"msg_1","status":"queued"}`))
	}))
	defer server.Close()

	client := New(server.URL, "dmk_liv_test", "otp@notify.example.com")
	id, err := client.SendPasswordReset(context.Background(), "owner@example.com", "https://note.example/reset?token=abc", 30)
	if err != nil {
		t.Fatal(err)
	}
	if id != "msg_1" {
		t.Fatalf("id %s", id)
	}
	if gotAuth != "Bearer dmk_liv_test" || gotIdem == "" || gotTemplate != "password-reset" || gotTo != "owner@example.com" {
		t.Fatalf("auth=%s idem=%s template=%s to=%s", gotAuth, gotIdem, gotTemplate, gotTo)
	}
}
