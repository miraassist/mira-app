package main

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/mcp"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/testsupport/fakemcp"
	"github.com/miraassist/mira-app/internal/tools"
)

// MU-64 and MU-76 music_play replaces Home Assistant's play_media and
// search_media while there are Music Assistant players: hidden with or
// without the domain before the name, a call of either is an unknown tool;
// without players both stay; other servers stay.
func TestMU64_HomeAssistantsPlayMediaIsHiddenWhileThereAreMusicAssistantPlayers(t *testing.T) {
	hiddenMediaTools(t)
}

// MU-76 Home Assistant's search and play are hidden while there are Music
// Assistant players.
func TestMU76_HomeAssistantsSearchAndPlayAreHidden(t *testing.T) {
	hiddenMediaTools(t)
}

func hiddenMediaTools(t *testing.T) {
	t.Helper()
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
	want := []string{"other__media_player__play_media", "other__media_player__search_media", "other__play_media"}
	if got := listed(); !slices.Equal(got, want) {
		t.Errorf("listed %v, want %v", got, want)
	}
	for _, name := range []string{"ha__media_player__play_media", "ha__play_media", "ha__media_player__search_media"} {
		if _, _, err := reg.Execute(ctx, tools.Invocation{Name: name, Args: []byte(`{}`)}); !errors.Is(err, tools.ErrUnknownTool) {
			t.Errorf("%s: %v, want an unknown tool", name, err)
		}
	}
	players = false
	if got := listed(); !slices.Contains(got, "ha__media_player__play_media") || !slices.Contains(got, "ha__play_media") ||
		!slices.Contains(got, "ha__media_player__search_media") {
		t.Errorf("without players: %v", got)
	}
}

// MU-75 The item goes to music_assistant.play_media by name: media_id, and
// media_type, artist and album only when given.
func TestMU75_TheItemGoesByName(t *testing.T) {
	got := musicItemData(music.Item{Media: "SWR3", Type: "radio"})
	if !maps.Equal(got, map[string]any{"media_id": "SWR3", "media_type": "radio"}) {
		t.Errorf("station: %v", got)
	}
	got = musicItemData(music.Item{Media: "Bohemian Rhapsody", Artist: "Queen", Album: "A Night at the Opera"})
	if !maps.Equal(got, map[string]any{"media_id": "Bohemian Rhapsody", "artist": "Queen", "album": "A Night at the Opera"}) {
		t.Errorf("track: %v", got)
	}
	if got := musicItemData(music.Item{Media: "Queen II"}); !maps.Equal(got, map[string]any{"media_id": "Queen II"}) {
		t.Errorf("no type: %v", got)
	}
}
