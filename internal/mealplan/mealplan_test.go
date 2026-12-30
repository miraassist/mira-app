package mealplan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/calendar"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/todo"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/meal-plan.md, step 1: essensplan and essensplan_eintragen
// against Home Assistant's calendars faked.

var loc = time.UTC

// at is a day after the tests' today, Monday 2026-12-07.
func at(day int) time.Time { return time.Date(2026, 12, 7+day, 0, 0, 0, 0, loc) }

type fakeHA struct {
	mu        sync.Mutex
	cals      []calendar.Info
	events    map[string][]calendar.Event // entity -> events
	reads     []string                    // entity from..to
	deleted   []string                    // uids
	created   []calendar.NewEvent
	refuseDay string // a day (YYYY-MM-DD) Home Assistant refuses entering
	next      int
}

func (h *fakeHA) Calendars(context.Context) ([]calendar.Info, error) { return h.cals, nil }

func (h *fakeHA) Events(_ context.Context, entity string, from, to time.Time) ([]calendar.Event, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.reads = append(h.reads, entity+" "+from.Format(time.DateOnly)+".."+to.Format(time.DateOnly))
	var out []calendar.Event
	for _, e := range h.events[entity] {
		if e.Start.Before(to) && !e.Start.Before(from) {
			out = append(out, e)
		}
	}
	return out, nil
}

func (h *fakeHA) Delete(_ context.Context, entity, uid, _ string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.deleted = append(h.deleted, uid)
	var keep []calendar.Event
	for _, e := range h.events[entity] {
		if e.UID != uid {
			keep = append(keep, e)
		}
	}
	h.events[entity] = keep
	return nil
}

func (h *fakeHA) Create(_ context.Context, e calendar.NewEvent) (calendar.Created, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if e.Day.Format(time.DateOnly) == h.refuseDay {
		return calendar.Created{}, errors.New("calendar.create_event: HTTP 500 entity unavailable")
	}
	h.created = append(h.created, e)
	h.add(e.Calendar, e.Day, e.Title, e.Description)
	return calendar.Created{Entity: e.Calendar, Event: e}, nil
}

func (h *fakeHA) add(entity string, day time.Time, title, desc string) {
	if h.events == nil {
		h.events = map[string][]calendar.Event{}
	}
	h.next++
	h.events[entity] = append(h.events[entity], calendar.Event{Start: day, End: day.AddDate(0, 0, 1), AllDay: true,
		Summary: title, Description: desc, UID: fmt.Sprintf("uid-%d", h.next)})
}

func (h *fakeHA) dishes(entity string, day time.Time) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, e := range h.events[entity] {
		if e.Start.Equal(day) {
			out = append(out, e.Summary)
		}
	}
	return out
}

// fakeAgent is the agent essensplan.zutaten: it answers per recipe, and a
// recipe in hold waits until its channel is closed.
type fakeAgent struct {
	mu      sync.Mutex
	answers map[string]string
	errs    map[string]error
	hold    map[string]chan struct{}
	calls   []string
	started chan string
}

func (a *fakeAgent) ReadRecipe(ctx context.Context, recipe string, portions int) (string, error) {
	a.mu.Lock()
	a.calls = append(a.calls, fmt.Sprintf("%s %d", recipe, portions))
	hold, answer, err := a.hold[recipe], a.answers[recipe], a.errs[recipe]
	a.mu.Unlock()
	if a.started != nil {
		a.started <- fmt.Sprintf("%s %d", recipe, portions)
	}
	if hold != nil {
		select {
		case <-hold:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return answer, err
}

func (a *fakeAgent) callList() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.calls...)
}

// fakeList is the shopping list "Einkaufsliste" and Home Assistant's
// todo.add_item on it.
type fakeList struct {
	mu    sync.Mutex
	name  string
	open  []todo.Item
	added []string
}

func (l *fakeList) Lists(context.Context) ([]todo.List, error) {
	return []todo.List{{Entity: "todo.familie", Name: "Familie"}, {Entity: "todo.einkauf", Name: l.name}}, nil
}

func (l *fakeList) Items(context.Context, string) ([]todo.Item, error) { return l.open, nil }

func (l *fakeList) Act(_ context.Context, domain, service string, data map[string]any) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if domain != "todo" || service != "add_item" || data["entity_id"] != "todo.einkauf" {
		return fmt.Errorf("unexpected %s.%s %v", domain, service, data)
	}
	l.added = append(l.added, data["item"].(string))
	return nil
}

const plan = "calendar.essensplan"

func newPlan(t *testing.T, h *fakeHA, ag *fakeAgent) *Plan {
	return newPlanWith(t, h, ag, &fakeList{name: "Einkaufsliste"}, "", clock.NewFake(at(0).Add(9*time.Hour)))
}

func newPlanWith(t *testing.T, h *fakeHA, ag *fakeAgent, l *fakeList, rewe string, clk *clock.Fake) *Plan {
	t.Helper()
	if h.events == nil {
		h.events = map[string][]calendar.Event{}
	}
	if h.cals == nil {
		h.cals = []calendar.Info{{Entity: "calendar.familie", Name: "Familie", Writable: true},
			{Entity: plan, Name: "essensplan", Writable: true, Deletable: true}}
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	opts := Options{Lang: i18n.DE, Location: loc, Clock: clk, Base: ctx,
		Calendars: h.Calendars, Events: h.Events, Create: h.Create, Delete: h.Delete,
		Lists: l.Lists, Items: l.Items, Act: l.Act, ListName: func() string { return rewe }}
	if ag != nil {
		opts.ReadRecipe = ag.ReadRecipe
	}
	return New(opts)
}

func run(t *testing.T, p *Plan, name string, args any) (string, error) {
	t.Helper()
	raw, _ := json.Marshal(args)
	for _, tl := range p.Tools() {
		if tl.Name == name {
			return tl.Run(context.Background(), tools.Invocation{Name: name, Args: raw})
		}
	}
	t.Fatalf("no tool %s", name)
	return "", nil
}

func TestEP01_TheMealPlanCalendarIsFoundByItsName(t *testing.T) {
	h := &fakeHA{}
	p := newPlan(t, h, nil)
	h.add("calendar.familie", at(1), "Elternabend", "")
	if _, err := run(t, p, ToolRead, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if len(h.reads) != 1 || !strings.HasPrefix(h.reads[0], plan+" ") {
		t.Fatalf("reads %v, want the meal plan calendar only", h.reads)
	}
	// The job template vorbereitung reads with it, and the agent kochen.rezept
	// with rezept (Background); what enters something stays out.
	for _, tl := range p.Tools() {
		if tl.Background != (tl.Name == ToolRead || tl.Name == ToolRecipe) {
			t.Errorf("%s: background %v", tl.Name, tl.Background)
		}
	}
}

func TestEP02_WithoutAMealPlanCalendarTheToolSaysHowToMakeOne(t *testing.T) {
	h := &fakeHA{cals: []calendar.Info{{Entity: "calendar.familie", Name: "Familie", Writable: true}}}
	p := newPlan(t, h, nil)
	out, err := run(t, p, ToolRead, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if len(h.reads) != 0 {
		t.Fatalf("reads %v, want none", h.reads)
	}
	if !strings.Contains(out, "Local Calendar") || !strings.Contains(out, "„Essensplan“") {
		t.Fatalf("answer %q names neither Local Calendar nor the name", out)
	}
	// Entering tells the same and enters nothing.
	out, err = run(t, p, ToolEnter, map[string]any{"tage": []Day{{Date: "2026-12-08", Dish: "Pizza", Portions: 2}}})
	if err != nil || !strings.Contains(out, "Local Calendar") || len(h.created) != 0 {
		t.Fatalf("entering without the calendar: %q, %v, created %v", out, err, h.created)
	}
}

func TestEP03_AnEntryIsReadWithItsRecipeAndPortions(t *testing.T) {
	h := &fakeHA{}
	p := newPlan(t, h, nil)
	h.add(plan, at(0), "Spaghetti Bolognese", "Rezept: https://www.chefkoch.de/rezepte/1/x.html\nPortionen: 4")
	h.add(plan, at(1), "Pizza", "")
	// A recipe line that is no address counts as without a recipe.
	h.add(plan, at(2), "Linsensuppe", "Rezept: von Oma")
	out, err := run(t, p, ToolRead, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Mo 2026-12-07: Spaghetti Bolognese, 4 Portionen, mit Rezept https://www.chefkoch.de/rezepte/1/x.html",
		"Di 2026-12-08: Pizza, ohne Rezept",
		"Mi 2026-12-09: Linsensuppe, ohne Rezept",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("answer lacks %q:\n%s", want, out)
		}
	}
}

func TestEP04_KnownDishesAreCountedOverTheLast12Weeks(t *testing.T) {
	h := &fakeHA{}
	p := newPlan(t, h, nil)
	for i, d := range []int{-80, -50, -20} {
		h.add(plan, at(d), "Spaghetti Bolognese", fmt.Sprintf("Rezept: https://example.org/%d\nPortionen: 4", i))
	}
	h.add(plan, at(-10), "spaghetti  bolognese", "Rezept: https://example.org/newest")
	h.add(plan, at(-91), "Spaghetti Bolognese", "") // 13 weeks ago
	h.add(plan, at(-3), "Pfannkuchen", "")
	out, err := run(t, p, ToolRead, map[string]any{"known": true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "spaghetti bolognese: 4-mal, zuletzt Fr 2026-11-27, mit Rezept https://example.org/newest") {
		t.Fatalf("known dishes wrong:\n%s", out)
	}
	// What was on the plan in the 7 days before is marked not to be proposed.
	if !strings.Contains(out, "Pfannkuchen: 1-mal, zuletzt Fr 2026-12-04, ohne Rezept, in den letzten 7 Tagen gegessen, nicht vorschlagen") ||
		strings.Contains(out, "2026-11-27, mit Rezept https://example.org/newest, in den letzten") {
		t.Errorf("the recent dish is not marked, or the older one is:\n%s", out)
	}
	if strings.Index(out, "spaghetti") > strings.Index(out, "Pfannkuchen: 1-mal") {
		t.Errorf("the most frequent dish is not first:\n%s", out)
	}
}

func TestEP05_EnteringReplacesWhatADayHad(t *testing.T) {
	h := &fakeHA{}
	p := newPlan(t, h, nil)
	h.add(plan, at(2), "Pfannkuchen", "Portionen: 4")
	h.add(plan, at(3), "Ofengemüse", "Portionen: 4")
	out, err := run(t, p, ToolEnter, map[string]any{"tage": []Day{
		{Date: "2026-12-09"}, {Date: "2026-12-10", Dish: "Pfannkuchen", Portions: 4}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := h.dishes(plan, at(2)); len(got) != 0 {
		t.Errorf("Wednesday has %v, want nothing", got)
	}
	if got := h.dishes(plan, at(3)); len(got) != 1 || got[0] != "Pfannkuchen" {
		t.Errorf("Thursday has %v, want only Pfannkuchen", got)
	}
	if !strings.Contains(out, "Mi 2026-12-09: geleert") || !strings.Contains(out, "Do 2026-12-10: Pfannkuchen, 4 Portionen, ohne Rezept") {
		t.Errorf("answer:\n%s", out)
	}
	if len(h.reads) != 1 {
		t.Errorf("reads %v, want one read over the range", h.reads)
	}
	if c := h.created[0]; c.Description != "Portionen: 4" || c.Calendar != plan || !c.DayAfter.Equal(at(4)) {
		t.Errorf("entered %+v", c)
	}
}

func TestEP06_AWrongFieldEntersNothing(t *testing.T) {
	ok := Day{Date: "2026-12-08", Dish: "Pizza", Portions: 2}
	fifteen := make([]Day, 15)
	for i := range fifteen {
		fifteen[i] = Day{Date: at(i).Format(time.DateOnly), Dish: "Pizza", Portions: 2}
	}
	for _, c := range []struct {
		name string
		days []Day
		want []string
	}{
		{"past", []Day{ok, {Date: "2026-12-06", Dish: "Suppe", Portions: 2}}, []string{"2026-12-06", "datum"}},
		{"15 days", fifteen, []string{"15 Tage"}},
		{"0 portions", []Day{ok, {Date: "2026-12-09", Dish: "Suppe"}}, []string{"2026-12-09", "portionen"}},
		{"no address", []Day{ok, {Date: "2026-12-09", Dish: "Suppe", Recipe: "Omas Heft", Portions: 2}}, []string{"2026-12-09", "rezept"}},
		{"twice", []Day{ok, ok}, []string{"2026-12-08", "zweimal"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := &fakeHA{}
			p := newPlan(t, h, nil)
			_, err := run(t, p, ToolEnter, map[string]any{"tage": c.days})
			if err == nil {
				t.Fatal("no error")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q lacks %q", err, w)
				}
			}
			if len(h.created) != 0 || len(h.deleted) != 0 || len(h.reads) != 0 {
				t.Errorf("something was done: created %v, deleted %v, reads %v", h.created, h.deleted, h.reads)
			}
		})
	}
}

func TestEP07_ADayHomeAssistantRefusesDoesNotStopTheOthers(t *testing.T) {
	h := &fakeHA{refuseDay: "2026-12-08"}
	p := newPlan(t, h, nil)
	out, err := run(t, p, ToolEnter, map[string]any{"tage": []Day{
		{Date: "2026-12-07", Dish: "Lachs", Portions: 2}, {Date: "2026-12-08", Dish: "Curry", Portions: 2},
		{Date: "2026-12-09", Dish: "Suppe", Portions: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(h.dishes(plan, at(0))) != 1 || len(h.dishes(plan, at(2))) != 1 {
		t.Errorf("Monday and Wednesday are not entered: %v", h.created)
	}
	if !strings.Contains(out, "Di 2026-12-08: calendar.create_event: HTTP 500 entity unavailable") {
		t.Errorf("answer does not name Tuesday and Home Assistant's answer:\n%s", out)
	}
}

func TestEP08_EnteringStartsReadingTheRecipesAndDoesNotWaitForIt(t *testing.T) {
	h := &fakeHA{}
	never := make(chan struct{})
	defer close(never)
	ag := &fakeAgent{hold: map[string]chan struct{}{"https://example.org/lachs": never, "https://example.org/curry": never,
		"https://example.org/suppe": never}, started: make(chan string, 4)}
	p := newPlan(t, h, ag)
	// The agent's reads do not end: the tool answers all the same.
	_, err := run(t, p, ToolEnter, map[string]any{"tage": []Day{
		{Date: "2026-12-07", Dish: "Lachs", Recipe: "https://example.org/lachs", Portions: 2},
		{Date: "2026-12-08", Dish: "Curry", Recipe: "https://example.org/curry", Portions: 4},
		{Date: "2026-12-09", Dish: "Pizza", Portions: 2},
		{Date: "2026-12-10", Dish: "Suppe", Recipe: "https://example.org/suppe", Portions: 3}}})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for range 3 {
		got[<-ag.started] = true
	}
	for _, w := range []string{"https://example.org/lachs 2", "https://example.org/curry 4", "https://example.org/suppe 3"} {
		if !got[w] {
			t.Errorf("read %q not started: %v", w, got)
		}
	}
}

// RC-08 (docs/spec/calculating.md): the meal plan's tools take a day as it
// was said; the code works out the date.
func TestRC08_TheMealPlanTakesDayExpressions(t *testing.T) {
	tuesday := clock.NewFake(at(-6).Add(9 * time.Hour)) // Tuesday 2026-12-01
	h := &fakeHA{}
	p := newPlanWith(t, h, &fakeAgent{}, &fakeList{name: "Einkaufsliste"}, "", tuesday)
	if _, err := run(t, p, ToolShop, map[string]any{"from": "+1", "to": "fri"}); err != nil {
		t.Fatal(err)
	}
	if want := plan + " 2026-12-02..2026-12-05"; len(h.reads) == 0 || h.reads[len(h.reads)-1] != want {
		t.Fatalf("essensplan_einkauf read %v, want %s (2026-12-02 to 2026-12-04, the end exclusive)", h.reads, want)
	}
	out, err := run(t, p, ToolRead, map[string]any{"from": "+1", "to": "12-03"})
	if err != nil || !strings.Contains(out, "Mi 2026-12-02 bis Do 2026-12-03") {
		t.Fatalf("essensplan answered %q, %v; want the days 2026-12-02 to 2026-12-03 named", out, err)
	}

	// Entering: "+1" and its date are the same day.
	_, err = run(t, p, ToolEnter, map[string]any{"tage": []map[string]any{
		{"datum": "fri", "gericht": "Fisch", "portionen": 2},
		{"datum": "+1", "gericht": "Suppe", "portionen": 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := h.dishes(plan, at(-5)); len(got) != 1 || got[0] != "Suppe" {
		t.Errorf("2026-12-02 has %v, want Suppe", got)
	}
	if got := h.dishes(plan, at(-3)); len(got) != 1 || got[0] != "Fisch" {
		t.Errorf("2026-12-04 has %v, want Fisch", got)
	}
	_, err = run(t, p, ToolEnter, map[string]any{"tage": []map[string]any{
		{"datum": "+1", "gericht": "Suppe", "portionen": 2}, {"datum": "2026-12-02", "gericht": "Brot", "portionen": 2},
	}})
	if err == nil || !strings.Contains(err.Error(), "zweimal") {
		t.Errorf("morgen and 2026-12-02 together: %v, want the day named twice", err)
	}

	// A day not understood: the error names the input and the forms, in the turn's language.
	_, err = run(t, p, ToolShop, map[string]any{"from": "nächste Woche"})
	if err == nil || !strings.Contains(err.Error(), `from: Tag "nächste Woche" nicht verstanden`) || !strings.Contains(err.Error(), "+2") {
		t.Errorf("from \"nächste Woche\": %v", err)
	}
	_, err = run(t, p, ToolEnter, map[string]any{"tage": []map[string]any{{"datum": "02-30", "gericht": "Suppe", "portionen": 2}}})
	if err == nil || !strings.Contains(err.Error(), `Tag 02-30, datum: Tag "02-30" nicht verstanden`) {
		t.Errorf("datum 02-30: %v", err)
	}
}
