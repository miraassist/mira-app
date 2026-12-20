package notifier

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/store"
)

// The ring at night (docs/spec/messages.md): quiet hours 22:30 to 06:30, the
// defaults of the test's configuration.

func lastLight(t *testing.T, e *env) call {
	t.Helper()
	lights := e.lightCalls()
	if len(lights) == 0 {
		t.Fatal("no light switched")
	}
	return lights[len(lights)-1]
}

func TestMS48_MirasMessagesDimAtNight(t *testing.T) {
	e := indicateEnv(t)
	e.clk.Set(at("03:00").Add(24 * time.Hour))
	e.message("n1", 1, nil)
	e.tick()
	c := lastLight(t, e)
	if c.Service != "turn_on" || c.Data["effect"] != "None" || c.Data["brightness"] != nightBrightness ||
		fmtColour(c.Data["rgb_color"]) != "[32 201 176]" {
		t.Fatalf("at night: %+v", c)
	}
	// Ticks in the night do not switch it again.
	before := len(e.lightCalls())
	e.clk.Set(at("06:29").Add(24 * time.Hour))
	e.tick()
	if len(e.lightCalls()) != before {
		t.Fatalf("switched again in the night: %+v", e.lightCalls())
	}
	// The first round after the quiet hours shows the indicator's style.
	e.clk.Set(at("06:30").Add(24 * time.Hour))
	e.tick()
	if c = lastLight(t, e); c.Service != "turn_on" || c.Data["effect"] != "Pulse" || c.Data["brightness"] != 160 {
		t.Fatalf("after the quiet hours: %+v", c)
	}
	// And the first round of the next quiet hours dims it again.
	e.clk.Set(at("22:30").Add(24 * time.Hour))
	e.tick()
	if c = lastLight(t, e); c.Data["effect"] != "None" || c.Data["brightness"] != nightBrightness {
		t.Fatalf("at the start of the quiet hours: %+v", c)
	}
}

func TestMS49_AnUrgentMessageShowsAsByDay(t *testing.T) {
	e := indicateEnv(t)
	e.clk.Set(at("03:00").Add(24 * time.Hour))
	e.message("n1", 1, nil)
	e.message("leak", 3, func(m *store.Message) { m.Kind = store.KindUrgent })
	e.n.SyncIndicators(context.Background())
	if c := lastLight(t, e); c.Service != "turn_on" || c.Data["effect"] != "Pulse" || c.Data["brightness"] != 160 {
		t.Fatalf("urgent at night: %+v", c)
	}
}

func TestMS50_TheAnsweringMachineWaitsForTheMorning(t *testing.T) {
	news := PhoneNews{Messages: 1, Missed: 1}
	e := phoneEnv(t, &news)
	e.clk.Set(at("03:00").Add(24 * time.Hour))
	e.message("v1", 1, func(m *store.Message) {
		m.Kind, m.Source, m.Receiver, m.ThreadID = store.KindVoicemail, store.SourceVoicemail, store.ReceiverHouse, "th1"
	})
	e.n.SyncIndicators(context.Background())
	if c := lastLight(t, e); c.Service != "turn_off" {
		t.Fatalf("the answering machine at night: %+v", c)
	}
	e.clk.Set(at("06:30").Add(24 * time.Hour))
	e.tick()
	if c := lastLight(t, e); c.Service != "turn_on" || fmtColour(c.Data["rgb_color"]) != "[255 160 0]" {
		t.Fatalf("the answering machine in the morning: %+v", c)
	}
}

func TestMS51_ARingThatCannotDimStaysOff(t *testing.T) {
	e := indicateEnv(t)
	e.clk.Set(at("03:00").Add(24 * time.Hour))
	e.ha.refuse = func(domain, service string, data map[string]any) error {
		if service == "turn_on" {
			if _, dimmed := data["brightness"]; dimmed && data["brightness"] == nightBrightness {
				return errors.New("light does not support brightness")
			}
		}
		return nil
	}
	e.message("n1", 1, nil)
	e.tick()
	lights := e.lightCalls()
	if len(lights) != 3 || lights[0].Data["effect"] != "None" || len(lights[1].Data) != 1 || lights[2].Service != "turn_off" {
		t.Fatalf("calls: %+v", lights)
	}
	log := e.logged()
	if !strings.Contains(log, "could not dim the indicator; it stays off until the quiet hours end") ||
		!strings.Contains(log, "light=light.ring") || !strings.Contains(log, "does not support brightness") {
		t.Fatalf("log:\n%s", log)
	}
	// It is not tried again in the night, and shown in the morning.
	e.tick()
	if len(e.lightCalls()) != 3 {
		t.Fatalf("tried again in the night: %+v", e.lightCalls())
	}
	e.clk.Set(at("06:30").Add(24 * time.Hour))
	e.tick()
	if c := lastLight(t, e); c.Service != "turn_on" || c.Data["effect"] != "Pulse" {
		t.Fatalf("in the morning: %+v", c)
	}
}

// A lamp without effects or colour is dimmed with the brightness alone.
func TestMS51_ALampWithoutEffectsIsDimmedByBrightness(t *testing.T) {
	e := indicateEnv(t)
	e.clk.Set(at("03:00").Add(24 * time.Hour))
	e.ha.refuse = func(_, service string, data map[string]any) error {
		if _, styled := data["effect"]; service == "turn_on" && styled {
			return errors.New("effect not supported")
		}
		return nil
	}
	e.message("n1", 1, nil)
	e.tick()
	lights := e.lightCalls()
	if len(lights) != 2 || lights[1].Service != "turn_on" || lights[1].Data["brightness"] != nightBrightness || len(lights[1].Data) != 1 {
		t.Fatalf("calls: %+v", lights)
	}
	if strings.Contains(e.logged(), "could not dim") {
		t.Fatalf("warned:\n%s", e.logged())
	}
}
