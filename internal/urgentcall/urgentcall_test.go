package urgentcall

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/phone"
)

var start = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

// dial is one call the fake line got.
type dial struct{ number, words string }

// env is the calls with a fake line: outcome per number ("answered" when
// unset, "not_reached" ends at once, before the response is handled,
// "line_busy"); the test ends an answered call with end.
type env struct {
	clk     *clock.Fake
	c       *Calls
	dialed  chan dial
	done    chan string
	mu      sync.Mutex
	outcome map[string][]string
	acked   map[string]bool
	n       int
}

var numbers = map[string]string{"anna": "+491511", "ben": "+491512", "carl": "+491513"}

func setup(t *testing.T, line bool) *env {
	t.Helper()
	e := &env{clk: clock.NewFake(start), dialed: make(chan dial, 16), done: make(chan string, 4),
		outcome: map[string][]string{}, acked: map[string]bool{}}
	contacts := []phone.Contact{
		{Name: "Anna Fake", Numbers: []phone.Number{{Number: numbers["anna"], Type: "mobile"}}},
		{Name: "Ben Fake", Numbers: []phone.Number{{Number: numbers["ben"], Type: "mobile"}}},
		{Name: "Carl Fake", Numbers: []phone.Number{{Number: numbers["carl"], Type: "mobile"}}},
	}
	e.c = New(Options{
		Clock: e.clk,
		Line:  func(context.Context) (string, bool, error) { return "event.phone_for_assist_calls", line, nil },
		Subscribe: func(_ context.Context, _ string, ended func(End)) (func(), error) {
			return func() {}, nil
		},
		Persons: func() []Person {
			return []Person{{"carl", "Carl"}, {"anna", "Anna"}, {"ben", "Ben"}, {"martin", "Martin"}}
		},
		Contacts: func(context.Context) ([]phone.Contact, error) { return contacts, nil },
		Word: func(_ context.Context, m Message, p Person, _ i18n.Lang) (string, error) {
			return "Für " + p.Name + ": " + m.Text, nil
		},
		Lang: func(context.Context, string) i18n.Lang { return i18n.DE },
		Call: func(_ context.Context, number, words string) (Dialed, error) {
			e.mu.Lock()
			out := "answered"
			if list := e.outcome[number]; len(list) > 0 {
				out, e.outcome[number] = list[0], list[1:]
			}
			e.n++
			id := fmt.Sprintf("call%d", e.n)
			e.mu.Unlock()
			e.dialed <- dial{number, words}
			switch out {
			case "line_busy":
				return Dialed{Result: "line_busy"}, nil
			case "not_reached":
				// The end before the response is handled (decision 39 of
				// the line: the event comes after the response at Home
				// Assistant, but may be handled first here).
				e.c.end(End{CallID: id, Direction: "out", Reason: "not_reached"})
			}
			return Dialed{Result: "dialing", CallID: id, ConversationID: "conv-" + id}, nil
		},
		Open: func(_ context.Context, id string) (bool, error) {
			e.mu.Lock()
			defer e.mu.Unlock()
			return !e.acked[id], nil
		},
		Pending: func(context.Context) ([]Message, error) { return nil, nil },
	})
	e.c.done = func(id string) { e.done <- id }
	ready := make(chan struct{})
	e.c.ready = func() { close(ready) }
	ctx, cancel := context.WithCancel(context.Background())
	ran := make(chan struct{})
	t.Cleanup(func() { cancel(); <-ran })
	go func() { e.c.Run(ctx); close(ran) }()
	<-ready
	return e
}

func (e *env) ack(id string) {
	e.mu.Lock()
	e.acked[id] = true
	e.mu.Unlock()
}

func (e *env) next(t *testing.T) dial {
	t.Helper()
	return <-e.dialed
}

// urgent delivers a message now and lets its 5 minutes pass.
func (e *env) urgent(t *testing.T, m Message) {
	t.Helper()
	m.Delivered = e.clk.Now()
	e.c.Urgent(context.Background(), m)
	<-e.clk.AwaitWaiters(1)
	e.clk.Advance(Wait)
}

var leak = Message{ID: "m1", Text: "Im Keller ist Wasser ausgetreten."}

func TestUC01_NobodyAcknowledgedAnUrgentMessageMiraCallsAfter5Minutes(t *testing.T) {
	e := setup(t, true)
	e.urgent(t, leak)
	d := e.next(t)
	if d.number != numbers["anna"] || d.words != "Für Anna: Im Keller ist Wasser ausgetreten." {
		t.Errorf("dialed %+v", d)
	}
}

func TestUC02_AnAcknowledgedMessageIsNotCalled(t *testing.T) {
	e := setup(t, true)
	e.ack(leak.ID)
	e.urgent(t, leak)
	if id := <-e.done; id != leak.ID || len(e.dialed) != 0 {
		t.Errorf("done %s, dialed %d", id, len(e.dialed))
	}
}

func TestUC03_TheReceiverFirstThenTheOthersByName(t *testing.T) {
	e := setup(t, true)
	for _, k := range []string{"anna", "ben", "carl"} {
		e.outcome[numbers[k]] = []string{"not_reached"}
	}
	m := leak
	m.Receiver = "ben"
	e.urgent(t, m)
	var got []string
	for range 3 {
		got = append(got, e.next(t).number)
	}
	<-e.done
	if strings.Join(got, ",") != numbers["ben"]+","+numbers["anna"]+","+numbers["carl"] {
		t.Errorf("order %v", got)
	}
}

func TestUC04_AnsweredButNotTakenCareOfTheNextPersonAfterTheCallsEnd(t *testing.T) {
	e := setup(t, true)
	e.urgent(t, leak)
	if d := e.next(t); d.number != numbers["anna"] {
		t.Fatalf("first %+v", d)
	}
	// Anna answered and hung up without taking care of it.
	e.c.end(End{CallID: "call1", Reason: "hung_up", Seconds: 20})
	if d := e.next(t); d.number != numbers["ben"] {
		t.Fatalf("second %+v", d)
	}
	// Ben takes care of it in the call, then hangs up: nobody else is called.
	e.ack(leak.ID)
	e.c.end(End{CallID: "call2", Reason: "hung_up", Seconds: 40})
	<-e.done
	if len(e.dialed) != 0 {
		t.Errorf("called on: %+v", <-e.dialed)
	}
}

// Without its end the next is called after the safety net (decision 7).
func TestUC04_WithoutTheEndTheSafetyNet(t *testing.T) {
	e := setup(t, true)
	e.urgent(t, leak)
	e.next(t)
	<-e.clk.AwaitWaiters(1)
	e.clk.Advance(endNet)
	if d := e.next(t); d.number != numbers["ben"] {
		t.Errorf("after the safety net %+v", d)
	}
}

func TestUC05_TheLineBusyTheSamePersonAgain(t *testing.T) {
	e := setup(t, true)
	e.outcome[numbers["anna"]] = []string{"line_busy", "line_busy", "line_busy"}
	e.urgent(t, leak)
	for try := 1; try <= 3; try++ {
		if d := e.next(t); d.number != numbers["anna"] {
			t.Fatalf("try %d: %+v", try, d)
		}
		// The call on the line ends (someone else's).
		<-e.clk.AwaitWaiters(1)
		e.c.end(End{CallID: fmt.Sprintf("other%d", try), Direction: "in", Reason: "hung_up"})
	}
	if d := e.next(t); d.number != numbers["ben"] {
		t.Errorf("after three busy lines %+v", d)
	}
}

func TestUC07_ATurnFromTheLineKnowsTheCall(t *testing.T) {
	e := setup(t, true)
	e.urgent(t, leak)
	e.next(t)
	<-e.clk.AwaitWaiters(1) // the call waits for its end, its note set
	note := e.c.Note("conv-call1")
	for _, want := range []string{"Anna", "Im Keller ist Wasser ausgetreten.", "m1", "message_ack"} {
		if !strings.Contains(note, want) {
			t.Errorf("note has no %q: %s", want, note)
		}
	}
	if e.c.Note("conv-other") != "" || e.c.Note("") != "" {
		t.Error("another conversation got the note")
	}
	e.ack(leak.ID)
	e.c.end(End{CallID: "call1", Reason: "hung_up"})
	<-e.done
	if e.c.Note("conv-call1") != "" {
		t.Error("the note stays after the call's end")
	}
}

func TestUC08_WithoutTheLineNothingIsCalled(t *testing.T) {
	e := setup(t, false)
	e.c.Urgent(context.Background(), Message{ID: "m1", Delivered: e.clk.Now()})
	e.clk.Advance(Wait)
	if len(e.dialed) != 0 || len(e.c.Problems()) != 0 {
		t.Errorf("dialed %d, problems %v", len(e.dialed), e.c.Problems())
	}
	if _, line, _ := e.c.Numbers(context.Background()); line {
		t.Error("numbers without the line")
	}
}

// A person without a contact is a problem for the repair (UC-06 in the
// service: the phone book's matching is phone.ForPerson's test).
func TestUC06_APersonWithoutAContactIsAProblem(t *testing.T) {
	e := setup(t, true)
	p := e.c.Problems()
	if len(p) != 1 || p[0].Person.Key != "martin" || p[0].Number.Problem != phone.NoContact {
		t.Errorf("problems %+v", p)
	}
}

// The phone book that cannot be read is read again a minute later.
func TestThePhoneBookIsReadAgain(t *testing.T) {
	e := setup(t, true)
	fails := 1
	read := e.c.o.Contacts
	e.c.o.Contacts = func(ctx context.Context) ([]phone.Contact, error) {
		if fails > 0 {
			fails--
			return nil, errors.New("Mira FRITZ!Box not reachable")
		}
		return read(ctx)
	}
	e.urgent(t, leak)
	<-e.clk.AwaitWaiters(1)
	e.clk.Advance(time.Minute)
	if d := e.next(t); d.number != numbers["anna"] {
		t.Errorf("dialed %+v", d)
	}
}
