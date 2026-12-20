package main

import (
	"context"
	"testing"

	"github.com/miraassist/mira-app/internal/question"
)

// The call that brings mira_answer to Home Assistant's bus
// (docs/spec/automation-question.md, step 5); what Home Assistant does with
// fire_event is its own (QA-10's other half is pytest in miraassist/mira).
func TestQA10_TheAnswerIsFiredAsTheEvent(t *testing.T) {
	ha := &firing{}
	data := map[string]any{"question_id": "q1", "answer": "ja", "text": "Ja, mach.", "person": "anna", "area": "kueche"}
	if err := fireEvent(context.Background(), ha, question.EventAnswer, data); err != nil || len(ha.calls) != 1 {
		t.Fatalf("err %v, calls %v", err, ha.calls)
	}
	c := ha.calls[0]
	got, _ := c["event_data"].(map[string]any)
	if c["type"] != "fire_event" || c["event_type"] != "mira_answer" || got["question_id"] != "q1" || got["answer"] != "ja" {
		t.Errorf("call = %v", c)
	}
}
