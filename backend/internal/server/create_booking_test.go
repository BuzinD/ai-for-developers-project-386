package server_test

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCreateBookingReservesSharedCalendar(t *testing.T) {
	app := newBookingServer(t)
	postEventType(t, app, `{"id":"briefing","name":"Брифинг","description":"Описание","durationMinutes":60}`, http.StatusCreated, &eventTypeResponse{})

	body := bookingRequest("briefing", "2026-12-07T10:00:00+03:00")
	var created map[string]any
	postBooking(t, app, body, http.StatusCreated, &created)
	id, ok := created["id"].(string)
	if !ok || id == "" {
		t.Fatalf("created booking ID = %v, want a nonempty string", created["id"])
	}
	want := map[string]any{
		"id":            id,
		"eventTypeId":   "briefing",
		"eventTypeName": "Брифинг",
		"startAt":       "2026-12-07T07:00:00Z",
		"endAt":         "2026-12-07T08:00:00Z",
	}
	if !reflect.DeepEqual(created, want) {
		t.Fatalf("created booking = %+v, want %+v", created, want)
	}
	assertBookingError(t, app, body, http.StatusConflict, "slot_conflict")

	calendar := getAvailability(t, app, "consultation")
	overlapAvailable, adjacentAvailable := false, false
	for _, day := range calendar.Days {
		for _, slot := range day.Slots {
			overlapAvailable = overlapAvailable || slot.StartAt == "2026-12-07T07:30:00Z"
			adjacentAvailable = adjacentAvailable || slot.StartAt == "2026-12-07T08:00:00Z"
		}
	}
	if overlapAvailable || !adjacentAvailable {
		t.Errorf("availability of overlapping 10:30 slot = %t and adjacent 11:00 slot = %t, want false and true", overlapAvailable, adjacentAvailable)
	}

	assertBookingError(t, app, bookingRequest("consultation", "2026-12-07T10:30:00+03:00"), http.StatusConflict, "slot_conflict")
	var adjacent map[string]any
	postBooking(t, app, bookingRequest("consultation", "2026-12-07T03:00:00.0000000000-05:00"), http.StatusCreated, &adjacent)
	if adjacent["id"] == id {
		t.Errorf("adjacent booking reused ID %q", id)
	}
}

func TestCreateBookingRejectsInvalidRequest(t *testing.T) {
	valid := bookingRequest("consultation", "2026-12-07T10:00:00+03:00")
	tests := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{"eventTypeId":`},
		{"missing guest email", `{"eventTypeId":"consultation","startAt":"2026-12-07T07:00:00Z","guestName":"Анна"}`},
		{"guest name of wrong type", strings.Replace(valid, `" Анна "`, `123`, 1)},
		{"invalid date-time", strings.Replace(valid, `2026-12-07T10:00:00+03:00`, `2026-12-07T10:00:00`, 1)},
		{"blank guest name", strings.Replace(valid, `" Анна "`, `" \t "`, 1)},
		{"long guest name", strings.Replace(valid, "Анна", strings.Repeat("А", 101), 1)},
		{"invalid email", strings.Replace(valid, "anna@example.com", "anna.example.com", 1)},
		{"email with whitespace in the domain", strings.Replace(valid, "anna@example.com", "anna@ example.com", 1)},
		{"email with display name", strings.Replace(valid, "anna@example.com", "Анна <anna@example.com>", 1)},
		{"multiple emails", strings.Replace(valid, "anna@example.com", "anna@example.com, bob@example.com", 1)},
		{"long email", strings.Replace(valid, "anna@example.com", strings.Repeat("a", 243)+"@example.com", 1)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertBookingError(t, newBookingServer(t), test.body, http.StatusBadRequest, "invalid_request")
		})
	}
}

func TestCreateBookingRejectsInvalidSlot(t *testing.T) {
	for _, startAt := range []string{
		"2026-12-04T10:00:00+03:00",            // Same day.
		"2026-12-21T10:00:00+03:00",            // After the window.
		"2026-12-05T10:00:00+03:00",            // Weekend.
		"2026-12-07T08:45:00+03:00",            // Before opening.
		"2026-12-07T17:45:00+03:00",            // Ends after closing.
		"2026-12-07T10:10:00+03:00",            // Between grid positions.
		"2026-12-07T10:00:01+03:00",            // Off the grid by one second.
		"2026-12-07T10:00:00.0000000001+03:00", // Off the grid by less than a nanosecond.
	} {
		t.Run(startAt, func(t *testing.T) {
			body := bookingRequest("consultation", startAt)
			assertBookingError(t, newBookingServer(t), body, http.StatusBadRequest, "invalid_slot")
		})
	}
}

func TestCreateBookingRejectsUnknownEventType(t *testing.T) {
	body := bookingRequest("unknown", "2026-12-07T10:00:00+03:00")
	assertBookingError(t, newBookingServer(t), body, http.StatusNotFound, "event_type_not_found")
}

func TestCreateBookingRejectsConcurrentOverlap(t *testing.T) {
	app := newBookingServer(t)
	postEventType(t, app, `{"id":"briefing","name":"Брифинг","description":"Описание","durationMinutes":60}`, http.StatusCreated, &eventTypeResponse{})

	type attempt struct {
		body       string
		freeTime   string
		status     int
		problem    eventTypeErrorResponse
		requestErr error
	}
	first := attempt{
		body:     bookingRequest("briefing", "2026-12-07T10:00:00+03:00"),
		freeTime: "2026-12-07T11:00:00+03:00",
	}
	second := attempt{
		body:     bookingRequest("consultation", "2026-12-07T10:45:00+03:00"),
		freeTime: "2026-12-07T10:00:00+03:00",
	}
	ready := make(chan struct{}, 2)
	start := make(chan struct{})
	results := make(chan attempt, 2)
	for _, booking := range []attempt{first, second} {
		go func(booking attempt) {
			ready <- struct{}{}
			<-start
			booking.status, booking.requestErr = sendBooking(app, booking.body, &booking.problem)
			results <- booking
		}(booking)
	}
	<-ready
	<-ready
	close(start)

	winner, loser := <-results, <-results
	if winner.status != http.StatusCreated {
		winner, loser = loser, winner
	}
	if winner.requestErr != nil || loser.requestErr != nil || winner.status != http.StatusCreated || loser.status != http.StatusConflict || loser.problem.Code != "slot_conflict" {
		t.Fatalf("concurrent responses = %d (%v, %q) and %d (%v, %q), want one 201 and one 409 slot_conflict",
			winner.status, winner.requestErr, winner.problem.Code, loser.status, loser.requestErr, loser.problem.Code)
	}

	postBooking(t, app, bookingRequest("consultation", winner.freeTime), http.StatusCreated, &map[string]any{})
}

func newBookingServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newAvailabilityServer(t, func() time.Time {
		return time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	})
}

func bookingRequest(eventTypeID, startAt string) string {
	return fmt.Sprintf(`{"eventTypeId":%q,"startAt":%q,"guestName":" Анна ","guestEmail":" anna@example.com "}`, eventTypeID, startAt)
}

func sendBooking(app *httptest.Server, body string, target any) (int, error) {
	response, err := app.Client().Post(app.URL+"/api/bookings", "application/json", strings.NewReader(body))
	if err != nil {
		return 0, err
	}
	decodeErr := json.NewDecoder(response.Body).Decode(target)
	closeErr := response.Body.Close()
	contentType := response.Header.Get("Content-Type")
	if mediaType, _, err := mime.ParseMediaType(contentType); err != nil || mediaType != "application/json" {
		return response.StatusCode, fmt.Errorf("Content-Type = %q, want application/json", contentType)
	}
	if decodeErr != nil {
		return response.StatusCode, decodeErr
	}
	return response.StatusCode, closeErr
}

func postBooking(t *testing.T, app *httptest.Server, body string, status int, target any) {
	t.Helper()
	gotStatus, err := sendBooking(app, body, target)
	if gotStatus != status || err != nil {
		t.Fatalf("create booking returned %d (error %v), want %d", gotStatus, err, status)
	}
}

func assertBookingError(t *testing.T, app *httptest.Server, body string, status int, code string) {
	t.Helper()
	var problem eventTypeErrorResponse
	postBooking(t, app, body, status, &problem)
	if problem.Code != code || problem.Message == "" {
		t.Fatalf("error = %+v, want %s and a message", problem, code)
	}
}
