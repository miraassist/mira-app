package main

import (
	"context"
	"errors"

	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// lateThreads is the threads' manager for the deadlines
// (docs/spec/deadlines.md), looked up at each call: the manager is built
// after the tools that use it.
type lateThreads struct{ a *app }

var errNoThreads = errors.New("the threads are not running")

func (l lateThreads) StartHere(ctx context.Context, inv tools.Invocation, b threads.Begin) (store.Thread, error) {
	if l.a.threads == nil {
		return store.Thread{}, errNoThreads
	}
	return l.a.threads.StartHere(ctx, inv, b)
}

func (l lateThreads) StartPlace(ctx context.Context, inv tools.Invocation, target string) string {
	if l.a.threads == nil {
		return ""
	}
	return l.a.threads.StartPlace(ctx, inv, target)
}

func (l lateThreads) TurnPlaces(ctx context.Context, inv tools.Invocation) []string {
	if l.a.threads == nil {
		return nil
	}
	return l.a.threads.TurnPlaces(ctx, inv)
}

func (l lateThreads) CancelThread(ctx context.Context, id string) error {
	if l.a.threads == nil {
		return errNoThreads
	}
	return l.a.threads.CancelThread(ctx, id)
}
