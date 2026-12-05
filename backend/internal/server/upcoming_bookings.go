package server

import (
	"context"
	"slices"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/api"
)

func (app *applicationAPI) ListUpcomingBookings(context.Context, api.ListUpcomingBookingsRequestObject) (api.ListUpcomingBookingsResponseObject, error) {
	now := app.now()
	bookings := app.bookingsSnapshot()
	items := make([]api.UpcomingBooking, 0, len(bookings))
	for _, booking := range bookings {
		details := booking.details
		if details.StartAt.Before(now) {
			continue
		}
		items = append(items, api.UpcomingBooking{
			Id:            details.Id,
			EventTypeId:   details.EventTypeId,
			EventTypeName: details.EventTypeName,
			StartAt:       details.StartAt,
			EndAt:         details.EndAt,
			GuestName:     booking.guestName,
			GuestEmail:    booking.guestEmail,
		})
	}
	slices.SortFunc(items, func(a, b api.UpcomingBooking) int {
		return a.StartAt.Compare(b.StartAt)
	})
	return api.ListUpcomingBookings200JSONResponse{Items: items}, nil
}
