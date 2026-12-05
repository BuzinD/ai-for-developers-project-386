import "@typespec/http";
import "@typespec/openapi";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace CallCalendar;

@doc("Calendar date in the owner's time zone, formatted as YYYY-MM-DD.")
@pattern("^[0-9]{4}-[0-9]{2}-[0-9]{2}$")
scalar CalendarDate extends string;

model Slot {
  startAt: utcDateTime;
  endAt: utcDateTime;
}

model AvailabilityDay {
  date: CalendarDate;
  slots: Slot[];
}

model Availability {
  timeZone: string;
  windowStart: CalendarDate;
  windowEndExclusive: CalendarDate;
  days: AvailabilityDay[];
}

@get
@route("/api/event-types/{eventTypeId}/slots")
@operationId("getAvailability")
op getAvailability(@path eventTypeId: string): Availability | {
  @statusCode status: 404;
  @body body: ErrorResponse;
};
