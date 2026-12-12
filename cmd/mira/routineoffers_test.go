package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/routines"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// routineApp is an app with a store on a clock the test moves, and the
// threads of routine-anbieten.
func routineApp(t *testing.T, clk *clock.Fake) (*app, *bytes.Buffer) {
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
	return &app{store: st, log: logger, lang: i18n.DE,
		threads: threads.New(threads.Options{Lang: i18n.DE, Store: st, Targets: loaded, Logger: logger,
			Clock: clk})}, &log
}

func putRoutine(t *testing.T, a *app, key, entity, action, person string, voice bool, at time.Time) {
	t.Helper()
	d, _ := json.Marshal(routines.Draft{Trigger: routines.Trigger{Kind: "time", Time: "22:30"}, Days: "daily",
		Wording: "Du machst fast jeden Abend um halb elf " + entity + " aus.", Offer: "Soll ich dich künftig fragen?",
		Question: "Soll ich es ausmachen?"})
	if err := a.store.PutRoutine(context.Background(), store.FoundRoutine{Key: key, Entity: entity, Action: action,
		Person: person, Voice: voice, Draft: string(d), FoundAt: at, Moment: "22:32", MomentMinutes: 30}); err != nil {
		t.Fatal(err)
	}
}

// RO-07 A turn that repeats a routine may offer it: Anna's switching of the
// living room light within the routine's moment gets its line and opens the
// skill; out of the moment, by another person or on another action it gets
// none; routine_offer starts the offer's thread where a thread of Anna's
// turn lives (the threads' Assignment), and after
// it the line does not come again.
func TestRO07_ATurnThatRepeatsARoutineMayOfferIt(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 22, 40, 0, 0, time.Local)
	a, _ := routineApp(t, clock.NewFake(now))
	key := "light.wohnzimmer|off|time"
	putRoutine(t, a, key, "light.wohnzimmer", "off", "anna", true, now.Add(-19*time.Hour))
	ts := &tools.TurnState{SessionKey: "voice:v1", Person: "anna", Channel: config.ChannelVoice}
	if _, err := a.store.UpsertSession(ctx, store.Session{Key: "voice:v1", Channel: string(config.ChannelVoice)}, time.Hour); err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct {
		person, action string
		at             time.Time
	}{
		"out of its moment": {"anna", "off", now.Add(-2 * time.Hour)},
		"another person":    {"stefan", "off", now},
		"another action":    {"anna", "on", now},
	} {
		if line := a.routineHint(ctx, &tools.TurnState{SessionKey: "voice:x", Person: c.person}, "light.wohnzimmer", c.action, c.at); line != "" {
			t.Errorf("%s: %q", name, line)
		}
	}
	line := a.routineHint(ctx, ts, "light.wohnzimmer", "off", now)
	if !strings.Contains(line, "um halb elf light.wohnzimmer aus") || !strings.Contains(line, `"`+key+`"`) ||
		!strings.Contains(line, "Soll ich dich künftig fragen?") {
		t.Fatalf("line %q", line)
	}
	if open, _ := a.store.SessionSkills(ctx, "voice:v1"); len(open) != 1 || open[0] != RoutineSkill {
		t.Errorf("skills opened %v", open)
	}
	inv := tools.Invocation{SessionKey: "voice:v1", Person: "anna", Channel: config.ChannelVoice,
		Args: json.RawMessage(`{"key":"` + key + `"}`)}
	out, err := a.routineOfferTool().Run(ctx, inv)
	if err != nil || !strings.Contains(out, "Soll ich dich künftig fragen?") {
		t.Fatalf("routine_offer %q %v", out, err)
	}
	r, _ := a.store.Routine(ctx, key)
	th, err := a.store.GetThread(ctx, r.Thread)
	if err != nil || th.Target != RoutineSkill || th.Place != a.threads.StartPlace(ctx, inv, RoutineSkill) || th.Person != "anna" || th.Fields[FieldRoutine] != key || !r.OfferedAt.Equal(now) {
		t.Fatalf("thread %+v %v, routine %+v", th, err, r)
	}
	if line := a.routineHint(ctx, ts, "light.wohnzimmer", "off", now); line != "" {
		t.Errorf("offered, the line comes again: %q", line)
	}
}

// RO-08 A routine by hand is offered in a message: after the nightly job,
// an entry to Stefan offers it, leading to its thread, which waits for the
// answer; a voice routine is not offered so.
func TestRO08_ARoutineByHandIsOfferedInAMessage(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 3, 50, 0, 0, time.Local)
	a, _ := routineApp(t, clock.NewFake(now))
	putRoutine(t, a, "light.wohnzimmer|off|time", "light.wohnzimmer", "off", "anna", true, now.Add(-time.Hour))
	putRoutine(t, a, "light.flur|on|time", "light.flur", "on", "stefan", false, now)

	a.afterJob(ctx, "kurioses")
	if last, _ := a.store.LastRoutineOffer(ctx); !last.IsZero() {
		t.Fatal("another skill's job offered")
	}
	a.afterJob(ctx, RoutineSkill)

	r, _ := a.store.Routine(ctx, "light.flur|on|time")
	th, err := a.store.GetThread(ctx, r.Thread)
	if err != nil || th.Target != RoutineSkill || th.Person != "stefan" || th.Fields[FieldRoutine] != r.Key || th.State == store.ThreadDone {
		t.Fatalf("thread %+v %v", th, err)
	}
	m, err := a.store.OpenMessageByDedupeKey(ctx, "routine:light.flur|on|time")
	if err != nil || m.Receiver != "stefan" || m.ThreadID != th.ID ||
		!strings.HasPrefix(m.Spoken, "Mir ist aufgefallen: Du machst fast jeden Abend") ||
		!m.ExpiresAt.Equal(now.Add(7*24*time.Hour)) {
		t.Errorf("message %+v %v", m, err)
	}
	if v, _ := a.store.Routine(ctx, "light.wohnzimmer|off|time"); !v.OfferedAt.IsZero() {
		t.Error("a voice routine offered in an entry")
	}
}

// RO-09 At most one offer a day: a second routine by hand waits for the
// next day, and a voice routine on the same day is not offered either.
func TestRO09_AtMostOneOfferADay(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 3, 50, 0, 0, time.Local)
	clk := clock.NewFake(now)
	a, log := routineApp(t, clk)
	putRoutine(t, a, "light.flur|on|time", "light.flur", "on", "stefan", false, now)
	putRoutine(t, a, "cover.wohnzimmer|closed|time", "cover.wohnzimmer", "closed", "", false, now.Add(time.Minute))
	putRoutine(t, a, "light.wohnzimmer|off|time", "light.wohnzimmer", "off", "anna", true, now)

	a.afterJob(ctx, RoutineSkill)
	a.afterJob(ctx, RoutineSkill)
	if r, _ := a.store.Routine(ctx, "cover.wohnzimmer|closed|time"); !r.OfferedAt.IsZero() {
		t.Fatal("a second offer the same day")
	}
	if !strings.Contains(log.String(), "the next waits for tomorrow") {
		t.Error("the wait is not in the log")
	}
	evening := time.Date(2026, 12, 12, 22, 35, 0, 0, time.Local)
	if line := a.routineHint(ctx, &tools.TurnState{SessionKey: "voice:v1", Person: "anna"}, "light.wohnzimmer", "off", evening); line != "" {
		t.Errorf("a voice offer the same day: %q", line)
	}

	now = now.Add(24 * time.Hour)
	clk.Set(now)
	a.afterJob(ctx, RoutineSkill)
	r, _ := a.store.Routine(ctx, "cover.wohnzimmer|closed|time")
	if !r.OfferedAt.Equal(now) {
		t.Fatalf("the next day: %+v", r)
	}
	if m, err := a.store.OpenMessageByDedupeKey(ctx, "routine:"+r.Key); err != nil || m.Receiver != store.ReceiverHouse || m.ThreadID != r.Thread {
		t.Errorf("the house's entry %+v %v", m, err)
	}
}

// An eval scenario's routines found (docs/spec/evals.md, Routines) are kept
// at its reset, with their moment and draft.
func TestEvalRoutinesFound(t *testing.T) {
	ctx := context.Background()
	a, _ := routineApp(t, clock.NewFake(time.Date(2026, 12, 12, 21, 5, 0, 0, time.Local)))
	err := a.evalRoutines(ctx, nil, json.RawMessage(`[{"key":"light.bed_light|on|time","entity":"light.bed_light","action":"on",
		"voice":true,"moment":"21:05","moment_minutes":30,"draft":{"wording":"w","offer":"o"}}]`))
	if err != nil {
		t.Fatal(err)
	}
	r, err := a.store.Routine(ctx, "light.bed_light|on|time")
	if err != nil || !r.Voice || r.Moment != "21:05" || r.MomentMinutes != 30 || !strings.Contains(r.Draft, `"offer":"o"`) {
		t.Errorf("%+v %v", r, err)
	}
	if err := a.evalRoutines(ctx, nil, json.RawMessage(`[{"key":`)); err == nil {
		t.Error("broken routines taken")
	}
}

// RO-10 A yes drafts an asking task, a no is kept, later waits: three
// offers in entries, each answered in a turn that reads it. The yes saves
// the asking task (mira.ask with the question, at Stefan's) and ends the
// offer as done; a failing save leaves the offer open; the no is kept and
// never offered again; "später" is offered again after 14 days.
func TestRO10_AYesDraftsAnAskingTaskANoIsKeptLaterWaits(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 3, 50, 0, 0, time.Local)
	clk := clock.NewFake(now)
	a, _ := routineApp(t, clk)
	var saved []map[string]any
	fail := true
	a.routineTaskHooks = routineTaskHooks{
		house: func(context.Context) (routines.House, error) { return routines.House{}, nil },
		save: func(_ context.Context, cfg map[string]any) error {
			if fail {
				return errors.New("home assistant refused")
			}
			saved = append(saved, cfg)
			return nil
		},
	}
	keys := []string{"light.flur|on|time", "light.kueche|on|time", "light.bad|on|time"}
	for i, k := range keys {
		entity, _, _ := strings.Cut(k, "|")
		putRoutine(t, a, k, entity, "on", "stefan", false, now.Add(time.Duration(i)*time.Minute))
	}
	answer := func(tool string, key string, args string) (string, error) {
		for _, tl := range a.routineAnswerTools() {
			if tl.Name == tool {
				inv := tools.Invocation{SessionKey: "telegram:stefan", Person: "stefan", Place: "person:stefan", Channel: config.ChannelTelegram,
					Args: json.RawMessage(`{"key":"` + key + `"` + args + `}`)}
				return tl.Run(ctx, inv)
			}
		}
		t.Fatalf("no tool %s", tool)
		return "", nil
	}
	offerNext := func() store.FoundRoutine {
		t.Helper()
		before, _ := a.store.LastRoutineOffer(ctx)
		a.afterJob(ctx, RoutineSkill)
		for _, k := range keys {
			r, _ := a.store.Routine(ctx, k)
			if r.OfferedAt.After(before) {
				return r
			}
		}
		t.Fatal("nothing offered")
		return store.FoundRoutine{}
	}

	// The yes; the save fails first, the offer stays open.
	r := offerNext()
	if _, err := answer("routine_accept", r.Key, ""); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("a failing save: %v", err)
	}
	if th, _ := a.store.GetThread(ctx, r.Thread); !store.ThreadOpen(th.State) {
		t.Fatalf("the offer ended with a failing save: %+v", th)
	}
	fail = false
	if out, err := answer("routine_accept", r.Key, ""); err != nil || !strings.Contains(out, "Soll ich es ausmachen?") {
		t.Fatalf("yes: %q %v", out, err)
	}
	if len(saved) != 1 {
		t.Fatalf("saved %v", saved)
	}
	b, _ := json.Marshal(saved[0])
	for _, want := range []string{`"action":"mira.ask"`, `"person":"stefan"`, `"question":"Soll ich es ausmachen?"`,
		`"action":"light.turn_on"`, `"at":"22:30:00"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s in %s", want, b)
		}
	}
	if th, _ := a.store.GetThread(ctx, r.Thread); store.ThreadOpen(th.State) {
		t.Errorf("the offer is still open: %+v", th)
	}

	// The no, the next day.
	clk.Set(now.Add(24 * time.Hour))
	no := offerNext()
	if _, err := answer("routine_decline", no.Key, ""); err != nil {
		t.Fatal(err)
	}
	// "Später", the day after.
	clk.Set(now.Add(48 * time.Hour))
	later := offerNext()
	if _, err := answer("routine_decline", later.Key, `,"later":true`); err != nil {
		t.Fatal(err)
	}
	if r, _ := a.store.Routine(ctx, later.Key); r.Answer != store.RoutineLater || !r.AgainAt.Equal(now.Add(16*24*time.Hour)) {
		t.Fatalf("later %+v", r)
	}
	// Two weeks less a day: nothing to offer; then the later one, never the no.
	clk.Set(now.Add(15 * 24 * time.Hour))
	a.afterJob(ctx, RoutineSkill)
	if last, _ := a.store.LastRoutineOffer(ctx); !last.Equal(now.Add(48 * time.Hour)) {
		t.Fatalf("offered before the wait was over: %v", last)
	}
	clk.Set(now.Add(16 * 24 * time.Hour))
	if again := offerNext(); again.Key != later.Key {
		t.Errorf("offered again: %s", again.Key)
	}
	if r, _ := a.store.Routine(ctx, no.Key); r.Answer != store.RoutineNo || !r.OfferedAt.Equal(now.Add(24*time.Hour)) {
		t.Errorf("the no: %+v", r)
	}
}
