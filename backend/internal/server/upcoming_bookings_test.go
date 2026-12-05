package server_test

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestListUpcomingBookings(t *testing.T) {
	var now atomic.Int64
	now.Store(time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC).Unix())
	app := newAvailabilityServer(t, func() time.Time { return time.Unix(now.Load(), 0) })

	if items := getUpcomingBookings(t, app); items == nil || len(items) != 0 {
		t.Fatalf("initial items = %#v, want an empty array", items)
	}
	postEventType(t, app, `{"id":"briefing","name":"Брифинг","description":"Описание","durationMinutes":45}`, http.StatusCreated, &eventTypeResponse{})

	var later, current, past struct{ ID string }
	postBooking(t, app, `{"eventTypeId":"briefing","startAt":"2026-12-07T11:00:00+03:00","guestName":" Борис ","guestEmail":" boris@example.com "}`, http.StatusCreated, &later)
	postBooking(t, app, bookingRequest("consultation", "2026-12-07T10:00:00+03:00"), http.StatusCreated, &current)
	postBooking(t, app, bookingRequest("consultation", "2026-12-07T09:30:00+03:00"), http.StatusCreated, &past)

	now.Store(time.Date(2026, 12, 7, 7, 0, 0, 0, time.UTC).Unix()) // 10:00 in Moscow.
	want := []upcomingBookingResponse{
		{
			ID: current.ID, EventTypeID: "consultation", EventTypeName: "Консультация",
			StartAt: "2026-12-07T07:00:00Z", EndAt: "2026-12-07T07:30:00Z",
			GuestName: "Анна", GuestEmail: "anna@example.com",
		},
		{
			ID: later.ID, EventTypeID: "briefing", EventTypeName: "Брифинг",
			StartAt: "2026-12-07T08:00:00Z", EndAt: "2026-12-07T08:45:00Z",
			GuestName: "Борис", GuestEmail: "boris@example.com",
		},
	}
	if items := getUpcomingBookings(t, app); !reflect.DeepEqual(items, want) {
		t.Fatalf("upcoming bookings = %+v, want %+v", items, want)
	}

	now.Add(1)
	if items := getUpcomingBookings(t, app); !reflect.DeepEqual(items, want[1:]) {
		t.Errorf("upcoming bookings one second later = %+v, want %+v", items, want[1:])
	}
}

type upcomingBookingResponse struct {
	ID            string `json:"id"`
	EventTypeID   string `json:"eventTypeId"`
	EventTypeName string `json:"eventTypeName"`
	StartAt       string `json:"startAt"`
	EndAt         string `json:"endAt"`
	GuestName     string `json:"guestName"`
	GuestEmail    string `json:"guestEmail"`
}

func getUpcomingBookings(t *testing.T, app *httptest.Server) []upcomingBookingResponse {
	t.Helper()
	response, err := app.Client().Get(app.URL + "/api/admin/bookings")
	if err != nil {
		t.Fatalf("request upcoming bookings: %v", err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close upcoming bookings response: %v", err)
		}
	}()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d, want %d", response.StatusCode, http.StatusOK)
	}
	contentType := response.Header.Get("Content-Type")
	if mediaType, _, err := mime.ParseMediaType(contentType); err != nil || mediaType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", contentType)
	}
	var list struct {
		Items []upcomingBookingResponse `json:"items"`
	}
	if err := json.NewDecoder(response.Body).Decode(&list); err != nil {
		t.Fatalf("decode upcoming bookings: %v", err)
	}
	return list.Items
}
