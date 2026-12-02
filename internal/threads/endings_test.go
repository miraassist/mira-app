package threads

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// EN-01 A turn that ended takes no result of its agents
// (docs/spec/endings.md): the result is offered and refused, so the agent's
// side sends it as a message; a turn that still answers takes it; a second
// wait on the same thread stays when the first stops waiting.
func TestEN01_ATurnThatEndedTakesNoResultOfItsAgents(t *testing.T) {
	// The turn's wait never runs out on this clock: only its end counts.
	m := New(Options{Lang: i18n.DE, Clock: clock.NewFake(time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC))})

	alive := m.await("t1")
	said := make(chan string, 1)
	go func() { said <- m.waitFor(context.Background(), "t1", alive) }()
	if !m.handOver("t1", "Fertig.") || <-said != "Fertig." {
		t.Fatal("a turn that still answers did not take the result")
	}

	ctx, endTurn := context.WithCancel(context.Background())
	ended := m.await("t2")
	gone := make(chan string, 1)
	go func() { gone <- m.waitFor(ctx, "t2", ended) }()
	endTurn()
	if m.handOver("t2", "Fertig.") {
		t.Error("a turn that ended took the result")
	}
	if s := <-gone; s != "" {
		t.Errorf("the ended turn says %q", s)
	}

	first := m.await("t3")
	second := m.await("t3")
	m.unawait("t3", first)
	m.waitMu.Lock()
	kept := m.waiting["t3"] == second
	m.waitMu.Unlock()
	if !kept {
		t.Error("the first wait removed the second's")
	}
}

// EN-04 A thread's work cancelled with its thread is no failure.
func TestEN04_AThreadsWorkCancelledWithItsThreadIsNoFailure(t *testing.T) {
	lines := logcap.Default(t)
	sofort := skills.Skill{Name: "sofort", Description: "sofort", Body: "Frag nach.",
		Target: &skills.Target{Finish: skills.Finish{Name: "fin"}}}
	m := New(Options{Lang: i18n.DE, Targets: []skills.Skill{sofort},
		Run: func(context.Context, string, string, func(context.Context) error) error { return ErrWorkCancelled }})
	res := m.runWork(context.Background(), nil, store.Thread{ID: "th1", Target: "sofort"})
	if !res.cancelled || res.Cancel != "" {
		t.Errorf("result %+v", res)
	}
	if lines.Line("thread work failed") != "" || lines.Line("thread work cancelled with its thread", "thread=th1") == "" {
		t.Errorf("log:\n%s", lines.String())
	}
}

// EN-09: the thread ends before its work began, so the runtime does not
// hold the job's cancel yet. The work reads the end when it begins and does
// not run; the order is forced: the job begins only after the cancel.
func TestEN09_AWorkWhoseThreadEndedBeforeItBeganDoesNotRun(t *testing.T) {
	lines := logcap.Default(t)
	e := setup(t)
	entered, begin := make(chan struct{}), make(chan struct{})
	var mu sync.Mutex
	var cancels int
	e.m.opts.Run = func(ctx context.Context, _, _ string, work func(context.Context) error) error {
		close(entered)
		<-begin // the job is not registered yet: a cancel now finds nothing
		return work(ctx)
	}
	e.m.opts.Cancel = func(string) bool {
		mu.Lock()
		cancels++
		mu.Unlock()
		return false // no job under that id yet
	}
	ctx := context.Background()
	inv, _ := e.turn(t, "voice:a")
	e.m.Start(ctx, inv, "aufgabe", "Licht melden")
	e.clk.Drive(func() { e.m.Fill(ctx, inv, map[string]string{"watch": "licht im flur", "measure": "nachts"}) })
	<-entered
	if _, err := e.m.Cancel(ctx, inv); err != nil {
		t.Fatal(err)
	}
	notStarted := lines.Await("thread work not started: its thread ended before")
	cancelled := lines.Await("thread work cancelled with its thread")
	close(begin)
	<-notStarted
	<-cancelled
	e.fin.mu.Lock()
	defer e.fin.mu.Unlock()
	if len(e.fin.works) != 0 {
		t.Fatalf("the work ran %d times after its thread ended", len(e.fin.works))
	}
	mu.Lock()
	defer mu.Unlock()
	if cancels != 1 {
		t.Fatalf("%d cancels", cancels)
	}
	if lines.Line("thread work failed") != "" {
		t.Fatalf("log:\n%s", lines.String())
	}
}
