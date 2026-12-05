import "@typespec/http";
import "@typespec/openapi";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace CallCalendar;

model UpcomingBooking {
  ...Booking;
  guestName: string;
  guestEmail: string;
}

model UpcomingBookings {
  items: UpcomingBooking[];
}

@get
@route("/api/admin/bookings")
@operationId("listUpcomingBookings")
op listUpcomingBookings(): UpcomingBookings;
