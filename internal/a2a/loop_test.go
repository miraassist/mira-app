package a2a

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	sdk "github.com/a2aproject/a2a-go/v2/a2a"

	"github.com/miraassist/mira-app/internal/a2a/transport"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// fakeWire stands for a call's transport: it records what the loop asks
// and signals it.
type fakeWire struct {
	mu     sync.Mutex
	sent   []string
	closed bool
	asked  chan string
}

func newFakeWire() *fakeWire { return &fakeWire{asked: make(chan string, 16)} }

func (w *fakeWire) Send(m *sdk.Message) {
	w.mu.Lock()
	w.sent = append(w.sent, m.ID)
	w.mu.Unlock()
	w.asked <- "send " + m.ID
}
func (w *fakeWire) Follow(task string, attempt int) { w.asked <- "follow " + task }
func (w *fakeWire) Get(task string)                 { w.asked <- "get " + task }
func (w *fakeWire) Cancel(task string)              { w.asked <- "cancel " + task }
func (w *fakeWire) Close() {
	w.mu.Lock()
	w.closed = true
	w.mu.Unlock()
}

// loopHost is a host with a store, the questions asked and the runs
// delivered; its log is captured.
func loopHost(t *testing.T) (*Host, *[]string, chan store.AgentRun, *logcap.Lines) {
	t.Helper()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	log, lines := logcap.Logger()
	var mu sync.Mutex
	questions := &[]string{}
	got := make(chan store.AgentRun, 4)
	h := New(Options{Skills: load(t, skillFile(t, "          a2a_skill: ask\n", ""), "http://127.0.0.1:1"), Runs: st,
		Ask: func(_ context.Context, q Question) error {
			mu.Lock()
			defer mu.Unlock()
			*questions = append(*questions, q.Text)
			return nil
		},
		Deliver: func(_ context.Context, rec store.AgentRun) { got <- rec }, Logger: log})
	t.Cleanup(h.Close)
	return h, questions, got, lines
}

// openCall starts a call with a fake transport and its row.
func openCall(t *testing.T, h *Host, id string) (*call, *fakeWire) {
	t.Helper()
	rec := store.AgentRun{CallID: id, Agent: "recherche", Status: statusRunning}
	if err := h.runs.PutAgentRun(context.Background(), rec); err != nil {
		t.Fatal(err)
	}
	c := h.newCall(rec, h.agents[0], "Hermes", state{Agent: "recherche", Sent: 1})
	w := newFakeWire()
	c.tr = w
	h.start(c)
	return c, w
}

// settle returns once the loop handled everything put before it.
func settle(c *call) {
	done := make(chan struct{})
	c.in.put(runIn{func() { close(done) }})
	<-done
}

func question(text string) *sdk.Task {
	return &sdk.Task{ID: "t1", ContextID: "x1", Status: sdk.TaskStatus{State: sdk.TaskStateInputRequired,
		Message: sdk.NewMessage(sdk.MessageRoleAgent, sdk.NewTextPart(text))}}
}

// The send's answer and the pushes come side by side: a state behind the
// one taken since Mira's last message is stale and left
// (docs/spec/remote-agents.md, decision 37a). Seen on GitHub's runner: the
// send's answer already asked, a push "submitted" came after it.
func TestAStaleStateIsLeft(t *testing.T) {
	h, questions, _, _ := loopHost(t)
	c, _ := openCall(t, h, "c1")
	c.in.put(transport.Received{Event: question("Wie groß ist das Haus?")}) // the send's answer, asking already
	c.in.put(transport.Received{Event: &sdk.TaskStatusUpdateEvent{TaskID: "t1", ContextID: "x1", Status: sdk.TaskStatus{State: sdk.TaskStateSubmitted}}})
	c.in.put(transport.Received{Event: &sdk.TaskStatusUpdateEvent{TaskID: "t1", ContextID: "x1", Status: sdk.TaskStatus{State: sdk.TaskStateWorking}}})
	settle(c)
	if label, q, ok := h.Asking("c1"); !ok || label != "Hermes" || q != "Wie groß ist das Haus?" || len(*questions) != 1 {
		t.Errorf("asking: %q %q %v, asked %v", label, q, ok, *questions)
	}
	rec, err := h.runs.GetAgentRun(context.Background(), "c1")
	if err != nil || !strings.Contains(string(rec.Remote), `"state":"TASK_STATE_INPUT_REQUIRED"`) {
		t.Errorf("stored %s: %v", rec.Remote, err)
	}
}

// RM-28 An answer counts as passed on by the first sign of the agent
// (docs/spec/remote-agent-calls.md, decisions 11 and 12): the agent reports
// on the task before the send's answer comes; the owner hears it was passed
// on before the thread gets the result, and a send that fails after that is
// only a log line.
func TestRM28_AnAnswerCountsAsPassedOnByTheFirstSignOfTheAgent(t *testing.T) {
	h, _, got, lines := loopHost(t)
	c, w := openCall(t, h, "c1")
	// Given an agent request waits
	c.in.put(transport.Received{Event: question("Wie groß ist die Wohnfläche?")})
	settle(c)
	answered := make(chan error, 1)
	go func() { answered <- h.Answer(context.Background(), "c1", "140 Quadratmeter") }()
	if s := <-w.asked; s != "send c1-2" {
		t.Fatalf("asked %q", s)
	}
	// When the agent reports on the task before the answer to the send comes
	c.in.put(transport.Received{Event: &sdk.TaskStatusUpdateEvent{TaskID: "t1", ContextID: "x1",
		Status: sdk.TaskStatus{State: sdk.TaskStateCompleted, Message: sdk.NewMessage(sdk.MessageRoleAgent, sdk.NewTextPart("Die Wärmepumpe X."))}}})
	// Then the owner hears that the answer was passed on
	if err := <-answered; err != nil {
		t.Fatalf("answer: %v", err)
	}
	if rec := <-got; rec.Status != statusDone || rec.Output != "Die Wärmepumpe X." {
		t.Errorf("delivered %+v", rec)
	}
	// And a send that fails after that is only a log line
	c.in.put(transport.SendFailed{MessageID: "c1-2", Err: errors.New("context canceled"), Reached: true})
	<-lines.Await("failed after the agent reported on it", "message_id=c1-2")
	if lines.Line("the answer did not reach the remote agent") != "" {
		t.Errorf("the answer was said not to reach the agent:\n%s", lines.String())
	}
}

// RM-29 A cancel while the first send is on its way (decision 13 and
// decision 19 of docs/spec/remote-agents.md): the call ends cancelled at
// once; the send's answer brings the task, and Mira cancels it.
func TestRM29_ACancelWhileTheFirstSendIsOnItsWay(t *testing.T) {
	h, _, _, lines := loopHost(t)
	c, w := openCall(t, h, "c2")
	m := sdk.NewMessage(sdk.MessageRoleUser, sdk.NewTextPart("Finde X"))
	m.ID = "c2"
	c.in.put(runIn{func() { c.send(m) }})
	if s := <-w.asked; s != "send c2" {
		t.Fatalf("asked %q", s)
	}
	// When the thread ends
	if !h.Cancel("c2") {
		t.Fatal("no call to cancel")
	}
	settle(c)
	rec, err := h.runs.GetAgentRun(context.Background(), "c2")
	if err != nil || rec.Status != statusCancelled {
		t.Fatalf("row %+v %v", rec, err)
	}
	// And when the send's answer brings the task, Mira cancels that task
	c.in.put(transport.Answered{MessageID: "c2", Event: &sdk.Task{ID: "t9", Status: sdk.TaskStatus{State: sdk.TaskStateSubmitted}}})
	if s := <-w.asked; s != "cancel t9" {
		t.Fatalf("asked %q", s)
	}
	c.in.put(transport.CancelDone{TaskID: "t9"})
	<-lines.Await("remote agent's task cancelled", "task_id=t9")
}

// RM-31 The stop of the service ends the loops, not the calls: the loop
// and the transport end, the row stays running.
func TestRM31_TheStopOfTheServiceEndsTheLoopsNotTheCalls(t *testing.T) {
	h, _, _, _ := loopHost(t)
	c, _ := openCall(t, h, "c3")
	c.in.put(transport.Received{Event: &sdk.Task{ID: "t3", Status: sdk.TaskStatus{State: sdk.TaskStateWorking}}})
	settle(c)
	// When the Mira service stops (Close waits for the loops)
	h.Close()
	if c.read().ended {
		t.Error("the call was ended")
	}
	rec, err := h.runs.GetAgentRun(context.Background(), "c3")
	if err != nil || rec.Status != statusRunning {
		t.Errorf("row %+v %v", rec, err)
	}
}

// ended reports whether the loop returned by the time it would have handled
// everything put before: without waiting, also when it already returned.
func ended(c *call) bool {
	handled := make(chan struct{})
	c.in.put(runIn{func() { close(handled) }})
	select {
	case <-handled:
		return false
	case <-c.done:
		return true
	}
}

// The loop runs until the call ended and every operation of its transport is
// over, whichever comes last (docs/spec/remote-agent-calls.md, decision 13):
// a call cancelled while its send, its stream or its CancelTask is on its
// way keeps its loop until the last of them is reported.
func TestTheLoopEndsWithItsLastOperation(t *testing.T) {
	sendFirst := func(t *testing.T, c *call, w *fakeWire) {
		m := sdk.NewMessage(sdk.MessageRoleUser, sdk.NewTextPart("Finde X"))
		m.ID = c.id
		c.in.put(runIn{func() { c.send(m) }})
		if s := <-w.asked; s != "send "+c.id {
			t.Fatalf("asked %q", s)
		}
	}
	following := func(t *testing.T, c *call, w *fakeWire) {
		c.in.put(transport.Received{Event: &sdk.Task{ID: "t1", Status: sdk.TaskStatus{State: sdk.TaskStateWorking}}})
		c.in.put(runIn{c.follow})
		if s := <-w.asked; s != "follow t1" {
			t.Fatalf("asked %q", s)
		}
	}
	for _, tc := range []struct {
		name   string
		open   func(t *testing.T, c *call, w *fakeWire)
		cancel string // what the cancel asks of the transport, "" for nothing
		last   []any  // the reports after the cancel, the loop ends with the last
	}{
		{"the send answered", sendFirst, "", []any{transport.Answered{MessageID: "c1"}}},
		{"the send failed", sendFirst, "", []any{transport.SendFailed{MessageID: "c1", Err: errors.New("connection refused")}}},
		{"the stream ends, then the cancel", following, "cancel t1",
			[]any{transport.StreamEnded{Events: 1}, transport.CancelDone{TaskID: "t1"}}},
		{"the cancel ends, then the stream", following, "cancel t1",
			[]any{transport.CancelDone{TaskID: "t1"}, transport.StreamEnded{Events: 1}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, _, _, _ := loopHost(t)
			c, w := openCall(t, h, "c1")
			tc.open(t, c, w)
			if !h.Cancel("c1") {
				t.Fatal("no call to cancel")
			}
			if tc.cancel != "" {
				if s := <-w.asked; s != tc.cancel {
					t.Fatalf("asked %q", s)
				}
			}
			for _, r := range tc.last {
				if ended(c) {
					t.Fatalf("the loop ended before %T", r)
				}
				c.in.put(r)
			}
			<-c.done
		})
	}
}

// An answer counts as passed on by the answer to its own send only
// (decision 11): the answer to an earlier send that comes late changes
// nothing, and the answer's send that fails after it is told to the owner.
func TestAnAnswerIsNotPassedOnByTheAnswerToAnotherSend(t *testing.T) {
	h, _, _, _ := loopHost(t)
	c, w := openCall(t, h, "c1")
	m := sdk.NewMessage(sdk.MessageRoleUser, sdk.NewTextPart("Finde X"))
	m.ID = "c1"
	c.in.put(runIn{func() { c.send(m) }})
	if s := <-w.asked; s != "send c1" {
		t.Fatalf("asked %q", s)
	}
	c.in.put(transport.Received{Event: question("Wie groß ist die Wohnfläche?")})
	settle(c)
	answered := make(chan error, 1)
	go func() { answered <- h.Answer(context.Background(), "c1", "140 Quadratmeter") }()
	if s := <-w.asked; s != "send c1-2" {
		t.Fatalf("asked %q", s)
	}
	// When the answer to the first send comes after the answer went out
	c.in.put(transport.Answered{MessageID: "c1"})
	settle(c)
	select {
	case err := <-answered:
		t.Fatalf("the answer counted as passed on by another send's answer: %v", err)
	default:
	}
	// Then the answer's own send failing is told to the owner
	c.in.put(transport.SendFailed{MessageID: "c1-2", Err: errors.New("connection refused")})
	if err := <-answered; err == nil || !strings.Contains(err.Error(), "connection refused") {
		t.Errorf("answer: %v", err)
	}
}

// Mira subscribes to a task again when its stream ends early, up to three
// times without anything coming through; then the call fails (decision 35).
// A stream that brought something starts the count anew.
func TestFollowingGivesUpAfterThreeEmptyStreams(t *testing.T) {
	h, _, got, _ := loopHost(t)
	c, w := openCall(t, h, "c1")
	c.in.put(transport.Received{Event: &sdk.Task{ID: "t1", Status: sdk.TaskStatus{State: sdk.TaskStateWorking}}})
	// followed: the loop asked to follow the task again, by the time it
	// handled everything put before (it asks while it handles a report).
	followed := func() bool {
		t.Helper()
		settle(c)
		select {
		case s := <-w.asked:
			if s != "follow t1" {
				t.Fatalf("asked %q", s)
			}
			return true
		default:
			return false
		}
	}
	c.in.put(runIn{c.follow})
	for i, events := range []int{0, 0, 4, 0, 0} { // after 4 events the count starts anew
		if !followed() {
			t.Fatalf("not followed again before stream %d", i+1)
		}
		c.in.put(transport.StreamEnded{Events: events})
	}
	if !followed() {
		t.Fatal("not followed again after a stream with events")
	}
	// When the third stream without anything ends, Then the call failed:
	// seen in the loop, which returns once the call ended
	result := make(chan string, 1)
	c.in.put(runIn{func() {
		c.step(transport.StreamEnded{})
		select {
		case s := <-w.asked:
			result <- "asked " + s + " a fourth time"
		default:
			if !c.ended {
				result <- "the call did not end"
				return
			}
			result <- ""
		}
	}})
	if r := <-result; r != "" {
		t.Fatal(r)
	}
	rec := <-got
	if rec.Status != statusFailed || !strings.Contains(rec.Error, "could not be followed") {
		t.Errorf("delivered %+v", rec)
	}
}
