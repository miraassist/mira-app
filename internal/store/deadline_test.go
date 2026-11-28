package store

import (
	"context"
	"testing"
	"time"
)

// docs/spec/deadlines.md, step 2: the kind deadline.

func TestDL10_DeadlineRemindersAreScheduledApartAndLeaveWithTheirThread(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	th := Thread{ID: "th1", Target: "fristen", Place: "person:anna", Person: "anna", State: ThreadCollecting,
		RestsUntil: clk.Now().Add(48 * time.Hour)}
	if err := s.PutThread(ctx, &th); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.GetThread(ctx, "th1"); !got.RestsUntil.Equal(th.RestsUntil) {
		t.Fatalf("rests until %v, want %v", got.RestsUntil, th.RestsUntil)
	}
	for i, at := range []time.Duration{48 * time.Hour, 96 * time.Hour} {
		if _, err := s.ScheduleMessage(ctx, Message{ID: []string{"r1", "r2"}[i], Kind: KindDeadline, Source: SourceDeadline,
			Receiver: "anna", Spoken: "Frist", ThreadID: "th1", DeliverAt: clk.Now().Add(at)}); err != nil {
			t.Fatalf("kind deadline refused: %v", err)
		}
	}
	// Not gathered: two scheduled messages, each leading to the thread.
	list, err := s.ScheduledMessages(ctx, time.Time{})
	if err != nil || len(list) != 2 {
		t.Fatalf("%d scheduled, %v", len(list), err)
	}
	for _, m := range list {
		if m.Kind != KindDeadline || m.ThreadID != "th1" || len(m.Entries) != 0 && m.Entries[0].ThreadID != "th1" {
			t.Errorf("message %+v", m)
		}
	}
	// The thread ends: both are withdrawn before they were due.
	if n, err := s.WithdrawThreadMessages(ctx, "th1"); err != nil || n != 2 {
		t.Fatalf("withdrawn %d, %v", n, err)
	}
	if list, _ := s.ScheduledMessages(ctx, time.Time{}); len(list) != 0 {
		t.Fatalf("still scheduled: %+v", list)
	}
}
