package question

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/places"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// fakeThreads keeps the questions' threads in memory.
type fakeThreads struct {
	mu      sync.Mutex
	started []threads.Begin
	th      map[string]store.Thread
	// turn is the thread the turn belongs to.
	turn string
}

func (f *fakeThreads) HasTarget(name string) bool { return name == Skill }

func (f *fakeThreads) StartAt(_ context.Context, b threads.Begin) (store.Thread, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.started = append(f.started, b)
	place := b.Place
	if place == "" {
		place = store.PlaceHouse
		if b.Person != "" {
			place = "person:" + b.Person
		}
	}
	th := store.Thread{ID: "q" + string(rune('0'+len(f.started))), Target: b.Target, Place: place, Person: b.Person,
		State: store.ThreadCollecting, Request: b.Request, Fields: map[string]string{}, ExpiresAt: b.Deadline}
	for k, v := range b.Fields {
		th.Fields[k] = v
	}
	f.th[th.ID] = th
	return th, nil
}

func (f *fakeThreads) TurnThreadOf(_ context.Context, _ tools.Invocation, target string) (store.Thread, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	th, ok := f.th[f.turn]
	return th, ok && th.Target == target && store.ThreadOpen(th.State)
}

func (f *fakeThreads) SetFields(_ context.Context, id string, fields map[string]string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	th := f.th[id]
	for k, v := range fields {
		th.Fields[k] = v
	}
	f.th[id] = th
	return nil
}

func (f *fakeThreads) end(id, state string) store.Thread {
	f.mu.Lock()
	defer f.mu.Unlock()
	th := f.th[id]
	th.State = state
	f.th[id] = th
	return th
}

func (f *fakeThreads) Finish(_ context.Context, id string) { f.end(id, store.ThreadDone) }
func (f *fakeThreads) CancelThread(_ context.Context, id string) error {
	f.end(id, store.ThreadCancelled)
	return nil
}

type env struct {
	q     *Questions
	st    *store.Store
	th    *fakeThreads
	clk   *clock.Fake
	log   *bytes.Buffer
	fired []map[string]any
	fail  error
	mu    sync.Mutex
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{th: &fakeThreads{th: map[string]store.Thread{}}, clk: clock.NewFake(time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)),
		log: &bytes.Buffer{}}
	var err error
	e.st, err = store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: e.clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.st.Close() })
	snap := structure.Build(structure.Registry{
		Areas:  []haws.Area{{AreaID: "kueche", Name: "Küche", FloorID: "eg"}, {AreaID: "garten", Name: "Garten"}},
		Floors: []haws.Floor{{FloorID: "eg", Name: "Erdgeschoss"}},
	})
	e.q = New(Options{Lang: i18n.DE, Clock: e.clk, Store: e.st, Threads: e.th,
		Logger:  slog.New(slog.NewTextHandler(e.log, nil)),
		Places:  func() places.Places { return places.New([]string{"kueche"}, snap) },
		Persons: func() map[string]config.Person { return map[string]config.Person{"anna": {}} },
		Fire: func(_ context.Context, eventType string, data map[string]any) error {
			e.mu.Lock()
			defer e.mu.Unlock()
			if eventType != EventAnswer {
				t.Errorf("event %s", eventType)
			}
			if e.fail != nil {
				return e.fail
			}
			e.fired = append(e.fired, data)
			return nil
		}})
	return e
}

func (e *env) ask(t *testing.T, r Request) string {
	t.Helper()
	asked, err := e.q.Ask(context.Background(), r, "mira.ask")
	if err != nil {
		t.Fatal(err)
	}
	return asked.QuestionID
}

func (e *env) answer(t *testing.T, id, args string) (string, error) {
	t.Helper()
	e.th.turn = id
	return e.q.Tools()[0].Run(context.Background(), tools.Invocation{Person: "anna", Area: "kueche", Args: json.RawMessage(args)})
}

func TestQA01_AQuestionStartsAThreadAndAMessageThatWaits(t *testing.T) {
	e := newEnv(t)
	id := e.ask(t, Request{Question: "Soll der Sauger jetzt los?", Answers: []string{"ja", "nein"}, Area: "kueche", ExpiresIn: 3600})
	b := e.th.started[0]
	if b.Target != Skill || b.Place != "area:kueche" || b.Fields[fieldAnswers] != "ja\nnein" ||
		!b.Deadline.Equal(e.clk.Now().Add(time.Hour)) || !strings.Contains(b.Plan, "Erlaubte Antworten: ja, nein") {
		t.Fatalf("thread: %+v", b)
	}
	list, _ := e.st.ListMessages(context.Background(), store.MessageFilter{States: []string{store.MessagePending}})
	if len(list) != 1 || list[0].Kind != store.KindQuestion || list[0].Receiver != "area:kueche" || list[0].ThreadID != id ||
		!list[0].ExpiresAt.Equal(b.Deadline) {
		t.Fatalf("message: %+v", list)
	}
}

func TestQA02_AnAnswerInOtherWordsIsTakenToAnAllowedAnswer(t *testing.T) {
	e := newEnv(t)
	id := e.ask(t, Request{Question: "Soll der Sauger jetzt los?", Answers: []string{"ja", "nein"}, Area: "kueche", ExpiresIn: 3600})
	if _, err := e.answer(t, id, `{"answer":"Nein","text":"Lieber nicht, wir kochen gleich."}`); err != nil {
		t.Fatal(err)
	}
	th := e.th.th[id]
	if th.State != store.ThreadDone || th.Fields[fieldAnswer] != "nein" || th.Fields[fieldText] != "Lieber nicht, wir kochen gleich." {
		t.Fatalf("thread: %+v", th)
	}
}

func TestQA03_TheAnswerComesToHomeAssistantAsAnEvent(t *testing.T) {
	e := newEnv(t)
	id := e.ask(t, Request{Question: "Soll der Sauger jetzt los?", Answers: []string{"ja", "nein"}, Area: "kueche", ExpiresIn: 3600})
	if _, err := e.answer(t, id, `{"answer":"ja","text":"Ja, mach."}`); err != nil {
		t.Fatal(err)
	}
	e.q.Ended(context.Background(), e.th.th[id])
	want := map[string]any{"question_id": id, "answer": "ja", "text": "Ja, mach.", "person": "anna", "area": "kueche"}
	if len(e.fired) != 1 || !equal(e.fired[0], want) {
		t.Fatalf("fired %v, want %v", e.fired, want)
	}
}

func TestQA04_AnAnswerThatFitsNoneComesAsNoneWithTheWords(t *testing.T) {
	e := newEnv(t)
	id := e.ask(t, Request{Question: "Soll der Sauger jetzt los?", Answers: []string{"ja", "nein"}, ExpiresIn: 60})
	if _, err := e.answer(t, id, `{"answer":"none","text":"Erst in einer Stunde."}`); err != nil {
		t.Fatal(err)
	}
	e.q.Ended(context.Background(), e.th.th[id])
	if len(e.fired) != 1 || e.fired[0]["answer"] != AnswerNone || e.fired[0]["text"] != "Erst in einer Stunde." {
		t.Fatalf("fired %v", e.fired)
	}
	// Without answers, what was said comes as text.
	id = e.ask(t, Request{Question: "Was soll ich kochen?", ExpiresIn: 60})
	if _, err := e.answer(t, id, `{"answer":"none","text":"Nudeln."}`); err != nil {
		t.Fatal(err)
	}
	e.q.Ended(context.Background(), e.th.th[id])
	if e.fired[1]["answer"] != AnswerNone || e.fired[1]["text"] != "Nudeln." {
		t.Fatalf("fired %v", e.fired)
	}
}

func TestQA05_NobodyAnswers(t *testing.T) {
	e := newEnv(t)
	id := e.ask(t, Request{Question: "Musik zum Einschlafen?", Answers: []string{"ja", "nein"}, ExpiresIn: 3600})
	e.q.Ended(context.Background(), e.th.end(id, store.ThreadExpired))
	want := map[string]any{"question_id": id, "answer": AnswerNone, "text": "", "person": "", "area": ""}
	if len(e.fired) != 1 || !equal(e.fired[0], want) {
		t.Fatalf("fired %v", e.fired)
	}
}

// The model decides what is an answer (an eval); the code keeps the
// question open until frage_beantworten or its expiry.
func TestQA06_TheQuestionStaysOpenWithoutAnAnswer(t *testing.T) {
	e := newEnv(t)
	id := e.ask(t, Request{Question: "Musik zum Einschlafen?", Answers: []string{"ja", "nein"}, ExpiresIn: 3600})
	e.q.Ended(context.Background(), store.Thread{ID: "other", Target: "wecker", State: store.ThreadDone})
	if len(e.fired) != 0 || !store.ThreadOpen(e.th.th[id].State) {
		t.Fatalf("fired %v, thread %+v", e.fired, e.th.th[id])
	}
}

func TestQA07_AnAnswerOutsideTheAllowedOnesIsRefused(t *testing.T) {
	e := newEnv(t)
	id := e.ask(t, Request{Question: "Soll der Sauger jetzt los?", Answers: []string{"ja", "nein"}, ExpiresIn: 60})
	_, err := e.answer(t, id, `{"answer":"vielleicht","text":"Vielleicht."}`)
	if err == nil || !strings.Contains(err.Error(), "ja, nein, none") {
		t.Fatalf("err %v", err)
	}
	if !store.ThreadOpen(e.th.th[id].State) {
		t.Error("the thread ended")
	}
	e.th.turn = ""
	if _, err := e.q.Tools()[0].Run(context.Background(), tools.Invocation{Args: json.RawMessage(`{"answer":"ja","text":"ja"}`)}); err == nil {
		t.Error("an answer outside a question's thread was taken")
	}
}

func TestQA08_WrongFieldsAreRefused(t *testing.T) {
	e := newEnv(t)
	eleven := make([]string, 11)
	for i := range eleven {
		eleven[i] = string(rune('a' + i))
	}
	for _, c := range []struct {
		r    Request
		want string
	}{
		{Request{Question: "x"}, "expires_in is required"},
		{Request{Question: "x", ExpiresIn: 60, Answers: eleven}, "at most 10 answers"},
		{Request{Question: "x", ExpiresIn: 60, Area: "kueche", Floor: "eg"}, "one place only"},
		{Request{Question: "x", ExpiresIn: 60, Area: "garten"}, "has no satellite"},
		{Request{Question: "x", ExpiresIn: 60, Receiver: "zoe"}, "receiver zoe: no such person"},
		{Request{Question: strings.Repeat("x", 501), ExpiresIn: 60}, "longer than 500"},
		{Request{Question: "x", ExpiresIn: 60, Answers: []string{"ja", "Ja"}}, "given twice"},
		{Request{Question: "x", ExpiresIn: 60, Answers: []string{"none"}}, "answer none is Mira's own"},
	} {
		_, err := e.q.Ask(context.Background(), c.r, "mira.ask")
		var bad BadRequest
		if !errors.As(err, &bad) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v, want %q", c.r, err, c.want)
		}
	}
	list, _ := e.st.ListMessages(context.Background(), store.MessageFilter{})
	if len(e.th.started) != 0 || len(list) != 0 {
		t.Errorf("started %v, messages %v", e.th.started, list)
	}
}

func TestQA09_HomeAssistantCannotBeToldTheAnswer(t *testing.T) {
	e := newEnv(t)
	e.fail = errors.New("not connected to Home Assistant")
	id := e.ask(t, Request{Question: "Musik?", Answers: []string{"ja"}, ExpiresIn: 60})
	th := e.th.end(id, store.ThreadExpired)
	e.clk.Drive(func() { e.q.Ended(context.Background(), th) })
	log := e.log.String()
	if n := strings.Count(log, "level=WARN"); n != 3 {
		t.Errorf("%d warnings, want two retries and the giving up:\n%s", n, log)
	}
	if !strings.Contains(log, "could not tell Home Assistant the answer") || !strings.Contains(log, "question_id="+id) ||
		!strings.Contains(log, "answer=none") || !strings.Contains(log, "after 3 attempts") {
		t.Errorf("no warning:\n%s", log)
	}
}

func equal(a, b map[string]any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
