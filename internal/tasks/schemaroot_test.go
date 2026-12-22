package tasks

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/jsonschema"
	"github.com/miraassist/mira-app/internal/watch"
)

// SH-18 The task draft's forms stand under answer
func TestSH18_TheTaskDraftsFormsStandUnderAnswer(t *testing.T) {
	// Given the planner's schema with every blueprint offered
	schema := draftSchema(watch.All)
	// Then its root is an object whose only key answer holds the forms draft, question, error and blueprint
	var root struct {
		Type       string
		Required   []string
		Properties map[string]struct {
			AnyOf []struct {
				Required []string
			}
		}
	}
	if err := json.Unmarshal(schema, &root); err != nil {
		t.Fatal(err)
	}
	var forms []string
	for _, f := range root.Properties["answer"].AnyOf {
		forms = append(forms, f.Required[len(f.Required)-1])
	}
	if root.Type != "object" || len(root.Properties) != 1 || len(root.Required) != 1 || root.Required[0] != "answer" ||
		len(forms) != 4 || forms[0] != "automation" || forms[1] != "question" || forms[2] != "error" || forms[3] != "blueprint" {
		t.Errorf("schema %s", schema)
	}
	// And an answer of the planner inside answer is read as before, and one without it is a refused draft
	inside := `{"answer":{"question":"Ab wann ist es spät?"}}`
	if err := jsonschema.Check(schema, json.RawMessage(inside), "the answer"); err != nil {
		t.Errorf("inside answer: %v", err)
	}
	if d, err := readDraft(inside); err != nil || d.Question != "Ab wann ist es spät?" {
		t.Errorf("read: %+v, %v", d, err)
	}
	bare := `{"question":"Ab wann ist es spät?"}`
	if err := jsonschema.Check(schema, json.RawMessage(bare), "the answer"); err == nil {
		t.Error("an answer without answer follows the schema")
	}
	if _, err := readDraft(bare); !errors.Is(err, agent.ErrOutput) {
		t.Errorf("read without answer: %v", err)
	}
}

// SH-19 Every output schema of Mira's own has an object at its root
func TestSH19_EveryOutputSchemaHasAnObjectAtItsRoot(t *testing.T) {
	// Given each output schema Mira's own code sends to a model
	schemas := map[string]json.RawMessage{
		"tasks.assess": json.RawMessage(verdictSchema),
		"tasks.decide": json.RawMessage(decisionSchema),
		"tasks.plan":   draftSchema(watch.All),
	}
	for _, bp := range watch.All {
		schemas["tasks.plan fill "+bp.Name] = fillSchema(bp)
	}
	for name, s := range schemas {
		// Then its root has type object and properties, and no anyOf, oneOf, allOf, enum, const or not
		if err := jsonschema.RootObject(s); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
