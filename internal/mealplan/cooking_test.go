package mealplan

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// pancakes is a recipe for 4 as chefkoch's JSON has it (cut down).
const pancakes = `{"title":"Der perfekte Pfannkuchen","servings":4,"restingTime":30,
 "instructions":"Mehl mit 500 ml Milch verrühren.\n\nDie Eier unterrühren und den Teig ruhen lassen.",
 "ingredientGroups":[{"header":"","ingredients":[
 {"name":"Mehl","amount":250.0,"unit":"g","productGroup":"Backzutaten"},
 {"name":"Milch","amount":500.0,"unit":"ml","productGroup":"Milchprodukte"},
 {"name":"Ei(er)","amount":3.0,"unit":"","productGroup":"Milchprodukte,  Käse,  Eier & Co."},
 {"name":"Salz","amount":1.0,"unit":"Prise","productGroup":"Salz und Zucker"},
 {"name":"Butter zum Braten","amount":0.0,"unit":"","productGroup":"Milchprodukte"}]}]}`

const pancakesURL = "https://www.chefkoch.de/rezepte/1208161226570428/Der-perfekte-Pfannkuchen.html"

// cookServer answers the recipe's JSON with status and body; it keeps what
// was asked.
func cookServer(t *testing.T, status int, body string) (*Plan, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.URL.Path)
		mu.Unlock()
		if r.URL.Path != "/v2/recipes/1208161226570428" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return New(Options{Lang: i18n.DE, HTTP: srv.Client(), ChefkochAPI: srv.URL}), &asked
}

func callRecipe(t *testing.T, p *Plan, args map[string]any) (string, error) {
	t.Helper()
	raw, _ := json.Marshal(args)
	return p.recipe(context.Background(), tools.Invocation{Args: raw})
}

// KO-01: the code scales the amounts to the portions, a counted thing to a
// whole one, and says the instructions' amounts are not scaled.
func TestKO01_TheRecipeIsReadForThePortions(t *testing.T) {
	p, _ := cookServer(t, http.StatusOK, pancakes)
	out, err := callRecipe(t, p, map[string]any{"adresse": pancakesURL, "portionen": 2})
	if err != nil {
		t.Fatal(err)
	}
	want := "Rezept: Der perfekte Pfannkuchen\n" +
		"Portionen: 2 (das Rezept ist für 4; die Mengen unten sind umgerechnet)\n" +
		"Zutaten:\n" +
		"- 125 g Mehl\n" +
		"- 250 ml Milch\n" +
		"- 2 Eier\n" +
		"- 1 Prise Salz\n" +
		"- Butter zum Braten\n" +
		"Ruhezeit: 30 Minuten\n" +
		"Anleitung (für 4 Portionen; ihre Mengen sind nicht umgerechnet, nimm die Mengen aus den Zutaten): " +
		"Mehl mit 500 ml Milch verrühren. Die Eier unterrühren und den Teig ruhen lassen."
	if out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// KO-02: without portions the recipe as it is; one egg in the singular.
func TestKO02_WithoutPortionsTheRecipesOwn(t *testing.T) {
	one := strings.Replace(pancakes, `"amount":3.0,"unit":""`, `"amount":1.0,"unit":""`, 1)
	p, _ := cookServer(t, http.StatusOK, one)
	out, err := callRecipe(t, p, map[string]any{"adresse": pancakesURL})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"Portionen: 4\n", "- 250 g Mehl\n", "- 1 Ei\n", "- 1 Prise Salz\n"} {
		if !strings.Contains(out, s) {
			t.Errorf("%q missing in\n%s", s, out)
		}
	}
	if strings.Contains(out, "umgerechnet)") {
		t.Errorf("scaled without portions:\n%s", out)
	}
}

// KO-03: only a chefkoch recipe is read; the error names what came, and
// nothing is asked.
func TestKO03_AnotherAddressIsRefused(t *testing.T) {
	p, asked := cookServer(t, http.StatusOK, pancakes)
	for _, addr := range []string{"https://www.lecker.de/pfannkuchen", "", "Pfannkuchen"} {
		_, err := callRecipe(t, p, map[string]any{"adresse": addr})
		if err == nil || !strings.Contains(err.Error(), "keine Adresse eines Rezepts auf chefkoch.de") ||
			!strings.Contains(err.Error(), `"`+addr+`"`) {
			t.Errorf("%q: err = %v", addr, err)
		}
	}
	if len(*asked) != 0 {
		t.Errorf("chefkoch asked %v", *asked)
	}
}

// KO-04: portions out of bounds are refused with the number and the bound.
func TestKO04_PortionsOutOfBoundsAreRefused(t *testing.T) {
	p, asked := cookServer(t, http.StatusOK, pancakes)
	for _, n := range []int{-1, 21} {
		_, err := callRecipe(t, p, map[string]any{"adresse": pancakesURL, "portionen": n})
		if err == nil || !strings.Contains(err.Error(), "1 bis 20") {
			t.Errorf("%d: err = %v", n, err)
		}
	}
	if len(*asked) != 0 {
		t.Errorf("chefkoch asked %v", *asked)
	}
}

// KO-04: the bounds themselves are portions.
func TestKO04_OneAndTwentyPortionsAreRead(t *testing.T) {
	p, _ := cookServer(t, http.StatusOK, pancakes)
	for _, n := range []int{1, 20} {
		out, err := callRecipe(t, p, map[string]any{"adresse": pancakesURL, "portionen": n})
		if err != nil || !strings.Contains(out, fmt.Sprintf("Portionen: %d (", n)) {
			t.Errorf("%d: err = %v, out:\n%s", n, err, out)
		}
	}
}

// KO-01: a recipe without a resting time has no line for it.
func TestKO01_NoRestingTimeNoLine(t *testing.T) {
	p, _ := cookServer(t, http.StatusOK, strings.Replace(pancakes, `"restingTime":30`, `"restingTime":0`, 1))
	out, err := callRecipe(t, p, map[string]any{"adresse": pancakesURL})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Ruhezeit") {
		t.Errorf("a resting time of 0 is named:\n%s", out)
	}
}

// KO-05: a failed read names the URL and what came back; never an empty
// recipe.
func TestKO05_AFailedReadNamesTheURLAndTheAnswer(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
		want   []string
	}{
		"503":            {http.StatusServiceUnavailable, "upstream down", []string{"/v2/recipes/1208161226570428", "HTTP 503", "upstream down"}},
		"no JSON":        {http.StatusOK, "<html>Wartung</html>", []string{"/v2/recipes/1208161226570428", "no recipe JSON", "<html>Wartung"}},
		"no ingredients": {http.StatusOK, `{"title":"Leer","servings":2,"ingredientGroups":[]}`, []string{"/v2/recipes/1208161226570428", "no ingredients"}},
	} {
		t.Run(name, func(t *testing.T) {
			p, _ := cookServer(t, c.status, c.body)
			out, err := callRecipe(t, p, map[string]any{"adresse": pancakesURL})
			if err == nil {
				t.Fatalf("no error, answer %q", out)
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("err %q does not name %q", err, w)
				}
			}
		})
	}
}

// The tool comes with the skill kochen, only reads, and its answer is
// third-party text (the right web).
func TestKO01_TheToolIsTheSkillsAndWebContent(t *testing.T) {
	p, _ := cookServer(t, http.StatusOK, pancakes)
	var found bool
	for _, tool := range p.Tools() {
		if tool.Name == ToolRecipe {
			found = true
			if tool.Skill != CookSkill || !tool.ReadOnly || !tool.WebContent {
				t.Errorf("rezept: skill %q, read only %v, web content %v", tool.Skill, tool.ReadOnly, tool.WebContent)
			}
		}
	}
	if !found {
		t.Error("no tool rezept")
	}
}

// TK-12: rezept hands the recipe's title and picture, sized for the page, on
// with its call; the answer is the same as without.
func TestTK12_RezeptHandsTheRecipesPictureOn(t *testing.T) {
	withPic := strings.Replace(pancakes, `"restingTime":30,`,
		`"restingTime":30,"previewImageUrlTemplate":"https://img.chefkoch-cdn.de/rezepte/1208161226570428/bilder/1626735/<format>/p.jpg",`, 1)
	p, _ := cookServer(t, http.StatusOK, withPic)
	var got []string
	var gotInv tools.Invocation
	p.opts.Recipe = func(_ context.Context, inv tools.Invocation, title, picture string) {
		got = append(got, title, picture)
		gotInv = inv
	}
	raw, _ := json.Marshal(map[string]any{"adresse": pancakesURL})
	out, err := p.recipe(context.Background(), tools.Invocation{Args: raw, SessionKey: "voice:thread:t1"})
	if err != nil {
		t.Fatal(err)
	}
	want := "https://img.chefkoch-cdn.de/rezepte/1208161226570428/bilder/1626735/crop-960x540/p.jpg"
	if len(got) != 2 || got[0] != "Der perfekte Pfannkuchen" || got[1] != want || gotInv.SessionKey != "voice:thread:t1" {
		t.Errorf("picture = %v, session %q", got, gotInv.SessionKey)
	}
	plain, _ := cookServer(t, http.StatusOK, pancakes)
	if again, _ := callRecipe(t, plain, map[string]any{"adresse": pancakesURL}); again != out {
		t.Errorf("the answer changed with the picture:\n%s\n%s", out, again)
	}
}

// TK-13: a recipe without a picture hands only its title on and writes a
// line with the recipe's address.
func TestTK13_ARecipeWithoutAPictureKeepsNothing(t *testing.T) {
	p, _ := cookServer(t, http.StatusOK, pancakes)
	var log strings.Builder
	p.log = slog.New(slog.NewTextHandler(&log, nil))
	var gotPic, gotTitle string
	p.opts.Recipe = func(_ context.Context, _ tools.Invocation, title, picture string) { gotTitle, gotPic = title, picture }
	if _, err := callRecipe(t, p, map[string]any{"adresse": pancakesURL}); err != nil {
		t.Fatal(err)
	}
	if gotPic != "" || gotTitle != "Der perfekte Pfannkuchen" || !strings.Contains(log.String(), "names no picture") || !strings.Contains(log.String(), pancakesURL) {
		t.Errorf("picture %q, title %q, log %s", gotPic, gotTitle, log.String())
	}
}
