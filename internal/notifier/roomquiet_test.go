package notifier

import (
	"context"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/store"
)

// Quiet mode per room (docs/spec/room-quiet.md): the rooms bad and kueche of
// the test's configuration, after the quiet hours.

func (e *env) roomQuiet(area string, on bool) {
	e.t.Helper()
	if err := e.st.SetBool(context.Background(), store.QuietRoomKey(area), on); err != nil {
		e.t.Fatal(err)
	}
}

// RQ-02 No announcement in the quiet room, as usual elsewhere
func TestRQ02_NoAnnouncementInTheQuietRoomAsUsualElsewhere(t *testing.T) {
	e := newEnv(t, nil)
	e.clk.Set(at("08:00"))
	e.roomQuiet("bad", true)
	e.message("n1", 2, nil)
	if out := e.presence("bad"); out.Skipped != "room quiet mode" || len(e.ha.calls) != 0 {
		t.Fatalf("motion in the quiet room: %+v %+v", out, e.ha.calls)
	}
	if e.state("n1") != store.MessagePending {
		t.Fatalf("the message does not wait: %s", e.state("n1"))
	}
	if out := e.presence("kueche"); len(out.Announced) != 1 {
		t.Fatalf("motion in the kitchen: %+v", out)
	}
}

// RQ-03 The ring and the afterword
func TestRQ03_TheRingAndTheAfterword(t *testing.T) {
	e := newEnv(t, func(c *config.Config) {
		c.Notifier.MorningTrigger.Areas = nil // both rooms show, they do not announce on entry
		c.Notifier.Indicators = map[string]config.Entities{"bad": {"light.ring_bad"}, "kueche": {"light.ring_kueche"}}
	})
	e.clk.Set(at("08:00"))
	e.roomQuiet("bad", true)
	e.message("n1", 1, nil)
	e.tick()
	for _, c := range e.lightCalls() {
		switch c.Target.EntityID[0] {
		case "light.ring_bad":
			if c.Data["effect"] != "None" || c.Data["brightness"] != nightBrightness {
				t.Errorf("the quiet room's ring: %+v", c)
			}
		case "light.ring_kueche":
			if c.Data["effect"] != "Pulse" {
				t.Errorf("the kitchen's ring: %+v", c)
			}
		}
	}
	if len(e.lightCalls()) != 2 {
		t.Fatalf("lights: %+v", e.lightCalls())
	}
	if got := e.n.Afterword(context.Background(), "bad", "", ""); got != "" {
		t.Errorf("an afterword in the quiet room: %q", got)
	}
	if e.state("n1") != store.MessagePending {
		t.Errorf("the message was heard: %s", e.state("n1"))
	}
}

// RQ-04 Urgent and reminders
func TestRQ04_UrgentAndReminders(t *testing.T) {
	e := newEnv(t, nil)
	e.clk.Set(at("08:00"))
	e.roomQuiet("bad", true)
	// An urgent message is announced there all the same.
	e.message("leak", 3, nil)
	e.tick()
	spokenBad := false
	for _, c := range e.ha.calls {
		if c.Domain == "assist_satellite" && c.Target.EntityID[0] == "assist_satellite.bad" {
			spokenBad = true
		}
	}
	if !spokenBad {
		t.Fatalf("the urgent message was not spoken in the quiet room: %+v", e.ha.calls)
	}
	// A reminder due there is sent privately, not spoken (a room of its
	// own: the urgent call above leaves the satellite listening).
	e = newEnv(t, nil)
	e.clk.Set(at("08:00"))
	e.roomQuiet("bad", true)
	before := len(e.ha.servicesCalled())
	e.reminder("r1", e.clk.Now(), "bad", "ben")
	e.n.DueMessages(context.Background())
	if called := e.ha.servicesCalled(); len(called) != before {
		t.Errorf("the reminder was spoken: %v", called[before:])
	}
	if got := e.tg.sent["notify.ben"]; len(got) == 0 || got[len(got)-1] != "Erinnerung: Müll rausbringen." {
		t.Errorf("privately: %v", got)
	}
}

// RQ-05 When the quiet mode ends
func TestRQ05_WhenTheQuietModeEnds(t *testing.T) {
	e := newEnv(t, func(c *config.Config) {
		c.Notifier.Indicators = map[string]config.Entities{"bad": {"light.ring_bad"}}
	})
	e.clk.Set(at("08:00"))
	e.roomQuiet("bad", true)
	e.message("n1", 2, nil)
	e.tick()
	if c := lastLight(t, e); c.Data["brightness"] != nightBrightness {
		t.Fatalf("dimmed: %+v", c)
	}
	e.roomQuiet("bad", false)
	// The ring returns to its style at the next round.
	e.tick()
	if c := lastLight(t, e); c.Data["effect"] != "Pulse" {
		t.Fatalf("at the next round: %+v", c)
	}
	// And the next motion announces what waits.
	if out := e.presence("bad"); len(out.Announced) != 1 || out.Announced[0] != "n1" {
		t.Fatalf("motion after the quiet mode: %+v", out)
	}
}

// RQ-08 What fails (the notifier's part): a key that cannot be read on
// motion announces nothing there, and the error names the room for the log
// line of the motion's handling.
func TestRQ08_AKeyThatCannotBeReadAnnouncesNothing(t *testing.T) {
	e := newEnv(t, nil)
	e.clk.Set(at("08:00"))
	e.message("n1", 2, nil)
	e.st.Close()
	out, err := e.n.OnPresence(context.Background(), "bad")
	if err == nil || !strings.Contains(err.Error(), "quiet mode of room bad not read") {
		t.Fatalf("error %v", err)
	}
	if len(out.Announced) != 0 || len(e.ha.calls) != 0 {
		t.Errorf("announced: %+v %+v", out, e.ha.calls)
	}
}
