package music_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/music-players.md, decision 50: "hier" is the device the user
// speaks to, not the room.

// livingRoom is the living room of live (2026-11-29): the Onkyo and three
// Music Assistant players of Echos, one of them named like the room; the
// bathroom's Show plays.
func livingRoom() []music.Player {
	echo := func(entity, name, model string) music.Player {
		return music.Player{Entity: entity, Name: name, Names: []string{strings.ToLower(name)}, Area: "wohnzimmer",
			AreaName: "Wohnzimmer", Device: "ma-" + entity, Manufacturer: "TECHO5", DeviceName: name, Model: model}
	}
	return []music.Player{
		{Entity: "media_player.onkyo", Name: "Onkyo", Names: []string{"onkyo"}, Area: "wohnzimmer", AreaName: "Wohnzimmer",
			Device: "ma-onkyo", Manufacturer: "AirPlay", DeviceName: "Onkyo", Model: "AV Receiver"},
		echo("media_player.wohnzimmer", "wohnzimmer", "Echo Dot 2 (biscuit)"),
		echo("media_player.dot_2", "Dot 2", "Echo Dot 3 (donut)"),
		echo("media_player.show_four", "Show Four", "Echo Show 5 2nd gen (cronos)"),
		{Entity: "media_player.show_bad", Name: "Show Bad", Names: []string{"show bad"}, Area: "bad", AreaName: "Bad",
			Device: "ma-show-bad", Manufacturer: "TECHO5", DeviceName: "Show Bad", Model: "Echo Show 5 1st gen (checkers)"},
	}
}

// turnDevices are the devices turns come from, by id.
var turnDevices = map[string]music.Device{
	"sat-dot-2":   {Name: "Dot 2", Manufacturer: "TECHO5", Model: "Echo Dot 3 (donut)"},
	"sat-jarvis":  {Name: "wohnzimmer", Manufacturer: "TECHO5", Model: "Echo Dot 2 (biscuit)"},
	"sat-other":   {Name: "Dot 2", Manufacturer: "TECHO5", Model: "Echo Dot 2 (biscuit)"},
	"phone":       {Name: "Pixel", Manufacturer: "Google", Model: "Pixel 9"},
	"sat-unnamed": {Manufacturer: "TECHO5", Model: "Echo Dot 3 (donut)"},
}

func hereTool(ha *fakeHA, players []music.Player, logs *bytes.Buffer) tools.InternalTool {
	o := options(ha, players, logs)
	o.Device = func(id string) (music.Device, bool) {
		d, ok := turnDevices[id]
		return d, ok
	}
	return music.Tool(o)
}

// here calls music_move without to, from the device in the area.
func here(t *testing.T, tl tools.InternalTool, device, area string) string {
	t.Helper()
	out, err := tl.Run(context.Background(), tools.Invocation{Name: tl.Name, Args: json.RawMessage(`{}`), Area: area, DeviceID: device})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// MU-50 "Hier" is the player of the device the user speaks to, not the room
func TestMU50_HereIsThePlayerOfTheDeviceTheUserSpeaksTo(t *testing.T) {
	var logs bytes.Buffer
	ha := &fakeHA{states: map[string]string{"media_player.show_bad": "playing"}}
	out := here(t, hereTool(ha, livingRoom(), &logs), "sat-dot-2", "wohnzimmer")
	if len(ha.moves) != 1 || ha.moves[0] != "media_player.show_bad -> media_player.dot_2" {
		t.Fatalf("moves %v, answer %q", ha.moves, out)
	}
	if !strings.Contains(out, "auf Dot 2 (Wohnzimmer) weiter") {
		t.Errorf("answer %q", out)
	}
	// The satellite whose integration named it like the room (a user renamed it): its own player, by its name.
	ha = &fakeHA{states: map[string]string{"media_player.show_bad": "playing"}}
	here(t, hereTool(ha, livingRoom(), &logs), "sat-jarvis", "wohnzimmer")
	if len(ha.moves) != 1 || ha.moves[0] != "media_player.show_bad -> media_player.wohnzimmer" {
		t.Errorf("by its device's name: %v", ha.moves)
	}
	// A Music Assistant player on the satellite's own device wins over one matched by its name.
	players := livingRoom()
	players[3].Device = "sat-dot-2" // Show Four sits on the satellite's device
	ha = &fakeHA{states: map[string]string{"media_player.show_bad": "playing"}}
	here(t, hereTool(ha, players, &logs), "sat-dot-2", "wohnzimmer")
	if len(ha.moves) != 1 || ha.moves[0] != "media_player.show_bad -> media_player.show_four" {
		t.Errorf("on the same device: %v", ha.moves)
	}
	// A room named by the user is still the room, and a player named like it wins as before (decision 49).
	ha = &fakeHA{states: map[string]string{"media_player.show_bad": "playing"}}
	if _, err := call(t, hereTool(ha, livingRoom(), &logs), "wohnzimmer", "Wohnzimmer", ""); err != nil ||
		len(ha.moves) != 1 || ha.moves[0] != "media_player.show_bad -> media_player.wohnzimmer" {
		t.Errorf("a room by its name: %v %v", err, ha.moves)
	}
}

// MU-51 Without a player of its own, nothing moves and the tool names the room's players
func TestMU51_WithoutAPlayerOfItsOwnNothingMoves(t *testing.T) {
	for _, c := range []struct{ name, device, area string }{
		{"a phone", "phone", "wohnzimmer"},
		{"no device", "", "wohnzimmer"},
		{"a device the registry lacks", "gone", "wohnzimmer"},
		{"a device without a name", "sat-unnamed", "wohnzimmer"},
		{"another model of the same name", "sat-other", "wohnzimmer"},
	} {
		var logs bytes.Buffer
		ha := &fakeHA{states: map[string]string{"media_player.show_bad": "playing"}}
		out := here(t, hereTool(ha, livingRoom(), &logs), c.device, c.area)
		if len(ha.moves) != 0 || len(ha.read) != 1 { // read: which of the area's players are there (decision 78)
			t.Errorf("%s: moves %v, reads %v", c.name, ha.moves, ha.read)
		}
		if !strings.Contains(out, "keinen eigenen Music-Assistant-Player") || !strings.Contains(out, "Onkyo (Wohnzimmer)") ||
			strings.Contains(out, "Show Bad") {
			t.Errorf("%s: answer %q", c.name, out)
		}
	}
	// No area: every player is named.
	var logs bytes.Buffer
	ha := &fakeHA{states: map[string]string{"media_player.show_bad": "playing"}}
	if out := here(t, hereTool(ha, livingRoom(), &logs), "phone", ""); !strings.Contains(out, "Show Bad (Bad)") {
		t.Errorf("no area: %q", out)
	}
	// Two players match: none is taken, the log names the device and both.
	players := append(livingRoom(), music.Player{Entity: "media_player.dot_2_kopie", Name: "Dot 2 Kopie",
		Area: "kueche", AreaName: "Küche", Device: "ma-copy", Manufacturer: "TECHO5", DeviceName: "Dot 2", Model: "Echo Dot 3 (donut)"})
	logs.Reset()
	ha = &fakeHA{states: map[string]string{"media_player.show_bad": "playing"}}
	out := here(t, hereTool(ha, players, &logs), "sat-dot-2", "wohnzimmer")
	if len(ha.moves) != 0 || !strings.Contains(out, "keinen eigenen") {
		t.Errorf("two match: %v %q", ha.moves, out)
	}
	if l := logs.String(); !strings.Contains(l, "several Music Assistant players match") || !strings.Contains(l, "sat-dot-2") ||
		!strings.Contains(l, "Dot 2 (Wohnzimmer)") || !strings.Contains(l, "Dot 2 Kopie (Küche)") {
		t.Errorf("log %s", l)
	}
}

// MU-52 The tool tells the model to leave to out for "hier"
func TestMU52_TheToolTellsTheModelToLeaveToOutForHere(t *testing.T) {
	var logs bytes.Buffer
	tl := hereTool(&fakeHA{}, livingRoom(), &logs)
	if !strings.Contains(tl.Description, "„auf diesem Gerät“ sind das Gerät, mit dem der Nutzer spricht, nicht der Raum: dafür lass to weg") ||
		!strings.Contains(tl.Description, "Einen Raum nennt der Nutzer mit seinem Namen") {
		t.Errorf("description %s", tl.Description)
	}
	var schema struct {
		Required []string `json:"required"`
	}
	if err := json.Unmarshal([]byte(tl.Schema), &schema); err != nil || len(schema.Required) != 0 {
		t.Errorf("required %v %v", schema.Required, err)
	}
}
