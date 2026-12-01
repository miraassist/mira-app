package music_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/tools"
)

func steps(n int) *int           { return &n }
func percent(v float64) *float64 { return &v }

// MU-53 "Musik lauter" while Mira lowered the music: from the volume before,
// set when the turn ends.
func TestMU53_LouderStepsFromTheVolumeBeforeAndIsSetWhenTheTurnEnds(t *testing.T) {
	ha, logs, d := lowerLivingRoom(t)
	res, err := d.SetVolume(context.Background(), music.VolumeRequest{Step: steps(1), TurnArea: "wohnzimmer"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Lowered || len(res.Players) != 3 {
		t.Fatalf("result %+v", res)
	}
	wantCalls(t, ha) // nothing now: the music stays low while the turn lasts
	step(d, nil)
	wantCalls(t, ha, "media_player.onkyo 0.80", "media_player.sonos 0.60", "media_player.wohnzimmer_cast 1.00")
	if !strings.Contains(logs.String(), "volume after the turn") || !strings.Contains(logs.String(), "media_player.onkyo 0.70->0.80") {
		t.Errorf("log:\n%s", logs)
	}
	// The tool's answer names the players and says when the music comes back.
	out := music.VolumeAnswer(i18n.DE, res)
	if !strings.Contains(out, "Nach deiner Antwort") || !strings.Contains(out, "Onkyo (Wohnzimmer) 80 %") {
		t.Errorf("answer %q", out)
	}
}

// MU-54 Steps and a level, within 0 and 100 %.
func TestMU54_StepsAndALevelWithin0And100(t *testing.T) {
	for _, c := range []struct {
		step  *int
		level *float64
		want  string
	}{
		{step: steps(-2), want: "media_player.onkyo 0.50"},
		{level: percent(20), want: "media_player.onkyo 0.20"},
		{step: steps(6), want: "media_player.onkyo 1.00"},
		{step: steps(-9), want: "media_player.onkyo 0.00"},
	} {
		ha, _, d := lowerLivingRoom(t)
		if _, err := d.SetVolume(context.Background(), music.VolumeRequest{Step: c.step, Level: c.level, TurnArea: "wohnzimmer"}); err != nil {
			t.Fatal(err)
		}
		step(d, nil)
		if len(ha.calls) == 0 || ha.calls[0] != c.want {
			t.Errorf("step %v level %v: calls %v, want first %s", c.step, c.level, ha.calls, c.want)
		}
	}
	// The tool's arguments: both, neither, a level outside 0 to 100.
	_, _, d := lowerLivingRoom(t)
	tl := music.VolumeTool(i18n.DE, d)
	for _, args := range []string{`{"step":1,"level":20}`, `{}`, `{"level":120}`, `{"step":"lauter"}`} {
		if _, err := tl.Run(context.Background(), tools.Invocation{Args: json.RawMessage(args)}); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%q", args)) {
			t.Errorf("%s: %v", args, err)
		}
	}
}

// MU-55 Not lowered: the area's playing players at once, from their volume
// now.
func TestMU55_NotLoweredTheAreasPlayingPlayersAtOnce(t *testing.T) {
	ha, logs := newDuckHA(), &bytes.Buffer{}
	d := newDucker(ha, logs)
	ha.volumes["media_player.show_five"] = 0.4
	for _, req := range []music.VolumeRequest{
		{Step: steps(1), Area: "Küche"},
		{Step: steps(1), TurnArea: "kueche"},
	} {
		ha.calls, ha.reads = nil, nil
		res, err := d.SetVolume(context.Background(), req)
		if err != nil {
			t.Fatal(err)
		}
		if res.Lowered || len(ha.reads) != 1 || len(ha.reads[0]) != 1 || ha.reads[0][0] != "media_player.show_five" {
			t.Errorf("%+v: result %+v, reads %v", req, res, ha.reads)
		}
		if len(ha.calls) != 1 {
			t.Fatalf("%+v: calls %v", req, ha.calls)
		}
	}
	wantCalls(t, ha, "media_player.show_five 0.60")
	if !strings.Contains(logs.String(), `msg="volume set" players="media_player.show_five 0.40->0.50`) {
		t.Errorf("no log line of the volume set:\n%s", logs)
	}
	if out := music.VolumeAnswer(i18n.DE, music.VolumeResult{Players: []music.PlayerVolume{{Player: house()[2], Level: 0.6}}}); !strings.Contains(out, "jetzt") {
		t.Errorf("answer %q", out)
	}
	// Home Assistant refuses: the tool's error names the player, a log line.
	ha.refuse["media_player.show_five"] = true
	_, err := d.SetVolume(context.Background(), music.VolumeRequest{Step: steps(1), TurnArea: "kueche"})
	if err == nil || !strings.Contains(err.Error(), "Show Five") || !strings.Contains(logs.String(), "refused volume_set") {
		t.Errorf("refused: %v\n%s", err, logs)
	}
	// Reading fails: the tool's error, a log line, nothing set.
	ha.refuse = map[string]bool{}
	ha.readError, ha.calls = errors.New("connection lost"), nil
	if _, err := d.SetVolume(context.Background(), music.VolumeRequest{Step: steps(1), TurnArea: "kueche"}); err == nil ||
		!strings.Contains(err.Error(), "connection lost") || len(ha.calls) != 0 {
		t.Errorf("read failed: %v, calls %v", err, ha.calls)
	}
}

// MU-56 Nothing plays, several rooms, an unknown area; a name.
func TestMU56_NothingPlaysSeveralRoomsAnUnknownAreaAName(t *testing.T) {
	ha, logs := newDuckHA(), &bytes.Buffer{}
	d := newDucker(ha, logs)
	ctx := context.Background()
	if res, _ := d.SetVolume(ctx, music.VolumeRequest{Step: steps(1), TurnArea: "bad"}); len(res.Players) != 0 || len(ha.calls) != 0 ||
		!strings.Contains(music.VolumeAnswer(i18n.DE, res), "keine Musik") {
		t.Errorf("nothing plays: %+v %v", res, ha.calls)
	}
	// Without an area: players of the living room and the Show Five (kitchen) play.
	res, _ := d.SetVolume(ctx, music.VolumeRequest{Step: steps(1)})
	if len(res.Several) < 2 || len(ha.calls) != 0 || !strings.Contains(music.VolumeAnswer(i18n.DE, res), "mehreren Räumen") {
		t.Errorf("several: %+v %v", res, ha.calls)
	}
	res, _ = d.SetVolume(ctx, music.VolumeRequest{Step: steps(1), Area: "Dachboden"})
	if res.Unknown != "Dachboden" || !strings.Contains(music.VolumeAnswer(i18n.DE, res), "Bad unten, Küche, Wohnzimmer") {
		t.Errorf("unknown area: %+v", res)
	}
	// A name the user said: that player, at once, from its volume now.
	ha.calls = nil
	if res, err := d.SetVolume(ctx, music.VolumeRequest{Step: steps(-1), Name: "Sonos"}); err != nil || len(res.Players) != 1 {
		t.Fatalf("name: %+v %v", res, err)
	}
	wantCalls(t, ha, "media_player.sonos 0.40")
	if res, _ := d.SetVolume(ctx, music.VolumeRequest{Step: steps(1), Name: "Fernseher"}); res.UnknownName != "Fernseher" {
		t.Errorf("unknown name: %+v", res)
	}
}

// MU-57 A name of a lowered player is that player, from its volume before;
// the music Mira lowered is never named by the model to reach it.
func TestMU57_ANameOfALoweredPlayerStepsFromTheVolumeBefore(t *testing.T) {
	ha, _, d := lowerLivingRoom(t)
	if res, err := d.SetVolume(context.Background(), music.VolumeRequest{Step: steps(1), Name: "Onkyo", TurnArea: "wohnzimmer"}); err != nil || !res.Lowered {
		t.Fatalf("%+v %v", res, err)
	}
	wantCalls(t, ha)
	step(d, nil)
	wantCalls(t, ha, "media_player.onkyo 0.80", "media_player.sonos 0.50", "media_player.wohnzimmer_cast 0.90")
}

// MU-58 The model is told: one tool for every volume, the music's player
// found by Mira; Home Assistant's volume tools are hidden.
func TestMU58_TheModelIsToldTheToolFindsThePlayer(t *testing.T) {
	_, _, d := lowerLivingRoom(t)
	for lang, want := range map[i18n.Lang][]string{
		i18n.DE: {"findet das Werkzeug selbst", "10 Prozent", "bevor du zugehört hast"},
		i18n.EN: {"finds the player itself", "10 percent", "before you listened"},
	} {
		tl := music.VolumeTool(lang, d)
		for _, w := range want {
			if !strings.Contains(tl.Description, w) {
				t.Errorf("%s: description lacks %q:\n%s", lang, w, tl.Description)
			}
		}
		var schema struct {
			Properties map[string]any `json:"properties"`
		}
		if err := json.Unmarshal([]byte(tl.Schema), &schema); err != nil {
			t.Fatal(err)
		}
		if len(schema.Properties) != 4 || schema.Properties["player"] != nil {
			t.Errorf("%s: arguments %v", lang, schema.Properties)
		}
	}
	if !slices.Equal(music.HiddenHATools, []string{"HassSetVolume", "HassSetVolumeRelative"}) {
		t.Errorf("hidden %v", music.HiddenHATools)
	}
}

// MU-53 … the request runs in the ducker's goroutine: a lowering that is due
// is done before it; a stopped ducker is the tool's error.
func TestMU53_TheRequestRunsInTheDuckersLoop(t *testing.T) {
	ha, logs := newDuckHA(), &bytes.Buffer{}
	o := duckOptions(ha, logs)
	states := map[string]string{"assist_satellite.wohnzimmer": "idle"}
	ready := make(chan struct{})
	o.Watch = func(_ context.Context, _ func()) (func() map[string]string, func(), error) {
		close(ready)
		// Read only in the ducker's goroutine, after the test wrote it.
		return func() map[string]string {
			return map[string]string{"assist_satellite.wohnzimmer": states["assist_satellite.wohnzimmer"]}
		}, func() {}, nil
	}
	d := music.NewDucker(o)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- d.Run(ctx) }()
	<-ready
	// The first request only records the satellite (idle): nothing plays
	// lowered, the Onkyo is set at once.
	if res, err := d.Volume(context.Background(), music.VolumeRequest{Level: percent(70), TurnArea: "wohnzimmer"}); err != nil || res.Lowered {
		t.Fatalf("first: %+v %v", res, err)
	}
	ha.calls = nil
	// The satellite listens, and no signal came yet: the request takes the
	// states in first, so the music is lowered before the step.
	states["assist_satellite.wohnzimmer"] = "listening"
	res, err := d.Volume(context.Background(), music.VolumeRequest{Step: steps(1), TurnArea: "wohnzimmer"})
	if err != nil || !res.Lowered {
		t.Fatalf("second: %+v %v", res, err)
	}
	wantCalls(t, ha, "media_player.onkyo 0.23")
	cancel()
	<-done
	if _, err := d.Volume(context.Background(), music.VolumeRequest{Step: steps(1)}); err == nil || !strings.Contains(err.Error(), "does not run") {
		t.Errorf("stopped: %v", err)
	}
}

// MU-55 … a speaker that is no Music Assistant player counts too: radio
// without Music Assistant plays on the satellite's speaker.
func TestMU55_ASpeakerWithoutMusicAssistantCountsWhenNothingIsLowered(t *testing.T) {
	ha, logs := newDuckHA(), &bytes.Buffer{}
	o := duckOptions(ha, logs)
	speaker := music.Player{Entity: "media_player.bad_speaker", Name: "Bad Lautsprecher", Area: "bad", AreaName: "Bad unten"}
	o.Media = func() []music.Player { return append(duckPlayers(), speaker) }
	ha.states["media_player.bad_speaker"], ha.volumes["media_player.bad_speaker"] = "playing", 0.3
	d := music.NewDucker(o)
	step(d, nil)
	res, err := d.SetVolume(context.Background(), music.VolumeRequest{Step: steps(2), TurnArea: "bad"})
	if err != nil || len(res.Players) != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	wantCalls(t, ha, "media_player.bad_speaker 0.50")
}

// MU-55 … a turn whose area Mira lowered nothing in: only players that lower
// themselves play there, and they are set at once.
func TestMU55_AnAreaWithOnlyPlayersThatLowerThemselves(t *testing.T) {
	ha, logs := newDuckHA(), &bytes.Buffer{}
	d := newDucker(ha, logs)
	ha.states["media_player.onkyo"] = "paused"
	step(d, map[string]string{"assist_satellite.wohnzimmer": "listening"})
	wantCalls(t, ha) // the TECHO5 and EchoLocal players lower themselves
	res, err := d.SetVolume(context.Background(), music.VolumeRequest{Step: steps(1), TurnArea: "wohnzimmer"})
	if err != nil || res.Lowered || len(res.Players) != 2 {
		t.Fatalf("%+v %v", res, err)
	}
	wantCalls(t, ha, "media_player.wohnzimmer_dot 0.90", "media_player.wohnzimmer_echo 0.90")
}
