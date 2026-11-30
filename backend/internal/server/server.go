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

	return api.HandlerWithOptions(api.NewStrictHandler(healthAPI{}, nil), api.StdHTTPServerOptions{
		Middlewares: []api.MiddlewareFunc{middleware.OapiRequestValidator(spec)},
	}), nil
}

type healthAPI struct{}

func (healthAPI) GetHealth(context.Context, api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}
