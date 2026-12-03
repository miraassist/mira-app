package main

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/mcp"
	"github.com/miraassist/mira-app/internal/testsupport/fakemcp"
	"github.com/miraassist/mira-app/internal/tools"
)

// CA-16 Home Assistant's calendar__get_events is hidden from the model
// (docs/spec/calendar.md, decision 6): calendar_events, with the weekday
// written by the code, replaces it. The same name on another server and Home
// Assistant's other calendar and to-do tools stay.
func TestCA16_HomeAssistantsCalendarGetEventsIsHidden(t *testing.T) {
	const schema = `{"type":"object","properties":{"name":{"type":"string"}}}`
	var servers []config.MCPServer
	for _, name := range []string{"ha", "other"} {
		srv := fakemcp.New(name)
		t.Cleanup(srv.Close)
		for _, tool := range []string{"calendar__get_events", "todo__get_items"} {
			srv.AddTool(tool, tool, schema, true, func(map[string]any) (string, bool) { return "done", false })
		}
		servers = append(servers, config.MCPServer{Name: name, Transport: config.TransportHTTP, URL: srv.Endpoint()})
	}
	host := mcp.New(mcp.Options{Servers: servers, IntentServer: haServer, CallTimeout: 5 * time.Second})
	ctx := context.Background()
	if err := host.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(host.Close)
	own := tools.InternalTool{Name: "calendar_events", Description: "Termine", ReadOnly: true, Schema: `{"type":"object"}`,
		Run: func(context.Context, tools.Invocation) (string, error) { return "", nil }}
	reg := tools.NewRegistry(host, own)
	reg.Hide(hiddenCalendarTool)
	var listed []string
	for _, s := range reg.Specs(false) {
		if s.Server == "" {
			listed = append(listed, s.Name)
		} else {
			listed = append(listed, s.Server+"__"+s.Name)
		}
	}
	slices.Sort(listed)
	want := []string{"calendar_events", "ha__todo__get_items", "other__calendar__get_events", "other__todo__get_items"}
	if !slices.Equal(listed, want) {
		t.Errorf("listed %v, want %v", listed, want)
	}
	if _, _, err := reg.Execute(ctx, tools.Invocation{Name: "ha__calendar__get_events", Args: []byte(`{}`)}); !errors.Is(err, tools.ErrUnknownTool) {
		t.Errorf("ha__calendar__get_events: %v, want an unknown tool", err)
	}
}
