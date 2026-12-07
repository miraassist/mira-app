package main

import (
	"context"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/urgentcall"
)

// The event's data as automations read it (docs/spec/urgent-calls.md,
// decision 13); UC-14 in the service is urgentcall's test.
func TestUC14_TheEventCarriesTheMessage(t *testing.T) {
	ha := &firing{}
	err := fireUrgent(context.Background(), ha, urgentcall.Event{MessageID: "m2", Text: "Im Keller ist Wasser ausgetreten.",
		Receiver: "stefan", Language: i18n.DE})
	if err != nil || len(ha.calls) != 1 {
		t.Fatalf("err %v, calls %v", err, ha.calls)
	}
	c := ha.calls[0]
	data, _ := c["event_data"].(map[string]any)
	if c["type"] != "fire_event" || c["event_type"] != "mira_urgent_unacknowledged" || data["message_id"] != "m2" ||
		data["text"] != "Im Keller ist Wasser ausgetreten." || data["receiver"] != "stefan" || data["language"] != "de" {
		t.Errorf("call = %v", c)
	}
}
