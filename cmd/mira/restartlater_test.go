package main

import (
	"context"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"gopkg.in/yaml.v3"
)

// restarted reports whether Mira was asked to restart.
func restarted(a *app) bool {
	select {
	case <-a.restartAsked:
		return true
	default:
		return false
	}
}

// BE-29 Mira restarts 15 s after the last save that needs it
func TestBE29_MiraRestarts15sAfterTheLastSaveThatNeedsIt(t *testing.T) {
	a, e, _ := editApp(t)
	clk := clock.NewFake(time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC))
	a.clock = clk
	a.restartAsked = make(chan struct{})
	// Given a model saved on the page (a save that needs a restart)
	if err := e.SaveGettingToKnow(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	// When another is saved 10 s later
	clk.Advance(10 * time.Second)
	if err := e.SaveGettingToKnow(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	// Then the edit state names the restart 15 s after the second save
	st := e.State(context.Background())
	if want := clk.Now().Add(15 * time.Second).Format(time.RFC3339Nano); st.RestartAt != want || !st.RestartNeeded {
		t.Fatalf("restart_at %q, want %q (needed %v)", st.RestartAt, want, st.RestartNeeded)
	}
	if st.Started == "" {
		t.Error("the state names no start")
	}
	// And nothing restarts before it, and at that time Mira restarts once
	clk.Advance(14 * time.Second)
	if restarted(a) {
		t.Fatal("restarted before 15 s after the last save")
	}
	clk.Advance(time.Second)
	if !restarted(a) {
		t.Fatal("no restart 15 s after the last save")
	}
}

// BE-30 A save that holds at once asks for no restart
func TestBE30_ASaveThatHoldsAtOnceAsksForNoRestart(t *testing.T) {
	a, e, _ := editApp(t)
	clk := clock.NewFake(time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC))
	a.clock = clk
	a.restartAsked = make(chan struct{})
	// When a settings section is saved (written as the sections are: no restart)
	if err := e.write(nil, func(*yaml.Node) error { return nil }, false); err != nil {
		t.Fatal(err)
	}
	// Then the edit state names no restart and nothing restarts
	if st := e.State(context.Background()); st.RestartAt != "" || st.RestartNeeded {
		t.Fatalf("restart_at %q needed %v", st.RestartAt, st.RestartNeeded)
	}
	clk.Advance(time.Minute)
	if restarted(a) || clk.Waiters() != 0 {
		t.Fatalf("restarted %v, waits %d", restarted(a), clk.Waiters())
	}
}

// BE-31 The button restarts at once
func TestBE31_TheButtonRestartsAtOnce(t *testing.T) {
	a, e, _ := editApp(t)
	clk := clock.NewFake(time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC))
	a.clock = clk
	a.restartAsked = make(chan struct{})
	// Given a restart named for 15 s from now
	if err := e.SaveGettingToKnow(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	// When "Jetzt neu starten" is pressed
	e.Restart()
	// Then Mira restarts at once, and once only: the wait is stopped
	if !restarted(a) {
		t.Fatal("no restart at once")
	}
	if n := clk.Waiters(); n != 0 {
		t.Fatalf("the restart by itself still waits (%d)", n)
	}
	clk.Advance(time.Minute)
}
