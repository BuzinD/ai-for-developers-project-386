import "@typespec/http";
import "@typespec/openapi";
import "./availability.tsp";
import "./create-booking.tsp";
import "./create-event-type.tsp";
import "./errors.tsp";
import "./upcoming-bookings.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

@service(#{ title: "Call Calendar API" })
namespace CallCalendar;

model Health {
  status: "ok";
}

@get
@route("/api/health")
@operationId("getHealth")
op getHealth(): Health;

@minLength(1)
@maxLength(64)
@pattern("^[a-z0-9]+(?:-[a-z0-9]+)*$")
scalar EventTypeId extends string;

model EventType {
  id: EventTypeId;

  @minLength(1)
  @maxLength(100)
  name: string;

  @minLength(1)
  @maxLength(1000)
  description: string;

  @minValue(1)
  @maxValue(540)
  durationMinutes: int32;
}

model EventTypeCatalog {
  items: EventType[];
}

@get
@route("/api/event-types")
@operationId("listEventTypes")
op listEventTypes(): EventTypeCatalog;
