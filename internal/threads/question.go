package threads

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
)

// The yes to a thread with third-party text in play is asked for by Mira's
// code (docs/spec/third-party-mark.md, decision 5).

// meant is the thread a thread_confirm acts on, without taking it up: by its
// id, else the turn's own, else the newest open one at its place.
func (m *Manager) meant(ctx context.Context, inv tools.Invocation, id string) (store.Thread, bool) {
	if id == "" {
		if sess, err := m.opts.Store.GetSession(ctx, inv.SessionKey); err == nil {
			id = sess.ThreadID
		}
	}
	if id != "" {
		if th, err := m.opts.Store.GetThread(ctx, id); err == nil && store.ThreadOpen(th.State) {
			return th, true
		}
	}
	open, err := m.openAt(ctx, m.turnPlaces(ctx, inv))
	if err != nil || len(open) == 0 {
		return store.Thread{}, false
	}
	return open[0], true
}

// confirmArgs are thread_confirm's id and the fields it would change.
func confirmArgs(inv tools.Invocation) (id string, fields map[string]string, ok bool) {
	var a struct {
		ID     string            `json:"id"`
		Fields map[string]string `json:"fields"`
	}
	if len(inv.Args) > 0 && tools.ParseArgs(inv, &a) != nil {
		return "", nil, false
	}
	return strings.TrimSpace(a.ID), a.Fields, true
}

// confirmQuestion asks for what the yes would do: the request with every
// field the finish takes, those of the call included; for a target whose
// finish drafted something, the draft as it was proposed. A thread that is
// not there is not asked about: the call could not succeed.
func (m *Manager) confirmQuestion(ctx context.Context, inv tools.Invocation) tools.Question {
	id, fields, ok := confirmArgs(inv)
	if !ok {
		return tools.Question{}
	}
	t := m.textsIn(ctx)
	th, ok := m.meant(ctx, inv, id)
	switch {
	case id != "" && th.ID != id:
		// Often a message's id instead of its thread's (seen in the evals,
		// 2026-12-29).
		m.log.Info("thread_confirm not asked about: no open thread with that id", "id", id)
		return tools.Question{Err: fmt.Errorf(t.wrongID, id)}
	case !ok:
		return tools.Question{Err: errors.New(t.noThread)}
	}
	target := m.targets[th.Target].TargetIn(m.lang(ctx))
	what := ""
	if target.Finish.Action == nil && target.Finish.Tool == "" && len(fields) == 0 && th.State == store.ThreadProposed {
		for _, e := range th.Log {
			if e.Who == "mira" {
				what = e.Text
			}
		}
	}
	if what == "" {
		what = m.whatFields(ctx, target, th, fields)
	}
	// A draft may end with its own question.
	if strings.HasSuffix(strings.TrimSpace(what), "?") {
		return tools.Question{What: what, Ask: what}
	}
	return tools.Question{What: what, Ask: fmt.Sprintf(t.confirmAsk, strings.TrimRight(what, ".")+".")}
}

// whatFields is a thread's request with its fields, those of the call over
// its own, in the target's order and by their labels. A field a Home
// Assistant action does not take is not named: the yes does nothing with it.
func (m *Manager) whatFields(ctx context.Context, target *skills.Target, th store.Thread, fields map[string]string) string {
	t := m.textsIn(ctx)
	taken := func(string) bool { return true }
	if a := target.Finish.Action; a != nil {
		raw, _ := json.Marshal(a)
		taken = func(field string) bool {
			return regexp.MustCompile(`\{\{\s*` + regexp.QuoteMeta(field) + `\s*\}\}`).Match(raw)
		}
	}
	var parts []string
	known := map[string]bool{}
	for _, f := range target.Fields {
		known[f.Name] = true
		v, ok := fields[f.Name]
		if !ok || strings.TrimSpace(v) == "" { // an empty value changes nothing (fill)
			v = th.Fields[f.Name]
		}
		if v = strings.TrimSpace(v); v == "" || notNeeded(v) || !taken(f.Name) {
			continue
		}
		label := f.Label
		if label == "" {
			label = f.Name
		}
		parts = append(parts, label+": "+m.sayValue(ctx, v))
	}
	// A field the target does not have is refused by the fill; the question
	// names it all the same, so nothing of the call is hidden.
	for _, k := range sortedKeys(fields) {
		if !known[k] {
			parts = append(parts, k+": "+fields[k])
		}
	}
	what := strings.TrimRight(th.Request, ".")
	if len(parts) == 0 {
		return what
	}
	return fmt.Sprintf(t.actionProposal, what, strings.Join(parts, "; "))
}

// sayValue is a field's value as it is said: a time and a day in words, the
// person's default by its word, anything else as it is.
func (m *Manager) sayValue(ctx context.Context, v string) string {
	if at, err := time.Parse("2006-01-02 15:04", v); err == nil {
		return i18n.FormatTime(m.lang(ctx), at)
	}
	if day, err := time.Parse(time.DateOnly, v); err == nil {
		return i18n.FormatDate(m.lang(ctx), day)
	}
	if v == "default" {
		return m.textsIn(ctx).valueDefault
	}
	return v
}

// confirmAsked: the satellite has just announced the thread, alone or with
// others, and the call changes no field that is filled; filling an empty one
// is what the person was asked for. The announcement was the question.
func (m *Manager) confirmAsked(ctx context.Context, inv tools.Invocation) bool {
	id, fields, ok := confirmArgs(inv)
	if !ok {
		return false
	}
	th, ok := m.meant(ctx, inv, id)
	if !ok || !tools.TurnOf(ctx).Announced(th.ID) {
		return false
	}
	for name, v := range fields {
		if was := strings.TrimSpace(th.Fields[name]); was != "" && strings.TrimSpace(v) != "" && strings.TrimSpace(v) != was {
			return false
		}
	}
	return true
}

// answerQuestion asks before an answer goes to a remote agent.
func (m *Manager) answerQuestion(ctx context.Context, inv tools.Invocation) tools.Question {
	var a struct {
		Text string `json:"text"`
	}
	if tools.ParseArgs(inv, &a) != nil || strings.TrimSpace(a.Text) == "" {
		return tools.Question{}
	}
	return tools.Question{What: fmt.Sprintf(m.textsIn(ctx).answerAsk, strings.TrimRight(strings.TrimSpace(a.Text), "."))}
}
