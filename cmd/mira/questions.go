package main

import (
	"context"

	"github.com/miraassist/mira-app/internal/question"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// Questions of an automation (docs/spec/automation-question.md): the
// threads' manager is bound late, as for the deadlines.

func (l lateThreads) HasTarget(name string) bool {
	return l.a.threads != nil && l.a.threads.HasTarget(name)
}

func (l lateThreads) StartAt(ctx context.Context, b threads.Begin) (store.Thread, error) {
	if l.a.threads == nil {
		return store.Thread{}, errNoThreads
	}
	return l.a.threads.StartAt(ctx, b)
}

func (l lateThreads) TurnThreadOf(ctx context.Context, inv tools.Invocation, target string) (store.Thread, bool) {
	if l.a.threads == nil {
		return store.Thread{}, false
	}
	return l.a.threads.TurnThreadOf(ctx, inv, target)
}

func (l lateThreads) SetFields(ctx context.Context, threadID string, fields map[string]string) error {
	if l.a.threads == nil {
		return errNoThreads
	}
	return l.a.threads.SetFields(ctx, threadID, fields)
}

func (l lateThreads) Finish(ctx context.Context, threadID string) {
	if l.a.threads != nil {
		l.a.threads.Finish(ctx, threadID)
	}
}

// newQuestions makes mira.ask's service side.
func (a *app) newQuestions() *question.Questions {
	return question.New(question.Options{Lang: a.lang, Clock: a.clock, Logger: a.log, Store: a.store,
		Threads: lateThreads{a}, Places: a.messagePlaces, Persons: a.persons,
		Fire: func(ctx context.Context, eventType string, data map[string]any) error {
			return fireEvent(ctx, a.ha, eventType, data)
		},
		// The event goes out on the service's life: the turn that
		// answered may end before Home Assistant took it.
		Background: func(fn func(ctx context.Context)) {
			ctx := a.runCtx
			if ctx == nil {
				ctx = context.Background()
			}
			a.goRun(ctx, "question-answer", func(ctx context.Context) error {
				fn(ctx)
				return nil
			})
		}})
}

// ask is mira.ask for the HTTP route; the questions are made with the tools.
func (a *app) ask(ctx context.Context, r question.Request, source string) (question.Asked, error) {
	if a.questions == nil {
		return question.Asked{}, question.ErrOff
	}
	return a.questions.Ask(ctx, r, source)
}

// fireEvent fires an event in Home Assistant over the service's connection,
// as the urgent calls' and the alarm's do.
func fireEvent(ctx context.Context, ha caller, eventType string, data map[string]any) error {
	_, err := ha.Call(ctx, map[string]any{"type": "fire_event", "event_type": eventType, "event_data": data})
	return err
}
