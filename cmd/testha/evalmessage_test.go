package main

import (
	"strings"
	"testing"
	"time"
)

// message_for with day and time finds a reminder only when it is due then.
func TestFindMessageWithADueTime(t *testing.T) {
	tomorrow, err := day("+1")
	if err != nil {
		t.Fatal(err)
	}
	items := []map[string]any{
		{"receiver": "house", "spoken": "Müll rausbringen", "deliver_at": tomorrow.Format(time.DateOnly) + " 07:30"},
	}
	if got := findMessage(items, MessageCheck{Contains: "müll", Day: "+1", Time: "07:30"}); got != "" {
		t.Errorf("due tomorrow 07:30: %s", got)
	}
	if got := findMessage(items, MessageCheck{Contains: "Müll", Day: "+1", Time: "19:30"}); !strings.Contains(got, "due") {
		t.Errorf("due 19:30 found: %q", got)
	}
	if got := findMessage(items, MessageCheck{Contains: "Müll", Day: "+0", Time: "07:30"}); got == "" {
		t.Error("due today found")
	}
	if got := findMessage(items, MessageCheck{Receiver: "anna", Contains: "Müll"}); got == "" {
		t.Error("a message for the house found for anna")
	}
	if got := findMessage(items, MessageCheck{Receiver: "house", Contains: "Müll"}); got != "" {
		t.Errorf("without a time: %s", got)
	}
}

// message_for takes alternatives in contains: one of them is enough.
func TestFindMessageWithAlternatives(t *testing.T) {
	items := []map[string]any{{"receiver": "anna", "spoken": "Kieferorthopädie: Kontrolle Fr 18.12. 8:00"}}
	if got := findMessage(items, MessageCheck{Receiver: "anna", Contains: "Kaya|Kieferorthop"}); got != "" {
		t.Errorf("one alternative matches: %s", got)
	}
	if got := findMessage(items, MessageCheck{Receiver: "anna", Contains: "Kaya|Zahnarzt"}); got == "" {
		t.Error("no alternative matches, but found")
	}
}
