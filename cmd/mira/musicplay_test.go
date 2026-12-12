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

// MU-64 music_play replaces Home Assistant's play_media while there are Music
// Assistant players: hidden with or without the domain before the name, a
// call of it is an unknown tool; without players it stays; search_media and
// other servers stay.
func TestMU64_HomeAssistantsPlayMediaIsHiddenWhileThereAreMusicAssistantPlayers(t *testing.T) {
	const schema = `{"type":"object","properties":{"media_content_id":{"type":"string"}}}`
	var servers []config.MCPServer
	for _, name := range []string{"ha", "other"} {
		srv := fakemcp.New(name)
		t.Cleanup(srv.Close)
		for _, tool := range []string{"media_player__play_media", "play_media", "media_player__search_media"} {
			srv.AddTool(tool, tool, schema, false, func(map[string]any) (string, bool) { return "done", false })
		}
		servers = append(servers, config.MCPServer{Name: name, Transport: config.TransportHTTP, URL: srv.Endpoint()})
	}
	host := mcp.New(mcp.Options{Servers: servers, IntentServer: haServer, CallTimeout: 5 * time.Second})
	ctx := context.Background()
	if err := host.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(host.Close)
	players := true
	reg := tools.NewRegistry(host)
	reg.Hide(hiddenPlayTool(func() bool { return players }))
	listed := func() []string {
		var out []string
		for _, s := range reg.Specs(false) {
			out = append(out, s.Server+"__"+s.Name)
		}
		slices.Sort(out)
		return out
	}
	want := []string{"ha__media_player__search_media", "other__media_player__play_media", "other__media_player__search_media", "other__play_media"}
	if got := listed(); !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
	for _, name := range []string{"ha__media_player__play_media", "ha__play_media"} {
		if _, _, err := reg.Execute(ctx, tools.Invocation{Name: name, Args: []byte(`{}`)}); !errors.Is(err, tools.ErrUnknownTool) {
			t.Errorf("%s: %v, want an unknown tool", name, err)
		}
	}
	players = false
	if got := listed(); !slices.Contains(got, "ha__media_player__play_media") || !slices.Contains(got, "ha__play_media") {
		t.Errorf("without players: %v", got)
	}
}
