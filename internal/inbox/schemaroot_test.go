package inbox

import (
	"encoding/json"
	"testing"

	"github.com/miraassist/mira-app/internal/jsonschema"
)

// SH-19 Every output schema of Mira's own has an object at its root
func TestSH19_EveryOutputSchemaHasAnObjectAtItsRoot(t *testing.T) {
	// Given each output schema Mira's own code sends to a model
	for name, s := range map[string]json.RawMessage{
		"inbox.read":               readingSchema(map[string][]KindField{"termin": {{Name: "title"}, {Name: "proposals", List: true, ReadingRequired: true}}, "todo": {{Name: "item", ReadingRequired: true}}}),
		"inbox.read without kinds": readingSchema(nil),
	} {
		// Then its root has type object and properties, and no anyOf, oneOf, allOf, enum, const or not
		if err := jsonschema.RootObject(s); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
