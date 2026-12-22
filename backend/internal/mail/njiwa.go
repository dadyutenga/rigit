package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	APIKey  string
	From    string
	HTTP    *http.Client
}

type accepted struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type apiError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func New(baseURL, apiKey, from string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		APIKey:  strings.TrimSpace(apiKey),
		From:    strings.TrimSpace(from),
		HTTP:    &http.Client{Timeout: 12 * time.Second},
	}
}

func (c *Client) Ready() bool {
	return c != nil && c.BaseURL != "" && c.APIKey != "" && c.From != ""
}

func NewIdempotencyKey(purpose string) string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return purpose + ":" + hex.EncodeToString(buf)
}

func (c *Client) SendText(ctx context.Context, to, subject, text, idempotency string) (string, error) {
	if !c.Ready() {
		return "", fmt.Errorf("njiwa mail is not configured")
	}
	body, err := json.Marshal(map[string]any{
		"from":    c.From,
		"to":      to,
		"subject": subject,
		"text":    text,
	})
	if err != nil {
		return "", err
	}
	if idempotency == "" {
		idempotency = NewIdempotencyKey("mail")
	}
	var last error
	delay := time.Second
	for attempt := 1; attempt <= 4; attempt++ {
		id, retryable, err := c.postEmail(ctx, idempotency, body)
		if err == nil {
			return id, nil
		}
		last = err
		if !retryable || attempt == 4 || ctx.Err() != nil {
			return "", err
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(delay):
		}
		delay *= 2
	}
	return "", last
}

func (c *Client) SendPasswordReset(ctx context.Context, to, resetURL string, expiresMinutes int) (string, error) {
	if !c.Ready() {
		return "", fmt.Errorf("njiwa mail is not configured")
	}
	body, err := json.Marshal(map[string]any{
		"from":     c.From,
		"to":       to,
		"template": "password-reset",
		"locale":   "en",
		"variables": map[string]any{
			"reset_url":          resetURL,
			"expires_in_minutes": expiresMinutes,
		},
	})
	if err != nil {
		return "", err
	}

	idem := NewIdempotencyKey("reset")
	var last error
	delay := time.Second
	for attempt := 1; attempt <= 4; attempt++ {
		id, retryable, err := c.postEmail(ctx, idem, body)
		if err == nil {
			return id, nil
		}
		last = err
		if !retryable || attempt == 4 || ctx.Err() != nil {
			return "", err
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(delay):
		}
		delay *= 2
	}
	return "", last
}

func (c *Client) postEmail(ctx context.Context, idem string, body []byte) (string, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/v1/emails", bytes.NewReader(body))
	if err != nil {
		return "", false, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", idem)

	res, err := c.HTTP.Do(req)
	if err != nil {
		return "", true, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode == http.StatusAccepted {
		var out accepted
		if err := json.Unmarshal(raw, &out); err != nil {
			return "", false, err
		}
		return out.ID, false, nil
	}
	var apiErr apiError
	_ = json.Unmarshal(raw, &apiErr)
	msg := apiErr.Error.Code
	if msg == "" {
		msg = strings.TrimSpace(string(raw))
	}
	retryable := res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500
	return "", retryable, fmt.Errorf("njiwa mail: %d %s", res.StatusCode, msg)
}
