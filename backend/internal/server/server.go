package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/api"
	middleware "github.com/oapi-codegen/nethttp-middleware"
)

func NewHandler() (http.Handler, error) {
	return NewHandlerWithClock(time.Now)
}

func NewHandlerWithClock(now func() time.Time) (http.Handler, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI specification: %w", err)
	}
	location, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		return nil, fmt.Errorf("load calendar time zone: %w", err)
	}

	application := &applicationAPI{
		now:              now,
		calendarLocation: location,
		eventTypes: []api.EventType{{
			Id:              "consultation",
			Name:            "Консультация",
			Description:     "Обсудим ваш вопрос на звонке.",
			DurationMinutes: 30,
		}},
	}

	strictHandler := api.NewStrictHandlerWithOptions(application, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: rejectInvalidRequest,
	})
	validator := middleware.OapiRequestValidatorWithOptions(spec, &middleware.Options{
		ErrorHandlerWithOpts: handleValidationError,
	})
	return api.HandlerWithOptions(strictHandler, api.StdHTTPServerOptions{
		Middlewares:      []api.MiddlewareFunc{validator},
		ErrorHandlerFunc: rejectInvalidRequest,
	}), nil
}

type applicationAPI struct {
	now              func() time.Time
	calendarLocation *time.Location
	eventTypesMu     sync.RWMutex
	eventTypes       []api.EventType
	bookingsMu       sync.RWMutex
	bookings         []booking
}

func (*applicationAPI) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}

func (app *applicationAPI) ListEventTypes(context.Context, api.ListEventTypesRequestObject) (api.ListEventTypesResponseObject, error) {
	app.eventTypesMu.RLock()
	defer app.eventTypesMu.RUnlock()

	return api.ListEventTypes200JSONResponse{Items: slices.Clone(app.eventTypes)}, nil
}

func handleValidationError(_ context.Context, err error, w http.ResponseWriter, r *http.Request, opts middleware.ErrorHandlerOpts) {
	if opts.StatusCode == http.StatusBadRequest {
		rejectInvalidRequest(w, r, err)
		return
	}
	http.Error(w, http.StatusText(opts.StatusCode), opts.StatusCode)
}

func rejectInvalidRequest(w http.ResponseWriter, _ *http.Request, _ error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(invalidRequest("Проверьте обязательные поля и формат данных."))
}

func invalidRequest(message string) api.ErrorResponse {
	return api.ErrorResponse{Code: "invalid_request", Message: message}
}
