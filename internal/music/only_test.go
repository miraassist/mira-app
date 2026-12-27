package music_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/music"
)

// docs/spec/music-players.md, decision 78: a device without a player of its
// own takes the only one in its room.

// MU-96 A device without a player of its own takes the only one in its room
func TestMU96_ADeviceWithoutAPlayerTakesTheOnlyOneInItsRoom(t *testing.T) {
	// The bathroom has one player, the Show Bad.
	var logs bytes.Buffer
	ha := &fakeHA{}
	out, err := playFrom(t, playTool(ha, livingRoom(), &logs), "phone", "bad", swr3, "")
	if err != nil || len(ha.plays) != 1 || !strings.HasPrefix(ha.plays[0], "media_player.show_bad ") ||
		!strings.Contains(out, "Show Bad (Bad)") {
		t.Fatalf("play: %v %v %q", err, ha.plays, out)
	}
	if l := logs.String(); !strings.Contains(l, `found_by="the only player there in the area of the turn"`) {
		t.Errorf("log %s", l)
	}
	ha = &fakeHA{states: map[string]string{"media_player.onkyo": "playing"}}
	here(t, hereTool(ha, livingRoom(), &logs), "phone", "bad")
	if len(ha.moves) != 1 || ha.moves[0] != "media_player.onkyo -> media_player.show_bad" {
		t.Errorf("move: %v", ha.moves)
	}
	// The living room's other players are not there: the Onkyo is the only one.
	ha = &fakeHA{states: map[string]string{"media_player.wohnzimmer": "unavailable", "media_player.dot_2": "unavailable"},
		missing: map[string]bool{"media_player.show_four": true}}
	if _, err := playFrom(t, playTool(ha, livingRoom(), &logs), "phone", "wohnzimmer", swr3, ""); err != nil ||
		len(ha.plays) != 1 || !strings.HasPrefix(ha.plays[0], "media_player.onkyo ") {
		t.Errorf("only one there: %v %v", err, ha.plays)
	}
}

// MU-97 The device's own player stays "hier"; otherwise Mira asks
func TestMU97_TheOwnPlayerStaysHereOtherwiseMiraAsks(t *testing.T) {
	gone := func(ids ...string) map[string]string {
		out := map[string]string{}
		for _, id := range ids {
			out["media_player."+id] = "unavailable"
		}
		return out
	}
	for _, c := range []struct {
		name, device, area string
		states             map[string]string
		want, not          string
	}{
		{"its own player is not there, the Onkyo is", "sat-dot-2", "wohnzimmer", gone("dot_2", "wohnzimmer", "show_four"),
			"Dot 2 (Wohnzimmer) ist gerade nicht erreichbar", "keinen eigenen"},
		{"two there", "phone", "wohnzimmer", gone("dot_2", "wohnzimmer"),
			"Onkyo (Wohnzimmer), Show Four (Wohnzimmer)", "Dot 2"},
		{"none there", "phone", "bad", gone("show_bad"), "keinen eigenen Music-Assistant-Player", "Onkyo"},
		{"no player in the area", "phone", "kueche", nil, "Show Bad (Bad)", "läuft jetzt"},
		{"no area", "phone", "", nil, "Show Bad (Bad)", "läuft jetzt"},
	} {
		var logs bytes.Buffer
		ha := &fakeHA{states: c.states}
		out, err := playFrom(t, playTool(ha, livingRoom(), &logs), c.device, c.area, swr3, "")
		if err != nil || len(ha.plays) != 0 {
			t.Errorf("%s: %v %v", c.name, err, ha.plays)
		}
		if !strings.Contains(out, c.want) || strings.Contains(out, c.not) {
			t.Errorf("%s: answer %q", c.name, out)
		}
	}
}

// MU-98 The model is told
func TestMU98_TheModelIsToldOfTheOnlyPlayerInTheRoom(t *testing.T) {
	var logs bytes.Buffer
	o := options(&fakeHA{}, livingRoom(), &logs)
	for lang, want := range map[i18n.Lang]string{i18n.DE: "einzigen im Raum", i18n.EN: "only one in the room", i18n.IT: "unico nella stanza"} {
		for _, d := range []string{music.PlayTool(o).DescribeIn(lang), music.Tool(o).DescribeIn(lang)} {
			if !strings.Contains(d, want) {
				t.Errorf("%s: %s", lang, d)
			}
		}
	}
}
