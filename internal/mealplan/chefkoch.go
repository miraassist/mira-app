package mealplan

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strings"
)

// A recipe on chefkoch.de is read from its JSON (docs/spec/meal-plan.md,
// decision 11): amounts, units and names as chefkoch keeps them, for the
// recipe's servings; the code scales them and marks the staples.

// chefkochAPI is where a recipe's JSON is; a test sets its own.
const chefkochAPI = "https://api.chefkoch.de"

var chefkochPage = regexp.MustCompile(`^https?://(?:www\.)?chefkoch\.de/rezepte/(\d+)(?:/|$)`)

// chefkochID is the recipe's number of a chefkoch.de address ("" for any
// other address).
func chefkochID(recipe string) string {
	if m := chefkochPage.FindStringSubmatch(recipe); m != nil {
		return m[1]
	}
	return ""
}

type chefkochRecipe struct {
	Title        string `json:"title"`
	Servings     int    `json:"servings"`
	Instructions string `json:"instructions"`
	RestingTime  int    `json:"restingTime"`
	// PictureTemplate is the preview picture's address with "<format>" in
	// it (docs/spec/techo5-cooking.md, decision 14); "" for none.
	PictureTemplate string `json:"previewImageUrlTemplate"`
	Groups          []struct {
		Ingredients []struct {
			Name    string  `json:"name"`
			Amount  float64 `json:"amount"`
			Unit    string  `json:"unit"`
			Product string  `json:"productGroup"`
		} `json:"ingredients"`
	} `json:"ingredientGroups"`
}

// readChefkoch reads a chefkoch recipe's ingredients for the portions (0:
// as the recipe is).
func (p *Plan) readChefkoch(ctx context.Context, id string, portions int) ([]Ingredient, error) {
	r, u, err := p.fetchChefkoch(ctx, id)
	if err != nil {
		return nil, err
	}
	return ingredientsOf(r, u, portions)
}

// ingredientsOf are a chefkoch recipe's ingredients for the portions (0: as
// the recipe is); u is its address, for the error.
func ingredientsOf(r chefkochRecipe, u string, portions int) ([]Ingredient, error) {
	factor := 1.0
	if portions > 0 && r.Servings > 0 {
		factor = float64(portions) / float64(r.Servings)
	}
	var out []Ingredient
	for _, g := range r.Groups {
		for _, in := range g.Ingredients {
			name, one := forms(in.Name)
			if name == "" {
				continue
			}
			ing := Ingredient{Name: name, one: one, Staple: chefkochStaple(name, in.Unit, in.Product)}
			ing.Unit, ing.unitOne = forms(in.Unit)
			if in.Amount > 0 {
				a := in.Amount * factor
				if counted(ing.Unit) {
					a = math.Ceil(a - 1e-9)
				}
				ing.Amount = &a
			}
			out = append(out, ing)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("GET %s: the recipe has no ingredients", u)
	}
	return out, nil
}

// fetchChefkoch is a chefkoch recipe's JSON, and its address for errors.
func (p *Plan) fetchChefkoch(ctx context.Context, id string) (chefkochRecipe, string, error) {
	var r chefkochRecipe
	u := strings.TrimRight(p.opts.ChefkochAPI, "/") + "/v2/recipes/" + id
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return r, u, err
	}
	resp, err := p.opts.HTTP.Do(req)
	if err != nil {
		return r, u, fmt.Errorf("GET %s: %w", u, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return r, u, fmt.Errorf("GET %s: %w", u, err)
	}
	if resp.StatusCode != http.StatusOK {
		return r, u, fmt.Errorf("GET %s: HTTP %d %s", u, resp.StatusCode, cut(string(body), 80))
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return r, u, fmt.Errorf("GET %s: no recipe JSON (%w), it starts %q", u, err, cut(string(body), 80))
	}
	return r, u, nil
}

// maxSteps bounds a recipe's steps in essensplan's answer.
const maxSteps = 3000

// steps are a chefkoch recipe's steps and resting time for essensplan with
// schritte (the job vorbereitung); another site's recipe has none here.
func (p *Plan) steps(ctx context.Context, tx texts, recipe string) string {
	id := chefkochID(recipe)
	if id == "" {
		return tx.stepsOther
	}
	r, u, err := p.fetchChefkoch(ctx, id)
	if err != nil {
		p.log.Warn("could not read a recipe's steps; essensplan says so", "recipe", u, "error", err)
		return fmt.Sprintf(tx.stepsFailed, err)
	}
	out := ""
	if r.RestingTime > 0 {
		out = fmt.Sprintf(tx.resting, r.RestingTime)
	}
	return out + fmt.Sprintf(tx.stepsLine, cut(strings.Join(strings.Fields(r.Instructions), " "), maxSteps))
}

var pluralMark = regexp.MustCompile(`(\pL)(?:\((\pL+)\)|/(\pL+))`)

// forms are chefkoch's "Zwiebel(n), rote" or "Zehe/n" as the plural
// ("Zwiebeln, rote", "Zehen") and the singular ("Zwiebel, rote", "Zehe").
func forms(s string) (plural, singular string) {
	s = strings.Join(strings.Fields(s), " ")
	plural = pluralMark.ReplaceAllString(s, "$1$2$3")
	singular = pluralMark.ReplaceAllString(s, "$1")
	return plural, singular
}

// counted: an amount of this unit is a number of things, never a part
// ("1,5 Zwiebeln" are 2).
func counted(unit string) bool {
	switch strings.ToLower(unit) {
	case "", "zehen", "stangen", "bund", "pck.", "dose", "dosen", "kleine", "große", "m.-große", "scheiben", "stück", "prise":
		return true
	}
	return false
}

// chefkochStaple: what a household mostly has (decision 13), by chefkoch's
// product group and a few names; a dried herb by the teaspoon too.
func chefkochStaple(name, unit, product string) bool {
	switch strings.Join(strings.Fields(product), " ") {
	case "Gewürze", "Salz und Zucker":
		return true
	}
	n := strings.ToLower(name)
	for _, s := range []string{"öl", "essig"} {
		if strings.HasSuffix(n, s) {
			return true
		}
	}
	switch n {
	case "mehl", "wasser", "pfeffer", "backpulver", "natron", "speisestärke":
		return true
	}
	switch strings.ToLower(unit) {
	case "tl", "prise", "msp.", "msp":
		return strings.HasPrefix(product, "Obst")
	}
	return false
}
