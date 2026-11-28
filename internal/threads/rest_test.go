package threads

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
)

// docs/spec/deadlines.md, step 2: a resting thread, a code start at a
// turn's place, and Ended told how a thread ended.

// restEnv has the plan target "brief" and records how threads ended.
func restEnv(t *testing.T) (*env, *[]store.Thread) {
	t.Helper()
	e := setup(t)
	var ended []store.Thread
	e.m = New(Options{Lang: i18n.DE, Store: e.st, Targets: briefSkill(t), Clock: e.clk,
		Ended: func(_ context.Context, th store.Thread) { ended = append(ended, th) }})
	return e, &ended
}

// resting starts a resting thread of Anna's from her turn, waking in a day.
func (e *env) resting(t *testing.T) store.Thread {
	t.Helper()
	inv := e.annasTurn(t)
	th, err := e.m.StartHere(context.Background(), inv, Begin{Target: "brief", Request: "Handyvertrag kündigen",
		Plan: "Frist\n- [ ] erledigt", RestsUntil: e.clk.Now().Add(24 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if th.Place != "person:anna" || th.Person != "anna" {
		t.Fatalf("started at %q for %q, want Anna's", th.Place, th.Person)
	}
	return th
}

func TestDL11_ARestingThreadIsNotShownUntilItsTime(t *testing.T) {
	e, _ := restEnv(t)
	ctx := context.Background()
	th := e.resting(t)
	// A later turn of Anna's: not shown waiting, and no thread tool takes it.
	inv, sess := e.turn(t, "voice:anna-2")
	inv.Person, inv.Place = "anna", "person:anna"
	if text, _ := e.m.Context(ctx, sess, "person:anna", nil, ""); strings.Contains(text, "Handyvertrag") {
		t.Fatalf("a resting thread in the context:\n%s", text)
	}
	if _, err := e.m.Plan(ctx, inv, "read", "", 0); err == nil {
		t.Fatal("thread_plan reached a resting thread")
	}
	if _, err := e.m.Cancel(ctx, inv); err == nil {
		t.Fatal("thread_cancel reached a resting thread")
	}
	// From its time on it is shown as every thread.
	e.clk.Advance(24 * time.Hour)
	inv, sess = e.turn(t, "voice:anna-3")
	inv.Person, inv.Place = "anna", "person:anna"
	if text, _ := e.m.Context(ctx, sess, "person:anna", nil, ""); !strings.Contains(text, "Handyvertrag") {
		t.Fatalf("an awake thread not in the context:\n%s", text)
	}
	if out, err := e.m.Plan(ctx, inv, "read", "", 0); err != nil || !strings.Contains(out, "erledigt") {
		t.Fatalf("thread_plan on the awake thread: %q %v", out, err)
	}
	if cur, _ := e.st.GetThread(ctx, th.ID); !store.ThreadOpen(cur.State) {
		t.Fatalf("state %s", cur.State)
	}
}

func TestDL12_ARestingThreadIsReachedByItsMessageAndByThreadTake(t *testing.T) {
	e, _ := restEnv(t)
	ctx := context.Background()
	th := e.resting(t)
	// The answer to its announced message joins it (Assignment 3a).
	if _, err := e.st.ScheduleMessage(ctx, store.Message{ID: "m1", Kind: store.KindDeadline, Receiver: "anna",
		Spoken: "Frist", ThreadID: th.ID, DeliverAt: e.clk.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := e.st.ReleaseScheduled(ctx, "m1", "Frist"); err != nil {
		t.Fatal(err)
	}
	if err := e.st.MarkDelivered(ctx, "m1", "voice:wohnzimmer"); err != nil {
		t.Fatal(err)
	}
	_, sess := e.turn(t, "voice:answer")
	if text, _ := e.m.Context(ctx, sess, "area:wohnzimmer", []string{"m1"}, ""); !strings.Contains(text, "Handyvertrag") {
		t.Fatalf("the answer did not join the resting thread:\n%s", text)
	}
	if got, _ := e.st.GetSession(ctx, "voice:answer"); got.ThreadID != th.ID {
		t.Fatalf("answer linked to %q", got.ThreadID)
	}
	// thread_take reaches it by its id.
	inv := e.annasTurn(t)
	if out, err := e.m.Take(ctx, inv, th.ID); err != nil || !strings.Contains(out, "Handyvertrag") {
		t.Fatalf("thread_take: %q %v", out, err)
	}
}

func TestDL13_EndedIsToldHowTheThreadEnded(t *testing.T) {
	e, ended := restEnv(t)
	ctx := context.Background()
	cancelled := e.resting(t)
	if err := e.m.CancelThread(ctx, cancelled.ID); err != nil {
		t.Fatal(err)
	}
	expired := e.resting(t)
	done := e.resting(t)
	// done: its box ticked, then its done_after passes.
	e.clk.Advance(24 * time.Hour)
	inv := e.annasTurn(t)
	if _, err := e.m.Take(ctx, inv, done.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.Plan(ctx, inv, "check", "", 1); err != nil {
		t.Fatal(err)
	}
	// expired: past its expiry (the type's 72 h from its start).
	e.clk.Advance(73 * time.Hour)
	e.m.expire(ctx)
	got := map[string]string{}
	for _, th := range *ended {
		got[th.ID] = th.State
	}
	for id, want := range map[string]string{cancelled.ID: store.ThreadCancelled, expired.ID: store.ThreadExpired, done.ID: store.ThreadDone} {
		if got[id] != want {
			t.Errorf("thread %s ended as %q to Ended, want %q (all: %v)", id, got[id], want, got)
		}
	}
}
