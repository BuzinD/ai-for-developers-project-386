package server_test

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/server"
)

func TestListEventTypesReturnsInitialConsultation(t *testing.T) {
	handler, err := server.NewHandler()
	if err != nil {
		t.Fatalf("initialize application: %v", err)
	}
	app := httptest.NewServer(handler)
	t.Cleanup(app.Close)

	client := app.Client()
	client.Timeout = 5 * time.Second
	response, err := client.Get(app.URL + "/api/event-types")
	if err != nil {
		t.Fatalf("request event type catalog: %v", err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close catalog response: %v", err)
		}
	}()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d, want %d", response.StatusCode, http.StatusOK)
	}
	contentType := response.Header.Get("Content-Type")
	if mediaType, _, err := mime.ParseMediaType(contentType); err != nil || mediaType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}

	type eventType struct {
		ID              string `json:"id"`
		Name            string `json:"name"`
		Description     string `json:"description"`
		DurationMinutes int    `json:"durationMinutes"`
	}
	var catalog struct {
		Items []eventType `json:"items"`
	}
	if err := json.NewDecoder(response.Body).Decode(&catalog); err != nil {
		t.Fatalf("decode catalog response: %v", err)
	}
	want := eventType{
		ID:              "consultation",
		Name:            "Консультация",
		Description:     "Обсудим ваш вопрос на звонке.",
		DurationMinutes: 30,
	}
	if len(catalog.Items) != 1 || catalog.Items[0] != want {
		t.Fatalf("event types = %+v, want [%+v]", catalog.Items, want)
	}
}
