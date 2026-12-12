package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

// The check routine_kept reads the service's own line for a kept routine,
// a key with spaces (quoted) and one without.
func TestCheckRoutineKept(t *testing.T) {
	var b bytes.Buffer
	log := slog.New(slog.NewTextHandler(&b, nil))
	log.Info("routines: a routine kept", "key", "light.flur|on|event:binary_sensor.haustuer → on", "person", "stefan", "voice", false)
	log.Info("routines: a routine kept", "key", "cover.wohnzimmer|closed|sunset", "person", "", "voice", false)
	lines := strings.SplitAfter(strings.TrimSpace(b.String()), "\n")
	for _, want := range []string{"light.flur|on|event:binary_sensor.haustuer", "cover.wohnzimmer|closed|sunset"} {
		if f := checkRoutineKept(lines, RoutineCheck{Contains: want}); f != "" {
			t.Error(f)
		}
	}
	if f := checkRoutineKept(lines, RoutineCheck{Contains: "light.wohnzimmer"}); !strings.Contains(f, "cover.wohnzimmer|closed|sunset") {
		t.Errorf("a routine not kept: %q", f)
	}
	if f := checkRoutineKept(lines, RoutineCheck{Not: true}); f == "" {
		t.Error("none wanted, two kept")
	}
	if f := checkRoutineKept(lines, RoutineCheck{Not: true, Contains: "light.wohnzimmer"}); f != "" {
		t.Errorf("not kept: %s", f)
	}
	if f := checkRoutineKept(lines, RoutineCheck{Not: true, Contains: "cover.wohnzimmer"}); f == "" {
		t.Error("the shutters kept, want not")
	}
	if f := checkRoutineKept(nil, RoutineCheck{Not: true}); f != "" {
		t.Error(f)
	}
}

// The check routine_task finds the offered task's id in the service's line,
// or why none was offered, and looks for texts with alternatives.
func TestOfferedTask(t *testing.T) {
	var b bytes.Buffer
	log := slog.New(slog.NewTextHandler(&b, nil))
	log.Warn("routines: no task can be drafted for a routine; it is not offered again", "routine", "a", "reason", "not exposed")
	lines := strings.SplitAfter(strings.TrimSpace(b.String()), "\n")
	if id, why := offeredTask(lines); id != "" || !strings.Contains(why, "not exposed") {
		t.Errorf("cannot: %q %q", id, why)
	}
	log.Info("routines: a routine offered", "routine", "light.x|on|time", "receiver", "anna", "thread", "t1", "automation", "mira_task_7")
	lines = strings.SplitAfter(strings.TrimSpace(b.String()), "\n")
	if id, _ := offeredTask(lines); id != "mira_task_7" {
		t.Errorf("offered: %q", id)
	}
	if m := containsAll(`{"triggers":[{"at":"22:30:00"}],"actions":[{"action":"light.turn_off"}]}`,
		[]string{"22:3", "turn_off|switch_off", "ceiling"}); len(m) != 1 || m[0] != "ceiling" {
		t.Errorf("missing %v", m)
	}
}
