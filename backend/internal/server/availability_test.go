package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/server"
)

func TestAvailabilityUsesMoscowDatesAndWorkingHours(t *testing.T) {
	var now atomic.Int64
	now.Store(time.Date(2026, 12, 4, 20, 59, 59, 0, time.UTC).Unix()) // Friday in Moscow.
	app := newAvailabilityServer(t, func() time.Time { return time.Unix(now.Load(), 0) })

	calendar := getAvailability(t, app, "consultation")
	if calendar.TimeZone != "Europe/Moscow" || calendar.WindowStart != "2026-12-05" || calendar.WindowEndExclusive != "2026-12-19" {
		t.Fatalf("initial window = [%s, %s) in %s, want [2026-12-05, 2026-12-19) in Europe/Moscow", calendar.WindowStart, calendar.WindowEndExclusive, calendar.TimeZone)
	}
	if len(calendar.Days) != 14 || calendar.Days[0].Date != "2026-12-05" || calendar.Days[13].Date != "2026-12-18" {
		t.Fatalf("want 14 ordered dates from 2026-12-05 through 2026-12-18, got %+v", calendar.Days)
	}
	if saturday, sunday := calendar.Days[0].Slots, calendar.Days[1].Slots; saturday == nil || sunday == nil || len(saturday) != 0 || len(sunday) != 0 {
		t.Fatalf("Saturday and Sunday slots = %v and %v, want two empty arrays", saturday, sunday)
	}

	monday := calendar.Days[2]
	if monday.Date != "2026-12-07" || len(monday.Slots) != 35 {
		t.Fatalf("Monday = %s with %d slots, want 2026-12-07 with 35 slots", monday.Date, len(monday.Slots))
	}
	if first := monday.Slots[0]; first.StartAt != "2026-12-07T06:00:00Z" || first.EndAt != "2026-12-07T06:30:00Z" {
		t.Errorf("first Monday slot = %+v, want 09:00–09:30 Moscow time in UTC", first)
	}
	if next := monday.Slots[1]; next.StartAt != "2026-12-07T06:15:00Z" || next.EndAt != "2026-12-07T06:45:00Z" {
		t.Errorf("second Monday slot = %+v, want 09:15–09:45 Moscow time in UTC", next)
	}
	if last := monday.Slots[34]; last.StartAt != "2026-12-07T14:30:00Z" || last.EndAt != "2026-12-07T15:00:00Z" {
		t.Errorf("last Monday slot = %+v, want 17:30–18:00 Moscow time in UTC", last)
	}

	now.Add(1) // Midnight in Moscow, still Friday in UTC.
	calendar = getAvailability(t, app, "consultation")
	if calendar.WindowStart != "2026-12-06" || calendar.WindowEndExclusive != "2026-12-20" {
		t.Errorf("window at Moscow midnight = [%s, %s), want [2026-12-06, 2026-12-20)", calendar.WindowStart, calendar.WindowEndExclusive)
	}
}

func TestAvailabilityReturnsNotFoundForUnknownEventType(t *testing.T) {
	app := newAvailabilityServer(t, time.Now)
	response, err := app.Client().Get(app.URL + "/api/event-types/unknown/slots")
	if err != nil {
		t.Fatalf("request slots for unknown event type: %v", err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close availability response: %v", err)
		}
	}()

	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status code = %d, want %d", response.StatusCode, http.StatusNotFound)
	}
	var problem struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatalf("decode availability error: %v", err)
	}
	if problem.Code != "event_type_not_found" || problem.Message == "" {
		t.Errorf("error = %+v, want event_type_not_found with a message", problem)
	}
}

type availabilityResponse struct {
	TimeZone           string `json:"timeZone"`
	WindowStart        string `json:"windowStart"`
	WindowEndExclusive string `json:"windowEndExclusive"`
	Days               []struct {
		Date  string `json:"date"`
		Slots []struct {
			StartAt string `json:"startAt"`
			EndAt   string `json:"endAt"`
		} `json:"slots"`
	} `json:"days"`
}

func newAvailabilityServer(t *testing.T, now func() time.Time) *httptest.Server {
	t.Helper()
	handler, err := server.NewHandlerWithClock(now)
	if err != nil {
		t.Fatalf("initialize application: %v", err)
	}
	app := httptest.NewServer(handler)
	app.Client().Timeout = 5 * time.Second
	t.Cleanup(app.Close)
	return app
}

func getAvailability(t *testing.T, app *httptest.Server, eventTypeID string) availabilityResponse {
	t.Helper()
	response, err := app.Client().Get(app.URL + "/api/event-types/" + eventTypeID + "/slots")
	if err != nil {
		t.Fatalf("request event type slots: %v", err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close availability response: %v", err)
		}
	}()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d, want %d", response.StatusCode, http.StatusOK)
	}
	var calendar availabilityResponse
	if err := json.NewDecoder(response.Body).Decode(&calendar); err != nil {
		t.Fatalf("decode availability: %v", err)
	}
	return calendar
}
