package skills_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
)

// The skill kochen-mealie's tools against a fake Mealie
// (docs/spec/mealie-cooking.md, step 6). The answers have the shape Mealie
// 3.33.0 gave in the trial (What Mealie gives).

const mealieURL = "http://mealie.example:9925"

// mealieFake answers the skill's requests as Mealie does; status or err,
// when set, is every answer's; body replaces the recipe's answer.
type mealieFake struct {
	status int
	err    error
	body   string
	reqs   []string
	skills []string
}

func unit(name string) map[string]any {
	return map[string]any{"id": "u-" + name, "name": name, "abbreviation": name, "useAbbreviation": false, "pluralName": nil}
}

func food(name, plural string) map[string]any {
	f := map[string]any{"id": "f-" + name, "name": name, "pluralName": nil}
	if plural != "" {
		f["pluralName"] = plural
	}
	return f
}

func ingredient(q float64, u, f map[string]any, note, display string) map[string]any {
	return map[string]any{"quantity": q, "unit": u, "food": f, "note": note, "display": display, "title": nil,
		"originalText": nil, "referenceId": "r"}
}

func mealieRecipes() map[string]map[string]any {
	return map[string]map[string]any{
		"pfannkuchen": {"id": "a6137009", "name": "Pfannkuchen", "slug": "pfannkuchen", "image": "4uyY", "rating": 4.0,
			"recipeServings": 4.0, "totalTime": "30 Minuten",
			"recipeIngredient": []any{
				ingredient(250, unit("g"), food("Mehl", ""), "", "250 g Mehl"),
				ingredient(0.5, unit("l"), food("Milch", ""), "", "¹/₂ l Milch"),
				ingredient(3, nil, food("Eier", ""), "Größe M", "3 Eier Größe M"),
				ingredient(0, nil, nil, "1 Prise Salz", "1 Prise Salz"),
			},
			"recipeInstructions": []any{
				map[string]any{"id": "s1", "title": "Teig", "text": "Mehl, Milch, Eier und Salz glatt rühren und 10 Minuten quellen lassen."},
				map[string]any{"id": "s2", "title": "", "text": "Von beiden Seiten goldbraun backen."},
				map[string]any{"id": "s3", "title": "", "text": "  "},
			}},
		"apfelpfannkuchen": {"id": "b2", "name": "Apfelpfannkuchen", "slug": "apfelpfannkuchen", "image": nil, "rating": nil,
			"recipeServings": 0.0, "totalTime": nil,
			"recipeIngredient": []any{ingredient(2, nil, food("Apfel", "Äpfel"), "", "2 Äpfel"),
				ingredient(150, unit("g"), food("Mehl", ""), "", "150 g Mehl")},
			"recipeInstructions": []any{map[string]any{"id": "s1", "title": nil, "text": "Äpfel schneiden."}}},
	}
}

func (f *mealieFake) Request(_ context.Context, skill, method, raw string, _ []byte) (int, []byte, error) {
	f.reqs = append(f.reqs, method+" "+strings.TrimPrefix(raw, mealieURL))
	f.skills = append(f.skills, skill)
	if f.err != nil {
		return 0, nil, f.err
	}
	if f.status != 0 {
		return f.status, []byte(`{"detail":"kaputt"}`), nil
	}
	u, _ := url.Parse(raw)
	path := strings.TrimPrefix(u.Path, "/api/")
	recipes := mealieRecipes()
	answer := func(v any) (int, []byte, error) {
		b, _ := json.Marshal(v)
		return 200, b, nil
	}
	switch {
	case path == "recipes":
		q := strings.ToLower(u.Query().Get("search"))
		var items []any
		for _, slug := range []string{"pfannkuchen", "apfelpfannkuchen"} {
			r := recipes[slug]
			if strings.Contains(strings.ToLower(r["name"].(string)), q) {
				items = append(items, map[string]any{"id": r["id"], "name": r["name"], "slug": slug, "image": r["image"],
					"rating": r["rating"], "totalTime": r["totalTime"], "recipeServings": r["recipeServings"]})
			}
		}
		return answer(map[string]any{"page": 1, "per_page": 5, "total": len(items), "total_pages": 1, "items": items})
	case strings.HasPrefix(path, "recipes/"):
		if f.body != "" {
			return 200, []byte(f.body), nil
		}
		r, ok := recipes[strings.TrimPrefix(path, "recipes/")]
		if !ok {
			return 404, []byte(`{"detail":"Not Found"}`), nil
		}
		return answer(r)
	}
	return 0, nil, fmt.Errorf("%s %s is not Mealie's", method, raw)
}

// kept is what mira.keep_recipe was given.
type kept struct{ title, picture string }

func runMealie(t *testing.T, f *mealieFake, tool, args string) (string, []kept, error) {
	t.Helper()
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{
		"kochen-mealie": {"url": mealieURL + "/", "token": "abc"}})
	if len(problems) > 0 || len(loaded) != 1 || loaded[0].Starlark == nil {
		t.Fatalf("kochen-mealie did not load: %v", problems)
	}
	var k []kept
	res := loaded[0].Starlark.Call(context.Background(), tool, json.RawMessage(args), startools.Env{Requester: f,
		KeepRecipe: func(_ context.Context, title, picture string) { k = append(k, kept{title, picture}) }})
	return res.Text, k, res.Err
}

const mealiePicture = mealieURL + "/api/media/recipes/a6137009/images/min-original.webp"

// ML-09 suchen gives up to five hits
func TestML09_SuchenGivesUpToFiveHits(t *testing.T) {
	f := &mealieFake{}
	// Given Mealie has recipes matching "Pfannkuchen"
	// When suchen is called with "Pfannkuchen"
	out, _, err := runMealie(t, f, "suchen", `{"gericht":" Pfannkuchen "}`)
	// Then it sends one GET with search and perPage 5 and the token
	if err != nil || len(f.reqs) != 1 || f.reqs[0] != "GET /api/recipes?perPage=5&search=Pfannkuchen" || f.skills[0] != "kochen-mealie" {
		t.Fatalf("%v %v %v", err, f.reqs, f.skills)
	}
	// And it gives gefunden and per hit name, kennung, bewertung, dauer and bild, leaving out what Mealie does not set
	want := `{"gefunden":2,"treffer":[{"bewertung":4,"bild":"` + mealiePicture + `","dauer":"30 Minuten","kennung":"pfannkuchen","name":"Pfannkuchen"},` +
		`{"kennung":"apfelpfannkuchen","name":"Apfelpfannkuchen"}]}`
	if out != want {
		t.Errorf("got  %s\nwant %s", out, want)
	}
	if _, _, err := runMealie(t, f, "suchen", `{"gericht":"  "}`); err == nil || !strings.Contains(err.Error(), "gericht ist leer") {
		t.Errorf("empty: %v", err)
	}
}

// ML-10 rezept as the recipe is
func TestML10_RezeptAsTheRecipeIs(t *testing.T) {
	f := &mealieFake{}
	// Given Pfannkuchen for 4 portions in Mealie
	// When rezept is called with its kennung and no portions
	out, k, err := runMealie(t, f, "rezept", `{"kennung":"pfannkuchen"}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then it gives the title, 4 portions, Mealie's ingredient lines and the steps with their titles
	want := "Rezept: Pfannkuchen\nPortionen: 4\nDauer: 30 Minuten\nZutaten:\n- 250 g Mehl\n- 0,5 l Milch\n- 3 Eier Größe M\n- 1 Prise Salz\n" +
		"Schritte (für 4 Portionen; ihre Mengen sind nicht umgerechnet, nimm die Mengen aus den Zutaten):\n" +
		"1. Teig: Mehl, Milch, Eier und Salz glatt rühren und 10 Minuten quellen lassen.\n2. Von beiden Seiten goldbraun backen."
	if out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
	if len(f.reqs) != 1 || f.reqs[0] != "GET /api/recipes/pfannkuchen" {
		t.Errorf("requests %v", f.reqs)
	}
	// And it keeps the title and the picture's address with mira.keep_recipe
	if len(k) != 1 || k[0] != (kept{"Pfannkuchen", mealiePicture}) {
		t.Errorf("kept %+v", k)
	}
}

// ML-11 rezept scales the split amounts
func TestML11_RezeptScalesTheSplitAmounts(t *testing.T) {
	// Given Pfannkuchen for 4 portions with 250 g Mehl, 0.5 l Milch and 3 Eier
	// When rezept is called for 2 portions
	out, _, err := runMealie(t, &mealieFake{}, "rezept", `{"kennung":"pfannkuchen","portionen":2}`)
	if err != nil {
		t.Fatal(err)
	}
	// Then the lines are 125 g Mehl, 0.25 l Milch and 2 Eier (counted, rounded up)
	for _, line := range []string{"- 125 g Mehl\n", "- 0,25 l Milch\n", "- 2 Eier Größe M\n"} {
		if !strings.Contains(out, line) {
			t.Errorf("no %q in\n%s", line, out)
		}
	}
	// And the answer says the recipe is for 4 and the amounts are scaled
	if !strings.Contains(out, "Portionen: 2 (das Rezept ist für 4; die Mengen unten sind umgerechnet)") {
		t.Errorf("portions in\n%s", out)
	}
	// A food's plural is used for more than one; portions out of range fail.
	out, _, _ = runMealie(t, &mealieFake{}, "rezept", `{"kennung":"apfelpfannkuchen"}`)
	if !strings.Contains(out, "- 2 Äpfel\n") {
		t.Errorf("plural in\n%s", out)
	}
	if _, _, err := runMealie(t, &mealieFake{}, "rezept", `{"kennung":"pfannkuchen","portionen":21}`); err == nil ||
		!strings.Contains(err.Error(), "21 Portionen gehen nicht") {
		t.Errorf("21: %v", err)
	}
}

// ML-12 An unsplit ingredient is marked when scaled
func TestML12_AnUnsplitIngredientIsMarkedWhenScaled(t *testing.T) {
	// Given Pfannkuchen with the unsplit ingredient "1 Prise Salz"
	// When rezept is called for 6 portions
	out, _, _ := runMealie(t, &mealieFake{}, "rezept", `{"kennung":"pfannkuchen","portionen":6}`)
	// Then the line is "1 Prise Salz (nicht umgerechnet)"
	if !strings.Contains(out, "- 1 Prise Salz (nicht umgerechnet)\n") || !strings.Contains(out, "- 375 g Mehl\n") || !strings.Contains(out, "- 5 Eier") {
		t.Errorf("6 portions:\n%s", out)
	}
	// And called without portions, the line has no mark
	out, _, _ = runMealie(t, &mealieFake{}, "rezept", `{"kennung":"pfannkuchen","portionen":4}`)
	if strings.Contains(out, "nicht umgerechnet)") {
		t.Errorf("4 portions:\n%s", out)
	}
}

// ML-13 A recipe without portions is not scaled
func TestML13_ARecipeWithoutPortionsIsNotScaled(t *testing.T) {
	// Given a recipe without recipeServings
	// When rezept is called for 2 portions
	out, k, err := runMealie(t, &mealieFake{}, "rezept", `{"kennung":"apfelpfannkuchen","portionen":2}`)
	// Then it gives the recipe as it is and says it names no portions and is not scaled
	if err != nil || !strings.Contains(out, "Portionen: das Rezept nennt keine; die Mengen sind nicht umgerechnet") ||
		!strings.Contains(out, "- 150 g Mehl\n") || !strings.Contains(out, "Schritte (für die Portionen des Rezepts;") {
		t.Errorf("%v\n%s", err, out)
	}
	// A recipe without a picture keeps its title only.
	if len(k) != 1 || k[0] != (kept{"Apfelpfannkuchen", ""}) {
		t.Errorf("kept %+v", k)
	}
}

// ML-14 Mealie refuses or cannot be reached
func TestML14_MealieRefusesOrCannotBeReached(t *testing.T) {
	// Given Mealie answers 401, or 500, or cannot be reached
	for _, c := range []struct {
		f    *mealieFake
		want string
	}{
		{&mealieFake{status: 401}, "Mealie lehnt den API-Token ab (401)"},
		{&mealieFake{status: 500}, "Mealie antwortet mit Fehler 500"},
		{&mealieFake{err: errors.New("dial tcp: connection refused")}, "connection refused"},
	} {
		// When suchen or rezept is called
		for _, call := range [][2]string{{"suchen", `{"gericht":"Pfannkuchen"}`}, {"rezept", `{"kennung":"pfannkuchen"}`}} {
			_, k, err := runMealie(t, c.f, call[0], call[1])
			// Then the tool's error names what failed (the api module's log line names the address)
			if err == nil || !strings.Contains(err.Error(), c.want) || len(k) != 0 {
				t.Errorf("%s with %+v: %v", call[0], c.f, err)
			}
		}
	}
}

// ML-15 A kennung Mealie does not know
func TestML15_AKennungMealieDoesNotKnow(t *testing.T) {
	// Given Mealie answers 404 for the kennung
	// When rezept is called
	_, k, err := runMealie(t, &mealieFake{}, "rezept", `{"kennung":"crepes"}`)
	// Then the tool's error names the kennung
	if err == nil || !strings.Contains(err.Error(), `kein Rezept mit der Kennung "crepes"`) || len(k) != 0 {
		t.Errorf("%v", err)
	}
	// A kennung that is no slug is refused before a request.
	f := &mealieFake{}
	if _, _, err := runMealie(t, f, "rezept", `{"kennung":"../users/self"}`); err == nil || len(f.reqs) != 0 {
		t.Errorf("not a slug: %v %v", err, f.reqs)
	}
}

// ML-16 A recipe that does not read
func TestML16_ARecipeThatDoesNotRead(t *testing.T) {
	// Given Mealie's answer is not JSON, or has no ingredients, or no steps
	for body, want := range map[string]string{
		`<html>Proxy</html>`: "kein JSON: <html>Proxy</html>",
		`{"id":"x","name":"Leer","recipeIngredient":[],"recipeInstructions":[{"text":"a"}]}`:                                "hat in Mealie keine Zutaten",
		`{"id":"x","name":"Leer","recipeIngredient":[{"quantity":0,"display":"Salz"}],"recipeInstructions":[{"text":" "}]}`: "hat in Mealie keine Schritte",
		`[1,2]`: "ist kein Rezept: [1,2]",
	} {
		// When rezept is called
		_, k, err := runMealie(t, &mealieFake{body: body}, "rezept", `{"kennung":"pfannkuchen"}`)
		// Then the tool's error says what is missing with the start of the answer
		if err == nil || !strings.Contains(err.Error(), want) || len(k) != 0 {
			t.Errorf("%s: %v", body, err)
		}
	}
}
