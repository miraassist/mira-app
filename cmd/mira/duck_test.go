package main

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/mcp"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/testsupport/fakemcp"
	"github.com/miraassist/mira-app/internal/tools"
)

// MU-58 Home Assistant's volume tools are hidden: the tool volume replaces
// them. With their names as Home Assistant's MCP server gives them (the
// domain before the intent) and without; muting and other servers stay.
func TestMU58_HomeAssistantsVolumeToolsAreHidden(t *testing.T) {
	const schema = `{"type":"object","properties":{"name":{"type":"string"}}}`
	var servers []config.MCPServer
	for _, name := range []string{"ha", "other"} {
		srv := fakemcp.New(name)
		t.Cleanup(srv.Close)
		for _, tool := range []string{"HassSetVolume", "media_player__HassSetVolume", "media_player__HassSetVolumeRelative",
			"media_player__HassMediaPlayerMute"} {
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
	reg := tools.NewRegistry(host)
	reg.Hide(hiddenVolumeTool)
	var listed []string
	for _, s := range reg.Specs(false) {
		listed = append(listed, s.Server+"__"+s.Name)
	}
	slices.Sort(listed)
	want := []string{"ha__media_player__HassMediaPlayerMute", "other__HassSetVolume", "other__media_player__HassMediaPlayerMute",
		"other__media_player__HassSetVolume", "other__media_player__HassSetVolumeRelative"}
	if !slices.Equal(listed, want) {
		t.Errorf("listed %v, want %v", listed, want)
	}
	for _, name := range []string{"ha__HassSetVolume", "ha__media_player__HassSetVolume", "ha__media_player__HassSetVolumeRelative"} {
		if _, _, err := reg.Execute(ctx, tools.Invocation{Name: name, Args: []byte(`{}`)}); !errors.Is(err, tools.ErrUnknownTool) {
			t.Errorf("%s: %v, want an unknown tool", name, err)
		}
	}
	if _, isErr, err := reg.Execute(ctx, tools.Invocation{Name: "ha__media_player__HassMediaPlayerMute", Args: []byte(`{}`)}); err != nil || isErr {
		t.Errorf("mute: %v %v", isErr, err)
	}
}

// MU-41 … not those that lower themselves: the manufacturer is the one the
// device registry gives the player's device, read through the house
// structure.
func TestMU41_TheManufacturerComesFromTheDeviceRegistry(t *testing.T) {
	snap := structure.Build(structure.Registry{
		Areas:   []haws.Area{{AreaID: "wohnzimmer", Name: "Wohnzimmer"}},
		Devices: []haws.Device{{ID: "dev-dot", Manufacturer: "TECHO5"}, {ID: "dev-onkyo", Manufacturer: "Unknown manufacturer"}},
		Entities: []haws.Entity{
			{EntityID: "media_player.dot_2", Platform: "music_assistant", DeviceID: "dev-dot", AreaID: "wohnzimmer"},
			{EntityID: "media_player.onkyo", Platform: "music_assistant", DeviceID: "dev-onkyo", AreaID: "wohnzimmer"},
			{EntityID: "media_player.cast", Platform: "music_assistant", AreaID: "wohnzimmer"},
		},
		Exposed: map[string]bool{"media_player.dot_2": true, "media_player.onkyo": true, "media_player.cast": true},
	})
	got := map[string]string{}
	for _, p := range musicPlayers(snap) {
		got[p.Entity] = p.Manufacturer
	}
	want := map[string]string{"media_player.dot_2": "TECHO5", "media_player.onkyo": "Unknown manufacturer", "media_player.cast": ""}
	if !maps.Equal(got, want) {
		t.Errorf("manufacturers %v, want %v", got, want)
	}
}

// MU-50 … the player of the device the user speaks to: the names compared are
// the ones the integrations gave the devices, not the user's.
func TestMU50_TheDeviceNamesComeFromTheDeviceRegistry(t *testing.T) {
	snap := structure.Build(structure.Registry{
		Areas: []haws.Area{{AreaID: "wohnzimmer", Name: "Wohnzimmer"}},
		Devices: []haws.Device{
			{ID: "sat", Name: "wohnzimmer", NameByUser: "Jarvis", Manufacturer: "TECHO5", Model: "Echo Dot 2 (biscuit)"},
			{ID: "ma", Name: "wohnzimmer", Manufacturer: "TECHO5", Model: "Echo Dot 2 (biscuit)"},
		},
		Entities: []haws.Entity{{EntityID: "media_player.wohnzimmer", Platform: "music_assistant", DeviceID: "ma", AreaID: "wohnzimmer"}},
		Exposed:  map[string]bool{"media_player.wohnzimmer": true},
	})
	players := musicPlayers(snap)
	if len(players) != 1 || players[0].DeviceName != "wohnzimmer" || players[0].Model != "Echo Dot 2 (biscuit)" {
		t.Fatalf("players %+v", players)
	}
	if d, ok := musicDevice(snap, "sat"); !ok || d != (music.Device{Name: "wohnzimmer", Manufacturer: "TECHO5", Model: "Echo Dot 2 (biscuit)"}) {
		t.Errorf("device %+v %v", d, ok)
	}
	if _, ok := musicDevice(snap, "gone"); ok {
		t.Error("an unknown device was found")
	}
}

// MU-99 … the satellite's speaker is the media player on the turn's device,
// also when it is not exposed; it then goes by its device's name.
func TestMU99_TheSpeakerAndItsNameComeFromTheTurnsDevice(t *testing.T) {
	snap := structure.Build(structure.Registry{
		Devices: []haws.Device{{ID: "sat", Name: "show", NameByUser: "Show"}, {ID: "phone", Name: "Phone"}},
		Entities: []haws.Entity{
			{EntityID: "assist_satellite.show", DeviceID: "sat"},
			{EntityID: "media_player.show_speaker", DeviceID: "sat"},
		},
		Exposed: map[string]bool{},
	})
	if got := snap.DeviceEntity("sat", "media_player"); got != "media_player.show_speaker" {
		t.Errorf("speaker %q", got)
	}
	if got := snap.DeviceEntity("phone", "media_player"); got != "" {
		t.Errorf("speaker of a phone %q", got)
	}
	if got := playerLabel(snap, "media_player.show_speaker"); got != "Show" {
		t.Errorf("label %q", got)
	}
}
