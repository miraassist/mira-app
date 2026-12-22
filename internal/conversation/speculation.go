package conversation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/peek"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/sidechannel"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
)

// Speculative turns (docs/spec/speculative-turns.md): on a reading of the
// side channel Mira builds the turn Home Assistant will most likely send and
// runs its rounds early, only reading. A turn whose request for a round is
// the same takes the run's round instead of asking the model.

const (
	// readingsFrom: a reading of less audio is the wake word's tail ("irá",
	// "lá" after "Okay Mira"), not the request: at a satellite the request
	// starts a second or more after the turn's audio does (Home Assistant's
	// pipeline runs, 2026-11-25: speech from 1.1 s and 1.8 s).
	readingsFrom = 1.0
	// keepAfterFinal is how long a run waits for its turn after the side
	// channel's final transcript.
	keepAfterFinal = 10 * time.Second
	// keepAtMost ends a run whose side-channel turn never ended (the side
	// channel lost it): a safety net, no signal comes.
	keepAtMost = 30 * time.Second
)

// specRound is one round of a run: its request's hash, then the model's
// answer.
type specRound struct {
	hash string
	// req is the request, for the log line of a turn whose request differs.
	req  llm.ChatRequest
	done chan struct{}
	out  *llm.ChatResponse
	err  error
	// took is how long the model took for the round, set before done is
	// closed (decision 9).
	took time.Duration
}

// specRun is one speculative run.
type specRun struct {
	side         string
	rev          int
	device, text string
	started      time.Time
	cancel       context.CancelFunc
	timer        interface{ Stop() bool }

	mu     sync.Mutex
	rounds []*specRound
	// changed is closed and replaced whenever a round is added or the run
	// is over.
	changed chan struct{}
	// over: no further round comes; why says how its rounds ended. ended
	// is why the run was ended, for its log line.
	over  bool
	why   string
	ended string
	// taken: a turn uses the run; only it ends it.
	taken bool
	// logged: its log line is written.
	logged bool
}

// speculation is the engine's runs, by side-channel turn, and what it
// remembers per satellite to build a run's turn.
type speculation struct {
	mu   sync.Mutex
	runs map[string]*specRun
	// final is the final text of the side-channel turns that sent one.
	final map[string]string
	// voice, lang and conv are per device: the person the voice named in its
	// last turn, the language Home Assistant sent with it, and its
	// conversation; convAt is when that turn ended.
	voice, lang, conv map[string]string
	convAt            map[string]time.Time
	// lastFinal is per device the side-channel turn whose final transcript
	// came last, and when: the turn's log line names it (decision 9).
	lastFinal map[string]sideFinal
}

// sideFinal is a side-channel turn's final transcript at a satellite.
type sideFinal struct {
	turn string
	at   time.Time
}

// haConversationTimeout is how long Home Assistant keeps a satellite's
// conversation: the next pipeline run there carries its id while the
// conversation was used less than this ago, whether the answer left the
// satellite listening or not (homeassistant/helpers/chat_session.py,
// CONVERSATION_TIMEOUT; docs/spec/speculative-turns.md, decision 8).
const haConversationTimeout = 5 * time.Minute

func (e *Engine) spec() *speculation {
	e.specOnce.Do(func() {
		e.specs = &speculation{runs: map[string]*specRun{}, final: map[string]string{},
			voice: map[string]string{}, lang: map[string]string{}, conv: map[string]string{}, convAt: map[string]time.Time{},
			lastFinal: map[string]sideFinal{}}
	})
	return e.specs
}

// noteForSpeculation remembers of a satellite's turn what the next run
// there builds on (decision 1).
func (e *Engine) noteForSpeculation(ctx context.Context, req Request, person, by string) {
	if req.Channel != config.ChannelVoice || req.DeviceID == "" || req.Speculative {
		return
	}
	s := e.spec()
	s.mu.Lock()
	was := satNote{Voice: s.voice[req.DeviceID], Lang: s.lang[req.DeviceID]}
	_, known := s.lang[req.DeviceID]
	s.mu.Unlock()
	if !known {
		// Read outside the lock: the side channel's handler takes it.
		was = e.readNote(ctx, req.DeviceID)
	}
	s.mu.Lock()
	now := was
	if by == prompt.ByVoice {
		now.Voice = person
	}
	now.Lang = req.Language
	s.voice[req.DeviceID], s.lang[req.DeviceID] = now.Voice, now.Lang
	s.conv[req.DeviceID], s.convAt[req.DeviceID] = req.ConversationID, e.clock()
	s.mu.Unlock()
	// Kept across a restart (docs/database.md): else the first run at each
	// satellite after it guesses nobody.
	if now != was {
		b, _ := json.Marshal(now)
		if err := e.store.SetKV(ctx, keySpeculation+req.DeviceID, string(b)); err != nil {
			e.log.Warn("could not keep the satellite's voice and language for speculative runs; kept in memory only",
				"device", req.DeviceID, "error", err)
		}
	}
}

// keySpeculation is the key family of what a satellite's last turn named:
// speculation.<device id> (docs/database.md).
const keySpeculation = "speculation."

// satNote is what Mira keeps per satellite for its runs: the person the
// voice named last, the language Home Assistant sent.
type satNote struct {
	Voice string `json:"voice,omitempty"`
	Lang  string `json:"lang,omitempty"`
}

// readNote is the satellite's note as kept; empty when there is none or it
// cannot be read (with a warning).
func (e *Engine) readNote(ctx context.Context, device string) satNote {
	var n satNote
	raw, err := e.store.GetKV(ctx, keySpeculation+device)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return n
	case err != nil:
		e.log.Warn("could not read the satellite's voice and language for speculative runs; the run guesses nobody",
			"device", device, "error", err)
		return n
	}
	if err := json.Unmarshal([]byte(raw), &n); err != nil {
		e.log.Warn("the satellite's kept voice and language are not understood; the run guesses nobody",
			"device", device, "value", excerpt.Of(raw), "error", err)
		return satNote{}
	}
	return n
}

// Speculate takes an event of the side channel and the satellite its turn
// belongs to ("" for none). It runs on the side channel's read loop: it
// starts and ends runs, never waits.
func (e *Engine) Speculate(ev sidechannel.Event, device string) {
	if device == "" {
		return
	}
	s := e.spec()
	switch ev.Kind {
	case sidechannel.Reading:
		if ev.AudioS < readingsFrom {
			e.log.Debug("reading of the wake word's tail left out", "side_turn", ev.Turn, "audio_s", ev.AudioS,
				"text", excerpt.Of(ev.Text))
			return
		}
		e.startRun(ev.Turn, ev.Rev, device, ev.Text)
	case sidechannel.ReadingStale:
		s.mu.Lock()
		r := s.runs[ev.Turn]
		s.mu.Unlock()
		if r != nil && r.rev == ev.Rev {
			e.endRun(r, "stale")
		}
	case sidechannel.TurnFinal:
		s.mu.Lock()
		r := s.runs[ev.Turn]
		s.final[ev.Turn] = ev.Text
		s.lastFinal[device] = sideFinal{turn: ev.Turn, at: e.clock()}
		s.mu.Unlock()
		if r == nil || r.text != ev.Text {
			r = e.startRun(ev.Turn, ev.Rev, device, ev.Text)
		}
		if r != nil {
			e.expire(r, keepAfterFinal)
		}
	}
}

// startRun starts a run, ending the side-channel turn's earlier one.
func (e *Engine) startRun(side string, rev int, device, text string) *specRun {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	s := e.spec()
	// A run lives at most keepAtMost; it is not one of the turns the
	// service waits for on its stop.
	ctx, cancel := context.WithCancel(context.Background())
	r := &specRun{side: side, rev: rev, device: device, text: text, started: e.clock(), cancel: cancel,
		changed: make(chan struct{})}
	s.mu.Lock()
	old := s.runs[side]
	if old != nil && old.isTaken() {
		s.mu.Unlock()
		cancel()
		return nil
	}
	s.runs[side] = r
	s.mu.Unlock()
	if old != nil {
		e.endRun(old, "replaced")
	}
	e.expire(r, keepAtMost)
	go e.run(ctx, r)
	return r
}

// expire ends a run after d unless a turn took it.
func (e *Engine) expire(r *specRun, d time.Duration) {
	t := clock.Or(e.timers).AfterFunc(d, func() {
		if !r.isTaken() {
			e.endRun(r, "expired")
		}
	})
	r.mu.Lock()
	if r.timer != nil {
		r.timer.Stop()
	}
	r.timer = t
	r.mu.Unlock()
}

// endRun ends a run and forgets it; the first reason counts.
func (e *Engine) endRun(r *specRun, why string) {
	r.mu.Lock()
	if r.ended == "" {
		r.ended = why
	}
	r.mu.Unlock()
	r.finish(why)
	r.cancel()
	r.mu.Lock()
	if r.timer != nil {
		r.timer.Stop()
	}
	r.mu.Unlock()
	s := e.spec()
	s.mu.Lock()
	if s.runs[r.side] == r {
		delete(s.runs, r.side)
		delete(s.final, r.side)
	}
	s.mu.Unlock()
	e.logRun(r, nil)
}

func (r *specRun) isTaken() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.taken
}

// finish marks the run over; the first reason counts.
func (r *specRun) finish(why string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.over {
		return
	}
	r.over, r.why = true, why
	close(r.changed)
	r.changed = make(chan struct{})
}

// add starts a round with its request's hash.
func (r *specRun) add(hash string, req llm.ChatRequest) *specRound {
	sr := &specRound{hash: hash, req: req, done: make(chan struct{})}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rounds = append(r.rounds, sr)
	close(r.changed)
	r.changed = make(chan struct{})
	return sr
}

// round waits for the run's round n: nil when the run is over without it.
func (r *specRun) round(ctx context.Context, n int) *specRound {
	for {
		r.mu.Lock()
		if n < len(r.rounds) {
			sr := r.rounds[n]
			r.mu.Unlock()
			return sr
		}
		if r.over {
			r.mu.Unlock()
			return nil
		}
		ch := r.changed
		r.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return nil
		}
	}
}

// requestHash is what decides whether a turn's round is a run's: the whole
// request as it goes to the model (decision 2).
func requestHash(req llm.ChatRequest) string {
	b, err := json.Marshal(req)
	if err != nil {
		return "" // never the same as another
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// run builds the turn Home Assistant will most likely send and runs its
// rounds while they only read (docs/spec/speculative-turns.md, 2).
func (e *Engine) run(ctx context.Context, r *specRun) {
	err := e.runRounds(ctx, r)
	var no errNoRun
	switch {
	case err == nil:
		r.finish("done")
		r.mu.Lock()
		rounds := len(r.rounds)
		r.mu.Unlock()
		// A trace that the run is waiting to be taken, nothing more to do.
		e.log.Debug("speculative run ready", "device", r.device, "text", excerpt.Of(r.text), "rounds", rounds)
	case ctx.Err() != nil:
		r.finish("ended")
	case errors.As(err, &no):
		e.log.Debug("no speculative run", "device", r.device, "text", excerpt.Of(r.text), "reason", no.reason)
		e.endRun(r, "skipped: "+no.reason)
	default:
		e.log.Info("speculative run failed", "device", r.device, "text", excerpt.Of(r.text), "error", err)
		e.endRun(r, "failed")
	}
}

func (e *Engine) runRounds(ctx context.Context, r *specRun) error {
	s := e.spec()
	s.mu.Lock()
	voice, lang, conv := s.voice[r.device], s.lang[r.device], s.conv[r.device]
	if e.clock().Sub(s.convAt[r.device]) > haConversationTimeout {
		conv = "" // Home Assistant starts a new conversation (decision 8)
	}
	_, known := s.lang[r.device]
	s.mu.Unlock()
	if !known {
		n := e.readNote(ctx, r.device)
		voice, lang = n.Voice, n.Lang
		s.mu.Lock()
		if _, known := s.lang[r.device]; !known {
			s.voice[r.device], s.lang[r.device] = n.Voice, n.Lang
		}
		s.mu.Unlock()
	}
	if conv == "" {
		conv = ulid.Make().String()
	}
	// The character of the satellite (docs/spec/characters.md, step 4): a
	// turn of another character does not take the run's rounds, its request
	// differs.
	req := Request{Channel: config.ChannelVoice, ConversationID: conv, DeviceID: r.device, Language: lang, Text: r.text,
		Character:   e.characterAtDevice(r.device),
		Speculative: true, Voice: voice}
	ctx, note := peek.With(ctx)
	person, personBy := "", ""
	if e.identify != nil {
		person, personBy = e.identify(ctx, req)
	}
	person, personBy = e.continued(req, person, personBy, nil) // speaker-id has not heard it yet
	snap := e.structure()
	area := snap.DeviceArea[req.DeviceID]
	own, place := belongsTo(req.Channel, req.ConversationID, person, area, snap.Private[area])
	var pre turnPre
	pre.messageText, pre.followedUp, pre.announced = e.messageContext(ctx, req.DeviceID)
	pre.thread = e.threadOf(ctx, req, pre.followedUp, pre.announced, area, snap)
	if pre.thread != "" {
		return errNoRun{"the turn runs in a thread"}
	}
	pre.own = own
	key := own
	ts := &tools.TurnState{SessionKey: key, Channel: req.Channel, UserText: req.Text, Person: person, Area: area,
		HoldsSummaries: true, DeviceID: req.DeviceID, Place: place, PersonBy: personBy, PersonName: e.nameOf(person)}
	ctx, _ = e.agents.Enter(ctx, agent.Spec{Name: config.ChannelAgent(req.Channel), Profile: agent.Conversation,
		Rights: agent.AllRights}, agent.CallContext{Origin: originOf(req), Person: person, Place: area, SessionKey: key,
		DeviceID: req.DeviceID, Rights: agent.AllRights}, ts)
	b, _, err := e.build(ctx, ts, req, snap, pre, e.clock(), true)
	if err != nil {
		return err
	}
	if left := note.Left(); len(left) > 0 {
		return errNoRun{"it would " + left[0]}
	}
	ctx = b.ctx
	msgs := b.built.Messages
	for round := 0; ; round++ {
		chatReq := e.chatRequestOn(b.modelName, req.Channel, msgs, b.built)
		chatReq.Tools = append(chatReq.Tools, e.skillTools(ctx, key)...)
		if round >= b.model.MaxToolRounds {
			chatReq.ToolChoice = "none"
		}
		sr := r.add(requestHash(chatReq), chatReq)
		release, ok := e.agents.TryAcquire(b.modelName, b.model, func() { e.endRun(r, "yielded") })
		if !ok {
			sr.err = errors.New("no free place at the model")
			close(sr.done)
			return errNoRun{"no free place at the model"}
		}
		began := e.clock()
		out, err := b.client.Chat(ctx, chatReq)
		release()
		sr.out, sr.err, sr.took = out, err, e.clock().Sub(began)
		close(sr.done)
		if err != nil {
			return err
		}
		msg := out.Message()
		msg.Role = llm.RoleAssistant
		msg.Content = stripThinking(msg.Content)
		if len(msg.ToolCalls) == 0 || round >= b.model.MaxToolRounds {
			return nil
		}
		ensureCallIDs(msg.ToolCalls, round)
		// The first call that does not only read ends the run after this
		// round (decision 3, 4).
		for _, call := range msg.ToolCalls {
			if spec, ok := e.tools.Lookup(call.Function.Name); !ok || !spec.ReadOnly {
				return nil
			}
		}
		msgs = append(msgs, msg)
		for _, call := range msg.ToolCalls {
			result := e.runTool(ctx, ts, call, b.model)
			msgs = append(msgs, llm.Message{Role: llm.RoleTool, ToolCallID: call.ID, Name: call.Function.Name, Content: result})
		}
		// As a streamed voice turn does: the round's text was spoken.
		if said := strings.TrimSpace(msg.Content); said != "" {
			msgs[len(msgs)-1].Content += fmt.Sprintf(e.texts(ctx).alreadySaid, said)
		}
	}
}

// adoption is a turn's use of a run.
type adoption struct {
	run    *specRun
	taken  int
	waited time.Duration
	// ran is the model's time of the taken rounds in the run; began is when
	// the turn began (decision 9).
	ran   time.Duration
	began time.Time
	// differed is the round whose request was not the run's, -1 for none.
	differed int
}

// takeRound is the run's answer for the turn's round n with this request,
// if a run of its satellite has the same request (docs/spec/speculative-
// turns.md, 3). At round 0 the turn waits until each run of its satellite
// has built its first request.
func (e *Engine) takeRound(ctx context.Context, a *adoption, req Request, n int, chatReq llm.ChatRequest) (*llm.ChatResponse, bool) {
	if req.Channel != config.ChannelVoice || req.DeviceID == "" || req.Speculative {
		return nil, false
	}
	if n > 0 && a.run == nil {
		return nil, false
	}
	hash := ""
	began := e.clock()
	if n == 0 {
		s := e.spec()
		s.mu.Lock()
		var runs []*specRun
		for _, r := range s.runs {
			if r.device == req.DeviceID {
				runs = append(runs, r)
			}
		}
		s.mu.Unlock()
		if len(runs) == 0 {
			return nil, false
		}
		hash = requestHash(chatReq)
		for _, r := range runs {
			sr := r.round(ctx, 0)
			if sr != nil && sr.hash != hash {
				e.logDiffer(r, 0, sr.req, chatReq)
			}
			if sr != nil && sr.hash == hash && a.run == nil {
				r.mu.Lock()
				r.taken = true
				r.mu.Unlock()
				a.run = r
				continue
			}
			e.endRun(r, "no_match")
		}
		if a.run == nil {
			return nil, false
		}
	}
	r := a.run
	sr := r.round(ctx, n)
	if sr == nil {
		return nil, false
	}
	if hash == "" {
		hash = requestHash(chatReq)
	}
	if sr.hash != hash {
		a.differed = n
		e.logDiffer(r, n, sr.req, chatReq)
		return nil, false
	}
	select {
	case <-sr.done:
	case <-ctx.Done():
		return nil, false
	}
	if sr.err != nil {
		return nil, false
	}
	a.taken++
	a.waited += e.clock().Sub(began)
	a.ran += sr.took
	return sr.out, true
}

// sideTurnAt is the side-channel turn whose final transcript came last at
// the device, at most keepAfterFinal before the turn began; "" for none
// (decision 9).
func (e *Engine) sideTurnAt(device string, began time.Time) string {
	if device == "" {
		return ""
	}
	s := e.spec()
	s.mu.Lock()
	f, ok := s.lastFinal[device]
	s.mu.Unlock()
	if !ok || began.Sub(f.at) > keepAfterFinal {
		return ""
	}
	return f.turn
}

// doneWith ends a turn's run: its log line and its place.
func (e *Engine) doneWith(a *adoption) {
	if a.run == nil {
		return
	}
	r := a.run
	r.finish("taken")
	r.cancel()
	s := e.spec()
	s.mu.Lock()
	if s.runs[r.side] == r {
		delete(s.runs, r.side)
		delete(s.final, r.side)
	}
	s.mu.Unlock()
	e.logRun(r, a)
}

// logRun writes the run's one line (docs/spec/speculative-turns.md, 3); a is
// the turn that took it, nil for none.
func (e *Engine) logRun(r *specRun, a *adoption) {
	r.mu.Lock()
	if r.logged {
		r.mu.Unlock()
		return
	}
	r.logged = true
	why, rounds, how := r.ended, len(r.rounds), r.why
	if r.taken {
		why = "taken"
	}
	r.mu.Unlock()
	attrs := []any{"side_turn", r.side, "rev", r.rev, "device", r.device, "text", excerpt.Of(r.text), "ended", why,
		"rounds", rounds, "rounds_ended", how, "ms", e.clock().Sub(r.started).Milliseconds()}
	if why == "taken" && a != nil {
		attrs = append(attrs, "rounds_taken", a.taken, "waited_ms", a.waited.Milliseconds(),
			"run_round_ms", a.ran.Milliseconds(), "saved_ms", (a.ran - a.waited).Milliseconds(),
			"lead_ms", a.began.Sub(r.started).Milliseconds())
		if a.differed >= 0 {
			attrs = append(attrs, "differed_at_round", a.differed)
		}
	}
	e.log.Info("speculation", attrs...)
}

// peekSession is a run's session and history: read, not opened (an expired
// one is empty), and no run where the turn would compact (decision 5).
func (e *Engine) peekSession(ctx context.Context, key string, req Request, area string) (store.Session, []llm.Message, error) {
	sess := store.Session{Key: key, Channel: string(req.Channel), ConversationID: req.ConversationID,
		DeviceID: req.DeviceID, AreaID: area, Language: req.Language}
	got, err := e.store.GetSession(ctx, key)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return sess, nil, nil
	case err != nil:
		return store.Session{}, nil, err
	case got.ExpiresAt.Before(e.clock()):
		return sess, nil, nil
	}
	if got.ThreadID != "" {
		return store.Session{}, nil, errNoRun{"the conversation is linked to a thread"}
	}
	sess.ThreadID = got.ThreadID
	history, _, err := e.history(ctx, key, "")
	if err != nil {
		return store.Session{}, nil, err
	}
	stored, err := e.store.ChatMessages(ctx, key)
	if err != nil {
		return store.Session{}, nil, err
	}
	if turnStarts(stored) >= e.cfg.Sessions.MaxTurns {
		return store.Session{}, nil, errNoRun{"the history is due for compaction"}
	}
	return sess, history, nil
}

// peekLang is the turn's language as languages.Turn finds it, without
// remembering the language sent.
func (e *Engine) peekLang(ctx context.Context, sent, person string) i18n.Lang {
	if l, err := i18n.Parse(sent); sent != "" && err == nil {
		return l
	}
	// Without a language sent, Turn remembers nothing.
	return e.languages.Turn(ctx, "", "", person)
}

// logDiffer says where a turn's request differs from its run's
// (docs/spec/speculative-turns.md, 3): the first message that differs, with
// both texts from where they part, or the tools or the settings.
func (e *Engine) logDiffer(r *specRun, round int, run, turn llm.ChatRequest) {
	attrs := []any{"side_turn", r.side, "device", r.device, "round", round}
	switch {
	case len(run.Messages) != len(turn.Messages):
		attrs = append(attrs, "where", "messages", "run_messages", len(run.Messages), "turn_messages", len(turn.Messages))
	default:
		for i := range run.Messages {
			a, b := mustJSON(run.Messages[i]), mustJSON(turn.Messages[i])
			if a == b {
				continue
			}
			at := 0
			for at < len(a) && at < len(b) && a[at] == b[at] {
				at++
			}
			from := max(0, at-40)
			for from > 0 && !utf8.RuneStart(a[from]) {
				from--
			}
			attrs = append(attrs, "where", fmt.Sprintf("message %d (%s)", i, run.Messages[i].Role),
				"run", excerpt.Of(a[from:]), "turn", excerpt.Of(b[from:]))
			break
		}
	}
	if len(attrs) == 6 {
		run.Messages, turn.Messages = nil, nil
		attrs = append(attrs, "where", "tools or settings", "run", excerpt.Of(mustJSON(run)), "turn", excerpt.Of(mustJSON(turn)))
	}
	e.log.Info("speculation request differed", attrs...)
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(b)
}
