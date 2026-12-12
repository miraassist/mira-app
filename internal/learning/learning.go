// Package learning is getting to know (docs/spec/getting-to-know.md): the
// learning log of a known person's turns, kept until a learning run has read
// them.
package learning

import (
	"context"
	"log/slog"
	"time"

	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/store"
)

// Log keeps the learning log while getting to know is on.
type Log struct {
	Store *store.Store
	Log   *slog.Logger
}

// Note keeps one turn in the learning log (decision 11): a turn of a known
// person outside a private area, on any channel. Nothing else waits for it;
// a row that cannot be written leaves a warning, and that turn is not
// learned.
func (l *Log) Note(ctx context.Context, t conversation.LearnTurn) {
	if t.Person == "" || t.Private {
		return
	}
	off, err := l.Store.LearningOff(ctx, t.Person)
	if err != nil {
		l.Log.Warn("learning log: could not read whether the person's learning is off; the turn is not kept", "person", t.Person, "error", err)
		return
	}
	if off {
		return
	}
	err = l.Store.AddLearningRow(ctx, store.LearningRow{At: t.At, Person: t.Person, Source: store.LearningSourceTurn,
		Channel: string(t.Channel), Area: t.Area, Said: t.Said, Answer: t.Answer, Did: t.Did})
	if err != nil {
		l.Log.Warn("learning log: turn not kept; it is not learned", "person", t.Person, "error", err)
	}
}

// NoteThread keeps how a thread of persons ended (decision 31): its summary,
// one row per person whose learning is on; not a thread in a private area.
// A row that cannot be written leaves a warning; the thread's end goes on.
func (l *Log) NoteThread(ctx context.Context, at time.Time, threadID string, private bool, persons []string, summary string) {
	if private {
		return
	}
	for _, p := range persons {
		off, err := l.Store.LearningOff(ctx, p)
		if err != nil {
			l.Log.Warn("learning log: could not read whether the person's learning is off; the thread's end is not kept", "thread", threadID, "person", p, "error", err)
			continue
		}
		if off {
			continue
		}
		if err := l.Store.AddLearningRow(ctx, store.LearningRow{At: at, Person: p, Source: store.LearningSourceThread, Said: summary}); err != nil {
			l.Log.Warn("learning log: the thread's end not kept; it is not learned", "thread", threadID, "person", p, "error", err)
		}
	}
}

// SwitchedOff deletes the learning log and the open talking points
// (decision 24), and forgets the first runs, so switching on again gives
// each person one again; Mira calls it at every start while getting to know
// is off, so a failed deletion is tried again. Presumptions stay.
func (l *Log) SwitchedOff(ctx context.Context) error {
	n, err := l.Store.ClearLearningLog(ctx, "")
	if err != nil {
		return err
	}
	tp, err := l.Store.ClearTalkingPoints(ctx, "")
	if err != nil {
		return err
	}
	if err := l.Store.ClearFirstRuns(ctx); err != nil {
		return err
	}
	if n > 0 || tp > 0 {
		l.Log.Info("getting to know is off: the learning log and the open talking points are deleted", "rows", n, "talking_points", tp)
	}
	return nil
}
