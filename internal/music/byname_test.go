package music_test

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/music-players.md, part 10: by name, in one call.

func run(t *testing.T, tl tools.InternalTool, device, area string, args map[string]string) (string, error) {
	t.Helper()
	raw, _ := json.Marshal(args)
	return tl.Run(context.Background(), tools.Invocation{Name: tl.Name, Args: raw, Area: area, DeviceID: device})
}

// MU-75 "Spiel SWR3" here is one call by name on the device's own player
func TestMU75_PlayHereIsOneCallByName(t *testing.T) {
	players, ha := liveHouse()
	var logs bytes.Buffer
	if _, err := run(t, playTool(ha, players, &logs), "sat-dot-2", "wohnzimmer", map[string]string{"media": "SWR3", "media_type": "radio"}); err != nil ||
		!slices.Equal(ha.plays, []string{"media_player.dot_2 <- SWR3 radio"}) {
		t.Fatalf("%v %v", err, ha.plays)
	}
	players, ha = liveHouse()
	if _, err := run(t, playTool(ha, players, &logs), "sat-dot-2", "wohnzimmer",
		map[string]string{"media": "Bohemian Rhapsody", "media_type": "track", "artist": "Queen", "album": "A Night at the Opera"}); err != nil ||
		!slices.Equal(ha.plays, []string{"media_player.dot_2 <- Bohemian Rhapsody track Queen A Night at the Opera"}) {
		t.Errorf("artist and album: %v %v", err, ha.plays)
	}
	// (Which keys go to Music Assistant: cmd/mira, TestMU75.)
}

// MU-77 "Plays" by the target's state at the subscription's first state
func TestMU77_PlaysByTheTargetsFirstState(t *testing.T) {
	// The Dot 2 stands idle with SWR3's id, as on live: the first later playing counts.
	players, ha := liveHouse()
	ha.contents["media_player.dot_2"] = "library://radio/1"
	var logs bytes.Buffer
	if out, err := run(t, playTool(ha, players, &logs), "sat-dot-2", "wohnzimmer", map[string]string{"media": "SWR3", "media_type": "radio"}); err != nil ||
		!strings.Contains(out, "Es läuft jetzt auf Dot 2 (Wohnzimmer)") {
		t.Errorf("idle with the same id: %q %v", out, err)
	}
	// A target that played already: the call's success, without waiting (no clock moves here).
	players, ha = liveHouse()
	ha.states["media_player.dot_2"] = "playing"
	ha.start = "never"
	logs.Reset()
	out, err := run(t, playTool(ha, players, &logs), "sat-dot-2", "wohnzimmer", map[string]string{"media": "Queen II"})
	if err != nil || !strings.Contains(out, "Es läuft jetzt auf Dot 2") || !strings.Contains(logs.String(), "waited_ms=0") {
		t.Errorf("played already: %q %v\n%s", out, err, logs.String())
	}
}

// MU-78 A name not found
func TestMU78_ANameNotFound(t *testing.T) {
	players, ha := liveHouse()
	ha.refuse = errorString("Could not resolve ['Xyzzy'] to playable media item")
	var logs bytes.Buffer
	_, err := run(t, playTool(ha, players, &logs), "sat-dot-2", "wohnzimmer", map[string]string{"media": "Xyzzy", "media_type": "track"})
	if err == nil || !strings.Contains(err.Error(), "Could not resolve ['Xyzzy'] to playable media item") {
		t.Fatalf("%v", err)
	}
	if l := logs.String(); !strings.Contains(l, `"music_play: Music Assistant did not play it" target=media_player.dot_2 media=Xyzzy media_type=track`) {
		t.Errorf("log %s", l)
	}
}

type errorString string

func (e errorString) Error() string { return string(e) }

// MU-79 The arguments
func TestMU79_TheArguments(t *testing.T) {
	var logs bytes.Buffer
	for _, args := range []string{`{}`, `{"media":"  "}`, `{"media_content_id":"x"}`, `[1]`, `{"media":"SWR3","media_type":"station"}`} {
		ha := &fakeHA{}
		_, err := playTool(ha, livingRoom(), &logs).Run(context.Background(), tools.Invocation{Name: music.ToolPlay, Args: json.RawMessage(args)})
		if err == nil || !strings.Contains(err.Error(), "music_play") || len(ha.events) != 0 {
			t.Errorf("%s: %v %v", args, err, ha.events)
		}
		if strings.Contains(args, "station") && !strings.Contains(err.Error(), `"station"`) {
			t.Errorf("the type is not named: %v", err)
		}
	}
	// music_queue and music_more take the item the same way.
	ha := &fakeHA{states: map[string]string{"media_player.show_five": "playing"}}
	if _, err := run(t, music.QueueTool(options(ha, house(), &logs)), "", "", map[string]string{"media": "Thriller", "media_type": "album", "when": "next"}); err != nil ||
		!slices.Equal(ha.queued, []string{"media_player.show_five <- Thriller album next"}) {
		t.Errorf("queue: %v %v", err, ha.queued)
	}
	if _, err := run(t, music.QueueTool(options(ha, house(), &logs)), "", "", map[string]string{"media_content_id": "x"}); err == nil {
		t.Error("queue without media")
	}
	ha = &fakeHA{states: map[string]string{"media_player.show_five": "playing"}, contents: map[string]string{"media_player.show_five": "library://track/1"}}
	if _, err := run(t, music.MoreTool(options(ha, house(), &logs)), "", "", map[string]string{"media": "Queen", "media_type": "artist"}); err != nil ||
		!slices.Equal(ha.more, []string{"media_player.show_five <- Queen"}) {
		t.Errorf("more: %v %v", err, ha.more)
	}
	if _, err := run(t, music.MoreTool(options(ha, house(), &logs)), "", "", map[string]string{"media_type": "song"}); err == nil {
		t.Error("more with a type that is none")
	}
}

// MU-80 The model is told
func TestMU80_TheModelIsTold(t *testing.T) {
	var logs bytes.Buffer
	for _, c := range []struct {
		lang   i18n.Lang
		byName string
	}{{i18n.DE, "vorher wird nichts gesucht"}, {i18n.EN, "nothing is searched first"}} {
		o := options(&fakeHA{}, livingRoom(), &logs)
		o.Lang = c.lang
		for _, tl := range []tools.InternalTool{music.PlayTool(o), music.QueueTool(o), music.MoreTool(o)} {
			if !strings.Contains(tl.Description, c.byName) || strings.Contains(tl.Description+tl.Schema, "search_media") ||
				strings.Contains(tl.Description+tl.Schema, "play_media") || strings.Contains(tl.Schema, "media_content_id") {
				t.Errorf("%s %s: %s\n%s", c.lang, tl.Name, tl.Description, tl.Schema)
			}
		}
		if s := music.Section(c.lang, livingRoom()); strings.Contains(s, "search_media") || strings.Contains(s, "play_media") {
			t.Errorf("%s: section %q", c.lang, s)
		}
	}
}
