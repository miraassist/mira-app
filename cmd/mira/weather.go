package main

import (
	"context"
	"encoding/json"
	"strings"

	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/trace"
	"github.com/miraassist/mira-app/internal/weather"
)

// weatherEntities are the weather entities exposed to Assist, read as the
// calendars are (docs/spec/weather.md).
func (a *app) weatherEntities(ctx context.Context) ([]weather.Entity, error) {
	exposed := a.structure.Snapshot().ExposedEntities
	states, err := a.ha.GetStates(ctx, haws.StateFilter{Domains: []string{"weather"}})
	if err != nil {
		return nil, err
	}
	var out []weather.Entity
	for _, s := range states {
		if !strings.HasPrefix(s.EntityID, "weather.") || !exposed[s.EntityID] {
			continue
		}
		out = append(out, weather.Entity{ID: s.EntityID, Name: s.FriendlyName(), State: s.State,
			Features: features(s.Attributes), Attributes: s.Attributes})
	}
	return out, nil
}

// weatherForecast is weather.get_forecasts of one entity, Home Assistant's
// response as it is.
func (a *app) weatherForecast(ctx context.Context, entity, form string) (json.RawMessage, error) {
	trace.Add(ctx, trace.Action, "weather.get_forecasts", entity+" "+form)
	return a.ha.CallServiceResponse(ctx, "weather", "get_forecasts", map[string]any{"entity_id": entity, "type": form})
}
