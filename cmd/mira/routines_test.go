package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/routines"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/tools"
)

// RO-13 (the repair): a recorder that keeps less than 3 weeks makes a repair
// with its days and the next step; a long enough one takes it away.
func TestRO13_TheRepairOfARecorderThatKeepsTooLittle(t *testing.T) {
	var p routineProblem
	p.set(true, 10*24*time.Hour+3*time.Hour, i18n.DE)
	got, ok := p.problem()
	if !ok || got.Source != "routines" || !strings.Contains(got.Text, "nur 10 Tage") || !strings.Contains(got.Text, "purge_keep_days") {
		t.Fatalf("problem %+v %v", got, ok)
	}
	p.set(false, 30*24*time.Hour, i18n.DE)
	if _, ok := p.problem(); ok {
		t.Error("the repair stays with a recorder that keeps enough")
	}
}

// RO-15 A draft is checked against its dossier: the hall light with the
// front door before it; routine_found with the front door as its event is
// kept, with a motion sensor that is not in the dossier refused with the
// reason, and a condition that did not hold in every scene too.
func TestRO15_ADraftIsCheckedAgainstItsDossier(t *testing.T) {
	ctx := tools.WithEveryone(context.Background()) // the nightly job runs for every person
	now := time.Date(2026, 12, 12, 3, 45, 0, 0, time.UTC)
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	a := &app{store: st, lang: i18n.DE, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	door := "binary_sensor.haustuer → on"
	a.routineNight.set([]routines.Dossier{{
		Entity: "light.flur", Action: "on", Days: 8, Persons: map[string]int{"stefan": 7, "-": 1},
		Always: []string{"stefan home", "sun below horizon"},
		Before: []routines.Event{{Event: door, Scenes: 8, Controls: 1}}, Controls: 9,
		Scenes: make([]routines.Scene, 8),
	}}, now)
	var found tools.InternalTool
	for _, tl := range a.routineTools() {
		if tl.Name == "routine_found" {
			found = tl
		}
	}
	call := func(args string) (string, error) {
		return found.Run(ctx, tools.Invocation{Name: "routine_found", Args: json.RawMessage(args)})
	}
	out, err := call(`{"dossier":1,"trigger":{"kind":"event","event":"binary_sensor.haustuer → on"},
		"conditions":["sun below horizon"],"days":"daily","wording":"Wenn du abends heimkommst, machst du das Flurlicht an.","proposal":"Ich würde es einschalten."}`)
	if err != nil || !strings.Contains(out, "light.flur|on|event:"+door) {
		t.Fatalf("the front door: %q %v", out, err)
	}
	_, err = call(`{"dossier":1,"trigger":{"kind":"event","event":"binary_sensor.flur_bewegung → on"},
		"days":"daily","wording":"x","proposal":"p"}`)
	if err == nil || !strings.Contains(err.Error(), "binary_sensor.flur_bewegung") || !strings.Contains(err.Error(), door) {
		t.Errorf("the motion sensor: %v", err)
	}
	_, err = call(`{"dossier":1,"trigger":{"kind":"event","event":"binary_sensor.haustuer → on"},
		"conditions":["workday"],"days":"daily","wording":"x","proposal":"p"}`)
	if err == nil || !strings.Contains(err.Error(), `"workday"`) {
		t.Errorf("a condition not in always: %v", err)
	}
	if _, err := call(`{"dossier":2,"trigger":{"kind":"time","time":"22:30"},"days":"daily","wording":"x","proposal":"p"}`); err == nil {
		t.Error("a dossier that is not tonight's was taken")
	}
	kept, err := st.Routines(ctx)
	if err != nil || len(kept) != 1 {
		t.Fatalf("kept %+v %v", kept, err)
	}
	r := kept[0]
	if r.Entity != "light.flur" || r.Person != "stefan" || !r.FoundAt.Equal(now) ||
		!strings.Contains(r.Draft, `"wording":"Wenn du abends heimkommst, machst du das Flurlicht an."`) {
		t.Errorf("kept %+v", r)
	}
}

// An eval scenario's dossiers (docs/spec/evals.md, Routines): given at the
// reset, routine_dossiers gives them numbered without searching (the app
// has no Home Assistant here), and routine_found checks against them; a
// reset without them searches again.
func TestRoutineDossiersOfAnEval(t *testing.T) {
	ctx := tools.WithEveryone(context.Background()) // the nightly job runs for every person
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: func() time.Time { return time.Date(2026, 12, 12, 3, 45, 0, 0, time.UTC) }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	a := &app{store: st, lang: i18n.DE, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if err := a.evalRoutines(ctx, json.RawMessage(`[{"entity":"light.flur","action":"on","days":8,"scenes":[{}]}]`)); err != nil {
		t.Fatal(err)
	}
	var run func(context.Context, tools.Invocation) (string, error)
	for _, tl := range a.routineTools() {
		if tl.Name == "routine_dossiers" {
			run = tl.Run
		}
	}
	out, err := run(ctx, tools.Invocation{})
	if err != nil || !strings.Contains(out, `"id":1,"entity":"light.flur"`) || !strings.Contains(out, `"recorder_days":42`) {
		t.Fatalf("dossiers %s %v", out, err)
	}
	if d, ok := a.routineNight.get(1); !ok || d.Entity != "light.flur" {
		t.Errorf("tonight's dossier 1: %+v %v", d, ok)
	}
	if err := a.evalRoutines(ctx, json.RawMessage(`{"entity":`)); err == nil || !strings.Contains(err.Error(), `{\"entity\":`) {
		t.Errorf("a broken file: %v", err)
	}
	if err := a.evalRoutines(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := run(ctx, tools.Invocation{}); err == nil || !strings.Contains(err.Error(), "Home Assistant") {
		t.Errorf("without the eval's dossiers it searches: %v", err)
	}
}

// SJ-27 (the tools' part): the routines' tools hold every person's scenes,
// so a run without owner "alle" is refused and gets nothing.
func TestSJ27_TheRoutineToolsRefuseARunWithoutOwnerAlle(t *testing.T) {
	a := &app{lang: i18n.DE, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	for _, tl := range a.routineTools() {
		if tl.Name != "routine_dossiers" && tl.Name != "routine_found" {
			continue
		}
		if _, err := tl.Run(context.Background(), tools.Invocation{Args: json.RawMessage(`{}`)}); err == nil ||
			!strings.Contains(err.Error(), "owner: alle") {
			t.Errorf("%s without alle: %v", tl.Name, err)
		}
	}
}

// RO-23 (the trace): a search that fails leaves a warning with its error,
// not only the tool's error to the model.
func TestRO23_AFailedSearchLeavesAWarning(t *testing.T) {
	var log strings.Builder
	a := &app{lang: i18n.DE, log: slog.New(slog.NewTextHandler(&log, nil))} // no connection to Home Assistant
	for _, tl := range a.routineTools() {
		if tl.Name != "routine_dossiers" {
			continue
		}
		if _, err := tl.Run(tools.WithEveryone(context.Background()), tools.Invocation{Name: tl.Name}); err == nil {
			t.Error("the failed search gave no error")
		}
	}
	if got := log.String(); !strings.Contains(got, "level=WARN") || !strings.Contains(got, "the search failed") || !strings.Contains(got, errNoHA.Error()) {
		t.Errorf("log %q", got)
	}
}

// RO-30 Only what is exposed to Mira is searched; not knowing what is ends
// the search with an error instead of finding nothing.
func TestRO30_OnlyWhatIsExposedIsSearched(t *testing.T) {
	reg := structure.Registry{Entities: []haws.Entity{{EntityID: "light.flur"}, {EntityID: "switch.nicht_freigegeben"}},
		Exposed: map[string]bool{"light.flur": true}}
	if got := strings.Join(routineSwitched(structure.Build(reg)), ","); got != "light.flur" {
		t.Errorf("switched %s", got)
	}
	client, err := haws.New(haws.Options{URL: "http://127.0.0.1:1", Token: "x"}) // never connected
	if err != nil {
		t.Fatal(err)
	}
	a := &app{ha: client, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	a.structure = structure.NewCache(structure.Options{Source: routineRegistry{"light.flur"}, Logger: a.log})
	if _, err := a.structure.Rebuild(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := a.routineSearch(context.Background()); err == nil || !strings.Contains(err.Error(), "not known yet") {
		t.Errorf("without the integration's list: %v", err)
	}
}

// RO-27 A satellite's own parts are no candidates: its screen and the ring
// on a device that hangs off it are not among the entities the search asks
// the logbook for, a lamp in the same room is.
func TestRO27_ASatellitesOwnPartsAreNoCandidates(t *testing.T) {
	snap := structure.Build(structure.Registry{
		Devices: []haws.Device{{ID: "sat", AreaID: "flur"}, {ID: "ring", AreaID: "flur", ViaDeviceID: "sat"}, {ID: "lamp", AreaID: "flur"}},
		Entities: []haws.Entity{{EntityID: "assist_satellite.show", DeviceID: "sat"}, {EntityID: "light.show_screen", DeviceID: "sat"},
			{EntityID: "light.show_ring", DeviceID: "ring"}, {EntityID: "light.flur", DeviceID: "lamp"}, {EntityID: "switch.ohne_geraet"}, {EntityID: "switch.nicht_freigegeben"}},
		Exposed: map[string]bool{"assist_satellite.show": true, "light.show_screen": true, "light.show_ring": true, "light.flur": true,
			"switch.ohne_geraet": true},
	})
	if got := strings.Join(routineSwitched(snap), ","); got != "light.flur,switch.ohne_geraet" {
		t.Errorf("switched %s", got)
	}
}

// RO-25 (the calls' data): targets as an entity, a list, an area or a
// device, the position as a number or its text; what does not parse is an
// error without the data.
func TestRO25_ACoverCallsTargetsAndPosition(t *testing.T) {
	snap := structure.Snapshot{EntityArea: map[string]string{"cover.a": "bad", "cover.b": "flur", "light.a": "bad"},
		Entities: map[string]haws.Entity{"cover.a": {EntityID: "cover.a", DeviceID: "d1"}, "cover.b": {EntityID: "cover.b", DeviceID: "d2"},
			"light.a": {EntityID: "light.a", DeviceID: "d1"}}}
	for data, want := range map[string]string{
		`{"entity_id":"cover.a","position":20}`:               "cover.a 20",
		`{"entity_id":["cover.a","cover.b"],"position":"40"}`: "cover.a,cover.b 40",
		`{"entity_id":"cover.a, cover.b"}`:                    "cover.a,cover.b",
		`{"area_id":["bad"],"position":0}`:                    "cover.a 0",
		`{"device_id":"d2"}`:                                  "cover.b",
		`{"entity_id":"all"}`:                                 "cover.a,cover.b",
	} {
		c, err := coverCall(haws.ActionCall{Service: "x", Data: json.RawMessage(data)}, snap)
		got := strings.Join(c.EntityIDs, ",")
		if c.Position != nil {
			got += fmt.Sprintf(" %g", *c.Position)
		}
		if err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", data, got, err, want)
		}
	}
	if _, err := coverCall(haws.ActionCall{Data: json.RawMessage(`{"entity_id":4711}`)}, snap); err == nil || strings.Contains(err.Error(), "4711") {
		t.Errorf("data that does not parse: %v", err)
	}
}
