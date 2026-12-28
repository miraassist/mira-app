package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/routines"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

// recorderNow is a fixed night: the tests do not read the clock.
var recorderNow = time.Date(2026, 12, 28, 3, 45, 0, 0, time.UTC)

func daysBefore(n int) string {
	b, _ := json.Marshal(recorderNow.AddDate(0, 0, -n).Unix())
	return string(b)
}

// RO-13 (the repair): a recorder set to keep 10 days makes a repair with the
// days and the next step, in every language; 21 days are enough.
func TestRO13_TheRepairOfARecorderThatKeepsTooLittle(t *testing.T) {
	log, _ := logcap.Logger()
	var k recorderKeeps
	k.set(log, "10", "true", daysBefore(10))
	got, ok := k.problem(i18n.DE)
	if !ok || got.Source != "routines" || got.Name != "recorder" || !strings.Contains(got.Text, "nur 10 Tage") || !strings.Contains(got.Text, "purge_keep_days") {
		t.Fatalf("problem %+v %v", got, ok)
	}
	if d := k.days(recorderNow); d == nil || *d != 10 {
		t.Errorf("days %v", d)
	}
	k.set(log, "20", "true", "")
	if _, ok := k.problem(i18n.EN); !ok {
		t.Error("20 days make no repair")
	}
	k.set(log, "21", "true", "")
	if p, ok := k.problem(i18n.EN); ok {
		t.Errorf("21 days make a repair: %+v", p)
	}
}

// RO-31 Set to 42 days with 7 days of history: no repair, and the dossiers
// say 7 days; more history than the window is the window.
func TestRO31_ALongSettingWithAYoungHistoryMakesNoRepair(t *testing.T) {
	log, _ := logcap.Logger()
	var k recorderKeeps
	k.set(log, "42", "true", daysBefore(7))
	if p, ok := k.problem(i18n.DE); ok {
		t.Errorf("a repair: %+v", p)
	}
	out, err := routineDossiersResult(routines.Result{}, k.days(recorderNow))
	if err != nil || !strings.Contains(out, `"recorder_days":7`) {
		t.Errorf("dossiers %s %v", out, err)
	}
	if d := k.describe(recorderNow); d != "keep_days=42 auto_purge=true reach_days=7" {
		t.Errorf("log %q", d)
	}
	k.set(log, "90", "true", daysBefore(80))
	if d := k.days(recorderNow); d == nil || *d != 42 {
		t.Errorf("80 days of history: %v", d)
	}
}

// RO-32 With the automatic deletion off, 5 days set make no repair.
func TestRO32_ARecorderThatDeletesNothingMakesNoRepair(t *testing.T) {
	log, _ := logcap.Logger()
	var k recorderKeeps
	k.set(log, "5", "false", "")
	if p, ok := k.problem(i18n.DE); ok {
		t.Errorf("a repair: %+v", p)
	}
}

// RO-33 (the repair): the setting alone decides, no entity's history; the
// search without the sun is TestRO33_WithoutTheSunTheScenesNameNone.
func TestRO33_ARecorderWithoutTheSunMakesNoRepair(t *testing.T) {
	log, _ := logcap.Logger()
	var k recorderKeeps
	k.set(log, "42", "true", "")
	if p, ok := k.problem(i18n.DE); ok {
		t.Errorf("a repair: %+v", p)
	}
}

// RO-34 Nothing told, or a value that does not parse: no repair, no recorder
// days in the dossiers, and the log says why, once per value.
func TestRO34_ASettingThatIsNotKnownMakesNoRepair(t *testing.T) {
	log, logs := logcap.Logger()
	ctx := tools.WithEveryone(context.Background())
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: func() time.Time { return recorderNow }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	a := &app{store: st, lang: i18n.DE, log: log}
	unknown := func(name string) {
		t.Helper()
		if p, ok := a.recorder.problem(a.lang); ok {
			t.Errorf("%s: a repair: %+v", name, p)
		}
		if out, err := routineDossiersResult(routines.Result{}, a.recorder.days(recorderNow)); err != nil || strings.Contains(out, "recorder_days") {
			t.Errorf("%s: dossiers %s %v", name, out, err)
		}
		if d := a.recorder.describe(recorderNow); d != "unknown" {
			t.Errorf("%s: log %q", name, d)
		}
	}
	unknown("never told")
	a.recorderTold("", "", "")
	unknown("an older integration")
	if logs.String() != "" {
		t.Errorf("an older integration is no warning: %s", logs.String())
	}
	a.recorderTold("ten", "true", "")
	a.recorderTold("ten", "true", "")
	unknown("days that do not parse")
	if n := strings.Count(logs.String(), "recorder_keep_days"); n != 1 || !strings.Contains(logs.String(), "ten") {
		t.Errorf("%d warnings: %s", n, logs.String())
	}
	a.recorderTold("10", "maybe", "yesterday")
	unknown("a deletion and a time that do not parse")
	for _, want := range []string{"recorder_auto_purge", "maybe", "recorder_oldest", "yesterday"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("the log does not name %s: %s", want, logs.String())
		}
	}
	a.recorderTold("10", "true", "")
	if _, ok := a.recorder.problem(a.lang); !ok {
		t.Error("told rightly again: no repair")
	}
	a.recorderTold("", "", "")
	unknown("told no more")
}
