package mealplan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/todo"
	"github.com/miraassist/mira-app/internal/tools"
)

// ToolShop is the shopping list's tool.
const ToolShop = "essensplan_einkauf"

// Agent reads a recipe's ingredients (docs/spec/meal-plan.md, decision 11).
const Agent = "essensplan.zutaten"

// The bounds of the reading (decision 11, The shopping list).
const (
	maxReads  = 4
	keepReads = time.Hour
	waitReads = 90 * time.Second
)

// Ingredient is one line of the agent's answer.
type Ingredient struct {
	Name   string   `json:"name"`
	Amount *float64 `json:"menge"`
	Unit   string   `json:"einheit"`
	Staple bool     `json:"grundzutat"`
	// one and unitOne are the singulars chefkoch names, for an amount of
	// 1 ("1 Zwiebel", "1 Zehe"); empty: as Name and Unit.
	one, unitOne string
}

// agentAnswer is the agent's JSON (its output schema in the skill).
type agentAnswer struct {
	Ingredients []Ingredient `json:"zutaten"`
	Error       string       `json:"fehler"`
}

// parseIngredients reads the agent's answer; an error names the start of
// the answer.
func parseIngredients(text string) ([]Ingredient, error) {
	var a agentAnswer
	if err := json.Unmarshal([]byte(strings.TrimSpace(text)), &a); err != nil {
		return nil, fmt.Errorf("the agent's answer is no ingredient list (%w), it starts %q", err, cut(text, 120))
	}
	if a.Error != "" {
		return nil, fmt.Errorf("the agent could not read the recipe: %s", cut(a.Error, 200))
	}
	var out []Ingredient
	for _, in := range a.Ingredients {
		in.Name, in.Unit = strings.Join(strings.Fields(in.Name), " "), strings.TrimSpace(in.Unit)
		if in.Name != "" {
			out = append(out, in)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the agent's answer has no ingredients, it starts %q", cut(text, 120))
	}
	return out, nil
}

// read is one recipe read for some portions: done is closed when it ends.
type read struct {
	recipe   string
	portions int
	done     chan struct{}
	items    []Ingredient
	err      error
	at       time.Time
}

func (r *read) ended() bool {
	select {
	case <-r.done:
		return true
	default:
		return false
	}
}

// reads are the reads running and those kept for an hour (key: address and
// portions). A failed read is not kept: the next asking starts it again.
type reads struct {
	p    *Plan
	sem  chan struct{}
	mu   sync.Mutex
	byID map[string]*read
}

func newReads(p *Plan) *reads {
	return &reads{p: p, sem: make(chan struct{}, maxReads), byID: map[string]*read{}}
}

// get is the read of a recipe for the portions: the one running, the one
// kept, or a new one started.
func (rs *reads) get(recipe string, portions int) *read {
	now := rs.p.opts.Clock.Now()
	key := recipe + "|" + strconv.Itoa(portions)
	rs.mu.Lock()
	defer rs.mu.Unlock()
	for k, r := range rs.byID {
		if r.ended() && (r.err != nil || now.Sub(r.at) >= keepReads) {
			delete(rs.byID, k)
		}
	}
	if r, ok := rs.byID[key]; ok {
		return r
	}
	r := &read{recipe: recipe, portions: portions, done: make(chan struct{})}
	rs.byID[key] = r
	if rs.p.opts.ReadRecipe == nil && chefkochID(recipe) == "" {
		r.err = errors.New("no agent reads recipes")
		close(r.done)
		return r
	}
	go rs.run(r)
	return r
}

// run reads in the background, at most four at once; it ends with the
// service (Base), not with the turn that started it.
func (rs *reads) run(r *read) {
	p := rs.p
	select {
	case rs.sem <- struct{}{}:
	case <-p.opts.Base.Done():
		r.err = p.opts.Base.Err()
		close(r.done)
		return
	}
	defer func() { <-rs.sem }()
	var items []Ingredient
	var err error
	if id := chefkochID(r.recipe); id != "" {
		// chefkoch's JSON: no model (decision 11).
		items, err = p.readChefkoch(p.opts.Base, id, r.portions)
	} else {
		var text string
		text, err = p.opts.ReadRecipe(p.opts.Base, r.recipe, r.portions)
		if err == nil {
			items, err = parseIngredients(text)
		}
	}
	if err != nil {
		p.log.Warn("a recipe was not read; the shopping list reads it again", "recipe", r.recipe, "portions", r.portions, "error", err)
	} else {
		p.log.Info("recipe read", "recipe", r.recipe, "portions", r.portions, "ingredients", len(items))
	}
	rs.mu.Lock()
	r.items, r.err, r.at = items, err, p.opts.Clock.Now()
	rs.mu.Unlock()
	close(r.done)
}

// shopTool is essensplan_einkauf.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (p *Plan) shopTool() tools.InternalTool {
	describe := func(l i18n.Lang) string { return textsFor(l).shopDesc }
	schema := func(l i18n.Lang) string {
		tx := textsFor(l)
		return fmt.Sprintf(`{"type":"object","properties":{"from":{"type":"string","description":%q},"to":{"type":"string","description":%q}}}`,
			tx.pFrom, tx.pTo)
	}
	return tools.InternalTool{
		Name: ToolShop, Description: describe(p.opts.Lang), Skill: Skill,
		Schema: schema(p.opts.Lang), DescribeIn: describe, SchemaIn: schema,
		Run: p.shop,
	}
}

// item is one line for the list: the same name and unit added up.
type item struct {
	name, unit   string
	one, unitOne string
	amount       float64
	hasAmount    bool
}

// shop is essensplan_einkauf (docs/spec/meal-plan.md, The shopping list).
func (p *Plan) shop(ctx context.Context, inv tools.Invocation) (string, error) {
	tx := p.texts(ctx)
	var in readInput
	if len(inv.Args) > 0 {
		if err := json.Unmarshal(inv.Args, &in); err != nil {
			return "", fmt.Errorf(tx.badArgs, ToolShop, err)
		}
	}
	from, to, err := p.window(ctx, tx, in.From, in.To)
	if err != nil {
		return "", err
	}
	list, answer, err := p.shoppingList(ctx)
	if err != nil || answer != "" {
		return answer, err
	}
	cal, answer, err := p.find(ctx)
	if err != nil || answer != "" {
		return answer, err
	}
	plan, err := p.entries(ctx, cal, from, to)
	if err != nil {
		return "", err
	}
	if len(plan) == 0 {
		return fmt.Sprintf(tx.shopNoPlan, formatDay(tx, from), formatDay(tx, to)), nil
	}
	// Step 2: wait for the reads, start the missing ones.
	type need struct {
		e Entry
		r *read
	}
	var needs []need
	var without []string
	for _, e := range plan {
		if e.Recipe == "" {
			without = append(without, formatDay(tx, e.Day)+" "+e.Dish)
			continue
		}
		needs = append(needs, need{e, p.reads.get(e.Recipe, e.Portions)})
	}
	timer := p.opts.Clock.NewTimer(waitReads)
	defer timer.Stop()
	late := false
	for _, n := range needs {
		if late {
			break
		}
		select {
		case <-n.r.done:
		case <-timer.C():
			late = true
			p.log.Warn("recipes not read within the wait; the shopping list goes without them", "wait", waitReads)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	// Step 3: add up, leave out.
	// A staple in one recipe is a staple in all (the agent judges each
	// recipe alone).
	staple := map[string]bool{}
	for _, n := range needs {
		p.reads.mu.Lock()
		for _, ing := range n.r.items {
			if ing.Staple {
				staple[strings.ToLower(ing.Name)] = true
			}
		}
		p.reads.mu.Unlock()
	}
	var unread []string
	sums := map[string]*item{}
	var order []string
	staples := map[string]string{}
	for _, n := range needs {
		p.reads.mu.Lock()
		ended, items, rerr := n.r.ended(), n.r.items, n.r.err
		p.reads.mu.Unlock()
		if !ended || rerr != nil {
			why := tx.notInTime
			if ended {
				why = rerr.Error()
			}
			unread = append(unread, fmt.Sprintf("%s %s (%s)", formatDay(tx, n.e.Day), n.e.Dish, why))
			p.log.Info("a dish's ingredients are missing from the shopping list", "day", n.e.Day.Format(time.DateOnly),
				"recipe", n.e.Recipe, "why", why)
			continue
		}
		for _, ing := range items {
			name := strings.ToLower(ing.Name)
			if staple[name] {
				if _, ok := staples[name]; !ok {
					staples[name] = ing.Name
				}
				continue
			}
			key := name + "|" + strings.ToLower(ing.Unit)
			it, ok := sums[key]
			if !ok {
				it = &item{name: ing.Name, unit: ing.Unit, one: ing.one, unitOne: ing.unitOne}
				sums[key] = it
				order = append(order, key)
			}
			if ing.Amount != nil && *ing.Amount > 0 {
				it.amount += *ing.Amount
				it.hasAmount = true
			}
		}
	}
	open, err := p.opts.Items(ctx, list.Entity)
	if err != nil {
		p.log.Warn("could not read the shopping list's open items; nothing is added", "list", list.Entity, "error", err)
		return "", fmt.Errorf(tx.listUnreadable, list.Name, err)
	}
	onList := map[string]bool{}
	for _, o := range open {
		onList[strings.ToLower(bareName(o.Summary))] = true
	}
	// Step 4: add each item.
	house := p.opts.Lang
	var added, already, refused []string
	for _, key := range order {
		it := sums[key]
		if onList[strings.ToLower(it.name)] {
			already = append(already, it.name)
			continue
		}
		text := itemText(house, it)
		if err := p.opts.Act(ctx, "todo", "add_item", map[string]any{"entity_id": list.Entity, "item": text}); err != nil {
			p.log.Warn("Home Assistant did not add an item to the shopping list; the others go on", "list", list.Entity,
				"item", text, "error", err)
			refused = append(refused, fmt.Sprintf("%s (%v)", text, err))
			continue
		}
		added = append(added, text)
	}
	p.log.Info("shopping list filled from the meal plan", "list", list.Entity, "added", len(added), "already", len(already),
		"staples", len(staples), "unread", len(unread), "refused", len(refused))
	var b strings.Builder
	line := func(head string, items []string) {
		if len(items) == 0 {
			return
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(head + " " + strings.Join(items, "; "))
	}
	if len(added) == 0 {
		fmt.Fprintf(&b, tx.addedNone, list.Name)
	} else {
		line(fmt.Sprintf(tx.addedHead, list.Name, len(added)), added)
	}
	var st []string
	for _, n := range staples {
		st = append(st, n)
	}
	sort.Strings(st)
	line(tx.stapleHead, st)
	line(tx.alreadyHead, already)
	line(tx.unreadHead, unread)
	line(tx.withoutHead, without)
	line(tx.refusedHead, refused)
	return b.String(), nil
}

// shoppingList is the list of rewe's setting liste, else Einkaufsliste
// (decision 15). None is an answer for the model.
func (p *Plan) shoppingList(ctx context.Context) (todo.List, string, error) {
	tx := p.texts(ctx)
	name := ""
	if p.opts.ListName != nil {
		name = strings.TrimSpace(p.opts.ListName())
	}
	if name == "" {
		name = textsFor(p.opts.Lang).defaultList
	}
	lists, err := p.opts.Lists(ctx)
	if err != nil {
		p.log.Warn("could not list the to-do lists; nothing is added", "error", err)
		return todo.List{}, "", fmt.Errorf(tx.listsUnreadable, err)
	}
	for _, l := range lists {
		if strings.EqualFold(strings.TrimSpace(l.Name), name) || strings.EqualFold(l.Entity, name) {
			return l, "", nil
		}
	}
	p.log.Info("no shopping list for the meal plan; told which was looked for", "list", name)
	return todo.List{}, fmt.Sprintf(tx.noList, name), nil
}

// units are what may stand after a leading amount of an item on the list:
// the units of every language, as people write them on a list of their
// own (docs/spec/i18n.md, step 10: words a person writes stay words). A
// new language adds its own.
var units = map[string]bool{
	// every language
	"g": true, "kg": true, "mg": true, "ml": true, "l": true, "cl": true, "x": true,
	// German
	"el": true, "tl": true, "stk": true, "stk.": true, "stück": true, "pck": true, "pck.": true, "packung": true,
	"päckchen": true, "dose": true, "dosen": true, "bund": true, "becher": true, "glas": true, "prise": true,
	"zehe": true, "zehen": true,
	// English
	"tbsp": true, "tsp": true, "cup": true, "cups": true, "can": true, "pack": true,
	// Italian
	"pz": true, "pz.": true, "pezzo": true, "pezzi": true, "confezione": true, "confezioni": true, "conf.": true,
	"barattolo": true, "barattoli": true, "lattina": true, "lattine": true, "scatola": true, "scatole": true,
	"mazzo": true, "mazzi": true, "mazzetto": true, "vasetto": true, "vasetti": true, "bicchiere": true,
	"bicchieri": true, "tazza": true, "tazze": true, "cucchiaio": true, "cucchiai": true, "cucchiaino": true,
	"cucchiaini": true, "pizzico": true, "spicchio": true, "spicchi": true, "busta": true, "bustine": true,
	"bustina": true, "buste": true,
}

// bareName is an item's name without a leading amount and unit ("500 g
// Hackfleisch" is Hackfleisch).
func bareName(s string) string {
	f := strings.Fields(s)
	i := 0
	for i < len(f) && strings.IndexFunc(f[i], func(r rune) bool { return !strings.ContainsRune("0123456789.,/½¼¾-", r) }) < 0 {
		i++
	}
	if i > 0 && i < len(f)-1 && units[strings.ToLower(f[i])] {
		i++
	}
	if i >= len(f) {
		return strings.Join(f, " ")
	}
	return strings.Join(f[i:], " ")
}

// itemText is "500 g Hackfleisch", the amount as the house writes numbers.
func itemText(l i18n.Lang, it *item) string {
	var parts []string
	if it.hasAmount {
		n := strconv.FormatFloat(it.amount, 'f', -1, 64)
		if i := strings.IndexByte(n, '.'); i >= 0 && len(n)-i > 3 {
			n = strconv.FormatFloat(it.amount, 'f', 2, 64)
			n = strings.TrimRight(strings.TrimRight(n, "0"), ".")
		}
		if l != i18n.EN {
			n = strings.Replace(n, ".", ",", 1)
		}
		parts = append(parts, n)
	}
	name, unit := it.name, it.unit
	if it.hasAmount && it.amount == 1 {
		// One: the singular, when chefkoch names one ("1 Zwiebel").
		if unit == "" && it.one != "" {
			name = it.one
		}
		if it.unitOne != "" {
			unit = it.unitOne
		}
	}
	if unit != "" {
		parts = append(parts, unit)
	}
	return strings.Join(append(parts, name), " ")
}
