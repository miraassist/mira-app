package threads

import (
	"context"
	"fmt"
	"github.com/miraassist/mira-app/internal/i18n"
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
)

// maxLog bounds the thread log shown to the model.
const maxLog = 12

// Context links a turn to its thread and renders the thread for prompt
// layer 7. A turn that answers one of a thread's messages (followedUp, the
// messages announced on this satellite moments ago), or an announcement that
// named its thread (announced), joins that thread: the link is the code's,
// not the model's, and holds whoever speaks. Joining changes nothing about
// who speaks. Otherwise a
// thread waiting at the turn's place (what the conversation said the turn
// belongs to) is shown, and the model decides whether the user continues
// it, cancels it or talks about something else.
//
// foreign reports a thread with the third-party mark (a plan made from a web
// page, fields read from a mail): the turn then asks before it keeps or passes anything on.
func (m *Manager) Context(ctx context.Context, sess store.Session, place string, followedUp []string, announced string) (text string, foreign bool) {
	if !m.HasTargets() {
		return "", false
	}
	text, foreign = m.threadsInContext(ctx, sess, place, followedUp, announced)
	// One line of what still waits to be taken up, not the threads in full
	// (docs/spec/messages.md, decision 10).
	if line := m.waitingLine(ctx, place); line != "" {
		text = strings.TrimSpace(text + "\n\n" + line)
	}
	return text, foreign
}

// keepAddresses notes on a thread which addresses of its text are known: those
// the turn that writes it knows, and those noted before
// (docs/spec/third-party-mark.md, Addresses).
func keepAddresses(ctx context.Context, th *store.Thread) {
	var b strings.Builder
	b.WriteString(th.Request)
	for _, v := range th.Fields {
		b.WriteString("\n" + v)
	}
	for _, e := range th.Log {
		b.WriteString("\n" + e.Text)
	}
	b.WriteString("\n" + string(th.Content))
	text := b.String()
	keep := tools.TurnOf(ctx).KnownIn(text)
	for _, a := range tools.AddressesIn(text) {
		if slices.Contains(th.Addresses, a) && !slices.Contains(keep, a) {
			keep = append(keep, a)
		}
	}
	slices.Sort(keep)
	th.Addresses = keep
}

// inTurn marks the turn a thread's text comes into when the thread has the
// third-party mark (docs/spec/third-party-mark.md).
func inTurn(ctx context.Context, th store.Thread) {
	tools.TurnOf(ctx).Know(th.Addresses)
	if th.ThirdParty() {
		tools.TurnOf(ctx).MarkForeign()
	}
}

func (m *Manager) threadsInContext(ctx context.Context, sess store.Session, place string, followedUp []string, announced string) (text string, foreign bool) {
	t := m.textsIn(ctx)
	threadIDs := []string{announced}
	for _, id := range followedUp {
		if n, err := m.opts.Store.GetMessage(ctx, id); err == nil {
			threadIDs = append(threadIDs, n.ThreadID)
		}
	}
	var offered []store.Thread
	for _, id := range threadIDs {
		if id == "" || slices.ContainsFunc(offered, func(th store.Thread) bool { return th.ID == id }) {
			continue
		}
		if th, err := m.opts.Store.GetThread(ctx, id); err == nil && store.ThreadOpen(th.State) {
			offered = append(offered, th)
		}
	}
	// Whoever answers continues it, also another person's thread
	// (docs/spec/thread-history.md, decision 2); an answer to several
	// threads at once joins none, and all of them are shown as waiting
	// (decision 11).
	if len(offered) == 1 && sess.ThreadID != offered[0].ID {
		m.link(ctx, sess.Key, offered[0])
		sess.ThreadID = offered[0].ID
	}
	if len(offered) > 1 {
		return m.showWaiting(ctx, sess, offered)
	}
	if sess.ThreadID != "" {
		if th, err := m.opts.Store.GetThread(ctx, sess.ThreadID); err == nil && store.ThreadOpen(th.State) {
			tools.TurnOf(ctx).Know(th.Addresses)
			return t.current(sess.Channel) + "\n" + m.describe(th, m.lang(ctx)), th.ThirdParty()
		}
	}
	open, err := m.openAt(ctx, visible(place, sess.AreaID))
	if err != nil || len(open) == 0 {
		return "", false
	}
	// The three changed last, listed in the order they started: the threads
	// of one document in its order (docs/spec/threads.md, the context).
	shown := slices.Clone(open[:min(len(open), maxWaiting)])
	slices.SortStableFunc(shown, func(a, b store.Thread) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return m.showWaiting(ctx, sess, shown)
}

// showWaiting shows threads as waiting, each with its skill's tools there to go
// on with it.
func (m *Manager) showWaiting(ctx context.Context, sess store.Session, threads []store.Thread) (text string, foreign bool) {
	var parts []string
	for _, th := range threads {
		m.openSkill(ctx, sess.Key, th.Target)
		parts = append(parts, m.textsIn(ctx).headerWaiting+"\n"+m.describe(th, m.lang(ctx)))
		foreign = foreign || th.ThirdParty()
		tools.TurnOf(ctx).Know(th.Addresses)
	}
	return strings.Join(parts, "\n\n"), foreign
}

// maxWaiting is how many waiting threads a turn is shown.
const maxWaiting = 3

// describe renders a thread for the model: target, request, fields, log
// and what it waits for; the skill's texts in l.
func (m *Manager) describe(th store.Thread, l i18n.Lang) string {
	t := i18n.Pick(catalog, l)
	sk := m.targets[th.Target]
	var b strings.Builder
	fmt.Fprintf(&b, t.lineTarget, th.Target, sk.DescriptionIn(l))
	fmt.Fprintf(&b, t.lineRequest, th.Request)
	if !sk.Target.Plan {
		if th.Source != "" {
			b.WriteString(t.fieldsForeign + "\n")
		}
		if th.ThirdParty() {
			// Mira's code asks for the yes (docs/spec/third-party-mark.md,
			// decision 5).
			b.WriteString(t.codeAsks + "\n")
		}
	}
	b.WriteString(m.status(th, l))
	log := th.Log
	if len(log) > maxLog {
		log = log[len(log)-maxLog:]
	}
	if len(log) > 0 {
		b.WriteString("\n" + t.lineLog)
		for _, e := range log {
			who := t.whoUser
			if e.Who == "mira" {
				who = t.whoMira
			}
			fmt.Fprintf(&b, "\n- %s: %s", who, e.Text)
		}
	}
	if m.isPlan(th) {
		// A plan outlives the conversation that started it: its
		// instructions go with it into every later one.
		b.WriteString("\n" + t.planHint + "\n" + t.lineInstructions + "\n" + sk.BodyIn(l))
	} else {
		b.WriteString("\n" + t.stateHint[th.State])
	}
	return b.String()
}

// status lists the fields: filled, missing; for a plan, where it stands. The
// fields' descriptions are in l (docs/spec/i18n.md, step 4).
func (m *Manager) status(th store.Thread, l i18n.Lang) string {
	t := i18n.Pick(catalog, l)
	sk := m.targets[th.Target]
	if sk.Target.Plan {
		if call := th.Calls[PlanField]; call != "" {
			if m.opts.Asking != nil {
				if label, q, ok := m.opts.Asking(call); ok {
					return t.linePlan + "\n" + fmt.Sprintf(t.fieldAgentAsks, label, q)
				}
			}
			return t.linePlan + "\n" + fmt.Sprintf(t.planByAgent, sk.Target.Agent)
		}
		return t.linePlan + "\n" + m.planStatus(th)
	}
	var b strings.Builder
	b.WriteString(t.lineFields)
	for _, f := range sk.TargetIn(l).Fields {
		v := strings.TrimSpace(th.Fields[f.Name])
		switch {
		case v == "" && th.Calls[f.Name] != "":
			// An agent fills it: nothing to ask the user, unless it asks
			// back itself (an agent request).
			v = fmt.Sprintf(t.fieldByAgent, f.Agent)
			if m.opts.Asking != nil {
				if label, q, ok := m.opts.Asking(th.Calls[f.Name]); ok {
					v = fmt.Sprintf(t.fieldAgentAsks, label, q)
				}
			}
		case v == "":
			v = t.fieldMissing
		}
		desc := f.Description
		if len(f.Enum) > 0 {
			desc += " (" + strings.Join(f.Enum, " | ") + ")"
		}
		fmt.Fprintf(&b, "\n- %s – %s: %s", f.Name, desc, v)
	}
	var ask []string
	for _, name := range missing(sk.Target, th.Fields) {
		if th.Calls[name] == "" {
			ask = append(ask, name)
		}
	}
	if len(ask) > 0 {
		fmt.Fprintf(&b, "\n"+t.stillMissing, strings.Join(ask, ", "))
	}
	return b.String()
}

// summary is a thread in one paragraph, the details of its messages.
func (m *Manager) summary(th store.Thread) string {
	var parts []string
	for _, k := range sortedKeys(th.Fields) {
		parts = append(parts, k+": "+th.Fields[k])
	}
	return strings.TrimSpace(th.Request + " (" + strings.Join(parts, "; ") + ")")
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
