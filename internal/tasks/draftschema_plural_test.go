package tasks

import "testing"

// The planner wrote the older spelling trigger:, condition:, action:
// (seen in the eval aufgabe, 2026-12-20); Home Assistant reads it, so the
// draft keeps its trigger.
func TestReadDraftTakesTheOlderSingularKeys(t *testing.T) {
	raw := `{"answer":{"title":"Nachttischlampe nachts an","summary":"s","automation":"alias: a\ntrigger:\n  - trigger: state\n    entity_id: light.bed_light\n    to: \"on\"\ncondition:\n  - condition: time\n    after: \"01:00:00\"\naction:\n  - action: mira.send_message\n"}}`
	d, err := readDraft(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"triggers", "conditions", "actions"} {
		if v, _ := d.Automation[k].([]any); len(v) != 1 {
			t.Errorf("%s: %v", k, d.Automation[k])
		}
	}
	for _, k := range []string{"trigger", "condition", "action"} {
		if _, ok := d.Automation[k]; ok {
			t.Errorf("%s still there", k)
		}
	}
}
