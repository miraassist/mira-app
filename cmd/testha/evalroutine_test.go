package main

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

// A scenario's routine with the moment "now" gets the time of day of the
// run; another moment stays.
func TestRoutinesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.json")
	if err := os.WriteFile(path, []byte(`[{"key":"a","moment":"now"},{"key":"b","moment":"07:00"}]`), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := routinesFile(path, time.Date(2026, 12, 12, 21, 5, 0, 0, time.Local))
	if err != nil || !strings.Contains(string(raw), `"moment":"21:05"`) || !strings.Contains(string(raw), `"moment":"07:00"`) {
		t.Fatalf("%s %v", raw, err)
	}
	if _, err := routinesFile(filepath.Join(t.TempDir(), "none.json"), time.Time{}); err == nil {
		t.Error("a missing file was taken")
	}
}
