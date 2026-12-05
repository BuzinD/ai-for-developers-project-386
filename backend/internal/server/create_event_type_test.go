package server_test

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/server"
)

func TestCreateEventTypeAddsItToCatalog(t *testing.T) {
	app := newEventTypeServer(t)
	name := strings.Repeat("А", 100)
	description := strings.Repeat("Я", 1000)
	body, err := json.Marshal(eventTypeResponse{
		ID:              "briefing",
		Name:            " " + name + " ",
		Description:     " " + description + " ",
		DurationMinutes: 45,
	})
	if err != nil {
		t.Fatalf("encode event type request: %v", err)
	}

	var created eventTypeResponse
	postEventType(t, app, string(body), http.StatusCreated, &created)
	want := eventTypeResponse{
		ID:              "briefing",
		Name:            name,
		Description:     description,
		DurationMinutes: 45,
	}
	if created != want {
		t.Fatalf("created event type = %+v, want %+v", created, want)
	}

	catalog := getEventTypeCatalog(t, app)
	if wantCatalog := []eventTypeResponse{want, initialConsultation}; !reflect.DeepEqual(catalog, wantCatalog) {
		t.Fatalf("catalog = %+v, want %+v", catalog, wantCatalog)
	}
}

func TestCreateEventTypeRejectsInvalidRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{"id":`},
		{"missing field", `{"id":"briefing","name":"Брифинг","durationMinutes":30}`},
		{"invalid identifier", `{"id":"Briefing","name":"Брифинг","description":"Описание","durationMinutes":30}`},
		{"fractional duration", `{"id":"briefing","name":"Брифинг","description":"Описание","durationMinutes":30.5}`},
		{"duration out of range", `{"id":"briefing","name":"Брифинг","description":"Описание","durationMinutes":541}`},
		{"duration of wrong type", `{"id":"briefing","name":"Брифинг","description":"Описание","durationMinutes":"30"}`},
		{"blank name", `{"id":"briefing","name":" \t ","description":"Описание","durationMinutes":30}`},
		{"long name", `{"id":"briefing","name":"` + strings.Repeat("А", 101) + `","description":"Описание","durationMinutes":30}`},
		{"blank description", `{"id":"briefing","name":"Брифинг","description":" ","durationMinutes":30}`},
		{"long description", `{"id":"briefing","name":"Брифинг","description":"` + strings.Repeat("Я", 1001) + `","durationMinutes":30}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := newEventTypeServer(t)
			var problem eventTypeErrorResponse
			postEventType(t, app, tc.body, http.StatusBadRequest, &problem)
			if problem.Code != "invalid_request" || problem.Message == "" {
				t.Fatalf("error = %+v, want invalid_request and a message", problem)
			}

			catalog := getEventTypeCatalog(t, app)
			if want := []eventTypeResponse{initialConsultation}; !reflect.DeepEqual(catalog, want) {
				t.Fatalf("catalog = %+v, want %+v", catalog, want)
			}
		})
	}
}

func TestCreateEventTypeRejectsConflictingID(t *testing.T) {
	app := newEventTypeServer(t)
	var problem eventTypeErrorResponse
	postEventType(t, app, `{"id":"consultation","name":"Брифинг","description":"Описание","durationMinutes":15}`, http.StatusConflict, &problem)
	if problem.Code != "event_type_id_conflict" || problem.Message == "" {
		t.Fatalf("error = %+v, want event_type_id_conflict and a message", problem)
	}

	catalog := getEventTypeCatalog(t, app)
	if want := []eventTypeResponse{initialConsultation}; !reflect.DeepEqual(catalog, want) {
		t.Fatalf("catalog = %+v, want %+v", catalog, want)
	}
}

type eventTypeErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type eventTypeResponse struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"durationMinutes"`
}

var initialConsultation = eventTypeResponse{
	ID:              "consultation",
	Name:            "Консультация",
	Description:     "Обсудим ваш вопрос на звонке.",
	DurationMinutes: 30,
}

func newEventTypeServer(t *testing.T) *httptest.Server {
	t.Helper()
	handler, err := server.NewHandler()
	if err != nil {
		t.Fatalf("initialize application: %v", err)
	}
	app := httptest.NewServer(handler)
	t.Cleanup(app.Close)
	app.Client().Timeout = 5 * time.Second
	return app
}

func postEventType(t *testing.T, app *httptest.Server, body string, status int, target any) {
	t.Helper()
	response, err := app.Client().Post(app.URL+"/api/admin/event-types", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("create event type: %v", err)
	}
	decodeEventTypeResponse(t, response, status, target)
}

func getEventTypeCatalog(t *testing.T, app *httptest.Server) []eventTypeResponse {
	t.Helper()
	response, err := app.Client().Get(app.URL + "/api/event-types")
	if err != nil {
		t.Fatalf("request event type catalog: %v", err)
	}
	var catalog struct {
		Items []eventTypeResponse `json:"items"`
	}
	decodeEventTypeResponse(t, response, http.StatusOK, &catalog)
	return catalog.Items
}

func decodeEventTypeResponse(t *testing.T, response *http.Response, status int, target any) {
	t.Helper()
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close event type response: %v", err)
		}
	}()
	if response.StatusCode != status {
		t.Fatalf("status code = %d, want %d", response.StatusCode, status)
	}
	contentType := response.Header.Get("Content-Type")
	if mediaType, _, err := mime.ParseMediaType(contentType); err != nil || mediaType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		t.Fatalf("decode event type response: %v", err)
	}
}
