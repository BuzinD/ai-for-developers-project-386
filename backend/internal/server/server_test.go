package server_test

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/server"
)

func TestHealthSmoke(t *testing.T) {
	handler, err := server.NewHandler()
	if err != nil {
		t.Fatalf("initialize application: %v", err)
	}
	app := httptest.NewServer(handler)
	t.Cleanup(app.Close)

	client := app.Client()
	client.Timeout = 5 * time.Second
	response, err := client.Get(app.URL + "/api/health")
	if err != nil {
		t.Fatalf("request health endpoint: %v", err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close health response: %v", err)
		}
	}()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d, want %d", response.StatusCode, http.StatusOK)
	}
	contentType := response.Header.Get("Content-Type")
	if mediaType, _, err := mime.ParseMediaType(contentType); err != nil || mediaType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read health response: %v", err)
	}
	var health map[string]string
	if err := json.Unmarshal(body, &health); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if len(health) != 1 || health["status"] != "ok" {
		t.Fatalf(`response = %s, want {"status":"ok"}`, body)
	}
}
