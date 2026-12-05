import "@typespec/http";
import "@typespec/openapi";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace CallCalendar;

model CreateBookingInput {
  @minLength(1)
  @maxLength(64)
  @pattern("^[a-z0-9]+(?:-[a-z0-9]+)*$")
  eventTypeId: string;

  startAt: utcDateTime;

  @doc("1–100 characters after trimming leading and trailing whitespace.")
  guestName: string;

  @doc("A single email address without a display name, up to 254 characters after trimming.")
  guestEmail: string;
}

model Booking {
  id: string;
  eventTypeId: string;
  eventTypeName: string;
  ...Slot;
}

@post
@route("/api/bookings")
@operationId("createBooking")
op createBooking(
  @doc("The selected start time and guest contact details.")
  @body body: CreateBookingInput,
):
  | { @statusCode status: 201; @body body: Booking; }
  | { @statusCode status: 400; @body body: ErrorResponse; }
  | { @statusCode status: 404; @body body: ErrorResponse; }
  | { @statusCode status: 409; @body body: ErrorResponse; };
