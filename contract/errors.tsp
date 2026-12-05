import "@typespec/http";

namespace CallCalendar;

@error
model ErrorResponse {
  code: string;
  message: string;
}
