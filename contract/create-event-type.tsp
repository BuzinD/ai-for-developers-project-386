import "@typespec/http";
import "@typespec/openapi";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace CallCalendar;

model CreateEventTypeInput {
  ...PickProperties<EventType, "id" | "durationMinutes">;

  @doc("1–100 characters after trimming leading and trailing whitespace.")
  name: string;

  @doc("1–1000 characters after trimming leading and trailing whitespace.")
  description: string;
}

@post
@route("/api/admin/event-types")
@operationId("createEventType")
op createEventType(@body body: CreateEventTypeInput):
  | { @statusCode status: 201; @body body: EventType; }
  | { @statusCode status: 400; @body body: ErrorResponse; }
  | { @statusCode status: 409; @body body: ErrorResponse; };
