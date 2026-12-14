package mealplan

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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
		"1,5 kg Kartoffeln": "Kartoffeln", "3 x Joghurt": "Joghurt", "g": "g",
		"200 g farina": "farina", "2 vasetti yogurt": "yogurt", "1 confezione panna": "panna", "3 pezzi zucchine": "zucchine"} {
		if got := bareName(in); got != want {
			t.Errorf("bareName(%q) = %q, want %q", in, got, want)
		}
	}
}

// chefkochFixture is a recipe for 4 as chefkoch's JSON has it (cut down).
const chefkochFixture = `{"servings":4,"restingTime":720,"instructions":"Die Kichererbsen über Nacht einweichen.\n\nAm nächsten Tag kochen.","ingredientGroups":[{"header":"","ingredients":[
 {"name":"Zwiebel(n)","amount":1.0,"unit":"","productGroup":"Obst,  Gemüse und Kräuter","isBasic":false},
 {"name":"Knoblauch","amount":1.0,"unit":"Zehe/n","productGroup":"Obst,  Gemüse und Kräuter"},
 {"name":"Rinderhackfleisch","amount":500.0,"unit":"g","productGroup":"Fleisch und Wurstwaren"},
 {"name":"Salz und Pfeffer","amount":0.0,"unit":"","productGroup":"Gewürze"},
 {"name":"Gemüsebrühe","amount":200.0,"unit":"ml","productGroup":"Gewürze"},
 {"name":"Oregano","amount":1.0,"unit":"TL","productGroup":"Obst,  Gemüse und Kräuter"},
 {"name":"Sonnenblumenöl","amount":2.0,"unit":"EL","productGroup":"Essig,  Öl und Soßen"},
 {"name":"Ei(er)","amount":3.0,"unit":"","productGroup":"Milchprodukte,  Käse,  Eier & Co."},
 {"name":"Spaghetti","amount":500.0,"unit":"g","productGroup":"Nudeln,  Reis & Co."}]}]}`

func chefkochServer(t *testing.T) (*httptest.Server, *[]string) {
	t.Helper()
	var asked []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		if r.URL.Path != "/v2/recipes/393031127655461" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(chefkochFixture))
	}))
	t.Cleanup(srv.Close)
	return srv, &asked
}

func TestEP20_AChefkochRecipeIsReadFromItsJSONWithoutAModel(t *testing.T) {
	srv, asked := chefkochServer(t)
	h := &fakeHA{}
	h.add(plan, at(0), "Spaghetti Bolognese", "Rezept: https://www.chefkoch.de/rezepte/393031127655461/Spaghetti-Bolognese.html\nPortionen: 2")
	ag := &fakeAgent{}
	l := &fakeList{name: "Einkaufsliste"}
	p := newPlanWith(t, h, ag, l, "", clock.NewFake(at(0).Add(9*time.Hour)))
	p.opts.ChefkochAPI = srv.URL
	out := shop(t, p)
	// Halved for 2 of 4; a counted thing is never a part (1 Zwiebel, not 0,5).
	want := "1 Zwiebel|1 Zehe Knoblauch|250 g Rinderhackfleisch|2 Eier|250 g Spaghetti"
	if got := strings.Join(l.added, "|"); got != want {
		t.Errorf("added %q, want %q", got, want)
	}
	if !strings.Contains(out, "Weggelassen als Grundzutat: Gemüsebrühe; Oregano; Salz und Pfeffer; Sonnenblumenöl") {
		t.Errorf("answer:\n%s", out)
	}
	if len(ag.callList()) != 0 || len(*asked) != 1 {
		t.Errorf("agent calls %v, chefkoch asked %v", ag.callList(), *asked)
	}
}

func TestEP21_ARecipeOfAnotherSiteIsReadByTheAgent(t *testing.T) {
	h := &fakeHA{}
	h.add(plan, at(0), "Omas Gulasch", "Rezept: https://example.org/gulasch\nPortionen: 4")
	ag := &fakeAgent{answers: map[string]string{"https://example.org/gulasch": `{"zutaten":[{"name":"Rindergulasch","menge":800,"einheit":"g"}]}`}}
	l := &fakeList{name: "Einkaufsliste"}
	p := newPlanWith(t, h, ag, l, "", clock.NewFake(at(0).Add(9*time.Hour)))
	shop(t, p)
	if strings.Join(l.added, "|") != "800 g Rindergulasch" || strings.Join(ag.callList(), "|") != "https://example.org/gulasch 4" {
		t.Errorf("added %v, agent %v", l.added, ag.callList())
	}
}

func TestForms(t *testing.T) {
	for in, want := range map[string][2]string{"Zwiebel(n), rote": {"Zwiebeln, rote", "Zwiebel, rote"}, "Zehe/n": {"Zehen", "Zehe"},
		"Ei(er)": {"Eier", "Ei"}, "Pck.": {"Pck.", "Pck."}, "Tomaten, stückige": {"Tomaten, stückige", "Tomaten, stückige"}} {
		if p, s := forms(in); p != want[0] || s != want[1] {
			t.Errorf("forms(%q) = %q, %q; want %q", in, p, s, want)
		}
	}
}

func TestEP22_TheJobReadsAChefkochRecipesStepsFromItsJSON(t *testing.T) {
	srv, asked := chefkochServer(t)
	h := &fakeHA{}
	h.add(plan, at(1), "Kichererbseneintopf", "Rezept: https://www.chefkoch.de/rezepte/393031127655461/x.html\nPortionen: 4")
	h.add(plan, at(2), "Omas Gulasch", "Rezept: https://example.org/gulasch\nPortionen: 4")
	h.add(plan, at(3), "Pizza", "")
	p := newPlan(t, h, nil)
	p.opts.ChefkochAPI = srv.URL
	out, err := run(t, p, ToolRead, map[string]any{"from": "2026-12-08", "to": "2026-12-10", "schritte": true})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"Ruhezeit: 720 Minuten", "Schritte: Die Kichererbsen über Nacht einweichen. Am nächsten Tag kochen.",
		"Schritte: das Rezept ist nicht auf chefkoch.de; lies es mit web_page."} {
		if !strings.Contains(out, w) {
			t.Errorf("answer lacks %q:\n%s", w, out)
		}
	}
	if len(*asked) != 1 {
		t.Errorf("chefkoch asked %v", *asked)
	}
	// Without schritte nothing is fetched.
	if _, err := run(t, p, ToolRead, map[string]any{"from": "2026-12-08", "to": "2026-12-10"}); err != nil || len(*asked) != 1 {
		t.Errorf("without schritte: %v, asked %v", err, *asked)
	}
}
