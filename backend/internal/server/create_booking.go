package server

import (
	"context"
	"crypto/rand"
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/api"
)

type booking struct {
	details    api.Booking
	guestName  string
	guestEmail string
}

func (app *applicationAPI) CreateBooking(_ context.Context, request api.CreateBookingRequestObject) (api.CreateBookingResponseObject, error) {
	input := request.Body
	startAt, err := time.Parse(time.RFC3339, input.StartAt)
	if err != nil {
		return api.CreateBooking400JSONResponse(invalidRequest("Укажите дату и время в формате RFC 3339.")), nil
	}

	guestName := strings.TrimSpace(input.GuestName)
	if length := utf8.RuneCountInString(guestName); length == 0 || length > 100 {
		return api.CreateBooking400JSONResponse(invalidRequest("Имя должно содержать от 1 до 100 символов.")), nil
	}
	guestEmail := strings.TrimSpace(input.GuestEmail)
	domain := guestEmail[strings.LastIndexByte(guestEmail, '@')+1:]
	// Angle brackets make ParseAddress accept a bare address, including quoted local parts.
	if _, err := mail.ParseAddress("<" + guestEmail + ">"); err != nil ||
		utf8.RuneCountInString(guestEmail) > 254 || strings.IndexFunc(domain, unicode.IsSpace) >= 0 {
		return api.CreateBooking400JSONResponse(invalidRequest("Укажите один корректный email без имени.")), nil
	}

	eventType, found := app.findEventType(input.EventTypeId)
	if !found {
		return api.CreateBooking404JSONResponse{
			Code:    "event_type_not_found",
			Message: "Тип встречи не найден.",
		}, nil
	}

	app.bookingsMu.Lock()
	defer app.bookingsMu.Unlock()

	start := startAt.In(app.calendarLocation)
	end := start.Add(time.Duration(eventType.DurationMinutes) * time.Minute)
	windowStart, windowEnd := app.bookingWindow()
	open, close, workingDay := workingHours(start)
	if start.Before(windowStart) || !start.Before(windowEnd) || !workingDay ||
		!isWorkingHoursSlot(start, end, open, close) || hasNonzeroFractionalSecond(input.StartAt) {
		return api.CreateBooking400JSONResponse{
			Code:    "invalid_slot",
			Message: "Это время недоступно для записи. Выберите другой слот.",
		}, nil
	}

	slot := api.Slot{StartAt: start.UTC(), EndAt: end.UTC()}
	if overlapsBooking(slot, app.bookings) {
		return api.CreateBooking409JSONResponse{
			Code:    "slot_conflict",
			Message: "Это время уже занято. Выберите другой слот",
		}, nil
	}

	details := api.Booking{
		Id:            rand.Text(),
		EventTypeId:   eventType.Id,
		EventTypeName: eventType.Name,
		StartAt:       slot.StartAt,
		EndAt:         slot.EndAt,
	}
	app.bookings = append(app.bookings, booking{details: details, guestName: guestName, guestEmail: guestEmail})
	return api.CreateBooking201JSONResponse(details), nil
}

func hasNonzeroFractionalSecond(timestamp string) bool {
	_, fraction, _ := strings.Cut(timestamp, ".")
	zoneStart := strings.IndexAny(fraction, "Z+-")
	return zoneStart >= 0 && strings.TrimLeft(fraction[:zoneStart], "0") != ""
}

func (app *applicationAPI) bookingsSnapshot() []booking {
	app.bookingsMu.RLock()
	defer app.bookingsMu.RUnlock()
	return slices.Clone(app.bookings)
}

func overlapsBooking(slot api.Slot, bookings []booking) bool {
	for _, booking := range bookings {
		if slot.StartAt.Before(booking.details.EndAt) && booking.details.StartAt.Before(slot.EndAt) {
			return true
		}
	}
	return false
}
