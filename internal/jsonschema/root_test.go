package jsonschema

import (
	"encoding/json"
	"strings"
	"testing"
)

// The roots providers refused in the trial of 2026-12-22 are named
// (docs/spec/schemas.md, decision 12); the one every provider took passes.
func TestRootObjectNamesWhatProvidersRefuse(t *testing.T) {
	forms := `[{"type":"object","properties":{"question":{"type":"string"}},"required":["question"]}]`
	for raw, want := range map[string]string{
		`{"anyOf":` + forms + `}`:                                           "its type is not object, it has no properties, it has anyOf",
		`{"type":"object","anyOf":` + forms + `}`:                           "it has no properties, it has anyOf",
		`{"type":"object","properties":{},"oneOf":` + forms + `}`:           "it has oneOf",
		`{"type":"string","enum":["a"]}`:                                    "its type is not object, it has no properties, it has enum",
		`{"type":"object","properties":{"answer":{"anyOf":` + forms + `}}}`: "",
		`not json`: "unreadable schema",
	} {
		err := RootObject(json.RawMessage(raw))
		switch {
		case want == "" && err != nil:
			t.Errorf("%s: %v", raw, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("%s: %v, want %q", raw, err, want)
		}
	}
}
