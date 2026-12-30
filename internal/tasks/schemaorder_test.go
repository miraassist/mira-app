package tasks

import (
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/watch"
)

// SH-20 The task draft's schema names its keys in the instruction's order
func TestSH20_TheDraftsSchemaNamesItsKeysInTheInstructionsOrder(t *testing.T) {
	// Given the planner's schema and a blueprint's fill schema
	bp := watch.Blueprint{Name: "a", Inputs: []watch.Input{{Name: "meter", Kind: "entity"},
		{Name: "gap", Kind: "number"}, {Name: "duration", Kind: "number"}, {Name: watch.GroupInput, Kind: "group"}}}
	for name, c := range map[string]struct {
		schema string
		keys   []string
	}{
		// Then the draft has title, summary, automation in this order
		"draft": {string(draftSchema(nil)), []string{"title", "summary", "automation"}},
		// And the fill schema title, summary, inputs, the inputs in the blueprint's order
		"fill": {string(fillSchema(bp)), []string{"title", "summary", "inputs", "meter", "gap", "duration"}},
	} {
		at := -1
		for _, k := range c.keys {
			i := strings.Index(c.schema, `"`+k+`":`)
			if i <= at {
				t.Errorf("%s: %s is missing or not in its place: %s", name, k, c.schema)
			}
			at = i
		}
	}
}
