package todo

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// OK-09 To-do lists follow the same rules
func TestOK09_ToDoListsFollowTheSameRules(t *testing.T) {
	td, calls, _, _ := setup(t, List{"todo.anna", "Anna", all}, List{"todo.anna_schule", "Anna Schule", all},
		List{"todo.anna_ben", "Anna & Ben", all}, List{"todo.einkauf", "Einkauf", all})
	chosen := map[string][]string{"anna": {"todo.anna", "todo.anna_schule"}, "ben": {"todo.anna_ben"}}
	td.opts.Owners = func(_ context.Context, l List) []string {
		var out []string
		for _, p := range []string{"anna", "ben"} {
			if slices.Contains(chosen[p], l.Entity) {
				out = append(out, p)
			}
		}
		return out
	}
	// Several own lists and none named: Mira asks among them.
	text := refusal(t, act(td, "anna", map[string]any{"item": "Referat", "due_date": "2026-11-30"}))
	if !strings.Contains(text, "Anna, Anna Schule") || strings.Contains(text, "Einkauf") {
		t.Fatalf("question = %q", text)
	}
	// The memory's default, passed as the list, is taken.
	if err := act(td, "anna", map[string]any{"item": "Referat", "due_date": "2026-11-30", "entity_id": "Anna Schule"}); err != nil {
		t.Fatal(err)
	}
	// One own list: taken without asking; another person's is refused.
	if err := act(td, "ben", map[string]any{"item": "Batterien"}); err != nil {
		t.Fatal(err)
	}
	refusal(t, act(td, "ben", map[string]any{"item": "Batterien", "entity_id": "Anna Schule"}))
	if len(*calls) != 2 || (*calls)[0].data["entity_id"] != "todo.anna_schule" || (*calls)[1].data["entity_id"] != "todo.anna_ben" {
		t.Fatalf("calls = %+v", *calls)
	}
}

// OK-15 Another person's list can be neither read nor walked
// (docs/spec/personal-calendars.md, Who reads which calendars and lists).
func TestOK15_AnotherPersonsListCanBeNeitherReadNorWalked(t *testing.T) {
	td := New(Options{Lang: i18n.DE,
		Lists: func(context.Context) ([]List, error) {
			return []List{{"todo.anna", "Anna", all}, {"todo.einkauf", "Einkauf", all}}, nil
		},
		Owners: func(_ context.Context, l List) []string {
			if l.Entity == "todo.anna" {
				return []string{"anna"}
			}
			return nil
		},
		Items: func(_ context.Context, entity string) ([]Item, error) {
			t.Fatalf("read %s", entity)
			return nil, nil
		},
		Act: func(_ context.Context, domain, service string, data map[string]any) error {
			t.Fatalf("changed %s.%s %v", domain, service, data)
			return nil
		}})
	w := WalkOptions{All: func(_ context.Context, entity string) ([]Item, error) {
		t.Fatalf("walked %s", entity)
		return nil, nil
	}}
	for _, person := range []string{"ben", ""} {
		inv := tools.Invocation{Person: person, Args: json.RawMessage(`{"list":"Anna"}`)}
		out, err := td.DueTool(i18n.DE, "briefing").Run(context.Background(), inv)
		if err != nil || !strings.Contains(out, "nicht lesen") || !strings.Contains(out, "Einkauf") {
			t.Errorf("todo_due for %q: %q, %v", person, out, err)
		}
		inv.Args = json.RawMessage(`{"action":"start","list":"Anna"}`)
		out, err = td.WalkTool(i18n.DE, w).Run(context.Background(), inv)
		if err != nil || !strings.Contains(out, "nicht durchgehen") || !strings.Contains(out, "Einkauf") {
			t.Errorf("list_walk for %q: %q, %v", person, out, err)
		}
	}
}
