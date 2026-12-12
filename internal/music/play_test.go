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
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/music-players.md, part 9: music_play plays on the right player.

const swr3 = "library://radio/1"

// playTool is music_play in the house of live, from the devices of the turns.
func playTool(ha *fakeHA, players []music.Player, logs *bytes.Buffer) tools.InternalTool {
	o := options(ha, players, logs)
	o.Device = func(id string) (music.Device, bool) {
		d, ok := turnDevices[id]
		return d, ok
	}
	return music.PlayTool(o)
}

// playFrom calls music_play from the device in the area; player "" leaves it out.
func playFrom(t *testing.T, tl tools.InternalTool, device, area, id, player string) (string, error) {
	t.Helper()
	args := map[string]string{"media_content_id": id, "media_content_type": "music"}
	if player != "" {
		args["player"] = player
	}
	raw, _ := json.Marshal(args)
	return tl.Run(context.Background(), tools.Invocation{Name: tl.Name, Args: raw, Area: area, DeviceID: device})
}

// liveHouse is the house of live on 2026-12-12: the living room's player
// named like the room unavailable.
func liveHouse() ([]music.Player, *fakeHA) {
	players, ha := bedroomPlays()
	ha.states = map[string]string{"media_player.wohnzimmer": "unavailable"}
	return players, ha
}

// MU-64 music_play is offered only with Music Assistant players (the hiding
// of Home Assistant's play_media: cmd/mira, TestMU64).
func TestMU64_MusicPlayIsThereOnlyWithMusicAssistantPlayers(t *testing.T) {
	var logs bytes.Buffer
	if tl := playTool(&fakeHA{}, livingRoom(), &logs); tl.Name != "music_play" || !tl.Enabled() || tl.ReadOnly {
		t.Errorf("with players: %+v", tl)
	}
	if playTool(&fakeHA{}, nil, &logs).Enabled() {
		t.Error("offered without a Music Assistant player")
	}
}

// MU-65 "Spiel SWR3" here plays on the device's own player
func TestMU65_PlayHereOnTheDevicesOwnPlayer(t *testing.T) {
	for _, c := range []struct{ player, want string }{
		{"", "media_player.dot_2"},
		{"Wohnzimmer", "media_player.dot_2"}, // the room the user speaks in, also the dead Echo's name
		{"Onkyo", "media_player.onkyo"},
		{"Küche", "media_player.show_five"},
	} {
		players, ha := liveHouse()
		var logs bytes.Buffer
		out, err := playFrom(t, playTool(ha, players, &logs), "sat-dot-2", "wohnzimmer", swr3, c.player)
		if err != nil || len(ha.plays) != 1 || ha.plays[0] != c.want+" <- "+swr3+" music" {
			t.Errorf("player %q: %v %v %q", c.player, err, ha.plays, out)
		}
	}
	var logs bytes.Buffer
	players, ha := liveHouse()
	if _, err := playFrom(t, playTool(ha, players, &logs), "sat-dot-2", "wohnzimmer", swr3, "Wohnzimmer"); err != nil {
		t.Fatal(err)
	}
	if l := logs.String(); !strings.Contains(l, `msg="music played" target=media_player.dot_2 player_given=Wohnzimmer found_by="the room the user speaks in" media=library://radio/1`) {
		t.Errorf("log %s", l)
	}
}

// MU-66 A player not there is no target
func TestMU66_APlayerNotThereIsNoTarget(t *testing.T) {
	players, ha := liveHouse()
	ha.states["media_player.show_five"] = "unavailable"
	var logs bytes.Buffer
	tl := playTool(ha, players, &logs)
	out, err := playFrom(t, tl, "phone", "wohnzimmer", swr3, "Show Five")
	if err != nil || len(ha.plays) != 0 || slices.Contains(ha.events, "play") {
		t.Fatalf("%v %v %v", err, ha.plays, ha.events)
	}
	if !strings.Contains(out, "nichts gestartet. Show Five (Küche) ist gerade nicht erreichbar") || !strings.Contains(out, "Dot 2 (Wohnzimmer)") ||
		strings.Contains(out, "wohnzimmer (Wohnzimmer)") {
		t.Errorf("answer %q", out)
	}
	if l := logs.String(); !strings.Contains(l, "music_play: the target cannot be reached") || !strings.Contains(l, "state=unavailable") {
		t.Errorf("log %s", l)
	}
	// As on live: from a device without a player of its own, the dead player named like the room is no target.
	if out, _ := playFrom(t, tl, "phone", "wohnzimmer", swr3, "Wohnzimmer"); len(ha.plays) != 0 ||
		!strings.Contains(out, "wohnzimmer (Wohnzimmer) ist gerade nicht erreichbar") {
		t.Errorf("named like the room: %q %v", out, ha.plays)
	}
}

// MU-67 "Plays" only when the target plays the new media
func TestMU67_PlaysOnlyWhenTheTargetPlaysTheNewMedia(t *testing.T) {
	players, ha := liveHouse()
	var logs bytes.Buffer
	out, err := playFrom(t, playTool(ha, players, &logs), "phone", "kueche", swr3, "Küche")
	if err != nil || !strings.Contains(out, "Es läuft jetzt auf Show Five (Küche)") {
		t.Fatalf("%q %v", out, err)
	}
	if want := []string{"watch media_player.show_five", "play", "stop media_player.show_five"}; !slices.Equal(ha.events, want) {
		t.Errorf("events %v, want %v", ha.events, want)
	}
	// An album: its first track, another id than the player had, counts.
	players, ha = liveHouse()
	if out, err := playFrom(t, playTool(ha, players, &logs), "phone", "kueche", "library://album/1751", "Küche"); err != nil ||
		!strings.Contains(out, "Es läuft jetzt") {
		t.Errorf("album: %q %v", out, err)
	}
	// Playing the media it played already (the first state) does not count, nor playing it on.
	players, ha = liveHouse()
	ha.states["media_player.show_five"] = "playing"
	ha.contents["media_player.show_five"] = "library://track/9"
	ha.start = "other"
	o := options(ha, players, &logs)
	clk := iclock.NewFake(testNow)
	o.Clock = clk
	clk.Drive(func() { out, err = playFrom(t, music.PlayTool(o), "phone", "kueche", "library://album/1751", "Küche") })
	if err != nil || !strings.Contains(out, "aber dort läuft nichts an") {
		t.Errorf("the old media: %q %v", out, err)
	}
}

// MU-68 The target does not start
func TestMU68_TheTargetDoesNotStart(t *testing.T) {
	players, ha := liveHouse()
	ha.start = "never"
	var logs bytes.Buffer
	o := options(ha, players, &logs)
	clk := iclock.NewFake(testNow)
	o.Clock = clk
	var out string
	var err error
	clk.Drive(func() { out, err = playFrom(t, music.PlayTool(o), "phone", "kueche", swr3, "Küche") })
	if err != nil || !strings.Contains(out, "Ich habe es auf Show Five (Küche) gestartet, aber dort läuft nichts an") {
		t.Fatalf("%q %v", out, err)
	}
	if l := logs.String(); !strings.Contains(l, `msg="music_play: the target did not start playing" target=media_player.show_five`) ||
		!strings.Contains(l, "media=library://radio/1 state=idle waited_ms=10000") {
		t.Errorf("log %s", l)
	}
	// It turns unavailable first: at once.
	players, ha = liveHouse()
	ha.start = "unavailable"
	logs.Reset()
	if out, err := playFrom(t, playTool(ha, players, &logs), "phone", "kueche", swr3, "Küche"); err != nil ||
		!strings.Contains(out, "läuft nichts an") || !strings.Contains(logs.String(), "state=unavailable waited_ms=0") {
		t.Errorf("unavailable: %q %v\n%s", out, err, logs.String())
	}
	// The turn is cancelled while the tool waits.
	players, ha = liveHouse()
	ha.start = "never"
	logs.Reset()
	o = options(ha, players, &logs)
	clk = iclock.NewFake(testNow)
	o.Clock = clk
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		raw, _ := json.Marshal(map[string]string{"media_content_id": swr3, "media_content_type": "music", "player": "Küche"})
		_, err := music.PlayTool(o).Run(ctx, tools.Invocation{Name: music.ToolPlay, Args: raw, Area: "kueche"})
		done <- err
	}()
	<-clk.AwaitWaiters(1)
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled: %v", err)
	}
	if !strings.Contains(logs.String(), "music_play: the wait for the target to play was cut") || ha.events[len(ha.events)-1] != "stop media_player.show_five" {
		t.Errorf("cancelled: %v\n%s", ha.events, logs.String())
	}
	// No subscription: the tool's error, nothing is played.
	players, ha = liveHouse()
	ha.watchErr = errors.New("not connected")
	logs.Reset()
	if _, err := playFrom(t, playTool(ha, players, &logs), "phone", "kueche", swr3, "Küche"); err == nil ||
		!strings.Contains(err.Error(), "not connected") || slices.Contains(ha.events, "play") || !strings.Contains(logs.String(), "could not watch the target") {
		t.Errorf("watch: %v %v\n%s", err, ha.events, logs.String())
	}
	// Home Assistant refuses the play.
	players, ha = liveHouse()
	ha.refuse = errors.New("bad media id")
	logs.Reset()
	if _, err := playFrom(t, playTool(ha, players, &logs), "phone", "kueche", swr3, "Küche"); err == nil ||
		!strings.Contains(err.Error(), "bad media id") || !strings.Contains(logs.String(), "music_play: Home Assistant refused the play") {
		t.Errorf("refused: %v\n%s", err, logs.String())
	}
}

// MU-69 The model is told
func TestMU69_TheModelIsTold(t *testing.T) {
	var logs bytes.Buffer
	for _, c := range []struct {
		lang                  i18n.Lang
		desc, player, section string
	}{
		{i18n.DE, "„Hier“ und der Raum, in dem der Nutzer gerade spricht, sind dieses Gerät: dafür lass player weg",
			"Weglassen für „hier“ und für den Raum, in dem der Nutzer gerade spricht",
			"media_player__search_media und music_play nur auf diesen Playern"},
		{i18n.EN, "\"Here\" and the room the user speaks in are that device: leave player out for them",
			"Leave it out for \"here\" and for the room the user speaks in",
			"media_player__search_media and music_play only on these players"},
	} {
		o := options(&fakeHA{}, livingRoom(), &logs)
		o.Lang = c.lang
		tl := music.PlayTool(o)
		var schema struct {
			Properties map[string]struct {
				Description string `json:"description"`
			} `json:"properties"`
			Required []string `json:"required"`
		}
		if err := json.Unmarshal([]byte(tl.Schema), &schema); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(tl.Description, c.desc) || !strings.Contains(schema.Properties["player"].Description, c.player) ||
			!slices.Equal(schema.Required, []string{"media_content_id", "media_content_type"}) {
			t.Errorf("%s: %q %q %v", c.lang, tl.Description, schema.Properties["player"].Description, schema.Required)
		}
		if s := music.Section(c.lang, livingRoom()); !strings.Contains(s, c.section) || strings.Contains(s, "play_media") {
			t.Errorf("%s: section %q", c.lang, s)
		}
	}
	for _, args := range []string{`{"media_content_type":"music"}`, `{"media_content_id":"x"}`, `[1]`} {
		_, err := playTool(&fakeHA{}, livingRoom(), &logs).Run(context.Background(), tools.Invocation{Name: music.ToolPlay, Args: json.RawMessage(args)})
		if err == nil || !strings.Contains(err.Error(), args) {
			t.Errorf("%s: %v", args, err)
		}
	}
}
