package server

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/api"
)

func (app *applicationAPI) CreateEventType(_ context.Context, request api.CreateEventTypeRequestObject) (api.CreateEventTypeResponseObject, error) {
	eventType := api.EventType{
		Id:              request.Body.Id,
		Name:            strings.TrimSpace(request.Body.Name),
		Description:     strings.TrimSpace(request.Body.Description),
		DurationMinutes: request.Body.DurationMinutes,
	}

	if length := utf8.RuneCountInString(eventType.Name); length == 0 || length > 100 {
		return api.CreateEventType400JSONResponse(invalidRequest("Название должно содержать от 1 до 100 символов.")), nil
	}
	if length := utf8.RuneCountInString(eventType.Description); length == 0 || length > 1000 {
		return api.CreateEventType400JSONResponse(invalidRequest("Описание должно содержать от 1 до 1000 символов.")), nil
	}

	app.eventTypesMu.Lock()
	defer app.eventTypesMu.Unlock()

	index, found := slices.BinarySearchFunc(app.eventTypes, eventType.Id, func(existing api.EventType, id string) int {
		return strings.Compare(existing.Id, id)
	})
	if found {
		return api.CreateEventType409JSONResponse{
			Code:    "event_type_id_conflict",
			Message: "Этот идентификатор уже занят.",
		}, nil
	}

	app.eventTypes = slices.Insert(app.eventTypes, index, eventType)
	return api.CreateEventType201JSONResponse(eventType), nil
}
