package skills_test

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
)

// The shipped skill essensplan's Starlark tool (docs/spec/meal-plan.md,
// Searching recipes).

// chefkochFake answers chefkoch's search per query and records the queries.
type chefkochFake struct {
	answers map[string]string
	status  map[string]int
	asked   []string
}

func (f *chefkochFake) Request(_ context.Context, _, _, raw string, _ []byte) (int, []byte, error) {
	u, _ := url.Parse(raw)
	q := u.Query().Get("query")
	f.asked = append(f.asked, u.Path+"?"+q+"&limit="+u.Query().Get("limit"))
	if s := f.status[q]; s != 0 {
		return s, []byte("Internal Server Error"), nil
	}
	return 200, []byte(f.answers[q]), nil
}

func runSuchen(t *testing.T, f *chefkochFake, gerichte ...string) []map[string]any {
	t.Helper()
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"essensplan": {}})
	if len(problems) > 0 || len(loaded) != 1 {
		t.Fatalf("essensplan did not load: %v", problems)
	}
	args, _ := json.Marshal(map[string]any{"gerichte": gerichte})
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	res := loaded[0].Starlark.Call(context.Background(), "rezepte_suchen", args, startools.Env{Requester: f, Now: func() time.Time { return now }})
	if res.Err != nil {
		t.Fatal(res.Err)
	}
	var out []map[string]any
	if err := json.Unmarshal([]byte(res.Text), &out); err != nil {
		t.Fatalf("rezepte_suchen: %q", res.Text)
	}
	return out
}

const chefkochLachs = `{"count":641,"results":[
 {"recipe":{"title":"Lachs-Spinat-Auflauf","rating":{"numVotes":274,"rating":4.56},"preparationTime":15,"siteUrl":"https://www.chefkoch.de/rezepte/1/a.html"}},
 {"recipe":{"title":"Bandnudeln mit Spinat und Lachs","rating":{"numVotes":639,"rating":4.68},"preparationTime":15,"siteUrl":"https://www.chefkoch.de/rezepte/2/b.html"}},
 {"recipe":{"title":"Süß-scharfer Lachs auf Spinat","rating":{"numVotes":563,"rating":4.68},"preparationTime":30,"siteUrl":"https://www.chefkoch.de/rezepte/3/c.html"}},
 {"recipe":{"title":"Nudelauflauf mit Spinat und Lachs","rating":{"numVotes":724,"rating":4.36},"preparationTime":20,"siteUrl":"https://www.chefkoch.de/rezepte/4/d.html"}},
 {"recipe":{"title":"Ohne Adresse","rating":{"numVotes":9999,"rating":5}}},
 {"recipe":{"title":"Wenige Stimmen","rating":{"numVotes":4,"rating":5},"siteUrl":"https://www.chefkoch.de/rezepte/6/f.html"}}]}`

const chefkochCurry = `{"count":1,"results":[{"recipe":{"title":"Gemüsecurry","rating":{"numVotes":10,"rating":4.2},"preparationTime":25,"siteUrl":"https://www.chefkoch.de/rezepte/5/e.html"}}]}`

func TestEP09_OneSearchPerDishTheBestRatedHit(t *testing.T) {
	f := &chefkochFake{answers: map[string]string{"Lachs mit Spinat": chefkochLachs, "Gemüsecurry": chefkochCurry}}
	out := runSuchen(t, f, "Lachs mit Spinat", "Gemüsecurry")
	if len(f.asked) != 2 || f.asked[0] != "/v2/recipes?Lachs mit Spinat&limit=5" {
		t.Fatalf("asked %v", f.asked)
	}
	// The best rating among hits with 20 votes and more; the tie goes to more votes; a hit without an address does not
	// count. The curry's only hit has fewer votes and is taken all the same.
	l := out[0]
	if l["gericht"] != "Lachs mit Spinat" || l["titel"] != "Bandnudeln mit Spinat und Lachs" ||
		l["rezept"] != "https://www.chefkoch.de/rezepte/2/b.html" || l["sterne"] != 4.7 || l["minuten"] != 15.0 {
		t.Errorf("Lachs: %v", l)
	}
	if out[1]["rezept"] != "https://www.chefkoch.de/rezepte/5/e.html" {
		t.Errorf("Curry: %v", out[1])
	}
}

func TestEP10_AFailedSearchNamesItsDishAndTheOthersGoOn(t *testing.T) {
	f := &chefkochFake{answers: map[string]string{"Lachs mit Spinat": chefkochLachs}, status: map[string]int{"Gemüsecurry": 500}}
	out := runSuchen(t, f, "Lachs mit Spinat", "Gemüsecurry")
	if out[0]["rezept"] != "https://www.chefkoch.de/rezepte/2/b.html" {
		t.Errorf("Lachs: %v", out[0])
	}
	if out[1]["gericht"] != "Gemüsecurry" || !strings.Contains(out[1]["fehler"].(string), "HTTP 500") {
		t.Errorf("Curry: %v", out[1])
	}
}

func essensplanSkill(t *testing.T) skills.Skill {
	t.Helper()
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"essensplan": {}})
	if len(problems) > 0 || len(loaded) != 1 {
		t.Fatalf("essensplan did not load: %v", problems)
	}
	return loaded[0]
}

// EP-18: the template's task ends in nothing to report without something
// to do; the run itself is the eval's (docs/spec/meal-plan.md, step 6).
func TestEP18_TheJobTheDayBeforeSaysNothingWithoutSomethingToDo(t *testing.T) {
	sk := essensplanSkill(t)
	var job *skills.JobTemplate
	for i := range sk.Templates {
		if sk.Templates[i].Key == "vorbereitung" {
			job = &sk.Templates[i]
		}
	}
	if job == nil {
		t.Fatalf("no job template vorbereitung: %v", sk.Templates)
	}
	if len(job.First) != 1 || job.First[0].Cron != "0 18 * * *" || job.To != "" || job.PerPerson {
		t.Errorf("first jobs %v, to %q, per person %v", job.First, job.To, job.PerPerson)
	}
	for _, w := range []string{"essensplan", "morgen", "ohne Rezept: importance 0 und spoken leer",
		"Braucht es nichts vorher, oder lässt sich das Rezept nicht\nlesen: importance 0 und spoken leer"} {
		if !strings.Contains(job.Task, strings.ReplaceAll(w, "\n", " ")) {
			t.Errorf("task lacks %q:\n%s", w, job.Task)
		}
	}
}

func TestEP19_TheSkillTellsTheModelToStartKochenWithTheEntrysRecipe(t *testing.T) {
	body := essensplanSkill(t).Body
	for _, w := range []string{"starte\nkochen ohne Auswahl mit `thread_start` (target kochen)", "der Name, die Adresse und die Portionen aus dem Plan"} {
		if !strings.Contains(body, w) {
			t.Errorf("prose lacks %q", w)
		}
	}
}
