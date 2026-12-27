package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/routines"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/tasks"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// fakeTasks stands in for Mira's tasks: the house, the tasks saved and
// whether they are on.
type fakeTasks struct {
	house  routines.House
	saved  []tasks.Draft
	on     map[string]bool // id → on
	n      int
	failOn string // "enable", "delete", "save"
}

func (f *fakeTasks) House(context.Context) (routines.House, error) { return f.house, nil }

func (f *fakeTasks) SaveOff(_ context.Context, d tasks.Draft) (string, error) {
	if f.failOn == "save" {
		return "", errors.New("home assistant refused")
	}
	f.saved = append(f.saved, d)
	f.n++
	id := fmt.Sprintf("mira_task_%d", f.n)
	f.on[id] = false
	return id, nil
}

func (f *fakeTasks) Enable(_ context.Context, id string) error {
	if f.failOn == "enable" {
		return errors.New("home assistant away")
	}
	if _, ok := f.on[id]; !ok {
		return store.ErrNotFound
	}
	f.on[id] = true
	return nil
}

func (f *fakeTasks) Delete(_ context.Context, id string) error {
	if f.failOn == "delete" {
		return errors.New("home assistant away")
	}
	delete(f.on, id)
	return nil
}

// routineApp is an app with a store and the threads of routine-anbieten on
// a clock the test moves, and fake tasks.
func routineApp(t *testing.T, clk *clock.Fake) (*app, *fakeTasks, *bytes.Buffer) {
	t.Helper()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{RoutineSkill: nil})
	if len(problems) > 0 {
		t.Fatalf("skills: %+v", problems)
	}
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, nil))
	tk := &fakeTasks{on: map[string]bool{}, house: routines.House{Persons: map[string]string{"stefan": "person.stefan"}}}
	return &app{store: st, log: logger, lang: i18n.DE, routineTaskHooks: tk,
		threads: threads.New(threads.Options{Lang: i18n.DE, Store: st, Targets: loaded, Logger: logger, Clock: clk})}, tk, &log
}

func putRoutine(t *testing.T, a *app, key, person string, dr routines.Draft, at time.Time) {
	t.Helper()
	parts := strings.SplitN(key, "|", 3)
	if dr.Wording == "" {
		dr.Wording = "Du schaltest " + parts[0] + " jeden Tag."
	}
	if dr.Days == "" {
		dr.Days = "daily"
	}
	d, _ := json.Marshal(dr)
	if err := a.store.PutRoutine(context.Background(), store.FoundRoutine{Key: key, Entity: parts[0], Action: parts[1],
		Person: person, Draft: string(d), FoundAt: at}); err != nil {
		t.Fatal(err)
	}
}

// searched says that a night searched at that time; what it found is put
// into the store by putRoutine (decision 23).
func searched(a *app, at time.Time) { a.routineNight.set(nil, at) }

var atTime = routines.Draft{Trigger: routines.Trigger{Kind: "time", Time: "22:30"}}

func routine(t *testing.T, a *app, key string) store.FoundRoutine {
	t.Helper()
	r, err := a.store.Routine(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// answerOffer answers as Stefan on Telegram, for the routine of key.
func answerOffer(t *testing.T, a *app, tool, key string) (string, error) {
	t.Helper()
	for _, tl := range a.routineAnswerTools() {
		if tl.Name == tool {
			return tl.Run(context.Background(), tools.Invocation{SessionKey: "telegram:stefan", Person: "stefan", Place: "person:stefan",
				Channel: config.ChannelTelegram, Args: json.RawMessage(`{"key":"` + key + `"}`)})
		}
	}
	t.Fatalf("no tool %s", tool)
	return "", nil
}

// RO-08 A routine is offered in a message, with its task switched off:
// after the nightly job the code writes the routine's task (its trigger,
// conditions, the switching), it is saved switched off, and an entry to
// Stefan offers it in the night's words, leading to its thread
// for 12 hours. Another skill's job offers nothing.
func TestRO08_ARoutineIsOfferedInAMessageWithItsTaskSwitchedOff(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 3, 50, 0, 0, time.Local)
	a, tk, _ := routineApp(t, clock.NewFake(now))
	key := "light.flur|on|event:binary_sensor.haustuer → on"
	putRoutine(t, a, key, "stefan", routines.Draft{Trigger: routines.Trigger{Kind: "event", Event: "binary_sensor.haustuer → on"},
		Conditions: []string{"sun below horizon", "stefan home"}, Days: "workdays",
		Wording:  "Wenn du abends heimkommst, machst du gleich das Flurlicht an.",
		Proposal: "Ich würde es künftig einschalten, wenn die Haustür aufgeht und es dunkel ist; dann stehst du nicht im Finstern."}, now)
	searched(a, now)

	a.afterJob(ctx, "kurioses")
	if len(tk.saved) != 0 {
		t.Fatal("another skill's job offered")
	}
	a.afterJob(ctx, RoutineSkill)

	if len(tk.saved) != 1 {
		t.Fatalf("saved %v", tk.saved)
	}
	d := tk.saved[0]
	b, _ := json.Marshal(d.Automation)
	for _, want := range []string{`{"entity_id":"binary_sensor.haustuer","to":"on","trigger":"state"}`,
		`"entity_id":"sun.sun","state":"below_horizon"`, `"entity_id":"person.stefan","state":"home"`,
		`"weekday":["mon","tue","wed","thu","fri"]`, `{"action":"light.turn_on","target":{"entity_id":"light.flur"}}`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s in %s", want, b)
		}
	}
	if d.Title != "light.flur" || d.Summary != "Wenn binary_sensor.haustuer auf on wechselt, an Arbeitstagen." {
		t.Errorf("title %q, summary %q", d.Title, d.Summary)
	}
	r := routine(t, a, key)
	if r.Automation == "" || tk.on[r.Automation] || !r.OfferedAt.Equal(now) {
		t.Fatalf("routine %+v, tasks %v", r, tk.on)
	}
	th, err := a.store.GetThread(ctx, r.Thread)
	if err != nil || th.Target != RoutineSkill || th.Person != "stefan" || th.Fields[FieldRoutine] != key {
		t.Fatalf("thread %+v %v", th, err)
	}
	m, err := a.store.OpenMessageByDedupeKey(ctx, "routine:"+key)
	if err != nil || m.Receiver != "stefan" || m.ThreadID != th.ID || !m.ExpiresAt.Equal(now.Add(12*time.Hour)) ||
		m.Spoken != "Mir ist aufgefallen: Wenn du abends heimkommst, machst du gleich das Flurlicht an. "+
			"Ich würde es künftig einschalten, wenn die Haustür aufgeht und es dunkel ist; dann stehst du nicht im Finstern. Passt das?" {
		t.Errorf("entry %+v %v", m, err)
	}
}

// RO-09 At most one offer a day: the job ending again the same day offers
// no second routine; the next day the next one, to the house when it is
// nobody's.
func TestRO09_AtMostOneOfferADay(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 3, 50, 0, 0, time.Local)
	clk := clock.NewFake(now)
	a, tk, log := routineApp(t, clk)
	putRoutine(t, a, "light.flur|on|time", "stefan", atTime, now)
	putRoutine(t, a, "cover.wohnzimmer|closed|sunset", "", routines.Draft{Trigger: routines.Trigger{Kind: "sun", Sun: "sunset", Offset: 60}},
		now.Add(time.Minute))
	searched(a, now)

	a.afterJob(ctx, RoutineSkill)
	a.afterJob(ctx, RoutineSkill)
	if len(tk.saved) != 1 || !routine(t, a, "cover.wohnzimmer|closed|sunset").OfferedAt.IsZero() {
		t.Fatalf("a second offer the same day: %v", tk.saved)
	}
	if !strings.Contains(log.String(), "the next waits for tomorrow") {
		t.Error("the wait is not in the log")
	}
	// The next night finds it again.
	clk.Set(now.Add(24 * time.Hour))
	searched(a, clk.Now())
	putRoutine(t, a, "cover.wohnzimmer|closed|sunset", "", routines.Draft{Trigger: routines.Trigger{Kind: "sun", Sun: "sunset", Offset: 60}},
		clk.Now())
	a.afterJob(ctx, RoutineSkill)
	r := routine(t, a, "cover.wohnzimmer|closed|sunset")
	if !r.OfferedAt.Equal(now.Add(24*time.Hour)) || tk.saved[1].Summary != "60 Minuten nach sunset." {
		t.Fatalf("the next day: %+v %v", r, tk.saved)
	}
	if m, err := a.store.OpenMessageByDedupeKey(ctx, "routine:"+r.Key); err != nil || m.Receiver != store.ReceiverHouse {
		t.Errorf("the house's entry %+v %v", m, err)
	}
}

// RO-10 A yes switches the task on, a no deletes it and is kept: a failing
// switch leaves the offer open; the yes's task stays on through the next
// night; the no's routine is never offered again, found again or not.
func TestRO10_AYesSwitchesTheTaskOnANoDeletesIt(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 3, 50, 0, 0, time.Local)
	clk := clock.NewFake(now)
	a, tk, _ := routineApp(t, clk)
	yes, no := "light.flur|on|time", "light.kueche|on|time"
	putRoutine(t, a, yes, "stefan", atTime, now)
	putRoutine(t, a, no, "stefan", atTime, now.Add(time.Minute))
	searched(a, now)
	a.afterJob(ctx, RoutineSkill)
	ry := routine(t, a, yes)
	if ry.Automation == "" {
		t.Fatalf("offer %+v", ry)
	}

	tk.failOn = "enable"
	if _, err := answerOffer(t, a, "routine_accept", yes); err == nil || !strings.Contains(err.Error(), "away") {
		t.Fatalf("a failing switch: %v", err)
	}
	if th, _ := a.store.GetThread(ctx, ry.Thread); !store.ThreadOpen(th.State) || routine(t, a, yes).Answer != "" {
		t.Fatalf("the offer ended with a failing switch: %+v", th)
	}
	tk.failOn = ""
	if _, err := answerOffer(t, a, "routine_accept", yes); err != nil {
		t.Fatal(err)
	}
	if !tk.on[ry.Automation] || routine(t, a, yes).Answer != store.RoutineYes {
		t.Errorf("yes: tasks %v, routine %+v", tk.on, routine(t, a, yes))
	}
	if th, _ := a.store.GetThread(ctx, ry.Thread); store.ThreadOpen(th.State) {
		t.Errorf("the yes's offer is still open: %+v", th)
	}

	clk.Set(now.Add(24 * time.Hour))
	searched(a, clk.Now())
	putRoutine(t, a, no, "stefan", atTime, clk.Now())
	a.afterJob(ctx, RoutineSkill)
	rn := routine(t, a, no)
	if rn.Automation == "" || !tk.on[ry.Automation] {
		t.Fatalf("the second offer %+v; the yes's task %v", rn, tk.on)
	}
	if _, err := answerOffer(t, a, "routine_decline", no); err != nil {
		t.Fatal(err)
	}
	if _, ok := tk.on[rn.Automation]; ok {
		t.Error("the no's task is still there")
	}
	if r := routine(t, a, no); r.Answer != store.RoutineNo || r.Automation != "" {
		t.Errorf("no: %+v", r)
	}
	if _, err := answerOffer(t, a, "routine_decline", no); err == nil {
		t.Error("an answered offer answered again")
	}
	// Found again by a later night: never offered again.
	clk.Set(now.Add(72 * time.Hour))
	searched(a, clk.Now())
	putRoutine(t, a, no, "stefan", atTime, clk.Now())
	a.afterJob(ctx, RoutineSkill)
	if len(tk.saved) != 2 {
		t.Errorf("saved again: %v", tk.saved)
	}
}

// RO-16 A no holds for the routine, not for the entity; an unanswered offer
// comes again: routine_found refuses the hall light at 19:00 after its no
// but keeps it on the front door's event; the living room light's offer
// nobody answered has its task deleted after 12 hours, and once the night
// finds it again it is offered again. A routine whose task cannot be
// written is kept as cannot and the next is offered.
func TestRO16_ANoHoldsForTheRoutineAnUnansweredOfferComesAgain(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 3, 50, 0, 0, time.Local)
	clk := clock.NewFake(now)
	a, tk, _ := routineApp(t, clk)
	putRoutine(t, a, "light.flur|on|time", "stefan", atTime, now)
	if err := a.store.RoutineAnswered(ctx, "light.flur|on|time", store.RoutineNo); err != nil {
		t.Fatal(err)
	}
	door := "binary_sensor.haustuer → on"
	a.routineNight.set([]routines.Dossier{{Entity: "light.flur", Action: "on", Persons: map[string]int{"stefan": 6},
		Before: []routines.Event{{Event: door, Scenes: 6}}, Answered: []string{"no: time"}, Scenes: make([]routines.Scene, 6)}}, now.Add(-2*time.Hour))
	if _, err := a.routineFound(ctx, json.RawMessage(`{"dossier":1,"trigger":{"kind":"time","time":"19:00"},"days":"daily","wording":"x","proposal":"p"}`)); err == nil ||
		!strings.Contains(err.Error(), "answered already") {
		t.Errorf("the declined routine kept again: %v", err)
	}
	if _, err := a.routineFound(ctx, json.RawMessage(`{"dossier":1,"trigger":{"kind":"event","event":"`+door+`"},"days":"daily","wording":"x","proposal":"p"}`)); err != nil {
		t.Errorf("the same light on another trigger: %v", err)
	}

	living := "light.wohnzimmer|off|time"
	putRoutine(t, a, living, "anna", atTime, now.Add(-time.Hour))
	a.afterJob(ctx, RoutineSkill)
	first := routine(t, a, living)
	if first.Automation == "" {
		t.Fatalf("not offered: %+v", first)
	}
	// The next night: the offer's 12 hours are over, its task goes; not
	// found again, it is not offered again; the hall light on the door is,
	// found again.
	clk.Set(now.Add(24 * time.Hour))
	searched(a, clk.Now())
	if _, err := a.store.Routine(ctx, "light.flur|on|event:"+door); err != nil {
		t.Fatal(err)
	}
	putRoutine(t, a, "light.flur|on|event:"+door, "stefan", routines.Draft{Trigger: routines.Trigger{Kind: "event", Event: door}}, clk.Now())
	a.afterJob(ctx, RoutineSkill)
	if r := routine(t, a, living); r.Automation != "" || r.Answer != "" {
		t.Fatalf("the unanswered task: %+v", r)
	}
	if _, ok := tk.on[first.Automation]; ok {
		t.Error("the unanswered offer's task is still there")
	}
	if r := routine(t, a, "light.flur|on|event:"+door); r.OfferedAt.IsZero() {
		t.Errorf("the hall light on the door not offered: %+v", r)
	}
	// Found again, it comes again the night after.
	searched(a, now.Add(47*time.Hour))
	putRoutine(t, a, living, "anna", atTime, now.Add(47*time.Hour))
	clk.Set(now.Add(48 * time.Hour))
	a.afterJob(ctx, RoutineSkill)
	if r := routine(t, a, living); !r.OfferedAt.Equal(now.Add(48 * time.Hour)) {
		t.Errorf("found again, not offered again: %+v", r)
	}

	// No task can be written (a person Mira has no entity for): kept as
	// cannot, the next one offered.
	searched(a, now.Add(49*time.Hour))
	putRoutine(t, a, "switch.pumpe|on|time", "", routines.Draft{Trigger: routines.Trigger{Kind: "time", Time: "07:00"},
		Conditions: []string{"ben home"}}, now.Add(49*time.Hour))
	putRoutine(t, a, "fan.bad|on|time", "", atTime, now.Add(50*time.Hour))
	clk.Set(now.Add(72 * time.Hour))
	a.afterJob(ctx, RoutineSkill)
	if r := routine(t, a, "switch.pumpe|on|time"); r.Answer != store.RoutineCannot {
		t.Errorf("cannot: %+v", r)
	}
	if r := routine(t, a, "fan.bad|on|time"); !r.OfferedAt.Equal(now.Add(72 * time.Hour)) {
		t.Errorf("the next one not offered: %+v", r)
	}

	// Saving fails: the routine waits for the next night, not cannot.
	searched(a, now.Add(73*time.Hour))
	putRoutine(t, a, "switch.ac|on|time", "", atTime, now.Add(73*time.Hour))
	tk.failOn = "save"
	clk.Set(now.Add(96 * time.Hour))
	a.afterJob(ctx, RoutineSkill)
	if r := routine(t, a, "switch.ac|on|time"); r.Answer != "" || !r.OfferedAt.IsZero() {
		t.Errorf("a failing save: %+v", r)
	}
	tk.failOn = ""
	clk.Set(now.Add(120 * time.Hour))
	searched(a, clk.Now())
	putRoutine(t, a, "switch.ac|on|time", "", atTime, clk.Now())
	a.afterJob(ctx, RoutineSkill)
	if r := routine(t, a, "switch.ac|on|time"); r.Automation == "" {
		t.Errorf("not offered the night after a failing save: %+v", r)
	}
}

// RO-24 Only what the last search found is offered: a routine of last week
// that waits is not, tonight's is; found again, the old one is offered. A
// service that has not searched since its start offers nothing.
func TestRO24_OnlyWhatTheLastSearchFoundIsOffered(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 3, 50, 0, 0, time.Local)
	clk := clock.NewFake(now)
	a, _, _ := routineApp(t, clk)
	old, tonight := "cover.kueche|open|time", "light.flur|on|time"
	putRoutine(t, a, old, "", atTime, now.Add(-7*24*time.Hour))
	a.afterJob(ctx, RoutineSkill)
	if r := routine(t, a, old); !r.OfferedAt.IsZero() {
		t.Fatalf("offered without a search: %+v", r)
	}
	searched(a, now.Add(-time.Minute))
	putRoutine(t, a, tonight, "", atTime, now)
	a.afterJob(ctx, RoutineSkill)
	if r := routine(t, a, old); !r.OfferedAt.IsZero() {
		t.Errorf("last week's routine offered: %+v", r)
	}
	if r := routine(t, a, tonight); r.OfferedAt.IsZero() {
		t.Errorf("tonight's routine not offered: %+v", r)
	}
	clk.Set(now.Add(24 * time.Hour))
	searched(a, clk.Now())
	putRoutine(t, a, old, "", atTime, clk.Now())
	a.afterJob(ctx, RoutineSkill)
	if r := routine(t, a, old); r.OfferedAt.IsZero() {
		t.Errorf("found again, not offered: %+v", r)
	}
}

// routineRegistry is a house with these entities.
type routineRegistry []string

func (routineRegistry) Areas(context.Context) ([]haws.Area, error)     { return nil, nil }
func (routineRegistry) Devices(context.Context) ([]haws.Device, error) { return nil, nil }
func (routineRegistry) Labels(context.Context) ([]haws.Label, error)   { return nil, nil }
func (routineRegistry) Floors(context.Context) ([]haws.Floor, error)   { return nil, nil }
func (r routineRegistry) Entities(context.Context) ([]haws.Entity, error) {
	var out []haws.Entity
	for _, id := range r {
		out = append(out, haws.Entity{EntityID: id})
	}
	return out, nil
}

// RO-17 The table of routines is cleaned up: a routine without an answer
// not found for 6 weeks goes, a declined one as old stays; one whose light
// is gone from Home Assistant goes after the night's job, a declined one
// too, with a task waiting for its answer.
func TestRO17_TheTableOfRoutinesIsCleanedUp(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 3, 50, 0, 0, time.Local)
	a, tk, _ := routineApp(t, clock.NewFake(now))
	old := now.Add(-43 * 24 * time.Hour)
	putRoutine(t, a, "light.alt|on|time", "", atTime, old)
	putRoutine(t, a, "light.nein|on|time", "", atTime, old)
	putRoutine(t, a, "light.frisch|on|time", "", atTime, now.Add(-time.Hour))
	if err := a.store.RoutineAnswered(ctx, "light.nein|on|time", store.RoutineNo); err != nil {
		t.Fatal(err)
	}
	p, err := a.store.PruneFinished(ctx)
	if err != nil || p.Routines != 1 {
		t.Fatalf("pruned %+v %v", p, err)
	}
	left, _ := a.store.Routines(ctx)
	var keys []string
	for _, r := range left {
		keys = append(keys, r.Key)
	}
	if strings.Join(keys, ",") != "light.nein|on|time,light.frisch|on|time" {
		t.Errorf("left %v", keys)
	}

	// light.nein and light.frisch are gone from the house; light.frisch
	// had an offer waiting.
	a.structure = structure.NewCache(structure.Options{Source: routineRegistry{"light.wohnzimmer"}, Logger: a.log})
	if _, err := a.structure.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
	tk.on["mira_task_9"] = false
	if err := a.store.RoutineOffered(ctx, "light.frisch|on|time", "t1", "mira_task_9", now); err != nil {
		t.Fatal(err)
	}
	a.afterJob(ctx, RoutineSkill)
	if left, _ := a.store.Routines(ctx); len(left) != 0 {
		t.Errorf("routines of entities gone: %+v", left)
	}
	if _, ok := tk.on["mira_task_9"]; ok {
		t.Error("the task of a gone entity's offer is still there")
	}
}
