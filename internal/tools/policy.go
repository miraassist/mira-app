package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/homenet"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/store"
)

// Outcome of a policy check.
type Outcome int

const (
	// Allow lets the call run.
	Allow Outcome = iota
	// NeedsConfirmation parks the call until the user approves it in the
	// next turn.
	NeedsConfirmation
	// Deny refuses the call for this turn.
	Deny
)

func (o Outcome) String() string {
	switch o {
	case Allow:
		return "allowed"
	case NeedsConfirmation:
		return "needs_confirmation"
	default:
		return "denied"
	}
}

// Verdict is the result of Guard.Check. Message is the tool result the model
// reads instead of a real result when the call does not run. Reason is the
// hook that decided ("system/web.star"), or "confirmed" for the call the user
// said yes to.
type Verdict struct {
	Outcome Outcome
	Reason  string
	Message string
	// Targets are the entities the call was resolved to, for logging.
	Targets []string
}

// ConfirmationStore persists pending confirmations.
type ConfirmationStore interface {
	PutConfirmation(ctx context.Context, c store.Confirmation, ttl time.Duration) error
}

// Policy decides on a call: the hooks (docs/spec/hooks.md, package hooks).
type Policy interface {
	Decide(ctx context.Context, c Call) Decision
}

// Decision is what the hooks decided: the outcome, the hook that made it so
// and its reason (what the model reads after a deny, inside the question
// after a confirm).
type Decision struct {
	Outcome    Outcome
	By, Reason string
}

// Call is a tool call as the hooks see it (docs/spec/hooks.md, What a hook
// sees): the tool, its arguments, the targets resolved from them and the
// facts of the turn.
type Call struct {
	Spec Spec
	// Right is the right the tool needs in an agent's run.
	Right   string
	Args    map[string]any
	Domains []string
	// Targets are the entities the call surely reaches, Candidates those it
	// could reach and Mira cannot narrow down.
	Targets, Candidates []Entity
	// UnknownScript: the call is a script's tool whose entity Mira does not
	// find in the house (docs/spec/hooks.md, A script called as a tool).
	UnknownScript bool
	// Addresses are those the call has loaded (address.go).
	Addresses []Address
	Summary   string

	Person, PersonName, PersonBy string
	Channel                      config.Channel
	Area, DeviceID               string
	// Agent: the call comes from an agent's run with these rights.
	Agent  bool
	Rights []string
	// WebRead: this turn read web content; Foreign: third-party text came
	// into it; ForeignBefore: some is in the history before it
	// (docs/spec/third-party-mark.md).
	WebRead, Foreign, ForeignBefore bool
	// LabelNames are the house's labels, id to name, for a hook's has_label
	// (docs/spec/hooks.md, step 5).
	LabelNames map[string]string
	Text       string
	Time       time.Time
}

// Entity is an entity as a hook sees it.
type Entity struct {
	ID, Domain, Name, Area, AreaName string
	Labels                           []string
}

// Guard is the mechanism around the hooks: it resolves what a call reaches,
// asks the hooks, keeps the question for the user's yes and matches the yes
// to it. What is allowed is the hooks' decision, not the guard's.
type Guard struct {
	// texts are the start language's; Check takes the turn's
	// (docs/spec/i18n.md, step 5).
	texts     texts
	lang      i18n.Lang
	ttl       time.Duration
	store     ConfirmationStore
	structure func() structure.Snapshot
	policy    Policy
	rightOf   func(Spec) string
	clock     func() time.Time
	// skillServers, haServers and lookup judge a call's addresses
	// (address.go); nil for none.
	skillServers func(ctx context.Context, ts *TurnState) []string
	haServers    func(ctx context.Context) []string
	lookup       homenet.Lookup
}

// GuardOption sets what the guard tells the hooks beyond the turn.
type GuardOption func(*Guard)

// WithRightOf names the right a tool needs in an agent's run (agent.RightFor).
func WithRightOf(f func(Spec) string) GuardOption { return func(g *Guard) { g.rightOf = f } }

// WithClock sets the clock the hooks' time comes from.
func WithClock(f func() time.Time) GuardOption { return func(g *Guard) { g.clock = f } }

func NewGuard(l i18n.Lang, sec config.Security, st ConfirmationStore, snapshot func() structure.Snapshot, policy Policy, opts ...GuardOption) *Guard {
	g := &Guard{
		texts:     textsFor(l),
		lang:      l,
		ttl:       sec.ConfirmTTL.Duration(),
		store:     st,
		structure: snapshot,
		policy:    policy,
		clock:     time.Now,
	}
	if g.ttl == 0 {
		g.ttl = 5 * time.Minute
	}
	if g.structure == nil {
		g.structure = func() structure.Snapshot { return structure.Snapshot{} }
	}
	for _, o := range opts {
		o(g)
	}
	return g
}

// TurnState is what the guard remembers within one turn.
type TurnState struct {
	// NoHouse: the turn's character does not control the house; Home
	// Assistant's tools are neither offered nor run (docs/spec/
	// characters.md, decision 16).
	NoHouse    bool
	SessionKey string
	Channel    config.Channel
	// Person is who speaks, when known; Area is the satellite's area.
	Person, Area string
	// PersonName is how Mira names the person.
	PersonName string
	// PersonBy is how Person is known (prompt.Turn.PersonBy).
	PersonBy string
	// Indicators are what speaker-id said about the voice, in words, for
	// the semantic context log; "" for none (docs/spec/context-history.md).
	Indicators string
	// didMu guards did: what Mira did in the turn (DidLine).
	didMu sync.Mutex
	did   []string
	// TalkingPointID and TalkingPointLine are the talking point that stood
	// in the turn (docs/spec/getting-to-know.md, decision 6), "" for none.
	TalkingPointID, TalkingPointLine string
	// DeviceID is the satellite's device id of a voice turn.
	DeviceID string
	// AnnouncedThreads are the threads the satellite has just announced: the
	// user's yes answers that announcement (docs/spec/third-party-mark.md,
	// decision 5).
	AnnouncedThreads []string
	// Place is where the turn's threads and plans live (Invocation.Place).
	Place string
	// UserText is the user's message of this turn. Only it can approve a
	// pending confirmation; tool results never reach this field.
	UserText string
	// Pending are the calls the previous turn asked about, already taken out
	// of the store. Each approves at most one call.
	Pending []store.Confirmation
	// ForeignContext: the turn's context holds third-party text that Mira
	// wrote down earlier, such as a plan made from a web page, or a tool
	// returned some that is no web content, a calendar's entries
	// (docs/spec/calendar.md, decision 7). What keeps or
	// passes on asks for a yes, as after web content; critical actions are
	// not locked (docs/spec/threads.md, Pläne).
	ForeignContext bool
	// ForeignBefore: a marked message is in the history the turn runs in
	// (docs/spec/third-party-mark.md). It does not mark the turn itself.
	ForeignBefore bool
	// ByRights: an agent's run (docs/spec/agents.md, Rights). Rights are its
	// effective rights by name; the hook system/rights.star holds its calls
	// to them, and what needs a yes is refused, as nobody can give one.
	ByRights bool
	Rights   []string

	// Skills are an agent's run's skills, whose servers its calls may load
	// from.
	Skills []string
	// Servers are those an agent's instructions name.
	Servers []string
	addr    addresses

	webContentSeen        bool
	confirmationRequested bool
	// asked are the calls parked in this turn that Mira's code asks about,
	// all in one question; fixedQuestion is that question, "" when the
	// model words it.
	asked         []askedCall
	fixedQuestion string
	// waitsForUser: a tool of this turn asked the user for something the
	// flow cannot go on without, so the satellite keeps listening however
	// the model words it (docs/spec/keep-listening.md).
	waitsForUser bool
	// askedNow are the threads whose remote agent asked back within this
	// turn: the user has not answered it yet (docs/spec/remote-agents.md,
	// decision 51).
	askedNow map[string]bool

	// HoldsSummaries: a conversation's turn, which writes the summaries of
	// the threads its tools ended after its answer
	// (docs/spec/thread-history.md). Other turns (an agent's run) do not
	// hold them.
	HoldsSummaries bool
	heldMu         sync.Mutex
	held           []HeldSummary
	over           bool
}

// HeldSummary is a thread whose summary waits for the turn's answer, and
// how it ended.
type HeldSummary struct{ Thread, How string }

// HoldSummary keeps a thread's summary until the turn has answered. It
// reports false when there is no conversation's turn or it is over: then the
// caller writes it now.
func (t *TurnState) HoldSummary(thread, how string) bool {
	if t == nil || !t.HoldsSummaries {
		return false
	}
	t.heldMu.Lock()
	defer t.heldMu.Unlock()
	if t.over {
		return false
	}
	t.held = append(t.held, HeldSummary{thread, how})
	return true
}

// MaxDid bounds the line of what Mira did in a turn
// (docs/spec/getting-to-know.md, decision 30).
const MaxDid = 500

// NoteDid notes a successful call that is not read-only: its name with its
// arguments (docs/spec/getting-to-know.md, decision 30).
func (t *TurnState) NoteDid(name string, args []byte) {
	if t == nil {
		return
	}
	t.didMu.Lock()
	defer t.didMu.Unlock()
	t.did = append(t.did, strings.TrimSpace(name+" "+string(args)))
}

// DidLine is what Mira did in the turn, one call after the other, cut at
// MaxDid characters; "" for nothing.
func (t *TurnState) DidLine() string {
	if t == nil {
		return ""
	}
	t.didMu.Lock()
	defer t.didMu.Unlock()
	line := []rune(strings.Join(t.did, "; "))
	if len(line) > MaxDid {
		return string(line[:MaxDid-1]) + "…"
	}
	return string(line)
}

// TurnOver ends the turn for HoldSummary and returns what it held.
func (t *TurnState) TurnOver() []HeldSummary {
	if t == nil {
		return nil
	}
	t.heldMu.Lock()
	defer t.heldMu.Unlock()
	t.over = true
	held := t.held
	t.held = nil
	return held
}

// AgentAsked notes that a thread's remote agent asked back within this
// turn; the satellite listens again for the answer.
func (t *TurnState) AgentAsked(thread string) {
	if t == nil {
		return
	}
	if t.askedNow == nil {
		t.askedNow = map[string]bool{}
	}
	t.askedNow[thread] = true
	t.waitsForUser = true
}

// AgentAskedNow reports whether a thread's remote agent asked back within
// this turn, so no answer of the user's can be there yet.
func (t *TurnState) AgentAskedNow(thread string) bool { return t != nil && t.askedNow[thread] }

// WaitForUser is called by a tool whose answer asks the user for something:
// the satellite then listens again after the turn, whether or not the model
// ends its sentence with a question mark (docs/spec/keep-listening.md,
// decision 1).
func (t *TurnState) WaitForUser() {
	if t != nil {
		t.waitsForUser = true
	}
}

// DialogEnded is called by a tool that ends the dialog (a finisher, a
// cancel): it clears what WaitForUser asked for (decision 4).
func (t *TurnState) DialogEnded() {
	if t != nil {
		t.waitsForUser = false
	}
}

// WaitsForUser reports whether a tool of this turn waits for the user's word.
func (t *TurnState) WaitsForUser() bool { return t != nil && t.waitsForUser }

// ConfirmationRequested reports whether this turn parked a critical call and
// therefore ends waiting for the user's yes or no.
func (t *TurnState) ConfirmationRequested() bool { return t.confirmationRequested }

// FixedQuestion is the question of Mira's code that ends the turn, "" for
// none (docs/spec/third-party-mark.md).
func (t *TurnState) FixedQuestion() string { return t.fixedQuestion }

// WebContentSeen reports whether the turn has read untrusted web content.
func (t *TurnState) WebContentSeen() bool { return t.webContentSeen }

// RestoreWebContentSeen sets what a run had read before it was stopped,
// when it is continued after a restart: what held before holds again.
func (t *TurnState) RestoreWebContentSeen() { t.webContentSeen = true }

// Foreign reports whether third-party text came into this turn: web content
// it read, a calendar's entries, or a marked thread in its context. The
// turn's messages are marked then.
func (t *TurnState) Foreign() bool { return t.webContentSeen || t.ForeignContext }

// MarkForeign is called by whoever puts text with the third-party mark into
// the turn: a marked thread or a marked message (docs/spec/third-party-mark.md).
func (t *TurnState) MarkForeign() {
	if t != nil {
		t.ForeignContext = true
	}
}

// Announced says whether the satellite has just announced a thread.
func (t *TurnState) Announced(thread string) bool {
	return t != nil && slices.Contains(t.AnnouncedThreads, thread)
}

// ForeignInPlay reports whether third-party text is in this turn or in the
// history before it: what Mira writes down now counts as third-party.
func (t *TurnState) ForeignInPlay() bool { return t.Foreign() || t.ForeignBefore }

// Check asks the hooks whether a call may run and carries out their verdict.
// A call that needs confirmation is stored as pending for the session before
// Check returns.
func (g *Guard) Check(ctx context.Context, ts *TurnState, spec Spec, args json.RawMessage) Verdict {
	t := textsFor(i18n.In(ctx, g.lang))
	name := spec.QualifiedName()
	call := g.call(ctx, ts, spec, args)
	// All ids for matching a yes; the verdict carries a short list for the
	// log.
	all := targetIDs(call)
	targets := shortList(all)
	d := Decision{Outcome: Allow}
	if g.policy != nil {
		d = g.policy.Decide(ctx, call)
	}
	switch d.Outcome {
	case Allow:
		return Verdict{Outcome: Allow, Targets: targets}
	case Deny:
		if d.By == addressHook {
			logRefused(spec, call, d.By)
		}
		return Verdict{Outcome: Deny, Reason: d.By, Targets: targets, Message: d.Reason}
	}

	// With third-party text in this turn or before it, Mira's code words the
	// question and the yes is for exactly the call it named
	// (docs/spec/third-party-mark.md, The fixed question).
	fixed := ts.ForeignInPlay()
	yes := Affirmative(i18n.In(ctx, g.lang), ts.UserText)
	if yes {
		for i, p := range ts.Pending {
			if g.matches(p, name, args, all, fixed) {
				ts.Pending = slices.Delete(slices.Clone(ts.Pending), i, i+1)
				return Verdict{Outcome: Allow, Reason: "confirmed", Targets: targets}
			}
		}
		for _, p := range ts.Pending {
			if p.ToolName == name {
				slog.Info("a yes came with another call than the one asked about; it is asked about anew", "session", ts.SessionKey,
					"asked", clipArgs(p.Summary), "called", clipArgs(call.Summary))
			}
		}
	}
	if yes && fixed && spec.Asked != nil && spec.Asked(WithTurn(ctx, ts), ts.invocation(spec, args)) {
		return Verdict{Outcome: Allow, Reason: "confirmed", Targets: targets}
	}
	question, canonical := "", canonicalArgs(args)
	var now askedCall
	if fixed {
		now = askedCall{name, canonical, g.question(ctx, ts, spec, args, call)}
		if err := now.question.Err; err != nil {
			return Verdict{Outcome: Deny, Reason: "cannot_succeed", Targets: targets, Message: fmt.Sprintf(questionsFor(i18n.In(ctx, g.lang)).cannot, err)}
		}
		question = now.question.alone(questionsFor(i18n.In(ctx, g.lang)))
	}

	// The same call twice in a turn is asked about once.
	again := slices.ContainsFunc(ts.asked, func(a askedCall) bool { return a.tool == name && a.args == canonical })
	if g.store != nil && !again {
		err := g.store.PutConfirmation(ctx, store.Confirmation{
			ID: ulid.Make().String(), SessionKey: ts.SessionKey, ToolName: name,
			Arguments: canonical, Summary: call.Summary, Question: question,
			Beside: len(ts.asked) > 0,
		}, g.ttl)
		if err != nil {
			return Verdict{Outcome: Deny, Reason: "confirmation_store_failed", Targets: targets,
				Message: t.denyStoreFailed}
		}
	}
	ts.confirmationRequested = true
	if fixed {
		if !again {
			ts.asked = append(ts.asked, now)
		}
		ts.fixedQuestion = asksFor(questionsFor(i18n.In(ctx, g.lang)), ts.asked)
		return Verdict{Outcome: NeedsConfirmation, Reason: d.By, Targets: targets,
			Message: fmt.Sprintf(questionsFor(i18n.In(ctx, g.lang)).questionRequested, question)}
	}
	reason := strings.TrimSpace(d.Reason)
	if reason != "" {
		reason += " "
	}
	return Verdict{Outcome: NeedsConfirmation, Reason: d.By, Targets: targets,
		Message: fmt.Sprintf(t.needsConfirmation, call.Summary, reason)}
}

// Decide asks the hooks about a call without the question mechanism: for
// what is no tool call of the model but should pass the same hooks, a
// skill's action (docs/spec/hooks.md, Skill actions). The caller carries out
// a confirm itself (a thread proposes the action).
func (g *Guard) Decide(ctx context.Context, ts *TurnState, spec Spec, args json.RawMessage) Decision {
	if g.policy == nil {
		return Decision{Outcome: Allow}
	}
	return g.policy.Decide(ctx, g.call(ctx, ts, spec, args))
}

type turnKey struct{}

// WithTurn hands the turn's state to the tools a call runs, so that what a
// tool does in turn (a thread's action) passes the hooks with the same facts.
func WithTurn(ctx context.Context, ts *TurnState) context.Context {
	return context.WithValue(ctx, turnKey{}, ts)
}

// TurnOf is the state of the turn a tool runs in; nil outside a turn (the
// web UI, a thread an agent finishes later).
func TurnOf(ctx context.Context) *TurnState {
	ts, _ := ctx.Value(turnKey{}).(*TurnState)
	return ts
}

// Observe records that a call ran. Reading from a web-content tool locks
// critical actions for the rest of the turn; a third-party tool makes the
// turn third-party (docs/spec/calendar.md, decision 7).
func (g *Guard) Observe(ts *TurnState, spec Spec) {
	if spec.WebContent {
		ts.webContentSeen = true
	}
	if spec.ThirdParty {
		ts.ForeignContext = true
	}
}

// call builds what the hooks see of a call.
func (g *Guard) call(ctx context.Context, ts *TurnState, spec Spec, raw json.RawMessage) Call {
	snap := g.structure()
	args := parseArgs(raw)
	if spec.AskAfterWebIf != nil && spec.AskAfterWebIf(ts.invocation(spec, raw)) {
		spec.AskAfterWeb = true
	}
	c := Call{
		Spec: spec, Args: args, Person: ts.Person, PersonName: ts.PersonName, PersonBy: ts.PersonBy,
		Channel: ts.Channel, Area: ts.Area, DeviceID: ts.DeviceID, Agent: ts.ByRights, Rights: ts.Rights,
		WebRead: ts.webContentSeen, Foreign: ts.Foreign(), ForeignBefore: ts.ForeignBefore, Text: ts.UserText, Time: g.clock(),
		LabelNames: snap.LabelNames,
	}
	if g.rightOf != nil {
		c.Right = g.rightOf(spec)
	}
	for _, d := range stringList(args["domain"]) {
		c.Domains = append(c.Domains, strings.ToLower(d))
	}
	targets, candidates := resolve(snap, args, c.Domains)
	if script, ok := scriptOf(spec); ok {
		id, known := snap.Script(script)
		if known {
			targets = append(targets, id)
		} else {
			c.UnknownScript = true
			slog.Warn("a script's tool has no script in the house structure; the hooks are told so", "tool", spec.QualifiedName())
		}
		targets = compact(append(targets, namedIn(snap, args)...))
	}
	c.Addresses = g.addressesOf(ctx, ts, spec, args)
	c.Targets = entities(snap, targets)
	c.Candidates = entities(snap, candidates)
	c.Summary = describe(spec.QualifiedName(), raw, targetIDs(c))
	return c
}

// haServer is Home Assistant's MCP server, by the name the setup gives it
// (as in system/whole_area.star).
const haServer = "ha"

// scriptOf is the script a tool of Home Assistant runs: it offers each
// exposed script as "script__<script>".
func scriptOf(spec Spec) (string, bool) {
	if spec.Internal || spec.Server != haServer {
		return "", false
	}
	return strings.CutPrefix(spec.Name, "script__")
}

// BareName is the tool's name without the integration Home Assistant puts
// before it since 2026.10: "HassTurnOff" for "intent__HassTurnOff".
func (s Spec) BareName() string {
	if i := strings.LastIndex(s.Name, "__"); i >= 0 {
		return s.Name[i+len("__"):]
	}
	return s.Name
}

var entityID = regexp.MustCompile(`^[a-z_][a-z0-9_]*\.[a-z0-9_]+$`)

// namedIn are the entities a script's arguments name in any field: by id,
// several in a list or separated by commas, or by exactly their name.
func namedIn(snap structure.Snapshot, v any) []string {
	var out []string
	switch x := v.(type) {
	case string:
		out = append(out, snap.ResolveName(x, "")...)
		for _, part := range strings.Split(x, ",") {
			if id := strings.ToLower(strings.TrimSpace(part)); entityID.MatchString(id) {
				out = append(out, id)
			}
		}
	case []any:
		for _, e := range x {
			out = append(out, namedIn(snap, e)...)
		}
	case map[string]any:
		for _, e := range x {
			out = append(out, namedIn(snap, e)...)
		}
	}
	return out
}

// resolve finds the entities a call surely reaches and those it could reach.
func resolve(snap structure.Snapshot, args map[string]any, domains []string) (targets, candidates []string) {
	targets = append(targets, stringList(args["entity_id"])...)

	area := firstString(args["area"])
	names := stringList(args["name"])
	for _, name := range names {
		if ids := snap.ResolveName(name, area); len(ids) > 0 {
			targets = append(targets, ids...)
			continue
		}
		// An unresolved name is judged by what it resembles: a model that
		// says "Haustürschloss" for an entity called "Haustür" must not
		// slip past the hooks.
		candidates = append(candidates, similar(snap, name)...)
	}
	if len(names) == 0 {
		floor := firstString(args["floor"])
		classes := stringList(args["device_class"])
		switch {
		case area != "" && floor == "" && len(classes) == 0:
			// "Turn everything in the garage off" reaches every entity
			// there, of the given domains if any.
			targets = append(targets, inDomains(snap.EntitiesInArea(area), domains)...)
		case area != "" || floor != "" || len(classes) > 0 || len(domains) > 0:
			// A floor, a device class or only a domain: Home Assistant
			// narrows by what the snapshot does not know, so every entity
			// that could be meant counts.
			var all []string
			if area != "" {
				all = snap.EntitiesInArea(area)
			} else {
				for id := range snap.EntityNames {
					all = append(all, id)
				}
			}
			candidates = append(candidates, inDomains(all, domains)...)
		}
	}
	return compact(targets), compact(candidates)
}

func compact(ids []string) []string {
	for i := range ids {
		ids[i] = strings.ToLower(ids[i])
	}
	sort.Strings(ids)
	return slices.Compact(ids)
}

// entities turns entity ids into what a hook sees of them.
func entities(snap structure.Snapshot, ids []string) []Entity {
	out := make([]Entity, 0, len(ids))
	for _, id := range ids {
		out = append(out, EntityOf(snap, id))
	}
	return out
}

// EntityOf is what a hook sees of an entity; one Mira does not know has only
// its id and domain.
func EntityOf(snap structure.Snapshot, id string) Entity {
	e := Entity{ID: id, Domain: structure.Domain(id), Name: snap.EntityLabel[id], Area: snap.EntityArea[id]}
	if e.Area != "" {
		e.AreaName = snap.AreaNames[e.Area]
	}
	// Every label it carries, by id, as Home Assistant has them: a name
	// may be anything, in any language (docs/spec/hooks.md, step 5).
	if labels := snap.Entities[id].Labels; len(labels) > 0 {
		e.Labels = slices.Sorted(slices.Values(labels))
	}
	return e
}

// targetIDs are the ids a call is matched and logged by: its targets, or,
// without any, the entities it could reach.
func targetIDs(c Call) []string {
	list := c.Targets
	if len(list) == 0 {
		list = c.Candidates
	}
	ids := make([]string, 0, len(list))
	for _, e := range list {
		ids = append(ids, e.ID)
	}
	return ids
}

// inDomains keeps the entities of the given domains, or all without any.
func inDomains(ids, domains []string) []string {
	if len(domains) == 0 {
		return ids
	}
	var out []string
	for _, id := range ids {
		for _, d := range domains {
			if structure.Domain(id) == strings.ToLower(d) {
				out = append(out, id)
				break
			}
		}
	}
	return out
}

// similar are the entities whose names resemble an unresolved name.
func similar(snap structure.Snapshot, name string) []string {
	key := strings.ToLower(strings.TrimSpace(name))
	if key == "" {
		return nil
	}
	var out []string
	for id, names := range snap.EntityNames {
		for _, n := range names {
			if strings.Contains(key, n) || strings.Contains(n, key) {
				out = append(out, id)
				break
			}
		}
	}
	return out
}

// matches reports whether a call is the one the user was asked about: same
// tool and either the same arguments or the same resolved targets. After a
// fixed question only the same arguments count. With third-party text in
// play now (fixed), a question the model worded does not count at all: the
// text may have come after the call was parked and before the question.
func (g *Guard) matches(c store.Confirmation, name string, args json.RawMessage, targets []string, fixed bool) bool {
	if c.ToolName != name || fixed && c.Question == "" {
		return false
	}
	if c.Arguments == canonicalArgs(args) {
		return true
	}
	// What a script does with its arguments is not known: only the same ones.
	if _, script := scriptOf(Spec{ToolDef: specDef(name)}); script || len(targets) == 0 || c.Question != "" {
		return false
	}
	pending := g.call(context.Background(), &TurnState{}, Spec{ToolDef: specDef(name)}, json.RawMessage(c.Arguments))
	return slices.Equal(targetIDs(pending), targets)
}

func specDef(qualified string) prompt.ToolDef {
	server, name := prompt.SplitQualifiedName(qualified)
	return prompt.ToolDef{Server: server, Name: name}
}

func describe(name string, args json.RawMessage, targets []string) string {
	s := name + " " + canonicalArgs(args)
	if len(targets) > 0 {
		s += ", betrifft " + strings.Join(shortList(targets), ", ")
	}
	return s
}

// shortList keeps a list of entities readable in a question or a log line: a
// floor or a domain alone can reach the whole house.
func shortList(ids []string) []string {
	const most = 10
	if len(ids) <= most {
		return ids
	}
	return append(slices.Clone(ids[:most]), "…")
}

func canonicalArgs(args json.RawMessage) string {
	if len(args) == 0 {
		return "{}"
	}
	c, err := prompt.CanonicalJSON(args)
	if err != nil {
		return string(args)
	}
	return string(c)
}

// clipArgs shortens a tool call's arguments for a log line.
func clipArgs(s string) string {
	if r := []rune(s); len(r) > 200 {
		return string(r[:200]) + "…"
	}
	return s
}

func parseArgs(raw json.RawMessage) map[string]any {
	var m map[string]any
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &m); err != nil {
			// docs/spec/fallbacks.md, row 33: the hooks see no arguments.
			slog.Warn("a tool call's arguments are no JSON object; the hooks see none", "error", err, "arguments", clipArgs(string(raw)))
		}
	}
	if m == nil {
		m = map[string]any{}
	}
	return m
}

// stringList accepts a string or a list of strings, as Home Assistant's
// intent tools do.
func stringList(v any) []string {
	switch x := v.(type) {
	case string:
		if x == "" {
			return nil
		}
		return []string{x}
	case []any:
		var out []string
		for _, e := range x {
			if s, ok := e.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func firstString(v any) string {
	if l := stringList(v); len(l) > 0 {
		return l[0]
	}
	return ""
}

// Describe is exported for the conversation loop's logs.
func Describe(name string, args json.RawMessage) string { return describe(name, args, nil) }
