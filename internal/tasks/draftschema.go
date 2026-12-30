package tasks

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/jsonschema"
	"github.com/miraassist/mira-app/internal/watch"
)

// draftSchema is the planner's schema (docs/spec/schemas.md, decision 3):
// exactly one of the forms draft (the automation as Home Assistant YAML),
// question, error, or the choice of one blueprint offered. Its inputs are
// filled in a second step with that blueprint's own schema (fillSchema):
// all blueprints' inputs in one schema are more optional parameters than
// Anthropic takes (24; decided 2026-12-06). The forms stand under the
// root's one key answer: no provider takes both an anyOf root with type and
// one without (decision 12). The keys stand in the order of the
// instruction (decision 13).
func draftSchema(blueprints []watch.Blueprint) json.RawMessage {
	str := map[string]any{"type": "string"}
	alts := []any{
		form(jsonschema.Props{{Name: "title", Value: str}, {Name: "summary", Value: str},
			{Name: "automation", Value: map[string]any{"type": "string", "description": "the automation as Home Assistant YAML"}}},
			"title", "summary", "automation"),
		form(jsonschema.Props{{Name: "question", Value: str}}, "question"),
		form(jsonschema.Props{{Name: "error", Value: str}}, "error"),
	}
	if len(blueprints) > 0 {
		names := make([]string, len(blueprints))
		for i, bp := range blueprints {
			names[i] = bp.Name
		}
		alts = append(alts, form(jsonschema.Props{{Name: "blueprint", Value: map[string]any{"type": "string", "enum": names}}}, "blueprint"))
	}
	raw, _ := json.Marshal(form(jsonschema.Props{{Name: "answer", Value: map[string]any{"anyOf": alts}}}, "answer"))
	return raw
}

// fillSchema is the second step's schema for the blueprint chosen: title,
// summary and exactly its inputs, in the blueprint's order; a group watch's
// exclude.
func fillSchema(bp watch.Blueprint) json.RawMessage {
	str := map[string]any{"type": "string"}
	inputs := jsonschema.Props{}
	var required []string
	for _, in := range bp.Inputs {
		if in.Name == watch.MessageInput {
			continue // the code fills it
		}
		inputs.Set(in.Name, inputSchema(in))
		if !in.HasDefault {
			required = append(required, in.Name)
		}
	}
	in := map[string]any{"type": "object", "additionalProperties": false, "properties": inputs}
	if len(required) > 0 {
		in["required"] = required
	}
	props := jsonschema.Props{{Name: "title", Value: str}, {Name: "summary", Value: str}, {Name: "inputs", Value: in}}
	if bp.Group() {
		props.Set("exclude", map[string]any{"type": "array", "items": str})
	}
	raw, _ := json.Marshal(form(props, "title", "summary", "inputs"))
	return raw
}

func form(props jsonschema.Props, required ...string) map[string]any {
	return map[string]any{"type": "object", "additionalProperties": false, "properties": props, "required": required}
}

// inputSchema is a blueprint input's type by its selector.
func inputSchema(in watch.Input) map[string]any {
	switch in.Kind {
	case "number":
		s := map[string]any{"type": "number"}
		if in.Max > in.Min {
			s["minimum"], s["maximum"] = in.Min, in.Max
		}
		return s
	case "boolean":
		return map[string]any{"type": "boolean"}
	case "area", "floor":
		return map[string]any{"type": "array", "items": map[string]any{"type": "string"}}
	}
	return map[string]any{"type": "string"} // entity, group, time, text
}

// draftAnswer is the planner's answer as it comes; the automation is
// read from YAML into Draft.Automation.
type draftAnswer struct {
	Title      string         `json:"title"`
	Summary    string         `json:"summary"`
	Automation string         `json:"automation"`
	Error      string         `json:"error"`
	Question   string         `json:"question"`
	Blueprint  string         `json:"blueprint"`
	Inputs     map[string]any `json:"inputs"`
	Exclude    []string       `json:"exclude"`
}

// readDraft makes a Draft of the planner's answer, its form under answer
// (docs/spec/schemas.md, decision 12). errYAML marks an automation that is
// no YAML mapping: a refused draft, made once more with the reason
// (docs/spec/schemas.md, step 3).
func readDraft(raw string) (Draft, error) {
	var w struct {
		Answer *draftAnswer `json:"answer"`
	}
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		return Draft{}, fmt.Errorf("unreadable draft %q: %w", excerpt.Of(raw), err)
	}
	if w.Answer == nil {
		// The schema requires answer; the runtime's check lets none through.
		return Draft{}, fmt.Errorf("%w: the draft has no answer: %q", agent.ErrOutput, excerpt.Of(raw))
	}
	a := *w.Answer
	d := Draft{Title: a.Title, Summary: a.Summary, Error: a.Error, Question: a.Question,
		Blueprint: a.Blueprint, Inputs: a.Inputs, Exclude: a.Exclude}
	if strings.TrimSpace(a.Automation) != "" {
		m, err := automationFromYAML(a.Automation)
		if err != nil {
			return Draft{}, errYAML{err}
		}
		pluralKeys(m)
		d.Automation = m
	}
	return d, nil
}

// pluralKeys moves an automation's top-level trigger, condition and action
// to triggers, conditions and actions, as Home Assistant itself reads the
// older spelling (seen 2026-12-20: the planner wrote trigger: and its draft
// was refused as having no trigger). Where both are given the plural stays
// and Home Assistant's check names the conflict.
func pluralKeys(m map[string]any) {
	for _, k := range []string{"trigger", "condition", "action"} {
		v, ok := m[k]
		if !ok {
			continue
		}
		if _, both := m[k+"s"]; both {
			continue
		}
		m[k+"s"] = v
		delete(m, k)
	}
}

// errYAML is an automation that could not be read as YAML.
type errYAML struct{ err error }

func (e errYAML) Error() string { return e.err.Error() }
func (e errYAML) Unwrap() error { return e.err }
