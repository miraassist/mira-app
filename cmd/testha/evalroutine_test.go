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
