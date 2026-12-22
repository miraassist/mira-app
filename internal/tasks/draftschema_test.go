package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// SH-09 A draft brings its automation as YAML
func TestSH09_ADraftBringsItsAutomationAsYAML(t *testing.T) {
	e := setup(t)
	// Given the planner answers a draft with title, summary and automation as Home Assistant YAML
	yaml := "alias: Wasser\ndescription: Achte auf den Wasserverbrauch.\ntriggers:\n  - trigger: time_pattern\n    minutes: 15\n" +
		"conditions:\n  - condition: time\n    after: \"23:00:00\"\n    weekday: [mon, tue]\nactions:\n  - action: mira.assess\n" +
		"    data:\n      goal: Achte auf den Wasserverbrauch.\n      since: 2026-12-10\n      data:\n        - entity_id: sensor.wasser\n          view: same_hour\nmode: single\n"
	answer, _ := json.Marshal(map[string]string{"title": "Wasser", "summary": "Ich vergleiche stündlich den Wasserverbrauch.", "automation": yaml})
	e.model.answers = []string{string(answer)}
	// When Mira reads it
	d, err := e.m.DraftAutomation(context.Background(), "Achte auf den Wasserverbrauch", nil, Origin{})
	if err != nil {
		t.Fatal(err)
	}
	// Then the automation is the mapping of that YAML and goes to Home Assistant's check
	trig := d.Automation["triggers"].([]any)[0].(map[string]any)
	cond := d.Automation["conditions"].([]any)[0].(map[string]any)
	data := d.Automation["actions"].([]any)[0].(map[string]any)["data"].(map[string]any)
	if trig["minutes"] != float64(15) || cond["after"] != "23:00:00" || data["since"] != "2026-12-10" || d.Automation["mode"] != "single" {
		t.Errorf("automation: %#v", d.Automation)
	}
	validated := false
	for _, c := range e.ha.commands {
		if c["type"] == "mira/automation/validate" {
			validated = true
		}
	}
	if !validated {
		t.Error("not checked by Home Assistant")
	}
}

// SH-10 YAML that does not parse is a refused draft
func TestSH10_YAMLThatDoesNotParseIsARefusedDraft(t *testing.T) {
	for name, bad := range map[string]string{"no YAML": "triggers: [a, b\nactions: x", "no mapping": "- trigger: state\n- action: x"} {
		t.Run(name, func(t *testing.T) {
			e := setup(t)
			// Given the planner's automation is no YAML mapping
			answer, _ := json.Marshal(map[string]string{"title": "x", "summary": "y", "automation": bad})
			e.model.answers = []string{string(answer), `{"question":"Was genau?"}`}
			// When Mira reads it
			_, err := e.m.DraftAutomation(context.Background(), "Pass auf", nil, Origin{})
			var q ErrQuestion
			if !errors.As(err, &q) {
				t.Fatalf("err: %v", err)
			}
			// Then the redraft gets the parser's error and the text's start
			if len(e.model.instructions) != 2 || !strings.Contains(e.model.instructions[1], "the automation is no") ||
				!strings.Contains(e.model.instructions[1], strings.SplitN(bad, "\n", 2)[0][:8]) {
				t.Errorf("redraft: %s", e.model.instructions[len(e.model.instructions)-1])
			}
		})
	}
}

// SH-11 A question and an error are forms of their own
func TestSH11_AQuestionAndAnErrorAreFormsOfTheirOwn(t *testing.T) {
	e := setup(t)
	// Given the planner answers only a question, or only an error
	e.model.answers = []string{`{"question":"Ab wann ist es spät?"}`}
	_, err := e.m.DraftAutomation(context.Background(), "Sag Bescheid, wenn es spät ist", nil, Origin{})
	// Then Mira asks it back, or says what is missing, as before
	var q ErrQuestion
	if !errors.As(err, &q) || q.Question != "Ab wann ist es spät?" {
		t.Errorf("question: %v", err)
	}
	e.model.answers = []string{`{"error":"Ich finde keinen Sensor an der Haustür."}`}
	_, err = e.m.DraftAutomation(context.Background(), "Haustür", nil, Origin{})
	var c ErrCannot
	if !errors.As(err, &c) || !strings.Contains(c.Error(), "Haustür") {
		t.Errorf("error: %v", err)
	}
	// A question with a key no form has is outside the schema: refused once.
	e.model.answers = []string{`{"question":"Wann?","automation":"alias: x"}`, `{"question":"Wann?"}`}
	e.model.instructions = nil
	if _, err = e.m.DraftAutomation(context.Background(), "x", nil, Origin{}); !errors.As(err, &q) || len(e.model.instructions) != 2 {
		t.Errorf("mixed form: %v, %d asks", err, len(e.model.instructions))
	}
}

// SH-12 A blueprint's inputs are that blueprint's
func TestSH12_ABlueprintsInputsAreThatBlueprints(t *testing.T) {
	e, _ := watchSetup(t)
	// Given the blueprints offered in a draft, one with the inputs meter (entity), gap and duration (numbers)
	e.model.answers = []string{waterWatch}
	d, err := e.m.DraftAutomation(context.Background(), "Pass auf, ob Wasser dauernd läuft", nil, Origin{})
	if err != nil {
		t.Fatal(err)
	}
	// When the schemas are built
	// Then the first names the blueprints offered to choose one, without inputs
	var first struct {
		Properties struct {
			Answer struct {
				AnyOf []struct {
					Properties map[string]struct{ Enum []string }
				}
			}
		}
	}
	json.Unmarshal(e.model.schemas[0], &first)
	forms := first.Properties.Answer.AnyOf
	if len(forms) == 0 {
		t.Fatalf("first schema %s", e.model.schemas[0])
	}
	choose := forms[len(forms)-1].Properties
	if len(choose) != 1 || !strings.Contains(strings.Join(choose["blueprint"].Enum, ","), "water_runs_on") {
		t.Errorf("first schema %s", e.model.schemas[0])
	}
	// And the second names exactly that blueprint's inputs
	var second struct {
		Properties struct {
			Inputs struct {
				Properties map[string]struct {
					Type             string
					Minimum, Maximum *float64
				}
				Required             []string
				AdditionalProperties *bool
			}
		}
	}
	if len(e.model.schemas) != 2 || json.Unmarshal(e.model.schemas[1], &second) != nil {
		t.Fatalf("schemas: %d", len(e.model.schemas))
	}
	in := second.Properties.Inputs
	if len(in.Properties) != 3 || in.Properties["meter"].Type != "string" || in.Properties["duration"].Type != "number" ||
		in.Properties["message"].Type != "" || in.AdditionalProperties == nil || *in.AdditionalProperties ||
		strings.Join(in.Required, ",") != "meter" {
		t.Errorf("inputs: %+v", in)
	}
	if !strings.Contains(e.model.instructions[1], "Du hast den Blueprint water_runs_on gewählt") || d.Blueprint != "water_runs_on" ||
		d.Inputs["duration"] != float64(30) || d.Title != "Wasser läuft" {
		t.Errorf("draft %+v; instruction: %s", d, e.model.instructions[1])
	}
}

// SH-13 Each schema stays within Anthropic's limits for strict
func TestSH13_EachSchemaStaysWithinAnthropicsLimits(t *testing.T) {
	e, _ := watchSetup(t)
	e.model.answers = []string{waterWatch}
	if _, err := e.m.DraftAutomation(context.Background(), "Pass auf, ob Wasser dauernd läuft", nil, Origin{}); err != nil {
		t.Fatal(err)
	}
	// The first schema has no optional parameter; the fill schema of every
	// blueprint has fewer than 24 (Anthropic's limit, seen 2026-12-06 with 56).
	if n := optional(e.model.schemas[0]); n != 0 {
		t.Errorf("first schema: %d optional", n)
	}
	for _, bp := range e.m.offered(context.Background()) {
		if n := optional(fillSchema(bp)); n >= 24 {
			t.Errorf("%s: %d optional", bp.Name, n)
		}
	}
}

// optional counts the properties no required list names.
func optional(raw json.RawMessage) int {
	var v any
	json.Unmarshal(raw, &v)
	n := 0
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if props, ok := x["properties"].(map[string]any); ok {
				req := map[string]bool{}
				if r, ok := x["required"].([]any); ok {
					for _, k := range r {
						req[k.(string)] = true
					}
				}
				for k := range props {
					if !req[k] {
						n++
					}
				}
			}
			for _, c := range x {
				walk(c)
			}
		case []any:
			for _, c := range x {
				walk(c)
			}
		}
	}
	walk(v)
	return n
}
