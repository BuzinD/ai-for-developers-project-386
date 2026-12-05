package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/api"
	middleware "github.com/oapi-codegen/nethttp-middleware"
)

func NewHandler() (http.Handler, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI specification: %w", err)
	}

	application := &applicationAPI{
		eventTypes: []api.EventType{{
			Id:              "consultation",
			Name:            "Консультация",
			Description:     "Обсудим ваш вопрос на звонке.",
			DurationMinutes: 30,
		}},
	}

	return api.HandlerWithOptions(api.NewStrictHandler(application, nil), api.StdHTTPServerOptions{
		Middlewares: []api.MiddlewareFunc{middleware.OapiRequestValidator(spec)},
	}), nil
}

type applicationAPI struct {
	eventTypes []api.EventType
}

func (*applicationAPI) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}

func (app *applicationAPI) ListEventTypes(context.Context, api.ListEventTypesRequestObject) (api.ListEventTypesResponseObject, error) {
	return api.ListEventTypes200JSONResponse{Items: app.eventTypes}, nil
}
