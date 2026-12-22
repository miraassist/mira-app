package jsonschema

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/miraassist/mira-app/internal/excerpt"
)

// rootRefused are the keywords a provider refuses at an output schema's root
// (docs/spec/schemas.md, decision 12): OpenAI names exactly these.
var rootRefused = []string{"anyOf", "oneOf", "allOf", "enum", "const", "not"}

// RootObject reports why an output schema's root is not what every provider
// takes (docs/spec/schemas.md, decision 12): an object with properties and
// none of the keywords that combine or fix the whole value; nil when it is.
func RootObject(raw json.RawMessage) error {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(raw, &root); err != nil {
		return fmt.Errorf("unreadable schema %q: %w", excerpt.Bytes(raw), err)
	}
	var problems []string
	if string(root["type"]) != `"object"` {
		problems = append(problems, "its type is not object")
	}
	if _, ok := root["properties"]; !ok {
		problems = append(problems, "it has no properties")
	}
	for _, k := range rootRefused {
		if _, ok := root[k]; ok {
			problems = append(problems, "it has "+k)
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("the schema's root is no plain object (%s): %q", strings.Join(problems, ", "), excerpt.Bytes(raw))
	}
	return nil
}
