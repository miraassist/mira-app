package mealplan

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/todo"
)

// docs/spec/meal-plan.md, step 3: the agent's reading in the background,
// its cache and essensplan_einkauf.

const (
	recipeMon = "https://example.org/montag"
	recipeTue = "https://example.org/dienstag"
	recipeWed = "https://example.org/mittwoch"
)

// week enters Monday to Wednesday with their recipes, for 4 portions.
func week(h *fakeHA) {
	h.add(plan, at(0), "Spaghetti Bolognese", "Rezept: "+recipeMon+"\nPortionen: 4")
	h.add(plan, at(1), "Gemüsecurry", "Rezept: "+recipeTue+"\nPortionen: 4")
	h.add(plan, at(2), "Chili con Carne", "Rezept: "+recipeWed+"\nPortionen: 4")
}

func shop(t *testing.T, p *Plan) string {
	t.Helper()
	out, err := run(t, p, ToolShop, map[string]any{"from": "2026-12-07", "to": "2026-12-09"})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestEP11_EqualIngredientsAreAddedUpOverTheWeek(t *testing.T) {
	h := &fakeHA{}
	h.add(plan, at(0), "Spaghetti Bolognese", "Rezept: "+recipeMon+"\nPortionen: 4")
	h.add(plan, at(4), "Frikadellen", "Rezept: "+recipeTue+"\nPortionen: 4")
	ag := &fakeAgent{answers: map[string]string{
		recipeMon: `{"zutaten":[{"name":"Hackfleisch","menge":250,"einheit":"g"},{"name":"Zwiebel","menge":1,"einheit":""}]}`,
		recipeTue: `{"zutaten":[{"name":"hackfleisch","menge":250,"einheit":"G"},{"name":"Zwiebeln","menge":100,"einheit":"g"},{"name":"Petersilie","menge":null,"einheit":""}]}`,
	}}
	l := &fakeList{name: "Einkaufsliste"}
	p := newPlanWith(t, h, ag, l, "", clock.NewFake(at(0).Add(9*time.Hour)))
	if _, err := run(t, p, ToolShop, map[string]any{}); err != nil {
		t.Fatal(err)
	}
	want := "500 g Hackfleisch|1 Zwiebel|100 g Zwiebeln|Petersilie"
	if got := strings.Join(l.added, "|"); got != want {
		t.Fatalf("added %q, want %q", got, want)
	}
}

func TestEP12_StaplesAndWhatIsOpenOnTheListAreLeftOut(t *testing.T) {
	h := &fakeHA{}
	h.add(plan, at(0), "Ofenkartoffeln", "Rezept: "+recipeMon+"\nPortionen: 4")
	h.add(plan, at(1), "Salat", "Rezept: "+recipeTue+"\nPortionen: 4")
	ag := &fakeAgent{answers: map[string]string{recipeMon: `{"zutaten":[
		{"name":"Salz","grundzutat":true},{"name":"Olivenöl","menge":2,"einheit":"EL","grundzutat":true},
		{"name":"Feta","menge":200,"einheit":"g"},{"name":"Kartoffeln","menge":1,"einheit":"kg"}]}`,
		// Another recipe's oil the agent did not call a staple: one in one
		// recipe is one in all.
		recipeTue: `{"zutaten":[{"name":"olivenöl","menge":3,"einheit":"EL"}]}`}}
	// "Feta" was ticked: todo.get_items with needs_action does not give it.
	l := &fakeList{name: "Einkaufsliste", open: []todo.Item{{Summary: "2 kg Kartoffeln", Status: "needs_action"}}}
	p := newPlanWith(t, h, ag, l, "", clock.NewFake(at(0).Add(9*time.Hour)))
	out := shop(t, p)
	if strings.Join(l.added, "|") != "200 g Feta" {
		t.Fatalf("added %v", l.added)
	}
	for _, w := range []string{"Weggelassen als Grundzutat: Olivenöl; Salz", "Steht schon auf der Liste: Kartoffeln"} {
		if !strings.Contains(out, w) {
			t.Errorf("answer lacks %q:\n%s", w, out)
		}
	}
}

func TestEP13_TheShoppingRunWaitsForAReadStillRunning(t *testing.T) {
	h := &fakeHA{}
	h.add(plan, at(0), "Spaghetti Bolognese", "Rezept: "+recipeMon+"\nPortionen: 4")
	release := make(chan struct{})
	ag := &fakeAgent{answers: map[string]string{recipeMon: `{"zutaten":[{"name":"Hackfleisch","menge":500,"einheit":"g"}]}`},
		hold: map[string]chan struct{}{recipeMon: release}, started: make(chan string, 2)}
	l := &fakeList{name: "Einkaufsliste"}
	clk := clock.NewFake(at(0).Add(9 * time.Hour))
	p := newPlanWith(t, h, ag, l, "", clk)
	// Entering started reading Monday's recipe; the read has not ended.
	p.reads.get(recipeMon, 4)
	<-ag.started
	done := make(chan string)
	go func() { done <- shop(t, p) }()
	// The shopping run waits: its bound is the clock's only timer.
	<-clk.AwaitWaiters(1)
	l.mu.Lock()
	n := len(l.added)
	l.mu.Unlock()
	if n != 0 {
		t.Fatalf("added before the read ended: %v", l.added)
	}
	close(release)
	<-done
	if strings.Join(l.added, "|") != "500 g Hackfleisch" {
		t.Errorf("added %v", l.added)
	}
	if calls := ag.callList(); len(calls) != 1 {
		t.Errorf("Monday's recipe read %d times: %v", len(calls), calls)
	}
}

func TestEP14_ARecipeThatCannotBeReadIsNamedAndTheOthersAreAdded(t *testing.T) {
	h := &fakeHA{}
	week(h)
	ag := &fakeAgent{answers: map[string]string{
		recipeMon: `{"zutaten":[{"name":"Hackfleisch","menge":500,"einheit":"g"}]}`,
		recipeWed: `{"zutaten":[{"name":"Kidneybohnen","menge":1,"einheit":"Dose"}]}`,
	}, errs: map[string]error{recipeTue: errors.New("web_page: HTTP 404")}}
	l := &fakeList{name: "Einkaufsliste"}
	p := newPlanWith(t, h, ag, l, "", clock.NewFake(at(0).Add(9*time.Hour)))
	out := shop(t, p)
	if strings.Join(l.added, "|") != "500 g Hackfleisch|1 Dose Kidneybohnen" {
		t.Errorf("added %v", l.added)
	}
	if !strings.Contains(out, "Rezept nicht gelesen, Zutaten fehlen: Di 2026-12-08 Gemüsecurry (web_page: HTTP 404)") {
		t.Errorf("answer:\n%s", out)
	}
}

func TestEP15_AnAgentsAnswerThatDoesNotParseLeavesATrace(t *testing.T) {
	h := &fakeHA{}
	h.add(plan, at(0), "Spaghetti Bolognese", "Rezept: "+recipeMon+"\nPortionen: 4")
	ag := &fakeAgent{answers: map[string]string{recipeMon: "Hier sind die Zutaten: Hackfleisch, Tomaten"}}
	l := &fakeList{name: "Einkaufsliste"}
	p := newPlanWith(t, h, ag, l, "", clock.NewFake(at(0).Add(9*time.Hour)))
	out := shop(t, p)
	if len(l.added) != 0 {
		t.Errorf("added %v", l.added)
	}
	// The error the log line carries names the start of the answer; the
	// answer names the dish.
	if !strings.Contains(out, "Spaghetti Bolognese") || !strings.Contains(out, `it starts "Hier sind die Zutaten`) {
		t.Errorf("answer:\n%s", out)
	}
	if _, err := parseIngredients("Hier sind die Zutaten"); err == nil || !strings.Contains(err.Error(), "Hier sind") {
		t.Errorf("parse error %v", err)
	}
}

func TestEP16_TheListIsRewesList(t *testing.T) {
	h := &fakeHA{}
	h.add(plan, at(0), "Spaghetti Bolognese", "Rezept: "+recipeMon+"\nPortionen: 4")
	ag := &fakeAgent{answers: map[string]string{recipeMon: `{"zutaten":[{"name":"Hackfleisch","menge":500,"einheit":"g"}]}`}}
	l := &fakeList{name: "Einkauf"}
	p := newPlanWith(t, h, ag, l, "Einkauf", clock.NewFake(at(0).Add(9*time.Hour)))
	out := shop(t, p)
	if len(l.added) != 1 || !strings.Contains(out, "Auf die Liste Einkauf gesetzt (1)") {
		t.Errorf("added %v, answer:\n%s", l.added, out)
	}
	// Without rewe's setting the list is Einkaufsliste; a house without it
	// is told which list was looked for.
	p = newPlanWith(t, h, ag, &fakeList{name: "Einkauf"}, "", clock.NewFake(at(0).Add(9*time.Hour)))
	if out := shop(t, p); !strings.Contains(out, "keine Liste „Einkaufsliste“") {
		t.Errorf("answer without the list:\n%s", out)
	}
}

func TestEP17_ACachedReadIsUsedForTheSameRecipeAndPortionsOnly(t *testing.T) {
	h := &fakeHA{}
	h.add(plan, at(0), "Spaghetti Bolognese", "Rezept: "+recipeMon+"\nPortionen: 2")
	ag := &fakeAgent{answers: map[string]string{recipeMon: `{"zutaten":[{"name":"Hackfleisch","menge":250,"einheit":"g"}]}`}}
	clk := clock.NewFake(at(0).Add(9 * time.Hour))
	p := newPlanWith(t, h, ag, &fakeList{name: "Einkaufsliste"}, "", clk)
	// Monday's recipe was read for 4 portions.
	<-p.reads.get(recipeMon, 4).done
	shop(t, p)
	shop(t, p)
	want := "https://example.org/montag 4|https://example.org/montag 2"
	if got := strings.Join(ag.callList(), "|"); got != want {
		t.Fatalf("reads %q, want %q", got, want)
	}
	// After an hour the read is not kept.
	clk.Advance(time.Hour)
	shop(t, p)
	if n := len(ag.callList()); n != 3 {
		t.Errorf("after an hour %d reads, want 3", n)
	}
}

// The wait for the reads is bounded (The shopping list, step 2): a read
// that hangs leaves its dish out after 90 s.
func TestShoppingWaitIsBounded(t *testing.T) {
	h := &fakeHA{}
	week(h)
	hang := make(chan struct{})
	defer close(hang)
	ag := &fakeAgent{answers: map[string]string{
		recipeMon: `{"zutaten":[{"name":"Hackfleisch","menge":500,"einheit":"g"}]}`,
		recipeWed: `{"zutaten":[{"name":"Mais","menge":1,"einheit":"Dose"}]}`,
	}, hold: map[string]chan struct{}{recipeTue: hang}}
	l := &fakeList{name: "Einkaufsliste"}
	clk := clock.NewFake(at(0).Add(9 * time.Hour))
	p := newPlanWith(t, h, ag, l, "", clk)
	done := make(chan string)
	go func() { done <- shop(t, p) }()
	<-clk.AwaitWaiters(1)
	clk.Advance(waitReads)
	out := <-done
	if !strings.Contains(out, "Di 2026-12-08 Gemüsecurry (nicht rechtzeitig gelesen)") {
		t.Errorf("answer:\n%s", out)
	}
}

func TestBareName(t *testing.T) {
	for in, want := range map[string]string{"500 g Hackfleisch": "Hackfleisch", "2 Zwiebeln": "Zwiebeln", "Milch": "Milch",
		"1,5 kg Kartoffeln": "Kartoffeln", "3 x Joghurt": "Joghurt", "g": "g"} {
		if got := bareName(in); got != want {
			t.Errorf("bareName(%q) = %q, want %q", in, got, want)
		}
	}
}
