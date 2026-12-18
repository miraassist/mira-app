// Package mealplan is the skill essensplan's part in Go
// (docs/spec/meal-plan.md): reading the meal plan calendar (essensplan) and
// entering a plan into it (essensplan_eintragen). The plan is Home
// Assistant's calendar named "Essensplan"; Mira keeps no plan of its own.
package mealplan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/miraassist/mira-app/internal/calendar"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/todo"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/when"
)

// Skill is the skill the tools come with.
const Skill = "essensplan"

// The skill's tools in Go.
const (
	ToolRead  = "essensplan"
	ToolEnter = "essensplan_eintragen"
)

// The limits (docs/spec/meal-plan.md, decisions 7 and 10, Entering).
const (
	maxDays      = 14
	maxDish      = 80
	maxPortions  = 20
	knownWeeks   = 12
	maxKnown     = 40
	recentDays   = 7
	calendarName = "Essensplan"
)

// calendarNames are the names the meal plan calendar is found by (decision
// 4), letter case aside.
var calendarNames = []string{"Essensplan", "Meal plan", "Piano dei pasti"}

// The entry's lines (decision 5): written in the house's language, read in
// either.
var (
	recipeLabels   = []string{"Rezept", "Recipe", "Ricetta"}
	portionsLabels = []string{"Portionen", "Portions", "Porzioni"}
)

// Options is what the meal plan needs of the service.
type Options struct {
	Lang     i18n.Lang
	Location *time.Location
	Clock    clock.Clock
	Logger   *slog.Logger
	// Calendars lists the calendars exposed to Assist.
	Calendars func(ctx context.Context) ([]calendar.Info, error)
	// Events reads a calendar's events over Home Assistant's REST API.
	Events func(ctx context.Context, entity string, from, to time.Time) ([]calendar.Event, error)
	// Create is the building block calendar.create.
	Create func(ctx context.Context, e calendar.NewEvent) (calendar.Created, error)
	// Delete is the building block calendar.delete (by uid).
	Delete func(ctx context.Context, entity, uid, recurrenceID string) error
	// ReadRecipe is the agent essensplan.zutaten: it reads a recipe page
	// for the portions (0: as the recipe is) and answers its JSON; nil
	// reads nothing.
	ReadRecipe func(ctx context.Context, recipe string, portions int) (string, error)
	// HTTP and ChefkochAPI read a chefkoch recipe's JSON; nil and "" are a
	// client with a 20 s bound and api.chefkoch.de.
	HTTP        *http.Client
	ChefkochAPI string
	// Recipe is told the title and the picture ("" for none) of a recipe
	// rezept read, with the call, so the open thread of kochen keeps them for
	// the cooking page (docs/spec/techo5-cooking.md, decisions 14 and 15).
	// Nil: nothing.
	Recipe func(ctx context.Context, inv tools.Invocation, title, picture string)
	// Base is the context of the reads in the background: they outlive the
	// turn that starts them and end with the service.
	Base context.Context
	// Lists are the to-do lists exposed to Assist; Items a list's open
	// to-dos; Act a Home Assistant action (todo.add_item).
	Lists func(ctx context.Context) ([]todo.List, error)
	Items func(ctx context.Context, entity string) ([]todo.Item, error)
	Act   func(ctx context.Context, domain, service string, data map[string]any) error
	// ListName is the setting liste of the skill rewe ("" when not set).
	ListName func() string
}

// Plan is the meal plan's tools.
type Plan struct {
	opts  Options
	log   *slog.Logger
	reads *reads
}

func New(opts Options) *Plan {
	if opts.Location == nil {
		opts.Location = time.Local
	}
	opts.Clock = clock.Or(opts.Clock)
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.HTTP == nil {
		opts.HTTP = &http.Client{Timeout: 20 * time.Second}
	}
	if opts.ChefkochAPI == "" {
		opts.ChefkochAPI = chefkochAPI
	}
	if opts.Base == nil {
		opts.Base = context.Background()
	}
	p := &Plan{opts: opts, log: opts.Logger.With("component", "mealplan")}
	p.reads = newReads(p)
	return p
}

func (p *Plan) lang(ctx context.Context) i18n.Lang {
	if l, ok := i18n.FromContext(ctx); ok {
		return l
	}
	return p.opts.Lang
}

func (p *Plan) texts(ctx context.Context) texts { return textsFor(p.lang(ctx)) }

// Tools are essensplan, essensplan_eintragen, the shopping tool, and the
// skill kochen's rezept (docs/spec/cooking.md).
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (p *Plan) Tools() []tools.InternalTool {
	readSchema := func(l i18n.Lang) string {
		tx := textsFor(l)
		return fmt.Sprintf(`{"type":"object","properties":{"from":{"type":"string","description":%q},"to":{"type":"string","description":%q},"known":{"type":"boolean","description":%q},"schritte":{"type":"boolean","description":%q}}}`,
			tx.pFrom, tx.pTo, tx.pKnown, tx.pSteps)
	}
	enterSchema := func(l i18n.Lang) string {
		tx := textsFor(l)
		return fmt.Sprintf(`{"type":"object","properties":{"tage":{"type":"array","items":{"type":"object","properties":{"datum":{"type":"string","description":%q},"gericht":{"type":"string","description":%q},"rezept":{"type":"string","description":%q},"portionen":{"type":"integer","description":%q}},"required":["datum"]}}},"required":["tage"]}`,
			tx.pDate, tx.pDish, tx.pRecipe, tx.pPortions)
	}
	readDesc := func(l i18n.Lang) string { return textsFor(l).readDesc }
	enterDesc := func(l i18n.Lang) string { return textsFor(l).enterDesc }
	lang := p.opts.Lang
	return []tools.InternalTool{
		{
			// Background: the job template vorbereitung reads with it too.
			Name: ToolRead, Description: readDesc(lang), Skill: Skill, ReadOnly: true, Background: true,
			Schema: readSchema(lang), DescribeIn: readDesc, SchemaIn: readSchema,
			// The meal plan calendar's entries (docs/spec/calendar.md, decision 7).
			ThirdParty: true,
			Run:        p.read,
		},
		{
			Name: ToolEnter, Description: enterDesc(lang), Skill: Skill,
			Schema: enterSchema(lang), DescribeIn: enterDesc, SchemaIn: enterSchema,
			Run: p.enter,
		},
		p.shopTool(),
		p.cookTool(),
	}
}

// Entry is one dish of the plan as the calendar holds it.
type Entry struct {
	Day      time.Time
	Dish     string
	Recipe   string
	Portions int
	event    calendar.Event
}

// find is the meal plan calendar (decision 4): the one writable exposed
// calendar named Essensplan. None or two are an answer for the model, not
// an error of the tool.
func (p *Plan) find(ctx context.Context) (calendar.Info, string, error) {
	tx := p.texts(ctx)
	all, err := p.opts.Calendars(ctx)
	if err != nil {
		p.log.Warn("could not list the calendars; the meal plan is not read", "error", err)
		return calendar.Info{}, "", fmt.Errorf(tx.noCalendars, err)
	}
	var found []calendar.Info
	for _, c := range all {
		if !c.Writable {
			continue
		}
		for _, n := range calendarNames {
			if strings.EqualFold(strings.TrimSpace(c.Name), n) {
				found = append(found, c)
				break
			}
		}
	}
	switch len(found) {
	case 0:
		p.log.Info("no meal plan calendar; told how to make one")
		return calendar.Info{}, tx.howToMake, nil
	case 1:
		return found[0], "", nil
	}
	var names []string
	for _, c := range found {
		names = append(names, fmt.Sprintf("%s (%s)", c.Name, c.Entity))
	}
	p.log.Warn("several meal plan calendars; none is read", "calendars", strings.Join(names, ", "))
	return calendar.Info{}, fmt.Sprintf(tx.twoCalendars, strings.Join(names, ", ")), nil
}

// entries reads the calendar's entries of the days from to to (both
// included), per day in order.
func (p *Plan) entries(ctx context.Context, cal calendar.Info, from, to time.Time) ([]Entry, error) {
	events, err := p.opts.Events(ctx, cal.Entity, from, to.AddDate(0, 0, 1))
	if err != nil {
		p.log.Warn("Home Assistant did not give the meal plan's entries", "calendar", cal.Entity,
			"from", from.Format(time.DateOnly), "to", to.Format(time.DateOnly), "error", err)
		return nil, fmt.Errorf(p.texts(ctx).unreadable, cal.Name, err)
	}
	var out []Entry
	for _, ev := range events {
		day := p.day(ev.Start)
		if day.Before(from) || day.After(to) {
			continue
		}
		e := Entry{Day: day, Dish: strings.TrimSpace(ev.Summary), event: ev}
		e.Recipe, e.Portions = p.lines(cal, day, ev.Description)
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Day.Before(out[j].Day) })
	return out, nil
}

// lines reads Mira's lines of an entry's description (decision 5).
func (p *Plan) lines(cal calendar.Info, day time.Time, description string) (recipe string, portions int) {
	for _, line := range strings.Split(description, "\n") {
		line = strings.TrimSpace(line)
		if v, ok := labelled(line, recipeLabels); ok {
			if isAddress(v) {
				recipe = v
			} else {
				p.log.Info("an entry's recipe line is no address; the dish counts as without a recipe", "calendar", cal.Entity,
					"day", day.Format(time.DateOnly), "line", cut(line, 60))
			}
		} else if v, ok := labelled(line, portionsLabels); ok {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				portions = n
			} else {
				p.log.Info("an entry's portions line is no number; it is left out", "calendar", cal.Entity,
					"day", day.Format(time.DateOnly), "line", cut(line, 60))
			}
		}
	}
	return recipe, portions
}

func labelled(line string, labels []string) (string, bool) {
	for _, l := range labels {
		if len(line) > len(l) && strings.EqualFold(line[:len(l)], l) && line[len(l)] == ':' {
			return strings.TrimSpace(line[len(l)+1:]), true
		}
	}
	return "", false
}

func isAddress(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && !strings.ContainsAny(s, " \t")
}

// day is the local day a time falls on.
func (p *Plan) day(t time.Time) time.Time {
	y, m, d := t.In(p.opts.Location).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, p.opts.Location)
}

func (p *Plan) today() time.Time { return p.day(p.opts.Clock.Now()) }

// dayOf is a day expression's day (docs/spec/calculating.md); its error is
// in the turn's language, naming the input and the forms.
func (p *Plan) dayOf(ctx context.Context, expr string) (time.Time, error) {
	d, err := when.Day(expr, p.opts.Clock.Now(), p.opts.Location)
	var e *when.Error
	if errors.As(err, &e) {
		return d, errors.New(e.Message(p.lang(ctx)))
	}
	return d, err
}

// readInput is essensplan's parameters.
type readInput struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Known bool   `json:"known"`
	Steps bool   `json:"schritte"`
}

// read is essensplan (docs/spec/meal-plan.md, Reading).
func (p *Plan) read(ctx context.Context, inv tools.Invocation) (string, error) {
	tx := p.texts(ctx)
	var in readInput
	if len(inv.Args) > 0 {
		if err := json.Unmarshal(inv.Args, &in); err != nil {
			return "", fmt.Errorf(tx.badArgs, ToolRead, err)
		}
	}
	from, to, err := p.window(ctx, tx, in.From, in.To)
	if err != nil {
		return "", err
	}
	cal, answer, err := p.find(ctx)
	if err != nil || answer != "" {
		return answer, err
	}
	plan, err := p.entries(ctx, cal, from, to)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, tx.planHead, formatDay(tx, from), formatDay(tx, to))
	if len(plan) == 0 {
		b.WriteString(tx.planEmpty)
	}
	for _, e := range plan {
		b.WriteString("\n" + entryLine(tx, e))
		if in.Steps && e.Recipe != "" {
			b.WriteString("\n" + p.steps(ctx, tx, e.Recipe))
		}
	}
	if in.Known {
		before := from.AddDate(0, 0, -7*knownWeeks)
		past, err := p.entries(ctx, cal, before, from.AddDate(0, 0, -1))
		if err != nil {
			return "", err
		}
		b.WriteString("\n\n")
		b.WriteString(knownLines(tx, Known(past), from.AddDate(0, 0, -recentDays)))
	}
	return b.String(), nil
}

// window is the days from to to (day expressions, docs/spec/calculating.md;
// empty: today, six days later), at most 14.
func (p *Plan) window(ctx context.Context, tx texts, fromS, toS string) (time.Time, time.Time, error) {
	from := p.today()
	if strings.TrimSpace(fromS) != "" {
		d, err := p.dayOf(ctx, fromS)
		if err != nil {
			return from, from, fmt.Errorf(tx.badDate, "from", err)
		}
		from = d
	}
	to := from.AddDate(0, 0, 6)
	if strings.TrimSpace(toS) != "" {
		d, err := p.dayOf(ctx, toS)
		if err != nil {
			return from, to, fmt.Errorf(tx.badDate, "to", err)
		}
		to = d
	}
	if to.Before(from) {
		return from, to, fmt.Errorf(tx.toBeforeFrom, toS, from.Format(time.DateOnly))
	}
	if days(from, to) > maxDays {
		return from, to, fmt.Errorf(tx.tooManyDays, from.Format(time.DateOnly), to.Format(time.DateOnly), maxDays)
	}
	return from, to, nil
}

// days counts the days from to to, both included.
func days(from, to time.Time) int {
	n := 0
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		n++
	}
	return n
}

func entryLine(tx texts, e Entry) string {
	s := formatDay(tx, e.Day) + ": " + e.Dish
	if e.Portions > 0 {
		s += ", " + fmt.Sprintf(tx.portions, e.Portions)
	}
	if e.Recipe != "" {
		return s + ", " + fmt.Sprintf(tx.withRecipe, e.Recipe)
	}
	return s + ", " + tx.withoutRecipe
}

// KnownDish is a dish the household has had (decision 7).
type KnownDish struct {
	Dish   string
	Times  int
	Last   time.Time
	Recipe string
}

// Known counts the entries per dish (letter case and spaces do not
// matter): how often, when last, the newest entry's title and recipe. The
// most frequent come first, then the newest.
func Known(entries []Entry) []KnownDish {
	byKey := map[string]*KnownDish{}
	var order []string
	for _, e := range entries {
		key := strings.ToLower(strings.Join(strings.Fields(e.Dish), " "))
		if key == "" {
			continue
		}
		k, ok := byKey[key]
		if !ok {
			k = &KnownDish{}
			byKey[key] = k
			order = append(order, key)
		}
		k.Times++
		if !e.Day.Before(k.Last) {
			k.Last, k.Dish, k.Recipe = e.Day, strings.Join(strings.Fields(e.Dish), " "), e.Recipe
		}
	}
	out := make([]KnownDish, 0, len(order))
	for _, key := range order {
		out = append(out, *byKey[key])
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Times != out[j].Times {
			return out[i].Times > out[j].Times
		}
		return out[i].Last.After(out[j].Last)
	})
	return out
}

// knownLines writes the known dishes; one had on or after recent is
// marked not to be proposed (decision 7: counting is code).
func knownLines(tx texts, known []KnownDish, recent time.Time) string {
	if len(known) == 0 {
		return fmt.Sprintf(tx.knownNone, knownWeeks)
	}
	var b strings.Builder
	fmt.Fprintf(&b, tx.knownHead, knownWeeks)
	for i, k := range known {
		if i == maxKnown {
			fmt.Fprintf(&b, "\n"+tx.knownMore, len(known)-maxKnown)
			break
		}
		fmt.Fprintf(&b, "\n"+tx.knownLine, k.Dish, k.Times, formatDay(tx, k.Last))
		if k.Recipe != "" {
			b.WriteString(", " + fmt.Sprintf(tx.withRecipe, k.Recipe))
		} else {
			b.WriteString(", " + tx.withoutRecipe)
		}
		if !k.Last.Before(recent) {
			b.WriteString(", " + fmt.Sprintf(tx.knownRecent, recentDays))
		}
	}
	return b.String()
}

// Day is one day of essensplan_eintragen.
type Day struct {
	Date     string `json:"datum"`
	Dish     string `json:"gericht"`
	Recipe   string `json:"rezept"`
	Portions int    `json:"portionen"`
}

type enterInput struct {
	Days []Day `json:"tage"`
}

// checked is a day that passed the check.
type checked struct {
	Day
	day time.Time
}

// check is step 1 of Entering: anything wrong enters nothing.
func (p *Plan) check(ctx context.Context, tx texts, in []Day) ([]checked, error) {
	if len(in) == 0 {
		return nil, errors.New(tx.noDays)
	}
	if len(in) > maxDays {
		return nil, fmt.Errorf(tx.tooManyEntries, len(in), maxDays)
	}
	today := p.today()
	seen := map[string]bool{}
	out := make([]checked, 0, len(in))
	for _, d := range in {
		d.Date, d.Dish, d.Recipe = strings.TrimSpace(d.Date), strings.TrimSpace(d.Dish), strings.TrimSpace(d.Recipe)
		day, err := p.dayOf(ctx, d.Date)
		if err == nil {
			d.Date = day.Format(time.DateOnly) // the day as it is, from here on
		}
		switch {
		case err != nil:
			return nil, fmt.Errorf(tx.badField, d.Date, "datum", err)
		case day.Before(today):
			return nil, fmt.Errorf(tx.badField, d.Date, "datum", fmt.Sprintf(tx.past, today.Format(time.DateOnly)))
		case seen[d.Date]:
			return nil, fmt.Errorf(tx.badField, d.Date, "datum", tx.twice)
		case utf8.RuneCountInString(d.Dish) > maxDish:
			return nil, fmt.Errorf(tx.badField, d.Date, "gericht", fmt.Sprintf(tx.dishTooLong, maxDish))
		case d.Dish != "" && d.Recipe != "" && !isAddress(d.Recipe):
			return nil, fmt.Errorf(tx.badField, d.Date, "rezept", tx.noAddress)
		case d.Dish != "" && (d.Portions < 1 || d.Portions > maxPortions):
			return nil, fmt.Errorf(tx.badField, d.Date, "portionen", fmt.Sprintf(tx.badPortions, maxPortions))
		}
		seen[d.Date] = true
		out = append(out, checked{Day: d, day: day})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].day.Before(out[j].day) })
	return out, nil
}

// enter is essensplan_eintragen (docs/spec/meal-plan.md, Entering).
func (p *Plan) enter(ctx context.Context, inv tools.Invocation) (string, error) {
	tx := p.texts(ctx)
	var in enterInput
	if err := json.Unmarshal(inv.Args, &in); err != nil {
		return "", fmt.Errorf(tx.badArgs, ToolEnter, err)
	}
	want, err := p.check(ctx, tx, in.Days)
	if err != nil {
		p.log.Info("essensplan_eintragen refused", "why", err.Error())
		return "", err
	}
	cal, answer, err := p.find(ctx)
	if err != nil || answer != "" {
		return answer, err
	}
	had, err := p.entries(ctx, cal, want[0].day, want[len(want)-1].day)
	if err != nil {
		return "", err
	}
	byDay := map[string][]Entry{}
	for _, e := range had {
		key := e.Day.Format(time.DateOnly)
		byDay[key] = append(byDay[key], e)
	}
	house := textsFor(p.opts.Lang)
	var done, failed []string
	var entered []checked
	for _, d := range want {
		if why := p.clear(ctx, cal, d.day, byDay[d.Date]); why != "" {
			failed = append(failed, fmt.Sprintf(tx.failedLine, formatDay(tx, d.day), why))
			continue
		}
		if d.Dish == "" {
			done = append(done, fmt.Sprintf(tx.clearedLine, formatDay(tx, d.day)))
			continue
		}
		desc := fmt.Sprintf("%s: %d", house.portionsLabel, d.Portions)
		if d.Recipe != "" {
			desc = fmt.Sprintf("%s: %s\n", house.recipeLabel, d.Recipe) + desc
		}
		if _, err := p.opts.Create(ctx, calendar.NewEvent{Title: d.Dish, Description: desc, Day: d.day,
			DayAfter: d.day.AddDate(0, 0, 1), Calendar: cal.Entity}); err != nil {
			p.log.Warn("the meal plan's day is left empty: Home Assistant did not enter the dish", "calendar", cal.Entity,
				"day", d.Date, "dish", d.Dish, "error", err)
			failed = append(failed, fmt.Sprintf(tx.failedLine, formatDay(tx, d.day), err.Error()))
			continue
		}
		done = append(done, entryLine(tx, Entry{Day: d.day, Dish: d.Dish, Recipe: d.Recipe, Portions: d.Portions}))
		entered = append(entered, d)
	}
	// The recipes are read while the conversation goes on (decision 11).
	for _, d := range entered {
		if d.Recipe != "" {
			p.reads.get(d.Recipe, d.Portions)
		}
	}
	p.log.Info("meal plan entered", "calendar", cal.Entity, "days", len(done), "failed", len(failed))
	var b strings.Builder
	if len(done) > 0 {
		b.WriteString(tx.enteredHead)
		for _, l := range done {
			b.WriteString("\n" + l)
		}
	}
	if len(failed) > 0 {
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(tx.failedHead)
		for _, l := range failed {
			b.WriteString("\n" + l)
		}
	}
	return b.String(), nil
}

// clear takes off a day's entries; it says why when one could not be taken
// off, and the day is then not entered (it stays as it was, or partly).
func (p *Plan) clear(ctx context.Context, cal calendar.Info, day time.Time, had []Entry) string {
	for _, e := range had {
		if err := p.opts.Delete(ctx, cal.Entity, e.event.UID, e.event.RecurrenceID); err != nil {
			p.log.Warn("the meal plan's day is not changed: Home Assistant did not take an entry off", "calendar", cal.Entity,
				"day", day.Format(time.DateOnly), "dish", e.Dish, "error", err)
			return err.Error()
		}
	}
	return ""
}

func cut(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n]) + "…"
}
