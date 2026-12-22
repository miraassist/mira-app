// Package urgentcall phones the household's persons for an urgent message
// nobody acknowledged (docs/spec/urgent-calls.md), through Mira FRITZ!Box's
// line (mira_fritz.call): after 5 minutes, one person after the other, until
// one says in the call that they take care of it. Before the calls, and also
// without the line, it fires the event for automations (decision 12).
package urgentcall

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/phone"
	"github.com/miraassist/mira-app/internal/retry"
)

const (
	// Wait is how long an urgent message may stay unacknowledged before
	// Mira calls (decision 1).
	Wait = 5 * time.Minute
	// endNet is the safety net when a call's end never comes (decision 7).
	endNet = 15 * time.Minute
	// busyNet bounds the wait for the line to be free, busyTries how often
	// the same person is tried on a busy line (decision 8).
	busyNet   = 5 * time.Minute
	busyTries = 3
	// keepEnds is how long an end is kept for a call whose response is not
	// yet handled (the event may come first).
	keepEnds = 10 * time.Minute
	// contactTries bounds the reads of the phone book, a minute apart.
	contactTries = 3
)

// EventUnacknowledged is the event fired on Home Assistant's bus when an
// urgent message is still open after Wait (decisions 12 and 13).
const EventUnacknowledged = "mira_urgent_unacknowledged"

// firePolicy bounds firing the event: 3 attempts, 1 and 2 s apart; a
// refusal of Home Assistant ends at once (decision 16).
var firePolicy = retry.Policy{Attempts: 3, First: time.Second, Growth: retry.Exponential}

// Event is the event's data (decision 13).
type Event struct {
	MessageID string
	Text      string
	// Receiver is the person's key, "" for the house.
	Receiver string
	Language i18n.Lang
}

// Message is an urgent message as the calls need it.
type Message struct {
	ID       string
	Receiver string // a person's key, "" for the house
	Text     string
	// Delivered is when it was delivered; Mira calls Wait after it.
	Delivered time.Time
}

// Person is one of the household's persons.
type Person struct{ Key, Name string }

// Dialed is mira_fritz.call's response.
type Dialed struct {
	Result         string `json:"result"`
	CallID         string `json:"call_id"`
	ConversationID string `json:"conversation_id"`
}

// End is a call's end, the line's event call_ended.
type End struct {
	CallID    string
	Direction string
	Reason    string
	Seconds   int
}

// Options are what the calls use.
type Options struct {
	Clock clock.Clock
	Log   *slog.Logger
	// Line is the line's event entity of its calls; ok false without a line
	// of Mira FRITZ!Box 0.6.0 or newer (decision 5).
	Line func(ctx context.Context) (entity string, ok bool, err error)
	// Subscribe passes every end of a call of the line's entity; ended must
	// not block.
	Subscribe func(ctx context.Context, entity string, ended func(End)) (stop func(), err error)
	Persons   func() []Person
	Contacts  func(ctx context.Context) ([]phone.Contact, error)
	// Word makes what is said when the callee answers (decision 6).
	Word func(ctx context.Context, m Message, p Person, lang i18n.Lang) (string, error)
	Lang func(ctx context.Context, person string) i18n.Lang
	Call func(ctx context.Context, number, words string) (Dialed, error)
	// Fire fires the event on Home Assistant's bus (decision 12).
	Fire func(ctx context.Context, e Event) error
	// Open says whether the message is still open: not acknowledged, not
	// expired, still there.
	Open func(ctx context.Context, id string) (bool, error)
	// Pending are the urgent messages delivered and open, for the start
	// (decision 11).
	Pending func(ctx context.Context) ([]Message, error)
}

// Calls are the calls for urgent messages.
type Calls struct {
	o   Options
	log *slog.Logger

	mu sync.Mutex
	// running are the messages being called for.
	running map[string]bool
	// waits get the end of a call by its id; busy waiters get the next end
	// of any call.
	waits map[string]chan End
	busy  []chan End
	// ended keeps ends that came before their call's response was handled.
	ended map[string]endAt
	// notes are what a turn of a call's conversation gets (decision 10);
	// messages the message each call's conversation is about, whose called
	// person may quit it there (docs/spec/messages.md, Sender and receiver,
	// step 4).
	notes    map[string]string
	messages map[string]string
	// problems are the persons without a number, as last looked at.
	problems []PersonProblem
	line     bool
	// done is told when a message's calls are over, ready when Run has set
	// up; for tests.
	done  func(id string)
	ready func()
}

type endAt struct {
	End
	at time.Time
}

// PersonProblem is a person Mira cannot call, and why.
type PersonProblem struct {
	Person Person
	Number phone.PersonNumber
}

// New makes the calls; Run starts them.
func New(o Options) *Calls {
	return &Calls{o: o, log: cmp.Or(o.Log, slog.Default()).With("component", "urgent-call"), running: map[string]bool{},
		waits: map[string]chan End{}, ended: map[string]endAt{}, notes: map[string]string{}, messages: map[string]string{}}
}

// Run finds the line, follows its calls' ends, looks at the persons' numbers
// and takes up the urgent messages open at the start, until ctx ends.
// Without the line the messages still get their event (decision 12).
func (c *Calls) Run(ctx context.Context) error {
	entity, ok, err := c.o.Line(ctx)
	if err != nil {
		return fmt.Errorf("find Mira FRITZ!Box's line: %w", err)
	}
	if ok {
		stop, err := c.o.Subscribe(ctx, entity, c.end)
		if err != nil {
			return fmt.Errorf("follow the line's calls (%s): %w", entity, err)
		}
		defer stop()
		c.mu.Lock()
		c.line = true
		c.mu.Unlock()
		c.LookAtNumbers(ctx)
	} else {
		c.log.Info("no line of Mira FRITZ!Box 0.6.0 or newer: urgent messages are not phoned, only their event is fired",
			"event", EventUnacknowledged)
	}
	pending, err := c.o.Pending(ctx)
	if err != nil {
		c.log.Warn("could not read the urgent messages open at the start; they get no event and are not phoned", "error", err)
	}
	for _, m := range pending {
		c.Urgent(ctx, m)
	}
	if c.ready != nil {
		c.ready()
	}
	<-ctx.Done()
	return nil
}

// end takes a call's end from the subscription: it never blocks.
func (c *Calls) end(e End) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := clock.Or(c.o.Clock).Now()
	for id, k := range c.ended {
		if now.Sub(k.at) > keepEnds {
			delete(c.ended, id)
		}
	}
	if ch, ok := c.waits[e.CallID]; ok {
		delete(c.waits, e.CallID)
		ch <- e
	} else if e.CallID != "" {
		c.ended[e.CallID] = endAt{e, now}
	}
	for _, ch := range c.busy {
		select {
		case ch <- e:
		default:
		}
	}
	c.busy = nil
}

// Urgent has an urgent message delivered get its event and be phoned once
// Wait passed, unless someone acknowledges it before. It never blocks; a
// message already being called for is not called twice.
func (c *Calls) Urgent(ctx context.Context, m Message) {
	c.mu.Lock()
	if c.running[m.ID] {
		c.mu.Unlock()
		return
	}
	c.running[m.ID] = true
	c.mu.Unlock()
	go func() {
		defer func() {
			c.mu.Lock()
			delete(c.running, m.ID)
			done := c.done
			c.mu.Unlock()
			if done != nil {
				done(m.ID)
			}
		}()
		c.escalate(ctx, m)
	}()
}

// Note is what a turn of the conversation gets, "" for a conversation of no
// urgent call (decision 10).
func (c *Calls) Note(conversationID string) string {
	if conversationID == "" {
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.notes[conversationID]
}

// Message is the id of the message a call's conversation is about, "" when
// the conversation is no running call's.
func (c *Calls) Message(conversationID string) string {
	if conversationID == "" {
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.messages[conversationID]
}

// Problems are the persons Mira cannot call, as last looked at; none
// without the line.
func (c *Calls) Problems() []PersonProblem {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.problems)
}

// Numbers are every person's number for a call, or why there is none; ok
// false without the line.
func (c *Calls) Numbers(ctx context.Context) (map[string]phone.PersonNumber, bool, error) {
	c.mu.Lock()
	line := c.line
	c.mu.Unlock()
	if !line {
		return nil, false, nil
	}
	contacts, err := c.o.Contacts(ctx)
	if err != nil {
		return nil, true, err
	}
	out := map[string]phone.PersonNumber{}
	for _, p := range c.o.Persons() {
		out[p.Key] = phone.ForPerson(contacts, p.Name)
	}
	return out, true, nil
}

// LookAtNumbers finds the persons without a number for the repair: at the
// start and when the persons change.
func (c *Calls) LookAtNumbers(ctx context.Context) {
	numbers, line, err := c.Numbers(ctx)
	if !line {
		return
	}
	if err != nil {
		c.log.Warn("could not read the phone book to check the persons' numbers for urgent calls", "error", err)
		return
	}
	var problems []PersonProblem
	for _, p := range c.o.Persons() {
		if n := numbers[p.Key]; n.Problem != "" {
			problems = append(problems, PersonProblem{Person: p, Number: n})
		}
	}
	slices.SortFunc(problems, func(a, b PersonProblem) int { return strings.Compare(a.Person.Name, b.Person.Name) })
	c.mu.Lock()
	c.problems = problems
	c.mu.Unlock()
}

// order is whom to call: the receiver first, then the others by name
// (decision 2).
func order(persons []Person, receiver string) []Person {
	out := slices.Clone(persons)
	slices.SortStableFunc(out, func(a, b Person) int {
		switch {
		case a.Key == receiver && b.Key != receiver:
			return -1
		case b.Key == receiver && a.Key != receiver:
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out
}

func (c *Calls) escalate(ctx context.Context, m Message) {
	clk := clock.Or(c.o.Clock)
	if wait := m.Delivered.Add(Wait).Sub(clk.Now()); wait > 0 {
		select {
		case <-clk.After(wait):
		case <-ctx.Done():
			return
		}
	}
	if !c.open(ctx, m) {
		return
	}
	c.fire(ctx, m)
	c.mu.Lock()
	line := c.line
	c.mu.Unlock()
	if !line {
		return
	}
	var contacts []phone.Contact
	var err error
	for try := 1; ; try++ {
		if contacts, err = c.o.Contacts(ctx); err == nil {
			break
		}
		if try == contactTries {
			c.log.Error("could not read the phone book for an urgent call; nobody is phoned", "message", m.ID, "tries", try, "error", err)
			return
		}
		c.log.Warn("could not read the phone book for an urgent call; trying again in a minute", "message", m.ID, "try", try, "error", err)
		select {
		case <-clk.After(time.Minute):
		case <-ctx.Done():
			return
		}
	}
	words := map[i18n.Lang]string{}
	for _, p := range order(c.o.Persons(), m.Receiver) {
		if !c.open(ctx, m) {
			return
		}
		n := phone.ForPerson(contacts, p.Name)
		if n.Problem != "" {
			c.log.Warn("a person has no number for an urgent call; skipped", "message", m.ID, "person", p.Key, "problem", n.Problem)
			continue
		}
		lang := c.o.Lang(ctx, p.Key)
		said, ok := words[lang]
		if !ok {
			if said, err = c.o.Word(ctx, m, p, lang); err != nil || strings.TrimSpace(said) == "" {
				c.log.Warn("could not word an urgent call; its own text is said", "message", m.ID, "error", err)
				said = fallbackWords(lang, m.Text)
			}
			words[lang] = said
		}
		if c.callPerson(ctx, m, p, phone.Dialable(n.Number), said) {
			return
		}
		if ctx.Err() != nil {
			return
		}
	}
	if c.open(ctx, m) {
		c.log.Warn("nobody was reached for the urgent message; it stays open", "message", m.ID)
	}
}

// callPerson calls one person, on a busy line again (decision 8); true when
// the message is done.
func (c *Calls) callPerson(ctx context.Context, m Message, p Person, number, said string) bool {
	clk := clock.Or(c.o.Clock)
	for try := 1; try <= busyTries; try++ {
		busy := make(chan End, 1)
		c.mu.Lock()
		c.busy = append(c.busy, busy)
		c.mu.Unlock()
		d, err := c.o.Call(ctx, number, said)
		if err != nil {
			c.dropBusy(busy)
			c.log.Warn("an urgent call failed; the next person", "message", m.ID, "person", p.Key, "error", err)
			return false
		}
		if d.Result == "line_busy" {
			c.log.Info("the line is busy; the same person once it is free", "message", m.ID, "person", p.Key, "try", try)
			select {
			case <-busy:
			case <-clk.After(busyNet):
				c.dropBusy(busy)
			case <-ctx.Done():
				return false
			}
			if !c.open(ctx, m) {
				return true
			}
			continue
		}
		c.dropBusy(busy)
		if d.Result != "dialing" || d.CallID == "" {
			c.log.Warn("mira_fritz.call answered something unknown; the next person", "message", m.ID, "result", d.Result)
			return false
		}
		c.log.Info("urgent call dialed", "message", m.ID, "person", p.Key, "call_id", d.CallID)
		e, ok := c.await(ctx, d, m.ID, c.note(m, p))
		switch {
		case !ok && ctx.Err() != nil:
			return false
		case !ok:
			c.log.Warn("an urgent call's end did not come; the next person", "message", m.ID, "person", p.Key, "waited", endNet)
		default:
			c.log.Info("urgent call over", "message", m.ID, "person", p.Key, "reason", e.Reason, "seconds", e.Seconds)
		}
		return !c.open(ctx, m)
	}
	return false
}

func (c *Calls) dropBusy(ch chan End) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.busy = slices.DeleteFunc(c.busy, func(x chan End) bool { return x == ch })
}

// await waits for the call's end, the note set for its conversation
// meanwhile; false when it did not come within the safety net.
func (c *Calls) await(ctx context.Context, d Dialed, message, note string) (End, bool) {
	ch := make(chan End, 1)
	c.mu.Lock()
	if e, ok := c.ended[d.CallID]; ok {
		delete(c.ended, d.CallID)
		c.mu.Unlock()
		return e.End, true
	}
	c.waits[d.CallID] = ch
	if d.ConversationID != "" {
		c.notes[d.ConversationID] = note
		c.messages[d.ConversationID] = message
	}
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.waits, d.CallID)
		delete(c.notes, d.ConversationID)
		delete(c.messages, d.ConversationID)
		c.mu.Unlock()
	}()
	select {
	case e := <-ch:
		return e, true
	case <-clock.Or(c.o.Clock).After(endNet):
		return End{}, false
	case <-ctx.Done():
		return End{}, false
	}
}

// fire fires the event for automations; a retryable error is tried again,
// a refusal ends at once, and giving up is an error in the log: the calls go
// on (decision 16).
func (c *Calls) fire(ctx context.Context, m Message) {
	ev := Event{MessageID: m.ID, Text: m.Text, Receiver: m.Receiver, Language: c.o.Lang(ctx, m.Receiver)}
	p := firePolicy
	p.Clock = c.o.Clock
	err := retry.Do(ctx, p, func(ctx context.Context) error { return c.o.Fire(ctx, ev) },
		retry.Warn(c.log, "firing the event of an urgent message", p, "event", EventUnacknowledged, "message", m.ID))
	if err != nil {
		c.log.Error("could not fire the event of an urgent message; automations do not learn of it",
			"event", EventUnacknowledged, "message", m.ID, "error", err)
		return
	}
	c.log.Info("urgent message still open: event fired", "event", EventUnacknowledged, "message", m.ID)
}

// open reads whether the message is still open; a failed read counts as
// open, with a log line, so a call is not left out by a hiccup of the
// database.
func (c *Calls) open(ctx context.Context, m Message) bool {
	ok, err := c.o.Open(ctx, m.ID)
	if err != nil {
		c.log.Warn("could not read an urgent message's state; taken as open", "message", m.ID, "error", err)
		return true
	}
	return ok
}
