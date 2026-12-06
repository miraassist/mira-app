package jsonschema_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/jsonschema"
)

func check(schema, value string) error {
	return jsonschema.Check(json.RawMessage(schema), json.RawMessage(value), "the answer")
}

// SH-01 A key the schema does not name is refused
func TestSH01_AKeyTheSchemaDoesNotNameIsRefused(t *testing.T) {
	// Given an output schema with additionalProperties false and the keys text and ids
	schema := `{"type":"object","additionalProperties":false,"properties":{"text":{"type":"string"},"ids":{"type":"array","items":{"type":"string"}}}}`
	// When the answer has the keys text, ids and extra
	err := check(schema, `{"text":"Hallo","ids":["a"],"extra":1}`)
	// Then the check fails naming extra and the keys allowed
	if err == nil || !strings.Contains(err.Error(), `"extra"`) || !strings.Contains(err.Error(), "ids, text") {
		t.Errorf("err = %v", err)
	}
	if err := check(schema, `{"text":"Hallo","ids":["a"]}`); err != nil {
		t.Errorf("good answer: %v", err)
	}
	// An open map checks every further key's value.
	open := `{"type":"object","additionalProperties":{"type":"string"}}`
	if err := check(open, `{"a":"x","b":2}`); err == nil || !strings.Contains(err.Error(), "b is not of type string") {
		t.Errorf("open map: %v", err)
	}
}

// SH-02 An answer follows one of the alternatives
func TestSH02_AnAnswerFollowsOneOfTheAlternatives(t *testing.T) {
	// Given an output schema whose items are anyOf two kinds, each with a const kind and its own fields
	schema := `{"type":"object","properties":{"items":{"type":"array","items":{"anyOf":[
{"type":"object","additionalProperties":false,"properties":{"kind":{"const":"appointment"},"fields":{"type":"object","additionalProperties":false,"properties":{"title":{"type":"string"}}}},"required":["kind","fields"]},
{"type":"object","additionalProperties":false,"properties":{"kind":{"const":"todo"},"fields":{"type":"object","additionalProperties":false,"properties":{"item":{"type":"string"}}}},"required":["kind","fields"]}]}}}}`
	// When an item has kind appointment and a field of the other kind
	err := check(schema, `{"items":[{"kind":"appointment","fields":{"item":"Milch"}}]}`)
	// Then the check fails naming the field and the alternative appointment
	if err == nil || !strings.Contains(err.Error(), "as appointment") || !strings.Contains(err.Error(), `"item"`) {
		t.Errorf("err = %v", err)
	}
	if err := check(schema, `{"items":[{"kind":"todo","fields":{"item":"Milch"}},{"kind":"appointment","fields":{"title":"Zahnarzt"}}]}`); err != nil {
		t.Errorf("good answer: %v", err)
	}
}

// SH-03 Bounds are checked by Mira (the agent's side: internal/agent; the
// schema sent to Anthropic without the bounds: MO-70)
func TestSH03_BoundsAreCheckedByMira(t *testing.T) {
	// Given an output schema with importance an integer from 0 to 3
	schema := `{"type":"object","properties":{"importance":{"type":"integer","minimum":0,"maximum":3},
"spoken":{"type":"string","minLength":1,"maxLength":5},"ids":{"type":"array","minItems":1,"maxItems":2}}}`
	// When the answer has importance 5
	// Then the check fails naming importance and its bound
	for value, want := range map[string]string{
		`{"importance":5}`:           "importance is 5, at most 3",
		`{"importance":-1}`:          "importance is -1, at least 0",
		`{"spoken":""}`:              "spoken has 0 characters, at least 1",
		`{"spoken":"zu lang"}`:       "spoken has 7 characters, at most 5",
		`{"ids":[]}`:                 "ids has 0 items, at least 1",
		`{"ids":["a","b","c"]}`:      "ids has 3 items, at most 2",
		`{"importance":2,"ids":[1]}`: "",
	} {
		err := check(schema, value)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: err = %v, want %q", value, err, want)
		}
	}
}

// SH-05 (the keywords): Unknown names what the check does not read, also
// inside properties, items and alternatives; annotations count as read.
func TestSH05_UnknownNamesTheKeywordsTheCheckDoesNotRead(t *testing.T) {
	got := jsonschema.Unknown(json.RawMessage(`{"type":"object","description":"d","properties":{
"pattern":{"type":"string","pattern":"^a"},"n":{"type":"number","multipleOf":2},
"l":{"type":"array","items":{"type":"string","format":"date"}},"x":{"anyOf":[{"oneOf":[]}]}}}`))
	if strings.Join(got, ",") != "format,multipleOf,oneOf,pattern" {
		t.Errorf("unknown = %v", got)
	}
}
