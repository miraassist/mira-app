// Package question is a question an automation asks through Mira
// (mira.ask, docs/spec/automation-question.md): a thread of the skill frage
// started by code with a message of kind question that waits; the answer
// comes with frage_beantworten, and at the thread's end Home Assistant gets
// the event mira_answer.
package question

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/places"
	"github.com/miraassist/mira-app/internal/retry"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// Skill is the skill whose target is a question's thread.
const Skill = "frage"

// ToolAnswer gives the answer to the question of the turn's thread.
const ToolAnswer = "frage_beantworten"

// EventAnswer is the event Home Assistant gets when a question ends.
const EventAnswer = "mira_answer"

// AnswerNone is the answer when nobody answered, the question expired or
// was dismissed, or what was said fits no allowed answer (decision 3).
const AnswerNone = "none"

// The bounds of decision 13.
const (
	maxQuestion = 500
	maxAnswers  = 10
	maxAnswer   = 60
)

// The thread's fields.
const (
	fieldQuestion = "question"
	fieldAnswers  = "answers"
	fieldAnswer   = "answer"
	fieldText     = "text"
	fieldPerson   = "person"
	fieldArea     = "area"
	// fieldWithdrawn marks a thread ended because its message could not be
	// put: nobody was asked, so no event goes out.
	fieldWithdrawn = "withdrawn"
)

// Threads is what a question needs of the threads' manager.
type Threads interface {
	HasTarget(name string) bool
	StartAt(ctx context.Context, b threads.Begin) (store.Thread, error)
	TurnThreadOf(ctx context.Context, inv tools.Invocation, target string) (store.Thread, bool)
	SetFields(ctx context.Context, threadID string, fields map[string]string) error
	Finish(ctx context.Context, threadID string)
	CancelThread(ctx context.Context, id string) error
}

// Options is what the questions need of the service.
type Options struct {
	Lang    i18n.Lang
	Clock   clock.Clock
	Logger  *slog.Logger
	Store   *store.Store
	Threads Threads
	Places  func() places.Places
	Persons func() map[string]config.Person
	// Fire fires an event in Home Assistant.
	Fire func(ctx context.Context, eventType string, data map[string]any) error
	// Background runs the event's sending on the service's life, not the
	// turn's; nil runs it at once (tests).
	Background func(fn func(ctx context.Context))
	// Policy bounds the event's retries (docs/spec/retry.md); zero is
	// FirePolicy.
	Policy retry.Policy
}

// FirePolicy is the retry of the event (docs/spec/retry.md, its row): a
// lost connection or a timeout up to 3 attempts, 1 s then 2 s apart.
var FirePolicy = retry.Policy{Attempts: 3, First: time.Second, Growth: retry.Exponential}

// Questions are mira.ask's service side.
type Questions struct {
	opts Options
	log  *slog.Logger
}

func New(opts Options) *Questions {
	opts.Clock = clock.Or(opts.Clock)
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.Policy == (retry.Policy{}) {
		opts.Policy = FirePolicy
	}
	opts.Policy.Clock = opts.Clock
	if opts.Places == nil {
		opts.Places = func() places.Places { return places.Places{} }
	}
	if opts.Persons == nil {
		opts.Persons = func() map[string]config.Person { return nil }
	}
	return &Questions{opts: opts, log: opts.Logger.With("component", "question")}
}

// Request is POST /v1/questions (decision 11 and Step 1).
type Request struct {
	Question string   `json:"question"`
	Answers  []string `json:"answers,omitempty"`
	// ExpiresIn is how long the question waits, in seconds; required.
	ExpiresIn int    `json:"expires_in"`
	Receiver  string `json:"receiver,omitempty"`
	Area      string `json:"area,omitempty"`
	Floor     string `json:"floor,omitempty"`
	Label     string `json:"label,omitempty"`
}

// Asked is POST /v1/questions's answer.
type Asked struct {
	QuestionID string `json:"question_id"`
}

// BadRequest is a request that names something wrong: the caller's error.
type BadRequest struct{ Reason string }

func (b BadRequest) Error() string { return b.Reason }

// ErrOff: the skill frage is switched off, so no question can be asked.
var ErrOff = errors.New("the skill frage is switched off; questions cannot be asked")

// Ask starts the question's thread and puts its message (Step 1, 2). The
// question's id is the thread's.
func (q *Questions) Ask(ctx context.Context, r Request, source string) (Asked, error) {
	r.Question = strings.TrimSpace(r.Question)
	answers, err := q.check(r)
	if err != nil {
		q.log.Info("a question was refused", "question", excerpt.Of(r.Question), "error", err)
		return Asked{}, err
	}
	to, err := q.opts.Places().Choose(places.Named{Receiver: r.Receiver, Area: r.Area, Floor: r.Floor, Label: r.Label})
	if err != nil {
		q.log.Info("a question was refused: its receiver", "question", excerpt.Of(r.Question), "error", err)
		return Asked{}, BadRequest{err.Error()}
	}
	b := threads.Begin{Target: Skill, Request: r.Question, Source: source,
		Deadline: q.opts.Clock.Now().Add(time.Duration(r.ExpiresIn) * time.Second),
		Plan:     q.plan(r.Question, answers),
		Fields:   map[string]string{fieldQuestion: r.Question, fieldAnswers: strings.Join(answers, "\n")}}
	switch to.Kind() {
	case store.ToPerson:
		if _, ok := q.opts.Persons()[to.Person()]; !ok {
			err := BadRequest{fmt.Sprintf("receiver %s: no such person", to)}
			q.log.Info("a question was refused: its receiver", "question", excerpt.Of(r.Question), "error", err)
			return Asked{}, err
		}
		b.Person = to.Person()
	case store.ToArea:
		// A room's question belongs to the room (decision 12).
		b.Place, b.Area = "area:"+to.ID(), to.ID()
	}
	if !q.opts.Threads.HasTarget(Skill) {
		q.log.Warn("a question was refused: the skill frage is off", "question", excerpt.Of(r.Question))
		return Asked{}, ErrOff
	}
	th, err := q.opts.Threads.StartAt(ctx, b)
	if err != nil {
		return Asked{}, fmt.Errorf("the question's thread %q: %w", excerpt.Of(r.Question), err)
	}
	m := store.Message{ID: ulid.Make().String(), Kind: store.KindQuestion, Source: store.SourceExternal,
		DedupeKey: "question:" + th.ID, Importance: 2, Receiver: to, Spoken: r.Question, ThreadID: th.ID,
		ExpiresAt: b.Deadline}
	if _, _, err := q.opts.Store.PutMessage(ctx, m); err != nil {
		// A thread without its message would wait for nobody: it ends at
		// once, without an event (Errors).
		q.log.Error("could not put the question's message; its thread ends", "thread", th.ID,
			"question", excerpt.Of(r.Question), "error", err)
		if ferr := q.opts.Threads.SetFields(ctx, th.ID, map[string]string{fieldWithdrawn: "1"}); ferr != nil {
			q.log.Warn("could not mark the question withdrawn", "thread", th.ID, "error", ferr)
		}
		if cerr := q.opts.Threads.CancelThread(ctx, th.ID); cerr != nil {
			q.log.Warn("could not end the question's thread", "thread", th.ID, "error", cerr)
		}
		return Asked{}, fmt.Errorf("the question's message %q: %w", excerpt.Of(r.Question), err)
	}
	q.log.Info("question asked", "thread", th.ID, "receiver", to, "answers", len(answers), "expires", b.Deadline)
	return Asked{QuestionID: th.ID}, nil
}

// check is decision 13 and the required fields; it returns the answers
// trimmed.
func (q *Questions) check(r Request) ([]string, error) {
	switch {
	case r.Question == "":
		return nil, BadRequest{"question is required"}
	case utf8.RuneCountInString(r.Question) > maxQuestion:
		return nil, BadRequest{fmt.Sprintf("question is longer than %d characters: %q", maxQuestion, excerpt.Of(r.Question))}
	case r.ExpiresIn <= 0:
		return nil, BadRequest{fmt.Sprintf("expires_in is required, in seconds above 0 (got %d)", r.ExpiresIn)}
	case len(r.Answers) > maxAnswers:
		return nil, BadRequest{fmt.Sprintf("at most %d answers (got %d)", maxAnswers, len(r.Answers))}
	}
	var out []string
	for _, a := range r.Answers {
		a = strings.TrimSpace(a)
		switch {
		case a == "":
			return nil, BadRequest{"an answer is empty"}
		case utf8.RuneCountInString(a) > maxAnswer:
			return nil, BadRequest{fmt.Sprintf("answer %q is longer than %d characters", excerpt.Of(a), maxAnswer)}
		case strings.EqualFold(a, AnswerNone):
			return nil, BadRequest{"answer none is Mira's own: it means no answer"}
		case slices.ContainsFunc(out, func(b string) bool { return strings.EqualFold(a, b) }):
			return nil, BadRequest{fmt.Sprintf("answer %q is given twice", a)}
		}
		out = append(out, a)
	}
	return out, nil
}

// plan is the thread's plan: the question and what may be answered, for the
// model (What the model is told).
func (q *Questions) plan(question string, answers []string) string {
	t := textsFor(q.opts.Lang)
	allowed := t.free
	if len(answers) > 0 {
		allowed = strings.Join(answers, ", ")
	}
	return fmt.Sprintf(t.plan, question, allowed)
}

// Tools are frage_beantworten, of the skill frage.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (q *Questions) Tools() []tools.InternalTool {
	desc := func(l i18n.Lang) string { return textsFor(l).toolDesc }
	schema := func(l i18n.Lang) string {
		t := textsFor(l)
		return fmt.Sprintf(`{"type":"object","properties":{"answer":{"type":"string","description":%q},"text":{"type":"string","description":%q}},"required":["answer","text"]}`,
			t.pAnswer, t.pText)
	}
	l := q.opts.Lang
	return []tools.InternalTool{{
		Name: ToolAnswer, Description: desc(l), Skill: Skill, Schema: schema(l), DescribeIn: desc, SchemaIn: schema,
		Run: q.answer,
	}}
}

func (q *Questions) lang(ctx context.Context) i18n.Lang {
	if l, ok := i18n.FromContext(ctx); ok {
		return l
	}
	return q.opts.Lang
}

// answer is frage_beantworten (Step 4): the answer into the thread, which
// ends as done; its end sends the event.
func (q *Questions) answer(ctx context.Context, inv tools.Invocation) (string, error) {
	t := textsFor(q.lang(ctx))
	var a struct {
		Answer string `json:"answer"`
		Text   string `json:"text"`
	}
	if err := tools.ParseArgs(inv, &a); err != nil {
		return "", err
	}
	th, ok := q.opts.Threads.TurnThreadOf(ctx, inv, Skill)
	if !ok {
		return "", errors.New(t.noQuestion)
	}
	allowed := strings.Split(th.Fields[fieldAnswers], "\n")
	if th.Fields[fieldAnswers] == "" {
		allowed = nil
	}
	given := strings.TrimSpace(a.Answer)
	answer := ""
	if strings.EqualFold(given, AnswerNone) {
		answer = AnswerNone
	}
	for _, x := range allowed {
		if strings.EqualFold(given, x) {
			answer = x
		}
	}
	if answer == "" {
		q.log.Info("frage_beantworten refused: not an allowed answer", "thread", th.ID, "answer", excerpt.Of(given))
		return "", fmt.Errorf(t.notAllowed, given, strings.Join(append(slices.Clone(allowed), AnswerNone), ", "))
	}
	if err := q.opts.Threads.SetFields(ctx, th.ID, map[string]string{fieldAnswer: answer,
		fieldText: strings.TrimSpace(a.Text), fieldPerson: inv.Person, fieldArea: inv.Area}); err != nil {
		return "", fmt.Errorf("the answer to the question %s: %w", th.ID, err)
	}
	q.opts.Threads.Finish(ctx, th.ID)
	q.log.Info("question answered", "thread", th.ID, "answer", answer, "person", inv.Person, "area", inv.Area)
	return t.passed, nil
}

// Ended sends mira_answer for a question's thread that ended (Step 5):
// done with its answer, else none. It does not wait for Home Assistant.
func (q *Questions) Ended(ctx context.Context, th store.Thread) {
	if th.Target != Skill || th.Fields[fieldWithdrawn] != "" {
		return
	}
	data := map[string]any{"question_id": th.ID, "answer": AnswerNone, "text": "", "person": "", "area": ""}
	if th.State == store.ThreadDone && th.Fields[fieldAnswer] != "" {
		data["answer"], data["text"] = th.Fields[fieldAnswer], th.Fields[fieldText]
		data["person"], data["area"] = th.Fields[fieldPerson], th.Fields[fieldArea]
	}
	send := func(ctx context.Context) { q.fire(ctx, data, th.State) }
	if q.opts.Background == nil {
		send(ctx)
		return
	}
	q.opts.Background(send)
}

// fire is the event with its retries (docs/spec/retry.md, its row).
func (q *Questions) fire(ctx context.Context, data map[string]any, state string) {
	if q.opts.Fire == nil {
		q.log.Warn("could not tell Home Assistant the answer: no connection", "question_id", data["question_id"],
			"answer", data["answer"])
		return
	}
	err := retry.Do(ctx, q.opts.Policy, func(ctx context.Context) error {
		return q.opts.Fire(ctx, EventAnswer, data)
	}, retry.Warn(q.log, "the event "+EventAnswer, q.opts.Policy, "question_id", data["question_id"]))
	if err != nil {
		q.log.Warn("could not tell Home Assistant the answer", "question_id", data["question_id"],
			"answer", data["answer"], "error", err)
		return
	}
	q.log.Info("answer told to Home Assistant", "question_id", data["question_id"], "answer", data["answer"], "how", state)
}
