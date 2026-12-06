package server

import (
	"context"
	"time"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/api"
)

const (
	bookingWindowDays = 14
	slotStep          = 15 * time.Minute
)

func (app *applicationAPI) GetAvailability(_ context.Context, request api.GetAvailabilityRequestObject) (api.GetAvailabilityResponseObject, error) {
	eventType, found := app.findEventType(request.EventTypeId)
	if !found {
		return api.GetAvailability404JSONResponse{
			Code:    "event_type_not_found",
			Message: "Тип встречи не найден.",
		}, nil
	}

	windowStart, windowEnd := app.bookingWindow()
	duration := time.Duration(eventType.DurationMinutes) * time.Minute
	bookings := app.bookingsSnapshot()
	days := make([]api.AvailabilityDay, 0, bookingWindowDays)
	for date := windowStart; date.Before(windowEnd); date = date.AddDate(0, 0, 1) {
		days = append(days, api.AvailabilityDay{
			Date:  date.Format(time.DateOnly),
			Slots: slotsOn(date, duration, bookings),
		})
	}

	return api.GetAvailability200JSONResponse{
		TimeZone:           app.calendarLocation.String(),
		WindowStart:        windowStart.Format(time.DateOnly),
		WindowEndExclusive: windowEnd.Format(time.DateOnly),
		Days:               days,
	}, nil
}

func (app *applicationAPI) findEventType(id string) (api.EventType, bool) {
	app.eventTypesMu.RLock()
	defer app.eventTypesMu.RUnlock()

	for _, eventType := range app.eventTypes {
		if eventType.Id == id {
			return eventType, true
		}
	}
	return api.EventType{}, false
}

func (app *applicationAPI) bookingWindow() (start, endExclusive time.Time) {
	year, month, day := app.now().In(app.calendarLocation).Date()
	start = time.Date(year, month, day+1, 0, 0, 0, 0, app.calendarLocation)
	return start, start.AddDate(0, 0, bookingWindowDays)
}

func workingHours(date time.Time) (open, close time.Time, workingDay bool) {
	if date.Weekday() == time.Saturday || date.Weekday() == time.Sunday {
		return time.Time{}, time.Time{}, false
	}
	year, month, day := date.Date()
	open = time.Date(year, month, day, 9, 0, 0, 0, date.Location())
	close = time.Date(year, month, day, 18, 0, 0, 0, date.Location())
	return open, close, true
}

func isWorkingHoursSlot(start, end, open, close time.Time) bool {
	return !start.Before(open) && !end.After(close) && start.Sub(open)%slotStep == 0
}

func slotsOn(date time.Time, duration time.Duration, bookings []booking) []api.Slot {
	slots := []api.Slot{}
	open, close, workingDay := workingHours(date)
	if !workingDay {
		return slots
	}
	for start := open; start.Before(close); start = start.Add(slotStep) {
		end := start.Add(duration)
		if !isWorkingHoursSlot(start, end, open, close) {
			break
		}
		slot := api.Slot{StartAt: start.UTC(), EndAt: end.UTC()}
		if !overlapsBooking(slot, bookings) {
			slots = append(slots, slot)
		}
	}
	return slots
}
