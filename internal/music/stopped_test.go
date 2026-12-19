package music_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	iclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/music-players.md, part 11: a stopped player as the source of
// music_move (decision 67), podcasts by type (decision 68).

const episode = "deezer--x://podcast_episode/980301982"

// MU-81 A stopped player is the source
func TestMU81_AStoppedPlayerIsTheSource(t *testing.T) {
	var logs bytes.Buffer
	// The kitchen's player stopped with a podcast episode; nothing plays or
	// is paused (every player not named is idle without an item).
	stopped := func() *fakeHA {
		return &fakeHA{states: map[string]string{}, contents: map[string]string{"media_player.show_five": episode}}
	}
	for _, from := range []string{"Küche", ""} {
		ha := stopped()
		// A driven clock: without auto_play the target stays idle and the
		// wait ends at its bound instead of hanging the test.
		o := options(ha, house(), &logs)
		clk := iclock.NewFake(testNow)
		o.Clock = clk
		var out string
		var err error
		clk.Drive(func() { out, err = call(t, music.Tool(o), "bad", "Bad", from) })
		if err != nil || !slices.Equal(ha.moves, []string{"media_player.show_five -> media_player.dot_2"}) ||
			!slices.Equal(ha.autoPlays, []bool{true}) {
			t.Fatalf("from %q: %q %v %v %v", from, out, err, ha.moves, ha.autoPlays)
		}
		// The target plays (the fake starts a stopped queue only with
		// auto_play, row I1/I2), and the answer says it was stopped.
		if !strings.Contains(out, "auf Show Five (Küche) angehalten war") || !strings.Contains(out, "auf Dot 2 (Bad unten) weiter") {
			t.Errorf("from %q: %q", from, out)
		}
	}
	if !strings.Contains(logs.String(), `msg="music moved" from=media_player.show_five to=media_player.dot_2`) ||
		!strings.Contains(logs.String(), "stopped=true") {
		t.Errorf("log %s", logs.String())
	}
	// A player idle without an item is no source.
	ha := &fakeHA{states: map[string]string{}}
	if out, _ := call(t, tool(t, ha, house(), &logs), "bad", "Bad", "Küche"); len(ha.moves) != 0 || !strings.Contains(out, "keiner hat angehaltene Musik") {
		t.Errorf("no item: %q %v", out, ha.moves)
	}
	// The target itself, stopped with an item, is no source.
	ha = stopped()
	ha.contents["media_player.dot_2"] = "library://track/1"
	if _, err := call(t, tool(t, ha, house(), &logs), "bad", "Bad", ""); err != nil ||
		!slices.Equal(ha.moves, []string{"media_player.show_five -> media_player.dot_2"}) {
		t.Errorf("target held an item: %v %v", err, ha.moves)
	}
}

// MU-82 Playing and paused come before stopped; several stopped are named
func TestMU82_PlayingAndPausedComeBeforeStopped(t *testing.T) {
	var logs bytes.Buffer
	ha := &fakeHA{states: map[string]string{"media_player.onkyo": "paused"},
		contents: map[string]string{"media_player.sonos": episode, "media_player.onkyo": "library://track/1"}}
	if _, err := call(t, tool(t, ha, house(), &logs), "", "Küche", "Wohnzimmer"); err != nil ||
		!slices.Equal(ha.moves, []string{"media_player.onkyo -> media_player.show_five"}) || !slices.Equal(ha.autoPlays, []bool{false}) {
		t.Fatalf("paused: %v %v %v", err, ha.moves, ha.autoPlays)
	}
	ha = &fakeHA{states: map[string]string{"media_player.carplay": "playing"},
		contents: map[string]string{"media_player.sonos": episode, "media_player.carplay": "library://track/1"}}
	if _, err := call(t, tool(t, ha, house(), &logs), "", "Küche", ""); err != nil ||
		!slices.Equal(ha.moves, []string{"media_player.carplay -> media_player.show_five"}) || !slices.Equal(ha.autoPlays, []bool{false}) {
		t.Fatalf("playing: %v %v %v", err, ha.moves, ha.autoPlays)
	}
	// Two stopped, one of them in the turn's area: both are named, the
	// turn's area is not preferred, nothing moves.
	ha = &fakeHA{states: map[string]string{},
		contents: map[string]string{"media_player.sonos": "library://track/1", "media_player.show_five": episode}}
	out, err := call(t, tool(t, ha, house(), &logs), "wohnzimmer", "Bad", "")
	if err != nil || len(ha.moves) != 0 || !strings.Contains(out, "angehaltene Musik gibt es an mehreren Orten") ||
		!strings.Contains(out, "Sonos (Wohnzimmer)") || !strings.Contains(out, "Show Five (Küche)") {
		t.Errorf("several stopped: %q %v %v", out, err, ha.moves)
	}
}

// MU-83 The model is told
func TestMU83_TheModelIsTold(t *testing.T) {
	var logs bytes.Buffer
	for _, c := range []struct {
		lang            i18n.Lang
		stopped, kinds  string
		withoutEpisodes string
	}{
		{i18n.DE, "angehalten wurde", "Ein Podcast ist immer podcast, ein Hörbuch immer audiobook", "ohne Folge oder Gast"},
		{i18n.EN, "stopped elsewhere", "A podcast is always podcast, an audiobook always audiobook", "without episode or guest"},
		{i18n.IT, "fermata altrove", "Un podcast è sempre podcast, un audiolibro sempre audiobook", "senza episodio né ospite"},
	} {
		o := options(&fakeHA{}, house(), &logs)
		o.Lang = c.lang
		if mv := music.Tool(o); !strings.Contains(mv.Description, c.stopped) {
			t.Errorf("%s music_move: %s", c.lang, mv.Description)
		}
		for _, tl := range []tools.InternalTool{music.PlayTool(o), music.QueueTool(o), music.MoreTool(o)} {
			if !strings.Contains(tl.Schema, c.kinds) || !strings.Contains(tl.Schema, c.withoutEpisodes) {
				t.Errorf("%s %s: %s", c.lang, tl.Name, tl.Schema)
			}
		}
	}
}
