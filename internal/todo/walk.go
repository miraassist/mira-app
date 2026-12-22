package todo

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// ToolWalk goes through a to-do list (docs/spec/list-walk.md).
const ToolWalk = "list_walk"

// WalkSkill is the skill the tool comes with and whose plan thread it writes.
const WalkSkill = "liste-durchgehen"

// The limits of list_walk (docs/spec/list-walk.md, decisions 2 and 8).
const (
	walkFirst   = 3
	walkInPlan  = 150
	walkMaxName = 200
)

// Home Assistant's statuses of a to-do.
const (
	statusOpen = "needs_action"
	statusDone = "completed"
)

// WalkOptions is what list_walk needs of the threads and of Home Assistant.
type WalkOptions struct {
	// All calls todo.get_items without a status filter: every entry in the
	// list's order.
	All func(ctx context.Context, entity string) ([]Item, error)
	// SetPlan writes the plan of the skill's thread at the turn's place,
	// starting it when none runs; it returns the thread's id.
	SetPlan func(ctx context.Context, inv tools.Invocation, request, text string) (string, error)
	// PlanText is the plan of the skill's thread of the turn; "" without one.
	PlanText func(ctx context.Context, inv tools.Invocation) string
	// Finish ends a thread as done.
	Finish func(ctx context.Context, threadID string)
}

type walkArgs struct {
	Action string   `json:"action"`
	List   string   `json:"list"`
	Items  []string `json:"items"`
}

// WalkTool is list_walk, offered with the skill liste-durchgehen.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (t *Todo) WalkTool(lang i18n.Lang, w WalkOptions) tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(walkCatalog, l).desc }
	schema := func(l i18n.Lang) string {
		tx := i18n.Pick(walkCatalog, l)
		return fmt.Sprintf(`{"type":"object","properties":{"action":{"type":"string","enum":["start","status","check","uncheck","reset"],"description":%q},"list":{"type":"string","description":%q},"items":{"type":"array","items":{"type":"string"},"description":%q}},"required":["action"]}`,
			tx.actionDesc, tx.listDesc, tx.itemsDesc)
	}
	return tools.InternalTool{
		Name: ToolWalk, Description: describe(lang), Skill: WalkSkill,
		Schema: schema(lang), DescribeIn: describe, SchemaIn: schema,
		Run: func(ctx context.Context, inv tools.Invocation) (string, error) {
			var a walkArgs
			if err := json.Unmarshal(inv.Args, &a); err != nil {
				return "", fmt.Errorf("arguments of %s: %w (arguments %q)", ToolWalk, err, Cut(string(inv.Args), 200))
			}
			return t.Walk(ctx, inv, w, a)
		},
	}
}

// Walk runs one action of list_walk. An error is the tool's (arguments, the
// plan); what Home Assistant refuses is said in the answer.
func (t *Todo) Walk(ctx context.Context, inv tools.Invocation, w WalkOptions, a walkArgs) (string, error) {
	tx := i18n.Pick(walkCatalog, t.lang(ctx))
	a.Action = strings.TrimSpace(a.Action)
	var list List
	switch a.Action {
	case "start":
		l, answer, err := t.walkList(ctx, tx, a.List, inv.Person)
		if answer != "" || err != nil {
			return answer, err
		}
		list = l
	case "status", "check", "uncheck", "reset":
		l, ok := planList(w.PlanText(ctx, inv))
		if !ok {
			return tx.notStarted, nil
		}
		list = l
	default:
		return "", fmt.Errorf("%s: unknown action %q", ToolWalk, a.Action)
	}

	items, err := w.All(ctx, list.Entity)
	if err != nil {
		t.log.Warn("list_walk: could not read the list", "list", list.Entity, "action", a.Action, "error", err)
		return fmt.Sprintf(tx.unreadable, list.Name), nil
	}

	var notFound, failed []string
	switch a.Action {
	case "check", "uncheck":
		from, to := statusOpen, statusDone
		if a.Action == "uncheck" {
			from, to = statusDone, statusOpen
		}
		for _, name := range a.Items {
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if !hasItem(items, name, from) {
				notFound = append(notFound, name)
				continue
			}
			if err := t.setStatus(ctx, list, name, to); err != nil {
				failed = append(failed, name)
			}
		}
	case "reset":
		for _, it := range items {
			if it.Status == statusDone {
				if err := t.setStatus(ctx, list, it.Summary, statusOpen); err != nil {
					failed = append(failed, it.Summary)
				}
			}
		}
	}
	if a.Action == "check" || a.Action == "uncheck" || a.Action == "reset" {
		if len(notFound) < len(a.Items) || a.Action == "reset" {
			after, err := w.All(ctx, list.Entity)
			if err != nil {
				t.log.Warn("list_walk: could not read the list after the change", "list", list.Entity, "action", a.Action, "error", err)
				return fmt.Sprintf(tx.unreadableAfter, list.Name), nil
			}
			items = after
		}
	}

	threadID, err := w.SetPlan(ctx, inv, list.Name, walkPlan(list, items))
	if err != nil {
		return "", fmt.Errorf("%s: the plan of %s: %w", ToolWalk, list.Entity, err)
	}
	if a.Action == "reset" && len(failed) == 0 {
		w.Finish(ctx, threadID)
		t.log.Info("list walk ended with the list set back", "list", list.Entity, "thread", threadID)
	}
	return walkAnswer(tx, a.Action, list, items, notFound, failed), nil
}

// walkList finds an exposed list by name or entity; answer is for the
// model when there is none.
//
// A person's own list is walked only with its owners
// (docs/spec/personal-calendars.md, decisions 10 and 11).
func (t *Todo) walkList(ctx context.Context, tx walkTexts, name, person string) (List, string, error) {
	lists, err := t.opts.Lists(ctx)
	if err != nil {
		t.log.Warn("list_walk: could not read the to-do lists", "list", name, "error", err)
		return List{}, fmt.Sprintf(tx.unreadable, name), nil
	}
	name = strings.TrimSpace(name)
	for _, l := range lists {
		if strings.EqualFold(l.Name, name) || strings.EqualFold(l.Entity, name) {
			if !t.mayRead(ctx, l, person) {
				return List{}, fmt.Sprintf(tx.notYours, name, names(t.readable(ctx, lists, person))), nil
			}
			return l, "", nil
		}
	}
	t.log.Info("list_walk: unknown list", "list", name)
	return List{}, fmt.Sprintf(tx.unknownList, name, names(lists)), nil
}

func (t *Todo) setStatus(ctx context.Context, list List, item, status string) error {
	err := t.opts.Act(ctx, "todo", "update_item", map[string]any{"entity_id": list.Entity, "item": item, "status": status})
	if err != nil {
		t.log.Warn("list_walk: Home Assistant did not change an entry", "list", list.Entity, "item", item, "status", status, "error", err)
		return err
	}
	return nil
}

func hasItem(items []Item, name, status string) bool {
	for _, it := range items {
		if it.Summary == name && it.Status == status {
			return true
		}
	}
	return false
}

// walkPlan is the plan: the list's name, its entity, and a checkbox per
// entry in the list's order; beyond walkInPlan entries, open ones are kept
// first.
func walkPlan(list List, items []Item) string {
	keep := items
	if len(items) > walkInPlan {
		keep = nil
		for _, it := range items {
			if it.Status != statusDone && len(keep) < walkInPlan {
				keep = append(keep, it)
			}
		}
		for _, it := range items {
			if it.Status == statusDone && len(keep) < walkInPlan {
				keep = append(keep, it)
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\nListe: %s\n", oneLine(list.Name), list.Entity)
	for _, it := range keep {
		box := "[ ]"
		if it.Status == statusDone {
			box = "[x]"
		}
		fmt.Fprintf(&b, "- %s %s\n", box, oneLine(it.Summary))
	}
	return strings.TrimRight(b.String(), "\n")
}

// planList reads the list back from the plan's second line.
func planList(plan string) (List, bool) {
	lines := strings.Split(plan, "\n")
	if len(lines) < 2 || !strings.HasPrefix(lines[0], "# ") {
		return List{}, false
	}
	entity, ok := strings.CutPrefix(strings.TrimSpace(lines[1]), "Liste: ")
	if !ok || !strings.HasPrefix(entity, "todo.") {
		return List{}, false
	}
	return List{Entity: entity, Name: strings.TrimPrefix(lines[0], "# ")}, true
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return Cut(s, walkMaxName)
}

func walkAnswer(tx walkTexts, action string, list List, items []Item, notFound, failed []string) string {
	var open []string
	done := 0
	for _, it := range items {
		if it.Status == statusDone {
			done++
		} else {
			open = append(open, it.Summary)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, tx.counts+"\n", list.Name, len(open), done)
	if len(notFound) > 0 {
		fmt.Fprintf(&b, tx.notFound+"\n", strings.Join(quoted(notFound), ", "))
	}
	if len(failed) > 0 {
		fmt.Fprintf(&b, tx.failed+"\n", strings.Join(quoted(failed), ", "))
	}
	if action == "reset" && len(failed) == 0 {
		b.WriteString(tx.wasReset + "\n")
		return strings.TrimRight(b.String(), "\n")
	}
	if len(open) == 0 {
		b.WriteString(tx.allDone + "\n")
		return strings.TrimRight(b.String(), "\n")
	}
	fmt.Fprintf(&b, tx.next+"\n", open[0])
	first := open
	if len(first) > walkFirst {
		first = first[:walkFirst]
	}
	fmt.Fprintf(&b, tx.first+"\n", strings.Join(first, ", "))
	b.WriteString(tx.openHead + "\n")
	for i, o := range open {
		if i == walkInPlan {
			fmt.Fprintf(&b, tx.more+"\n", len(open)-walkInPlan)
			break
		}
		fmt.Fprintf(&b, "- %s\n", oneLine(o))
	}
	return strings.TrimRight(b.String(), "\n")
}

func quoted(s []string) []string {
	out := make([]string, len(s))
	for i, v := range s {
		out[i] = fmt.Sprintf("%q", v)
	}
	return out
}

type walkTexts struct {
	desc, actionDesc, listDesc, itemsDesc                                    string
	notStarted, unreadable, unreadableAfter, unknownList, notYours           string
	counts, notFound, failed, wasReset, allDone, next, first, openHead, more string
}

var walkCatalog = map[i18n.Lang]walkTexts{
	i18n.DE: {
		desc:            "Eine To-do-Liste aus Home Assistant durchgehen (Packliste, Checkliste): starten, abhaken, wieder öffnen, Stand, alles zurücksetzen. Die Liste in Home Assistant bleibt die Wahrheit; der Plan des Vorgangs zeigt sie.",
		actionDesc:      "start: Liste beginnen (mit list). status: Stand lesen. check: Einträge abhaken (items). uncheck: abgehakte wieder öffnen (items). reset: alle abgehakten wieder öffnen und den Vorgang beenden.",
		listDesc:        "Name der Liste, nur bei start. Die eigenen Listen einer Person nur mit ihr; ist der Sprecher unbekannt, nur die des Hauses.",
		itemsDesc:       "Die genauen Namen der Einträge, wie sie in der Antwort unter „Offen“ oder im Plan stehen",
		notStarted:      "Es wird gerade keine Liste durchgegangen. Beginne mit action start und dem Namen der Liste.",
		unreadable:      "Die Liste %s kann ich gerade nicht lesen. Nichts wurde geändert.",
		unreadableAfter: "Die Liste %s konnte ich nach der Änderung nicht lesen; ob alles abgehakt ist, weiß ich nicht.",
		unknownList:     "Die Liste %q gibt es nicht. Freigegeben sind: %s",
		notYours:        "Die Liste %q kann ich mit dieser Person nicht durchgehen; sag nichts über ihren Inhalt. Möglich: %s",
		counts:          "%s: %d offen, %d erledigt.",
		notFound:        "Nicht auf der Liste (nichts geändert): %s",
		failed:          "Nicht geändert, Home Assistant hat abgelehnt: %s",
		wasReset:        "Alles wieder offen; das Durchgehen ist beendet.",
		allDone:         "Alles erledigt.",
		next:            "Als Nächstes: %s",
		first:           "Die ersten offenen: %s",
		openHead:        "Offen:",
		more:            "und %d weitere",
	},
	i18n.EN: {
		desc:            "Go through a to-do list of Home Assistant (packing list, checklist): start, tick, reopen, state, set everything back. The list in Home Assistant stays the truth; the thread's plan shows it.",
		actionDesc:      "start: begin the list (with list). status: read the state. check: tick entries (items). uncheck: reopen ticked ones (items). reset: reopen every ticked entry and end the thread.",
		listDesc:        "The list's name, only with start. A person's own lists only with that person; with the speaker unknown, only the house's.",
		itemsDesc:       "The entries' exact names, as under \"Open\" in the answer or in the plan",
		notStarted:      "No list is being gone through. Start with action start and the list's name.",
		unreadable:      "I cannot read the list %s right now. Nothing was changed.",
		unreadableAfter: "I could not read the list %s after the change; I do not know whether everything is ticked.",
		unknownList:     "There is no list %q. Exposed are: %s",
		notYours:        "I cannot go through the list %q with this person; say nothing about what it holds. Possible: %s",
		counts:          "%s: %d open, %d done.",
		notFound:        "Not on the list (nothing changed): %s",
		failed:          "Not changed, Home Assistant refused: %s",
		wasReset:        "Everything open again; going through the list has ended.",
		allDone:         "Everything is done.",
		next:            "Next: %s",
		first:           "The first open ones: %s",
		openHead:        "Open:",
		more:            "and %d more",
	},
	i18n.IT: {
		desc:            "Scorrere una lista di to-do di Home Assistant (lista per la valigia, checklist): iniziare, spuntare, riaprire, stato, rimettere tutto com'era. La lista in Home Assistant resta la verità; il piano della pratica la mostra.",
		actionDesc:      "start: iniziare la lista (con list). status: leggere lo stato. check: spuntare voci (items). uncheck: riaprire voci spuntate (items). reset: riaprire tutte le voci spuntate e chiudere la pratica.",
		listDesc:        "Il nome della lista, solo con start. Le liste personali di una persona solo con lei; se chi parla è sconosciuto, solo quelle della casa.",
		itemsDesc:       "I nomi esatti delle voci, come stanno nella risposta sotto \"Aperte\" o nel piano",
		notStarted:      "Al momento non si sta scorrendo nessuna lista. Inizia con action start e il nome della lista.",
		unreadable:      "Al momento non riesco a leggere la lista %s. Non è stato cambiato niente.",
		unreadableAfter: "Dopo la modifica non sono riuscita a leggere la lista %s; non so se è tutto spuntato.",
		unknownList:     "La lista %q non esiste. Esposte sono: %s",
		notYours:        "Non posso scorrere la lista %q con questa persona; non dire nulla del suo contenuto. Possibili: %s",
		counts:          "%s: %d aperte, %d fatte.",
		notFound:        "Non nella lista (niente cambiato): %s",
		failed:          "Non cambiato, Home Assistant ha rifiutato: %s",
		wasReset:        "Tutto di nuovo aperto; lo scorrimento della lista è finito.",
		allDone:         "Tutto fatto.",
		next:            "Prossima: %s",
		first:           "Le prime aperte: %s",
		openHead:        "Aperte:",
		more:            "e altre %d",
	},
}
