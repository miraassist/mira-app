package mealplan

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// The skill kochen's tool rezept (docs/spec/cooking.md): a chefkoch recipe
// read from its JSON as the meal plan reads it, the amounts scaled by the
// code; the model only splits the instructions into steps.

// CookSkill is the skill the tool comes with; ToolRecipe its name.
const (
	CookSkill  = "kochen"
	ToolRecipe = "rezept"
)

type cookTexts struct {
	desc, pAddress, pPortions                       string
	head, portionsSame, portionsScaled, ingredients string
	resting, instructions                           string
	badArgs, notChefkoch, badPortions               string
}

var cookCatalog = map[i18n.Lang]cookTexts{
	i18n.DE: {
		desc: "Liest ein Rezept von chefkoch.de: Zutaten mit Mengen, für die gewünschten Portionen schon umgerechnet, " +
			"dazu Ruhezeit und Anleitung. Die Mengen der Zutaten übernimmst du so, wie sie sind; die Anleitung gilt für " +
			"die Portionen des Rezepts, ihre Mengen sind nicht umgerechnet. Für eine andere Zahl von Portionen ruf das " +
			"Werkzeug erneut auf, rechne nie selbst.",
		pAddress:       "die Adresse des Rezepts auf chefkoch.de (https://www.chefkoch.de/rezepte/…)",
		pPortions:      "für wie viele Portionen (1 bis 20); ohne: so viele, wie das Rezept angibt",
		head:           "Rezept: %s\n",
		portionsSame:   "Portionen: %d\n",
		portionsScaled: "Portionen: %d (das Rezept ist für %d; die Mengen unten sind umgerechnet)\n",
		ingredients:    "Zutaten:\n",
		resting:        "Ruhezeit: %d Minuten\n",
		instructions:   "Anleitung (für %d Portionen; ihre Mengen sind nicht umgerechnet, nimm die Mengen aus den Zutaten): %s",
		badArgs:        "rezept: die Angaben sind kein gültiges JSON: %v",
		notChefkoch:    "rezept: %q ist keine Adresse eines Rezepts auf chefkoch.de (https://www.chefkoch.de/rezepte/…); nur solche kann ich lesen",
		badPortions:    "rezept: %d Portionen gehen nicht; es sind 1 bis %d",
	},
	i18n.EN: {
		desc: "Reads a recipe on chefkoch.de: the ingredients with amounts, already scaled to the portions asked, and " +
			"the resting time and the instructions. Take the ingredients' amounts as they are; the instructions are for " +
			"the recipe's portions, their amounts are not scaled. For another number of portions call the tool again; " +
			"never work out amounts yourself.",
		pAddress:       "the recipe's address on chefkoch.de (https://www.chefkoch.de/rezepte/…)",
		pPortions:      "for how many portions (1 to 20); without: as many as the recipe says",
		head:           "Recipe: %s\n",
		portionsSame:   "Portions: %d\n",
		portionsScaled: "Portions: %d (the recipe is for %d; the amounts below are scaled)\n",
		ingredients:    "Ingredients:\n",
		resting:        "Resting time: %d minutes\n",
		instructions:   "Instructions (for %d portions; their amounts are not scaled, take the amounts from the ingredients): %s",
		badArgs:        "rezept: the arguments are not valid JSON: %v",
		notChefkoch:    "rezept: %q is not the address of a recipe on chefkoch.de (https://www.chefkoch.de/rezepte/…); only those can be read",
		badPortions:    "rezept: %d portions cannot be; it is 1 to %d",
	},
	i18n.IT: {
		desc: "Legge una ricetta su chefkoch.de: gli ingredienti con le quantità, già convertite per le porzioni richieste, e " +
			"il tempo di riposo e le istruzioni. Prendi le quantità degli ingredienti così come sono; le istruzioni valgono per " +
			"le porzioni della ricetta, le loro quantità non sono convertite. Per un altro numero di porzioni chiama di nuovo lo strumento; " +
			"non calcolare mai le quantità da solo.",
		pAddress:       "l'indirizzo della ricetta su chefkoch.de (https://www.chefkoch.de/rezepte/…)",
		pPortions:      "per quante porzioni (da 1 a 20); senza: tante quante indica la ricetta",
		head:           "Ricetta: %s\n",
		portionsSame:   "Porzioni: %d\n",
		portionsScaled: "Porzioni: %d (la ricetta è per %d; le quantità qui sotto sono convertite)\n",
		ingredients:    "Ingredienti:\n",
		resting:        "Tempo di riposo: %d minuti\n",
		instructions:   "Istruzioni (per %d porzioni; le loro quantità non sono convertite, prendi le quantità dagli ingredienti): %s",
		badArgs:        "rezept: i dati non sono JSON valido: %v",
		notChefkoch:    "rezept: %q non è l'indirizzo di una ricetta su chefkoch.de (https://www.chefkoch.de/rezepte/…); si possono leggere solo quelle",
		badPortions:    "rezept: %d porzioni non sono possibili; vanno da 1 a %d",
	},
}

func (p *Plan) cookTexts(ctx context.Context) cookTexts { return i18n.Pick(cookCatalog, p.lang(ctx)) }

// cookTool is rezept: it only reads, and its answer is third-party text.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (p *Plan) cookTool() tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(cookCatalog, l).desc }
	schema := func(l i18n.Lang) string {
		tx := i18n.Pick(cookCatalog, l)
		return fmt.Sprintf(`{"type":"object","properties":{"adresse":{"type":"string","description":%q},"portionen":{"type":"integer","description":%q}},"required":["adresse"]}`,
			tx.pAddress, tx.pPortions)
	}
	return tools.InternalTool{
		Name: ToolRecipe, Description: describe(p.opts.Lang), Skill: CookSkill, Background: true, ReadOnly: true, WebContent: true,
		Schema: schema(p.opts.Lang), DescribeIn: describe, SchemaIn: schema,
		Run: p.recipe,
	}
}

func (p *Plan) recipe(ctx context.Context, inv tools.Invocation) (string, error) {
	tx := p.cookTexts(ctx)
	var in struct {
		Address  string `json:"adresse"`
		Portions int    `json:"portionen"`
	}
	if err := json.Unmarshal(inv.Args, &in); err != nil {
		return "", fmt.Errorf(tx.badArgs, err)
	}
	id := chefkochID(strings.TrimSpace(in.Address))
	if id == "" {
		return "", fmt.Errorf(tx.notChefkoch, in.Address)
	}
	if in.Portions < 0 || in.Portions > maxPortions {
		return "", fmt.Errorf(tx.badPortions, in.Portions, maxPortions)
	}
	r, u, err := p.fetchChefkoch(ctx, id)
	if err != nil {
		return "", err
	}
	items, err := ingredientsOf(r, u, in.Portions)
	if err != nil {
		return "", err
	}
	p.keepRecipe(ctx, inv, r, in.Address)
	var b strings.Builder
	fmt.Fprintf(&b, tx.head, strings.TrimSpace(r.Title))
	switch {
	case in.Portions > 0 && r.Servings > 0 && in.Portions != r.Servings:
		fmt.Fprintf(&b, tx.portionsScaled, in.Portions, r.Servings)
	case r.Servings > 0:
		fmt.Fprintf(&b, tx.portionsSame, r.Servings)
	}
	b.WriteString(tx.ingredients)
	for _, ing := range items {
		it := &item{name: ing.Name, unit: ing.Unit, one: ing.one, unitOne: ing.unitOne}
		if ing.Amount != nil {
			it.amount, it.hasAmount = *ing.Amount, true
		}
		fmt.Fprintf(&b, "- %s\n", itemText(p.lang(ctx), it))
	}
	if r.RestingTime > 0 {
		fmt.Fprintf(&b, tx.resting, r.RestingTime)
	}
	fmt.Fprintf(&b, tx.instructions, r.Servings, cut(strings.Join(strings.Fields(r.Instructions), " "), maxSteps))
	return b.String(), nil
}

// pictureFormat is the size asked of chefkoch's picture: as large as the
// cooking page shows it, and well under the add-on's 256 KB.
const pictureFormat = "crop-960x540"

// keepRecipe hands the recipe's title and picture to the open thread of
// kochen (docs/spec/techo5-cooking.md, decisions 14 and 15). A recipe without
// a picture writes a line; the tool's answer is the same either way.
func (p *Plan) keepRecipe(ctx context.Context, inv tools.Invocation, r chefkochRecipe, address string) {
	if p.opts.Recipe == nil {
		return
	}
	pic := strings.ReplaceAll(strings.TrimSpace(r.PictureTemplate), "<format>", pictureFormat)
	if !strings.HasPrefix(pic, "https://") {
		p.log.Info("the recipe names no picture; the cooking page shows none", "recipe", address, "template", r.PictureTemplate)
		pic = ""
	}
	p.opts.Recipe(ctx, inv, strings.TrimSpace(r.Title), pic)
}
