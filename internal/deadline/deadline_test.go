package deadline

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/todo"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/deadlines.md, step 3: frist_anlegen, fristen, and the to-do
// when the thread ends, against the shipped skill fristen, Mira's store and
// threads, and Home Assistant's to-do actions faked.

// fristenSkill is the shipped skill.
func fristenSkill(t *testing.T) skills.Skill {
	t.Helper()
	all, _ := skills.Load([]string{"../../skills"}, map[string]map[string]any{Skill: nil})
	for _, sk := range all {
		if sk.Name == Skill {
			return sk
		}
	}
	t.Fatal("the skill fristen did not load")
	return skills.Skill{}
}

type action struct {
	service string
	data    map[string]any
}

type env struct {
	st    *store.Store
	clk   *clock.Fake
	m     *threads.Manager
	d     *Deadlines
	th    Threads
	mu    sync.Mutex
	items []todo.NewItem
	acts  []action
	// createErr and actErr make todo.create and Home Assistant's actions fail.
	createErr, actErr error
	ended             chan store.Thread
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{clk: clock.NewFake(now), ended: make(chan store.Thread, 16)}
	var err error
	e.st, err = store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: e.clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.st.Close() })
	store.SetTakers(map[string]string{store.KindDeadline: Skill})
	e.m = threads.New(threads.Options{Lang: i18n.DE, Store: e.st, Targets: []skills.Skill{fristenSkill(t)}, Clock: e.clk,
		CodeStarted: []string{Skill},
		Ended: func(ctx context.Context, th store.Thread) {
			e.d.Ended(ctx, th)
			e.ended <- th
		}})
	e.th = e.m
	e.d = New(Options{Lang: i18n.DE, Location: berlin, Clock: e.clk, Store: e.st, Threads: lateThreads{e},
		Create: func(_ context.Context, n todo.NewItem) (todo.List, error) {
			e.mu.Lock()
			defer e.mu.Unlock()
			if e.createErr != nil {
				return todo.List{}, e.createErr
			}
			e.items = append(e.items, n)
			return todo.List{Entity: "todo.anna", Name: "Anna"}, nil
		},
		Act: func(_ context.Context, domain, service string, data map[string]any) error {
			e.mu.Lock()
			defer e.mu.Unlock()
			if domain != "todo" {
				t.Errorf("action %s.%s", domain, service)
			}
			e.acts = append(e.acts, action{service, data})
			return e.actErr
		}})
	return e
}

// lateThreads lets a test swap the threads the deadlines use.
type lateThreads struct{ e *env }

func (l lateThreads) StartHere(ctx context.Context, inv tools.Invocation, b threads.Begin) (store.Thread, error) {
	return l.e.th.StartHere(ctx, inv, b)
}
func (l lateThreads) StartPlace(ctx context.Context, inv tools.Invocation, target string) string {
	return l.e.th.StartPlace(ctx, inv, target)
}
func (l lateThreads) TurnPlaces(ctx context.Context, inv tools.Invocation) []string {
	return l.e.th.TurnPlaces(ctx, inv)
}
func (l lateThreads) CancelThread(ctx context.Context, id string) error {
	return l.e.th.CancelThread(ctx, id)
}

// turn is a voice turn at the fake Show in the bedroom: Anna's, or with
// person "" an unknown voice's.
func (e *env) turn(t *testing.T, key, person string) tools.Invocation {
	t.Helper()
	if _, err := e.st.UpsertSession(context.Background(), store.Session{Key: key, Channel: string(config.ChannelVoice),
		ConversationID: key, AreaID: "schlafzimmer", DeviceID: "show"}, time.Hour); err != nil {
		t.Fatal(err)
	}
	inv := tools.Invocation{SessionKey: key, Channel: config.ChannelVoice, Person: person, Area: "schlafzimmer", DeviceID: "show"}
	if person != "" {
		inv.Place = "person:" + person
	} else {
		inv.Place = "area:schlafzimmer"
	}
	return inv
}

func (e *env) call(t *testing.T, inv tools.Invocation, name string, args any) (string, error) {
	t.Helper()
	raw, _ := json.Marshal(args)
	inv.Args = raw
	for _, tool := range e.d.Tools() {
		if tool.Name == name {
			if tool.Skill != Skill {
				t.Errorf("%s belongs to %q", name, tool.Skill)
			}
			return tool.Run(context.Background(), inv)
		}
	}
	t.Fatalf("no tool %s", name)
	return "", nil
}

var handy = Input{What: "Handyvertrag kündigen", End: "2027-06-15", Notice: "3 Monate"}

func (e *env) open(t *testing.T) []store.Thread {
	t.Helper()
	all, err := e.st.OpenThreads(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func (e *env) scheduled(t *testing.T) []store.Message {
	t.Helper()
	list, err := e.st.ScheduledMessages(context.Background(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func (e *env) actions() []action {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]action(nil), e.acts...)
}

func TestDL14_FristAnlegenSetsUpTheToDoTheRestingThreadAndThreeReminders(t *testing.T) {
	e := newEnv(t)
	out, err := e.call(t, e.turn(t, "voice:1", "anna"), ToolSetUp, handy)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Montag, 15. März 2027", "Anna", "Montag, 1. März 2027", "Montag, 8. März 2027", "9 Uhr"} {
		if !strings.Contains(out, want) {
			t.Errorf("answer %q lacks %q", out, want)
		}
	}
	// The to-do: what, the last day, the end in its description.
	if len(e.items) != 1 || e.items[0].Item != "Handyvertrag kündigen" || !e.items[0].Due.Equal(day("2027-03-15")) ||
		e.items[0].Person != "anna" || !strings.Contains(e.items[0].Description, "15. Juni 2027") {
		t.Fatalf("to-do %+v", e.items)
	}
	// The thread: Anna's, resting until the first reminder, open until the
	// last day is over, its plan with one box.
	open := e.open(t)
	if len(open) != 1 {
		t.Fatalf("%d threads", len(open))
	}
	th := open[0]
	if th.Target != Skill || th.Place != "person:anna" || !th.RestsUntil.Equal(at9("2027-03-01")) ||
		!th.ExpiresAt.Equal(day("2027-03-16")) || th.Fields["list"] != "todo.anna" || th.Fields["item"] != "Handyvertrag kündigen" {
		t.Fatalf("thread %+v", th)
	}
	var c struct{ Plan string }
	_ = json.Unmarshal(th.Content, &c)
	if !strings.Contains(c.Plan, "- [ ] erledigt") || !strings.Contains(c.Plan, "Kündigungsfrist: 3 Monate") {
		t.Fatalf("plan:\n%s", c.Plan)
	}
	// Three reminders of kind deadline, in the bedroom at the Show, each
	// with the days left and the next one.
	list := e.scheduled(t)
	if len(list) != 3 {
		t.Fatalf("%d reminders", len(list))
	}
	wants := []struct {
		at         time.Time
		says, next string
	}{
		{at9("2027-03-01"), "noch 14 Tage", "Nächste Erinnerung: Montag, 8. März 2027"},
		{at9("2027-03-08"), "noch 7 Tage", "Nächste Erinnerung: Montag, 15. März 2027"},
		{at9("2027-03-15"), "heute ist der letzte Tag", "letzte Erinnerung"},
	}
	for i, m := range list {
		w := wants[i]
		if m.Kind != store.KindDeadline || m.ThreadID != th.ID || m.Receiver != "anna" || !m.DeliverAt.Equal(w.at) ||
			m.AreaID != "schlafzimmer" || m.OriginDevice != "show" || !strings.Contains(m.Spoken, w.says) ||
			!strings.Contains(m.Spoken, w.next) || !strings.Contains(m.Spoken, "Ist es erledigt?") {
			t.Errorf("reminder %d: %+v", i, m)
		}
	}
}

func TestDL15_WhoseItIsAndWhereItIsSaid(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	// From Anna's chat: no room, so it is sent privately.
	if _, err := e.st.UpsertSession(ctx, store.Session{Key: "telegram:anna", Channel: string(config.ChannelTelegram),
		ConversationID: "anna"}, time.Hour); err != nil {
		t.Fatal(err)
	}
	chat := tools.Invocation{SessionKey: "telegram:anna", Channel: config.ChannelTelegram, Person: "anna", Place: "person:anna"}
	if _, err := e.call(t, chat, ToolSetUp, handy); err != nil {
		t.Fatal(err)
	}
	for _, m := range e.scheduled(t) {
		if m.AreaID != "" || m.Receiver != "anna" {
			t.Fatalf("from the chat: %+v", m)
		}
	}
	// An unknown voice: the room's thread, the house's reminders, said there.
	if _, err := e.call(t, e.turn(t, "voice:x", ""), ToolSetUp, Input{What: "Fitnessstudio kündigen", LastDay: "2027-01-31"}); err != nil {
		t.Fatal(err)
	}
	var room store.Thread
	for _, th := range e.open(t) {
		if th.Fields["what"] == "Fitnessstudio kündigen" {
			room = th
		}
	}
	if room.Place != "area:schlafzimmer" {
		t.Fatalf("an unknown voice's deadline at %q", room.Place)
	}
	for _, m := range e.scheduled(t) {
		if m.ThreadID == room.ID && (m.Receiver != store.ReceiverHouse || m.AreaID != "schlafzimmer") {
			t.Fatalf("an unknown voice's reminder: %+v", m)
		}
	}
	// No owner at all: refused, nothing set up.
	e.th = noPlace{e.m}
	before := len(e.items)
	if _, err := e.call(t, tools.Invocation{}, ToolSetUp, handy); err == nil || !strings.Contains(err.Error(), "für wen") {
		t.Fatalf("without an owner: %v", err)
	}
	if len(e.items) != before {
		t.Fatal("a to-do without an owner")
	}
}

// noPlace is a turn without a place.
type noPlace struct{ *threads.Manager }

func (noPlace) StartPlace(context.Context, tools.Invocation, string) string { return "" }

func TestDL16_TheSameThingAgainReplacesIt(t *testing.T) {
	e := newEnv(t)
	inv := e.turn(t, "voice:1", "anna")
	if _, err := e.call(t, inv, ToolSetUp, handy); err != nil {
		t.Fatal(err)
	}
	first := e.open(t)[0]
	out, err := e.call(t, inv, ToolSetUp, Input{What: "  handyvertrag  KÜNDIGEN", End: "2027-07", Notice: "3 Monate"})
	if err != nil || !strings.Contains(out, "ersetzt") {
		t.Fatalf("again: %q %v", out, err)
	}
	if got, _ := e.st.GetThread(context.Background(), first.ID); got.State != store.ThreadCancelled {
		t.Fatalf("the first one is %s", got.State)
	}
	// Its to-do went before the new one came; its reminders went with it.
	if acts := e.actions(); len(acts) != 1 || acts[0].service != "remove_item" || acts[0].data["item"] != "Handyvertrag kündigen" {
		t.Fatalf("actions %+v", acts)
	}
	list := e.scheduled(t)
	if len(list) != 3 || list[0].ThreadID == first.ID {
		t.Fatalf("%d reminders, the first of thread %s", len(list), list[0].ThreadID)
	}
	if !e.items[1].Due.Equal(day("2027-04-30")) {
		t.Fatalf("the new last day %v", e.items[1].Due)
	}
}

func TestDL17_ADeadlinePassedSetsUpNothing(t *testing.T) {
	e := newEnv(t)
	_, err := e.call(t, e.turn(t, "voice:1", "anna"), ToolSetUp, Input{What: "Handyvertrag kündigen", End: "2027-02-15", Notice: "3 Monate"})
	if err == nil || !strings.Contains(err.Error(), "15. November 2026") || !strings.Contains(err.Error(), "15. Februar 2027") {
		t.Fatalf("err %v", err)
	}
	if len(e.items) != 0 || len(e.open(t)) != 0 || len(e.scheduled(t)) != 0 {
		t.Fatal("something was set up")
	}
}

func TestDL18_TheLastDayTodayAfterNinePutsOnlyTheToDo(t *testing.T) {
	e := newEnv(t)
	out, err := e.call(t, e.turn(t, "voice:1", "anna"), ToolSetUp, Input{What: "Widerspruch einlegen", LastDay: "2026-11-28"})
	if err != nil || !strings.Contains(out, "Heute ist der letzte Tag") {
		t.Fatalf("%q %v", out, err)
	}
	if len(e.items) != 1 || len(e.open(t)) != 0 || len(e.scheduled(t)) != 0 {
		t.Fatalf("items %d, threads %d, reminders %d", len(e.items), len(e.open(t)), len(e.scheduled(t)))
	}
}

func TestDL19_ARefusedToDoSetsUpNothingElse(t *testing.T) {
	e := newEnv(t)
	e.createErr = &todo.Refusal{Text: "Welche Liste? Einkauf, Haushalt"}
	_, err := e.call(t, e.turn(t, "voice:1", "anna"), ToolSetUp, handy)
	if err == nil || err.Error() != "Welche Liste? Einkauf, Haushalt" {
		t.Fatalf("err %v", err)
	}
	if len(e.open(t)) != 0 || len(e.scheduled(t)) != 0 {
		t.Fatal("a thread or a reminder without its to-do")
	}
}

// failingStart is threads whose start fails.
type failingStart struct{ *threads.Manager }

func (failingStart) StartHere(context.Context, tools.Invocation, threads.Begin) (store.Thread, error) {
	return store.Thread{}, errors.New("database is locked")
}

func TestDL20_WhatCannotBeKeptIsSaidAndTakenBack(t *testing.T) {
	e := newEnv(t)
	inv := e.turn(t, "voice:1", "anna")
	// The thread cannot start: the to-do stays, the answer says so.
	e.th = failingStart{e.m}
	_, err := e.call(t, inv, ToolSetUp, handy)
	if err == nil || !strings.Contains(err.Error(), "steht auf der Liste Anna") || !strings.Contains(err.Error(), "database is locked") {
		t.Fatalf("err %v", err)
	}
	// A reminder cannot be kept: the thread is cancelled, its to-do taken off.
	e.th = e.m
	calls := 0
	e.d.opts.Schedule = func(ctx context.Context, m store.Message) (store.Message, error) {
		if calls++; calls == 2 {
			return store.Message{}, errors.New("disk full")
		}
		return e.st.ScheduleMessage(ctx, m)
	}
	if _, err := e.call(t, inv, ToolSetUp, Input{What: "Fitnessstudio kündigen", LastDay: "2027-01-31"}); err == nil ||
		!strings.Contains(err.Error(), "disk full") {
		t.Fatalf("err %v", err)
	}
	if len(e.open(t)) != 0 || len(e.scheduled(t)) != 0 {
		t.Fatalf("left: %d threads, %d reminders", len(e.open(t)), len(e.scheduled(t)))
	}
	if acts := e.actions(); len(acts) != 1 || acts[0].service != "remove_item" || acts[0].data["item"] != "Fitnessstudio kündigen" {
		t.Fatalf("actions %+v", acts)
	}
}

// remind makes reminder i due and says it at the Show, as the notifier
// does: released, delivered by voice, the announcement recorded.
func (e *env) remind(t *testing.T, i int) store.Message {
	t.Helper()
	ctx := context.Background()
	m := e.scheduled(t)[i]
	e.clk.Set(m.DeliverAt)
	if err := e.st.ReleaseScheduled(ctx, m.ID, m.Spoken); err != nil {
		t.Fatal(err)
	}
	if err := e.st.MarkDelivered(ctx, m.ID, "voice:schlafzimmer"); err != nil {
		t.Fatal(err)
	}
	return m
}

// answer is the turn that answers a reminder at the Show: joined to its
// thread (Assignment 3a), with the context the model gets.
func (e *env) answer(t *testing.T, key string, m store.Message) (tools.Invocation, string) {
	t.Helper()
	inv := e.turn(t, key, "anna")
	sess, _ := e.st.GetSession(context.Background(), key)
	text, _ := e.m.Context(context.Background(), sess, inv.Place, []string{m.ID}, "")
	return inv, text
}

// endOf waits for the thread's end, which the threads' loop brings.
func (e *env) endOf(t *testing.T, id string) store.Thread {
	t.Helper()
	for th := range e.ended {
		if th.ID == id {
			return th
		}
	}
	return store.Thread{}
}

func TestDL21_YesTicksTheToDoAndEndsTheReminders(t *testing.T) {
	e := newEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, err := e.call(t, e.turn(t, "voice:1", "anna"), ToolSetUp, handy); err != nil {
		t.Fatal(err)
	}
	th := e.open(t)[0]
	inv, text := e.answer(t, "voice:2", e.remind(t, 0))
	if !strings.Contains(text, "erledigt") || !strings.Contains(text, "thread_plan") {
		t.Fatalf("the answer's context lacks the plan and the skill:\n%s", text)
	}
	// "Ja, hab ich": the box.
	if _, err := e.m.Plan(ctx, inv, "check", "", 1); err != nil {
		t.Fatal(err)
	}
	go e.m.Run(ctx)
	e.clk.Advance(6 * time.Minute)
	if end := e.endOf(t, th.ID); end.State != store.ThreadDone {
		t.Fatalf("ended %s", end.State)
	}
	acts := e.actions()
	if len(acts) != 1 || acts[0].service != "update_item" || acts[0].data["status"] != "completed" ||
		acts[0].data["entity_id"] != "todo.anna" || acts[0].data["item"] != "Handyvertrag kündigen" {
		t.Fatalf("actions %+v", acts)
	}
	if left := e.scheduled(t); len(left) != 0 {
		t.Fatalf("%d reminders left", len(left))
	}
}

func TestDL22_NoKeepsTheNextReminderCancelTakesTheToDoOffExpiryLeavesIt(t *testing.T) {
	e := newEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, err := e.call(t, e.turn(t, "voice:1", "anna"), ToolSetUp, handy); err != nil {
		t.Fatal(err)
	}
	if _, err := e.call(t, e.turn(t, "voice:1", "anna"), ToolSetUp, Input{What: "Fitnessstudio kündigen", LastDay: "2027-03-20"}); err != nil {
		t.Fatal(err)
	}
	var handyTh, gymTh store.Thread
	for _, th := range e.open(t) {
		if th.Fields["what"] == "Fitnessstudio kündigen" {
			gymTh = th
		} else {
			handyTh = th
		}
	}
	// "Nein, noch nicht": no tool; the next reminder of it stays.
	first := e.remind(t, 0)
	if first.ThreadID != handyTh.ID {
		t.Fatalf("the first reminder is of %s", first.ThreadID)
	}
	e.answer(t, "voice:2", first)
	n := 0
	for _, m := range e.scheduled(t) {
		if m.ThreadID == handyTh.ID {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("%d reminders of the contract left after a no", n)
	}
	// "Lösch die Frist fürs Fitnessstudio": taken, cancelled, the to-do goes.
	inv := e.turn(t, "voice:3", "anna")
	if _, err := e.m.Take(ctx, inv, gymTh.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.Cancel(ctx, inv); err != nil {
		t.Fatal(err)
	}
	if acts := e.actions(); len(acts) != 1 || acts[0].service != "remove_item" || acts[0].data["item"] != "Fitnessstudio kündigen" {
		t.Fatalf("actions %+v", acts)
	}
	// No answer to the contract's last reminder: it expires after the last
	// day and its to-do stays.
	go e.m.Run(ctx)
	e.clk.Set(day("2027-03-16").Add(time.Minute))
	if end := e.endOf(t, handyTh.ID); end.State != store.ThreadExpired {
		t.Fatalf("ended %s", end.State)
	}
	if acts := e.actions(); len(acts) != 1 {
		t.Fatalf("the expired one's to-do changed: %+v", acts)
	}
}

func TestDL23_ATickHomeAssistantRefusesIsToldToTheOwner(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if _, err := e.call(t, e.turn(t, "voice:1", "anna"), ToolSetUp, handy); err != nil {
		t.Fatal(err)
	}
	th := e.open(t)[0]
	e.actErr = errors.New("Unable to find to-do list item")
	th.State = store.ThreadDone
	e.d.Ended(ctx, th)
	msgs, err := e.st.ListMessages(ctx, store.MessageFilter{States: []string{store.MessagePending}, Receiver: "anna"})
	if err != nil || len(msgs) != 1 || msgs[0].Kind != store.KindSimple ||
		!strings.Contains(msgs[0].Spoken, "„Handyvertrag kündigen“ auf der Liste Anna nicht abhaken") {
		t.Fatalf("messages %+v %v", msgs, err)
	}
}

func TestDL24_FristenListsTheOpenDeadlinesWithTheirNextReminder(t *testing.T) {
	e := newEnv(t)
	inv := e.turn(t, "voice:1", "anna")
	if out, _ := e.call(t, inv, ToolList, struct{}{}); !strings.Contains(out, "keine offenen Fristen") {
		t.Fatalf("none: %q", out)
	}
	if _, err := e.call(t, inv, ToolSetUp, handy); err != nil {
		t.Fatal(err)
	}
	if _, err := e.call(t, inv, ToolSetUp, Input{What: "Fitnessstudio kündigen", LastDay: "2027-01-31", Lead: "1 Woche"}); err != nil {
		t.Fatal(err)
	}
	out, err := e.call(t, inv, ToolList, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Handyvertrag kündigen · spätestens Montag, 15. März 2027 · nächste Erinnerung Montag, 1. März 2027 um 09:00 Uhr",
		"Fitnessstudio kündigen · spätestens Sonntag, 31. Januar 2027 · nächste Erinnerung Sonntag, 24. Januar 2027 um 09:00 Uhr"} {
		if !strings.Contains(out, want) {
			t.Errorf("list lacks %q:\n%s", want, out)
		}
	}
	for _, th := range e.open(t) {
		if !strings.Contains(out, "["+th.ID+"]") {
			t.Errorf("list lacks the id %s", th.ID)
		}
	}
	// After the last reminder: none left.
	e.clk.Set(at9("2027-01-31").Add(time.Minute))
	if out, _ := e.call(t, inv, ToolList, struct{}{}); !strings.Contains(out, "Fitnessstudio kündigen · spätestens Sonntag, 31. Januar 2027 · keine Erinnerung mehr") {
		t.Errorf("after its last reminder:\n%s", out)
	}
}

func TestDL25_TheSkillTakesItsKindAndOnlyMirasCodeStartsItsThreads(t *testing.T) {
	sk := fristenSkill(t)
	if sk.Takes != store.KindDeadline || sk.Target == nil || !sk.Target.Plan || sk.Target.Bound != "person" ||
		sk.Category != "Kalender und Alltag" {
		t.Fatalf("skill %+v target %+v", sk, sk.Target)
	}
	if s := sk.Section(i18n.DE, skills.SectionAnnounce); !strings.Contains(s, "deadline") || !strings.Contains(s, "Hast du schon gekündigt?") {
		t.Fatalf("Ansage: %q", s)
	}
	for _, want := range []string{"frist_anlegen", "thread_plan", "thread_cancel", "fristen", "thread_take"} {
		if !strings.Contains(sk.Body, want) {
			t.Errorf("the prose does not name %s", want)
		}
	}
	e := newEnv(t)
	if _, err := e.m.Start(context.Background(), e.turn(t, "voice:1", "anna"), Skill, "Frist"); err == nil {
		t.Fatal("thread_start started a deadline thread")
	}
}
