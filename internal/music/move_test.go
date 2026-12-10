package music_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	iclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/music-players.md, decisions 56 to 58: the room the user speaks
// in is the device, a target not there is none, "moved" only when it plays.

// moveFrom calls music_move with to from the device in the area.
func moveFrom(t *testing.T, tl tools.InternalTool, device, area, to string) (string, error) {
	t.Helper()
	args, _ := json.Marshal(map[string]string{"to": to})
	return tl.Run(context.Background(), tools.Invocation{Name: tl.Name, Args: args, Area: area, DeviceID: device})
}

// bedroomPlays is the house of live with the bedroom's player playing the
// radio, as on 2026-12-10.
func bedroomPlays() ([]music.Player, *fakeHA) {
	players := append(livingRoom(),
		music.Player{Entity: "media_player.schlafzimmer", Name: "Schlafzimmer", Names: []string{"schlafzimmer"},
			Area: "schlafzimmer", AreaName: "Schlafzimmer", Device: "ma-schlafzimmer", Manufacturer: "WiiM", Model: "A30"},
		music.Player{Entity: "media_player.show_five", Name: "Show Five", Names: []string{"show five"},
			Area: "kueche", AreaName: "Küche", Device: "ma-show-five", Manufacturer: "TECHO5", Model: "Echo Show 5 1st gen (checkers)"})
	return players, &fakeHA{states: map[string]string{"media_player.schlafzimmer": "playing"},
		contents: map[string]string{"media_player.schlafzimmer": "library://radio/1"}}
}

// MU-59 The room the user speaks in is the device's own player
func TestMU59_TheRoomTheUserSpeaksInIsTheDevicesOwnPlayer(t *testing.T) {
	players, ha := bedroomPlays()
	var logs bytes.Buffer
	tl := hereTool(ha, players, &logs)
	// "Wohnzimmer": the area's name and the other Echo's name.
	if _, err := moveFrom(t, tl, "sat-dot-2", "wohnzimmer", "Wohnzimmer"); err != nil ||
		len(ha.moves) != 1 || ha.moves[0] != "media_player.schlafzimmer -> media_player.dot_2" {
		t.Fatalf("%v %v", err, ha.moves)
	}
	if l := logs.String(); !strings.Contains(l, `msg="music moved" from=media_player.schlafzimmer to=media_player.dot_2 to_given=Wohnzimmer found_by="the room the user speaks in"`) {
		t.Errorf("log %s", l)
	}
	for _, c := range []struct{ to, want string }{
		{"Onkyo", "media_player.onkyo"},         // a player with a name of its own in the same room
		{"Küche", "media_player.show_five"},     // a room the user does not speak in
		{"Show Five", "media_player.show_five"}, // a player of another room
	} {
		players, ha := bedroomPlays()
		if _, err := moveFrom(t, hereTool(ha, players, &logs), "sat-dot-2", "wohnzimmer", c.to); err != nil ||
			len(ha.moves) != 1 || ha.moves[0] != "media_player.schlafzimmer -> "+c.want {
			t.Errorf("%s: %v %v", c.to, err, ha.moves)
		}
	}
	// From a device without a player of its own: a name wins over an area, as before.
	players, ha = bedroomPlays()
	if _, err := moveFrom(t, hereTool(ha, players, &logs), "phone", "wohnzimmer", "Wohnzimmer"); err != nil ||
		len(ha.moves) != 1 || ha.moves[0] != "media_player.schlafzimmer -> media_player.wohnzimmer" {
		t.Errorf("without a player of its own: %v %v", err, ha.moves)
	}
}

// MU-60 A target that is not there is none
func TestMU60_ATargetThatIsNotThereIsNone(t *testing.T) {
	players, ha := bedroomPlays()
	ha.states["media_player.show_five"] = "unavailable"
	ha.states["media_player.wohnzimmer"] = "unavailable"
	var logs bytes.Buffer
	tl := hereTool(ha, players, &logs)
	out, err := moveFrom(t, tl, "phone", "wohnzimmer", "Show Five")
	if err != nil || len(ha.moves) != 0 || slices.Contains(ha.events, "transfer") {
		t.Fatalf("%v %v %v", err, ha.moves, ha.events)
	}
	if !strings.Contains(out, "Show Five (Küche) ist gerade nicht erreichbar") || !strings.Contains(out, "Dot 2 (Wohnzimmer)") ||
		strings.Contains(out, "wohnzimmer (Wohnzimmer)") {
		t.Errorf("answer %q", out)
	}
	if l := logs.String(); !strings.Contains(l, "the target cannot be reached") || !strings.Contains(l, "target=media_player.show_five state=unavailable") {
		t.Errorf("log %s", l)
	}
	// The player named like the room is unavailable: as on live, nothing goes to it.
	out, _ = moveFrom(t, tl, "phone", "wohnzimmer", "Wohnzimmer")
	if len(ha.moves) != 0 || !strings.Contains(out, "wohnzimmer (Wohnzimmer) ist gerade nicht erreichbar") {
		t.Errorf("named like the room: %q %v", out, ha.moves)
	}
	// In an area, the player not there is left out before the players are counted.
	// (livingRoom has Show Bad in the bathroom already.)
	bath := append(players, music.Player{Entity: "media_player.echo_bad", Name: "Echo Bad", Names: []string{"echo bad"}, Area: "bad", AreaName: "Bad"})
	_, ha = bedroomPlays()
	ha.states["media_player.echo_bad"] = "unavailable"
	if _, err := moveFrom(t, hereTool(ha, bath, &logs), "phone", "wohnzimmer", "Bad"); err != nil ||
		len(ha.moves) != 1 || ha.moves[0] != "media_player.schlafzimmer -> media_player.show_bad" {
		t.Errorf("the area: %v %v", err, ha.moves)
	}
	// An area with none there says so.
	_, ha = bedroomPlays()
	ha.states["media_player.echo_bad"] = "unavailable"
	ha.missing = map[string]bool{"media_player.show_bad": true} // Home Assistant does not report it
	if out, _ := moveFrom(t, hereTool(ha, bath, &logs), "phone", "wohnzimmer", "Bad"); len(ha.moves) != 0 ||
		!strings.Contains(out, "Im Raum Bad ist gerade kein Music-Assistant-Player erreichbar") {
		t.Errorf("none there: %q %v", out, ha.moves)
	}
	// "Hier" with the device's own player not there.
	players, ha = bedroomPlays()
	ha.states["media_player.dot_2"] = "unavailable"
	if out := here(t, hereTool(ha, players, &logs), "sat-dot-2", "wohnzimmer"); len(ha.moves) != 0 ||
		!strings.Contains(out, "Dot 2 (Wohnzimmer) ist gerade nicht erreichbar") {
		t.Errorf("here: %q %v", out, ha.moves)
	}
}

// MU-61 The tool tells the model that the room the user speaks in is the device
func TestMU61_TheToolTellsTheModelThatTheRoomTheUserSpeaksInIsTheDevice(t *testing.T) {
	var logs bytes.Buffer
	for _, c := range []struct {
		tl   tools.InternalTool
		want string
	}{
		{hereTool(&fakeHA{}, livingRoom(), &logs), "Der Raum, in dem der Nutzer gerade spricht, steht ebenfalls für dieses Gerät."},
		{music.Tool(func() music.Options { o := options(&fakeHA{}, livingRoom(), &logs); o.Lang = "en"; return o }()),
			"The room the user speaks in stands for that device as well."},
	} {
		var schema struct {
			Properties map[string]struct {
				Description string `json:"description"`
			} `json:"properties"`
		}
		if err := json.Unmarshal([]byte(c.tl.Schema), &schema); err != nil || !strings.Contains(schema.Properties["to"].Description, c.want) {
			t.Errorf("to: %q %v", schema.Properties["to"].Description, err)
		}
	}
}

// MU-62 "Moved" only when the target plays
func TestMU62_MovedOnlyWhenTheTargetPlays(t *testing.T) {
	players, ha := bedroomPlays()
	var logs bytes.Buffer
	out, err := moveFrom(t, hereTool(ha, players, &logs), "phone", "kueche", "Küche")
	if err != nil || !strings.Contains(out, "läuft jetzt auf Show Five (Küche) weiter") {
		t.Fatalf("%q %v", out, err)
	}
	// The subscription before the call, closed when the tool answers.
	if want := []string{"watch media_player.show_five", "transfer", "stop media_player.show_five"}; !slices.Equal(ha.events, want) {
		t.Errorf("events %v, want %v", ha.events, want)
	}
	// The first state (the one the player had) does not count, nor playing with other media.
	for _, c := range []struct{ name, start string }{{"already playing the same", "never"}, {"other media", "other"}} {
		players, ha := bedroomPlays()
		if c.start == "never" {
			ha.states["media_player.show_five"] = "playing"
			ha.contents["media_player.show_five"] = "library://radio/1"
		}
		ha.start = c.start
		o := options(ha, players, &logs)
		clk := iclock.NewFake(testNow)
		o.Clock = clk
		var out string
		args, _ := json.Marshal(map[string]string{"to": "Küche", "from": "Schlafzimmer"})
		clk.Drive(func() {
			out, err = music.Tool(o).Run(context.Background(), tools.Invocation{Name: music.ToolMove, Args: args, Area: "kueche"})
		})
		if err != nil || !strings.Contains(out, "aber dort läuft sie nicht an") {
			t.Errorf("%s: %q %v", c.name, out, err)
		}
	}
}

// MU-63 The target does not start
func TestMU63_TheTargetDoesNotStart(t *testing.T) {
	players, ha := bedroomPlays()
	ha.start = "never"
	var logs bytes.Buffer
	o := options(ha, players, &logs)
	clk := iclock.NewFake(testNow)
	o.Clock = clk
	var out string
	var err error
	clk.Drive(func() { out, err = moveFrom(t, music.Tool(o), "phone", "kueche", "Küche") })
	if err != nil || !strings.Contains(out, "Ich habe die Musik an Show Five (Küche) übergeben, aber dort läuft sie nicht an") {
		t.Fatalf("%q %v", out, err)
	}
	if l := logs.String(); !strings.Contains(l, `msg="music_move: the target did not start playing" from=media_player.schlafzimmer to=media_player.show_five`) ||
		!strings.Contains(l, "state=idle waited_ms=10000") {
		t.Errorf("log %s", l)
	}
	if ha.events[len(ha.events)-1] != "stop media_player.show_five" {
		t.Errorf("events %v", ha.events)
	}
	// It turns unavailable first: at once, without the bound.
	players, ha = bedroomPlays()
	ha.start = "unavailable"
	logs.Reset()
	out, err = moveFrom(t, hereTool(ha, players, &logs), "phone", "kueche", "Küche")
	if err != nil || !strings.Contains(out, "aber dort läuft sie nicht an") || !strings.Contains(logs.String(), "state=unavailable waited_ms=0") {
		t.Errorf("unavailable: %q %v\n%s", out, err, logs.String())
	}
	// The turn is cancelled while the tool waits.
	players, ha = bedroomPlays()
	ha.start = "never"
	logs.Reset()
	o = options(ha, players, &logs)
	clk = iclock.NewFake(testNow)
	o.Clock = clk
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		args, _ := json.Marshal(map[string]string{"to": "Küche"})
		_, err := music.Tool(o).Run(ctx, tools.Invocation{Name: music.ToolMove, Args: args, Area: "kueche"})
		done <- err
	}()
	<-clk.AwaitWaiters(1)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
	if !strings.Contains(logs.String(), "the wait for the target to play was cut") || ha.events[len(ha.events)-1] != "stop media_player.show_five" {
		t.Errorf("cancelled: %v\n%s", ha.events, logs.String())
	}
	// A subscription that cannot be opened: the tool's error, nothing is called.
	players, ha = bedroomPlays()
	ha.watchErr = errors.New("not connected")
	logs.Reset()
	if _, err := moveFrom(t, hereTool(ha, players, &logs), "phone", "kueche", "Küche"); err == nil ||
		!strings.Contains(err.Error(), "not connected") || slices.Contains(ha.events, "transfer") ||
		!strings.Contains(logs.String(), "could not watch the target") {
		t.Errorf("watch: %v %v\n%s", err, ha.events, logs.String())
	}
}
