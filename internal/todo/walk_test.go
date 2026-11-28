package todo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// docs/spec/list-walk.md: the tool list_walk against a list held in the test,
// the way Home Assistant's todo.get_items and todo.update_item treat it.

type walkHA struct {
	items    []Item
	readErr  error
	refuse   map[string]bool
	reads    int
	updates  []string // "item=status"
	plan     string
	finished []string
}

func walkSetup(t *testing.T, ha *walkHA) (*Todo, WalkOptions, *bytes.Buffer) {
	t.Helper()
	var log bytes.Buffer
	td := New(Options{Lang: i18n.DE, Logger: slog.New(slog.NewTextHandler(&log, nil)),
		Lists: func(context.Context) ([]List, error) {
			return []List{{"todo.einkauf", "Einkauf", all}, {"todo.packliste_skiurlaub", "Packliste Skiurlaub", all}}, nil
		},
		Act: func(_ context.Context, domain, service string, data map[string]any) error {
			if domain != "todo" || service != "update_item" || data["entity_id"] != "todo.packliste_skiurlaub" {
				t.Fatalf("unexpected call %s.%s %v", domain, service, data)
			}
			name, status := data["item"].(string), data["status"].(string)
			if ha.refuse[name] {
				return errors.New("refused by the test")
			}
			for i := range ha.items {
				if ha.items[i].Summary == name {
					ha.items[i].Status = status
				}
			}
			ha.updates = append(ha.updates, name+"="+status)
			return nil
		}})
	w := WalkOptions{
		All: func(_ context.Context, entity string) ([]Item, error) {
			if entity != "todo.packliste_skiurlaub" {
				t.Fatalf("read %s", entity)
			}
			ha.reads++
			if ha.readErr != nil {
				return nil, ha.readErr
			}
			return append([]Item(nil), ha.items...), nil
		},
		SetPlan: func(_ context.Context, _ tools.Invocation, _, text string) (string, error) {
			ha.plan = text
			return "th1", nil
		},
		PlanText: func(context.Context, tools.Invocation) string { return ha.plan },
		Finish:   func(_ context.Context, id string) { ha.finished = append(ha.finished, id) },
	}
	return td, w, &log
}

func walk(t *testing.T, td *Todo, w WalkOptions, args string) string {
	t.Helper()
	out, err := td.WalkTool(i18n.DE, w).Run(context.Background(), tools.Invocation{Args: json.RawMessage(args)})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func packing(open ...string) []Item {
	var items []Item
	for _, s := range open {
		st := statusOpen
		if name, ok := strings.CutSuffix(s, "!"); ok {
			s, st = name, statusDone
		}
		items = append(items, Item{Summary: s, Status: st})
	}
	return items
}

const walkPlanStarted = "# Packliste Skiurlaub\nListe: todo.packliste_skiurlaub\n"

func TestLD01_StartTakesTheListByItsNameAndWritesThePlan(t *testing.T) {
	ha := &walkHA{items: packing("Socken (5 Paar)", "Hemden!", "Skihose")}
	td, w, _ := walkSetup(t, ha)
	out := walk(t, td, w, `{"action":"start","list":"packliste skiurlaub"}`)
	if ha.reads != 1 {
		t.Errorf("reads = %d, want 1", ha.reads)
	}
	want := walkPlanStarted + "- [ ] Socken (5 Paar)\n- [x] Hemden\n- [ ] Skihose"
	if ha.plan != want {
		t.Errorf("plan =\n%s\nwant\n%s", ha.plan, want)
	}
	for _, s := range []string{"2 offen, 1 erledigt", "Als Nächstes: Socken (5 Paar)"} {
		if !strings.Contains(out, s) {
			t.Errorf("answer lacks %q:\n%s", s, out)
		}
	}
}

func TestLD02_AnUnknownListStartsNothing(t *testing.T) {
	ha := &walkHA{items: packing("Hemden")}
	td, w, log := walkSetup(t, ha)
	out := walk(t, td, w, `{"action":"start","list":"Packliste Sommer"}`)
	if ha.plan != "" || ha.reads != 0 {
		t.Errorf("plan %q, reads %d", ha.plan, ha.reads)
	}
	if !strings.Contains(out, "Einkauf, Packliste Skiurlaub") {
		t.Errorf("answer does not name the lists: %s", out)
	}
	if !strings.Contains(log.String(), "list_walk: unknown list") {
		t.Errorf("no log line:\n%s", log)
	}
}

func TestLD03_CheckTicksSeveralEntriesByTheirExactNames(t *testing.T) {
	ha := &walkHA{items: packing("Socken (5 Paar)", "Hemden", "Skihose"), plan: walkPlanStarted}
	td, w, _ := walkSetup(t, ha)
	out := walk(t, td, w, `{"action":"check","items":["Socken (5 Paar)","Hemden"]}`)
	if got := strings.Join(ha.updates, ","); got != "Socken (5 Paar)=completed,Hemden=completed" {
		t.Errorf("updates = %s", got)
	}
	if ha.reads != 2 {
		t.Errorf("reads = %d, want 2 (before and after)", ha.reads)
	}
	if want := walkPlanStarted + "- [x] Socken (5 Paar)\n- [x] Hemden\n- [ ] Skihose"; ha.plan != want {
		t.Errorf("plan =\n%s", ha.plan)
	}
	if !strings.Contains(out, "1 offen, 2 erledigt") || !strings.Contains(out, "Als Nächstes: Skihose") {
		t.Errorf("answer:\n%s", out)
	}
}

func TestLD04_ANameTheListDoesNotHaveIsNotTicked(t *testing.T) {
	ha := &walkHA{items: packing("Socken (5 Paar)"), plan: walkPlanStarted}
	td, w, _ := walkSetup(t, ha)
	out := walk(t, td, w, `{"action":"check","items":["Socken"]}`)
	if len(ha.updates) != 0 {
		t.Errorf("updates = %v", ha.updates)
	}
	if !strings.Contains(out, `Nicht auf der Liste (nichts geändert): "Socken"`) || !strings.Contains(out, "- Socken (5 Paar)") {
		t.Errorf("answer:\n%s", out)
	}
}

func TestLD05_TheFirstThreeAndTheCountsAreCountedByTheTool(t *testing.T) {
	ha := &walkHA{items: packing("a", "b!", "c", "d", "e!", "f", "g", "h", "i"), plan: walkPlanStarted}
	td, w, _ := walkSetup(t, ha)
	out := walk(t, td, w, `{"action":"status"}`)
	if !strings.Contains(out, "7 offen, 2 erledigt") || !strings.Contains(out, "Die ersten offenen: a, c, d") {
		t.Errorf("answer:\n%s", out)
	}
}

func TestLD06_ResetSetsEveryDoneEntryBackToOpenAndEndsTheThread(t *testing.T) {
	ha := &walkHA{items: packing("Socken (5 Paar)!", "Hemden!", "Skihose!"), plan: walkPlanStarted}
	td, w, _ := walkSetup(t, ha)
	out := walk(t, td, w, `{"action":"reset"}`)
	if got := strings.Join(ha.updates, ","); got != "Socken (5 Paar)=needs_action,Hemden=needs_action,Skihose=needs_action" {
		t.Errorf("updates = %s", got)
	}
	if strings.Join(ha.finished, ",") != "th1" {
		t.Errorf("finished = %v", ha.finished)
	}
	if !strings.Contains(out, "Alles wieder offen") {
		t.Errorf("answer:\n%s", out)
	}
}

func TestLD07_AListThatCannotBeReadChangesNothing(t *testing.T) {
	ha := &walkHA{items: packing("Hemden"), plan: walkPlanStarted, readErr: errors.New("connection lost")}
	td, w, log := walkSetup(t, ha)
	out := walk(t, td, w, `{"action":"check","items":["Hemden"]}`)
	if len(ha.updates) != 0 || ha.plan != walkPlanStarted {
		t.Errorf("updates %v, plan %q", ha.updates, ha.plan)
	}
	if !strings.Contains(out, "kann ich gerade nicht lesen") {
		t.Errorf("answer: %s", out)
	}
	if l := log.String(); !strings.Contains(l, "list_walk: could not read the list") || !strings.Contains(l, "todo.packliste_skiurlaub") || !strings.Contains(l, "connection lost") {
		t.Errorf("log:\n%s", l)
	}
}

func TestLD08_OneFailedChangeDoesNotStopTheOthers(t *testing.T) {
	ha := &walkHA{items: packing("Socken (5 Paar)", "Hemden"), plan: walkPlanStarted, refuse: map[string]bool{"Hemden": true}}
	td, w, log := walkSetup(t, ha)
	out := walk(t, td, w, `{"action":"check","items":["Socken (5 Paar)","Hemden"]}`)
	if strings.Join(ha.updates, ",") != "Socken (5 Paar)=completed" {
		t.Errorf("updates = %v", ha.updates)
	}
	if !strings.Contains(out, `Nicht geändert, Home Assistant hat abgelehnt: "Hemden"`) {
		t.Errorf("answer:\n%s", out)
	}
	if l := log.String(); !strings.Contains(l, "item=Hemden") || !strings.Contains(l, "refused by the test") {
		t.Errorf("log:\n%s", l)
	}
}

func TestListWalkWithoutAStartedListSaysToStart(t *testing.T) {
	ha := &walkHA{items: packing("Hemden")}
	td, w, _ := walkSetup(t, ha)
	if out := walk(t, td, w, `{"action":"status"}`); !strings.Contains(out, "action start") {
		t.Errorf("answer: %s", out)
	}
	if ha.reads != 0 {
		t.Errorf("reads = %d", ha.reads)
	}
}

// docs/spec/list-walk.md, step 2: the tool is offered with the skill only.
func TestLD10_TheToolComesWithTheSkillOnly(t *testing.T) {
	td, w, _ := walkSetup(t, &walkHA{})
	if tool := td.WalkTool(i18n.DE, w); tool.Skill != "liste-durchgehen" || tool.Name != "list_walk" {
		t.Errorf("tool %q comes with %q", tool.Name, tool.Skill)
	}
}
