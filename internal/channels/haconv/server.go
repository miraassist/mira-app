// Package haconv is the HTTP API the Home Assistant integration talks to. The
// integration is a pure forwarder: it posts what the satellite heard and
// speaks what comes back.
package haconv

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/channels/telegram"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/ha/updates"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/mailcal"
	"github.com/miraassist/mira-app/internal/places"
	"github.com/miraassist/mira-app/internal/question"
	"github.com/miraassist/mira-app/internal/releasewatch"
	"github.com/miraassist/mira-app/internal/removal"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tasks"
	"github.com/miraassist/mira-app/internal/trace"
	"github.com/miraassist/mira-app/internal/watch"
)

// Conversation is the part of the engine the API needs.
type Conversation interface {
	Handle(ctx context.Context, req conversation.Request) (conversation.Response, error)
}

// HealthCheck reports the state of one dependency.
type HealthCheck func(ctx context.Context) error

type Options struct {
	// Characters are the characters of the running configuration, for the
	// status (docs/spec/characters.md).
	Characters func() []config.Character
	// AITaskModels are the models of the running configuration, for the
	// status (docs/spec/generation-tasks.md, decision 4); Evaluate asks a
	// decision model (docs/spec/decision-models.md, decision 11), Generate a
	// generation model. Without them no POST /v1/evaluate, /v1/generate.
	AITaskModels func() []StatusModel
	Evaluate     Evaluate
	Generate     Generate
	// Eval is eval mode (docs/spec/evals.md): answers carry their trace,
	// and POST /v1/eval/reset empties Mira's state between scenarios.
	Eval bool
	// EvalRoutines takes a scenario's routine dossiers at the eval's reset
	// (nil: none, the search runs).
	EvalRoutines func(ctx context.Context, dossiers json.RawMessage) error
	Token        string
	// HATokenRepair: Mira's Home Assistant token came from the integration's
	// setup, so a refused token is reported in /v1/status for the
	// integration's repair; a token from mira.yaml is not the integration's
	// to replace (docs/spec/ha-api.md, decision 11).
	HATokenRepair bool
	Conversation  Conversation
	Store         *store.Store
	// Checks are run by /v1/health. A failing check makes the service
	// "degraded", not down: it still answers, just with less.
	Checks  map[string]HealthCheck
	Version string
	// InstanceID identifies this service; the integration uses it as the
	// config entry's unique id.
	InstanceID string
	Logger     *slog.Logger
	// Persons returns the valid personal receivers of a message. A function,
	// because the web UI can change them while the service runs.
	Persons func() map[string]config.Person
	// Places are the parts of the house a message can go to
	// (docs/spec/room-receiver.md); nil: none, only the house and persons.
	Places func() places.Places
	// Ask is mira.ask (docs/spec/automation-question.md); nil: no route.
	Ask func(ctx context.Context, r question.Request, source string) (question.Asked, error)
	// TurnTimeout bounds one conversation request.
	TurnTimeout time.Duration
	// Tasks serves mira.assess and mira.decide.
	Tasks Tasks
	// HAUser returns the service's Home Assistant user id, which the
	// integration lets manage Mira's automations; "" when unknown.
	HAUser func(ctx context.Context) string
	// Problems are what did not start and why, in plain words; the
	// integration shows them as repairs.
	Problems func() []Problem
	// RepairLang is Home Assistant's server language, the repairs' (decision
	// 14 of docs/spec/i18n.md); nil: the problems come without title and
	// description.
	RepairLang func() i18n.Lang
	// CallNote is what a turn of an urgent call's conversation gets in its
	// extra context (docs/spec/urgent-calls.md, decision 10); "" for any
	// other. Nil: nothing.
	CallNote func(conversationID string) string
	// Cleanup deletes Mira's automations, skill scripts and blueprints in
	// Home Assistant when the integration is removed
	// (docs/spec/removal.md); an error is Home Assistant not connected, and
	// nothing was deleted. Nil: the route answers 404.
	Cleanup func(ctx context.Context) (removal.Result, error)
	// Diagnostics is the diagnostics file (docs/spec/diagnostics.md); nil:
	// the route answers 404, as a service before it.
	Diagnostics func(ctx context.Context) any
	// ExposedHash is a fingerprint of the list of entities exposed to Assist
	// that the integration last sent ("" if none), so it can see whether
	// the service has the current one.
	ExposedHash func(ctx context.Context) string
	// IntegrationVersions gets the integration's version (its header
	// X-Mira-Integration, docs/spec/versions.md) and Music Assistant's (the
	// parameter music_assistant) from its status call, "" for one it did not
	// name (docs/spec/usage-reports.md, decision 21), and Mira FRITZ!Box's
	// (the parameter fritz, docs/spec/bulletins.md, step 9); only the
	// integration's own call is heard.
	IntegrationVersions func(integration, musicAssistant, fritz string)
	// Recorder gets how long Home Assistant's recorder keeps, as the
	// integration sends it with its status call; "" for what it does not send
	// (docs/spec/routines.md, step 8). Called before Problems, so the repair
	// of the same answer follows it. Nil: nobody wants it.
	Recorder func(keepDays, autoPurge, oldest string)
	// RunsAsApp: the service is the HA app (docs/spec/service-update.md,
	// decision 5); LatestRelease the newest release read from GitHub, nil
	// when none is read or none is asked for.
	RunsAsApp     bool
	LatestRelease func() (releasewatch.Release, bool)
	// Inbox takes Paperless's webhooks (docs/spec/inbox.md) at InboxPath,
	// checking its own token; nil answers 404 there.
	Inbox http.Handler
	// MailInbox takes the mails of the inbox's IMAP devices ("Postfach
	// anna") at /v1/mail and answers at once; nil passes none
	// (docs/spec/inbox.md, step 6).
	MailInbox MailInbox
	// Mail is the mail calendar (docs/spec/mail-calendar.md); nil turns
	// POST /v1/mail off.
	Mail Mail
	// Agents runs the agents Home Assistant calls (mira.agent); nil turns
	// /v1/agent off.
	Agents Agents
	// StartSkill starts a skill's thread from Home Assistant (mira.agent
	// with skill, docs/spec/remote-agents.md, F): its id, or an error; a
	// SkillRefused is the caller's (400).
	StartSkill func(ctx context.Context, skill, request, receiver string) (string, error)
	// Rooms are the areas that are rooms (with a satellite) now, for
	// PUT /v1/rooms/{area}/quiet_mode (docs/spec/room-quiet.md); nil turns
	// the route off.
	Rooms func() []string
	// RunJob queues a scheduled job as "run now" (mira.run_job,
	// docs/spec/run-job.md); ErrJobUnknown and ErrJobRunning as named,
	// any other error is the job's issue. nil turns /v1/jobs off.
	RunJob func(skill, job string) error
	// Backup writes Mira's snapshot for Home Assistant's backup, Restore
	// puts one in place (docs/spec/backup.md); nil turns them off.
	Backup func(ctx context.Context, w io.Writer) error
	// Logins are the skills' connections (docs/spec/oauth.md); nil for an
	// service without them, whose /v1/oauth is then missing.
	Logins  Logins
	Restore func(ctx context.Context, r io.Reader) (any, error)
	// Restored runs once a restore's answer is written: Mira starts anew
	// then, not after a wait.
	Restored func()
	// HA is Mira's connection to Home Assistant, for /v1/ha/…
	// (docs/spec/ha-api.md); nil when Mira runs without it (503 there).
	HA HA
}

// RefusedError is a restore that was refused, with the reason for the user;
// nothing was changed.
type RefusedError interface {
	error
	Refused() bool
}

// InboxPath is where Paperless's webhook posts (inbox.Path).
const InboxPath = "/v1/inbox/paperless"

// Mail takes the mails the integration passes on.
type Mail interface {
	// AppNames are the mail applications, for /v1/status (mail_apps).
	AppNames() []string
	Handle(ctx context.Context, m mailcal.Mail) (mailcal.Outcome, error)
}

// MailInbox is Mira's inbox for mails.
type MailInbox interface {
	// Owns says whether a mail of this IMAP device is the inbox's.
	Owns(entry string) bool
	// EnqueueMail queues a mail for reading; false when it is queued or
	// asked about already.
	EnqueueMail(ctx context.Context, m mailcal.Mail) bool
}

// MailInboxApp is the inbox's name in /v1/status (inbox_apps).
const MailInboxApp = "postfach"

// Problem is something that did not start: a skill with a wrong setting.
type Problem struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	// Text is the problem in Mira's language, for an integration that does
	// not know Kind.
	Text string `json:"text"`
	// Kind and Args, when set, let the integration write the problem in the
	// user's language (docs/spec/urgent-calls.md, The repair): which case,
	// and the words it names besides Name. Optional both ways.
	Kind string            `json:"kind,omitempty"`
	Args map[string]string `json:"args,omitempty"`
	// Title and Description are the whole repair in Home Assistant's
	// server language (docs/spec/i18n.md, decision 14), which a newer
	// integration shows as they come; optional both ways.
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
}

// Tasks judges for automations (package tasks).
type Tasks interface {
	Assess(ctx context.Context, r tasks.Request) (tasks.Verdict, error)
	Decide(ctx context.Context, r tasks.Request) (tasks.Decision, error)
	// Check is mira.check (docs/spec/group-watch.md, C2).
	Check(ctx context.Context, c tasks.CheckCall) (tasks.CheckAnswer, error)
}

type Server struct {
	opts Options
	log  *slog.Logger
	mux  *api.Mux
	// haRefused: Home Assistant refused Mira's token on a route to Home
	// Assistant, and no later call there was accepted (docs/spec/ha-api.md,
	// decision 10); /v1/status reports it for the integration's repair.
	haRefused atomic.Bool
}

// Mux is the integration's routes, for the service's mux and its
// description (docs/spec/openapi.md).
func (s *Server) Mux() *api.Mux { return s.mux }

func New(opts Options) *Server {
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.TurnTimeout == 0 {
		opts.TurnTimeout = 60 * time.Second
	}
	s := &Server{opts: opts, log: opts.Logger.With("component", "http"), mux: api.NewMux()}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// The inbox has a token of its own, and only it opens it; the service's
	// token does not (docs/spec/inbox.md, step 1).
	if r.URL.Path == InboxPath {
		if s.opts.Inbox == nil {
			writeError(w, http.StatusNotFound, "the inbox is off: the skill postfach is not loaded")
			return
		}
		s.opts.Inbox.ServeHTTP(w, r)
		return
	}
	if s.opts.Token != "" {
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.opts.Token)) != 1 {
			writeError(w, http.StatusUnauthorized, "missing or wrong bearer token")
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

// Health is GET /v1/health: the service's state ("ok", "degraded"), its
// version and id, each dependency's check ("ok" or its error), and the Home
// Assistant user of Mira's token when it is known.
type Health struct {
	Checks   map[string]string `json:"checks"`
	HAUserID string            `json:"ha_user_id,omitempty"`
	ID       string            `json:"id"`
	// MinIntegration is the oldest integration the service works with
	// (docs/spec/versions.md, decision 4); an older service sends none.
	MinIntegration string `json:"min_integration"`
	Status         string `json:"status"`
	Version        string `json:"version"`
}

// StatusCharacter is a character as the integration needs it: no persona.
type StatusCharacter struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// TelegramBot is the config entry id of its Telegram bot in Home
	// Assistant (docs/spec/characters.md, decision 18); absent: none, and
	// an older service never sends it.
	TelegramBot string `json:"telegram_bot,omitempty"`
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	// real time: a bound of a request of the integration or of a turn; no test waits for it
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	checks := map[string]string{}
	status := "ok"
	for name, check := range s.opts.Checks {
		if err := check(ctx); err != nil {
			checks[name] = err.Error()
			status = "degraded"
		} else {
			checks[name] = "ok"
		}
	}
	out := Health{Status: status, Version: s.opts.Version, MinIntegration: updates.MinIntegration, ID: s.opts.InstanceID, Checks: checks}
	if s.opts.HAUser != nil {
		out.HAUserID = s.opts.HAUser(ctx)
	}
	writeJSON(w, http.StatusOK, out)
}

// assess serves mira.assess: judge, maybe notify, answer the verdict.
func (s *Server) assess(w http.ResponseWriter, r *http.Request) {
	if s.opts.Tasks == nil {
		writeError(w, http.StatusServiceUnavailable, "tasks need Home Assistant")
		return
	}
	var req tasks.Request
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	v, err := s.opts.Tasks.Assess(r.Context(), req)
	if err != nil {
		s.log.Error("assess failed", "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// decide serves mira.decide: a yes/no answer, no message.
func (s *Server) decide(w http.ResponseWriter, r *http.Request) {
	if s.opts.Tasks == nil {
		writeError(w, http.StatusServiceUnavailable, "tasks need Home Assistant")
		return
	}
	var req tasks.Request
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	d, err := s.opts.Tasks.Decide(r.Context(), req)
	if err != nil {
		s.log.Error("decide failed", "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, d)
}

type conversationRequest struct {
	Text           string `json:"text"`
	ConversationID string `json:"conversation_id"`
	DeviceID       string `json:"device_id"`
	Language       string `json:"language"`
	AgentID        string `json:"agent_id"`
	// ExtraSystemPrompt is what HA passes for start_conversation and similar
	// flows. It only ever reaches layer 7.
	ExtraSystemPrompt string `json:"extra_system_prompt"`
	// UserID is the signed-in HA user (the app, its chat); satellites
	// send none.
	UserID string `json:"user_id"`
	// Channel is "voice" (default: satellites and the HA chat) or
	// "telegram": a chat of HA's Telegram integration, passed on by the
	// integration's adapter (docs/spec/channels.md).
	Channel string `json:"channel"`
	// Person is who writes on a messenger: the integration matched the
	// chat to a person's channels. Trusted, like everything that comes with
	// the token.
	Person string `json:"person"`
	// Character is the character whose agent in Home Assistant handles the
	// turn (docs/spec/characters.md); absent is Mira herself, and an older
	// integration sends none.
	Character string `json:"character"`
	// Stream asks for the answer while it is written. For voice one JSON
	// line per piece ({"delta": "…"}) and per tool call as it starts
	// ({"tool_call": {id, name, arguments}}) and ends ({"tool_result": {id,
	// name, result}}) (docs/spec/streaming.md); for Telegram drafts
	// ({"draft": html}) at the end of each sentence and complete parts
	// ({"part": html}) (docs/spec/telegram-streaming.md). Then a last line
	// with the whole answer as without it. An older service ignores it, and
	// one before Telegram's stream streams only voice.
	Stream bool `json:"stream"`
}

type conversationResponse struct {
	Text                 string `json:"text"`
	ConversationID       string `json:"conversation_id"`
	ContinueConversation bool   `json:"continue_conversation"`
	// HTML is the answer for Telegram: Telegram's HTML, split into
	// messages it accepts.
	HTML []string `json:"html,omitempty"`
	// Trace is what happened in the turn, in eval mode only.
	Trace []trace.Event `json:"trace,omitempty"`
}

func (s *Server) conversation(w http.ResponseWriter, r *http.Request) {
	var req conversationRequest
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeError(w, http.StatusBadRequest, "text is required")
		return
	}
	// real time: a bound of a request of the integration or of a turn; no test waits for it
	ctx, cancel := context.WithTimeout(r.Context(), s.opts.TurnTimeout)
	defer cancel()
	channel := config.ChannelVoice
	switch req.Channel {
	case "", string(config.ChannelVoice):
	case string(config.ChannelTelegram):
		channel = config.ChannelTelegram
	default:
		writeError(w, http.StatusBadRequest, "channel must be voice or telegram")
		return
	}
	creq := conversation.Request{
		Channel: channel, ConversationID: req.ConversationID, DeviceID: req.DeviceID,
		Language: req.Language, Text: req.Text, Extra: req.ExtraSystemPrompt, HAUser: req.UserID,
		Person: req.Person, Character: strings.TrimSpace(req.Character),
	}
	if s.opts.CallNote != nil {
		if note := s.opts.CallNote(req.ConversationID); note != "" {
			creq.Extra = strings.TrimSpace(creq.Extra + "\n\n" + note)
		}
	}
	var lines *lineWriter
	if req.Stream && channel == config.ChannelTelegram {
		lines = &lineWriter{w: w}
		creq.Stream = (&telegramStream{lines: lines}).piece
	}
	if req.Stream && channel == config.ChannelVoice {
		lines = &lineWriter{w: w}
		creq.Stream = func(p conversation.Piece) {
			switch {
			case p.Tool == nil:
				lines.write(map[string]string{"delta": p.Text})
			case !p.Tool.Done:
				lines.write(map[string]any{"tool_call": map[string]string{
					"id": p.Tool.ID, "name": p.Tool.Name, "arguments": p.Tool.Arguments}})
			default:
				lines.write(map[string]any{"tool_result": map[string]string{
					"id": p.Tool.ID, "name": p.Tool.Name, "result": p.Tool.Result}})
			}
		}
	}
	resp, err := s.opts.Conversation.Handle(ctx, creq)
	if say := conversation.SayOf(err); say != "" {
		// The model failed for its key or its address: Mira says so
		// (docs/spec/models.md, When a model fails); the engine logged it.
		resp, err = conversation.Response{Text: say, ConversationID: creq.ConversationID}, nil
	}
	if err != nil && ctx.Err() != nil {
		// Home Assistant ended the turn and is gone; the engine logged how
		// far it got (docs/spec/streaming.md, ways to interrupt).
		return
	}
	if err != nil {
		s.log.Error("conversation failed", "error", err)
		if lines.started() {
			lines.write(map[string]string{"error": "the service could not answer"})
			return
		}
		writeError(w, http.StatusBadGateway, "the service could not answer")
		return
	}
	out := conversationResponse{
		Text: resp.Text, ConversationID: resp.ConversationID, ContinueConversation: resp.ContinueConversation,
		Trace: resp.Trace,
	}
	if channel == config.ChannelTelegram {
		for _, part := range telegram.Split(resp.Text, telegram.MaxMessageLen) {
			out.HTML = append(out.HTML, telegram.ToHTML(part))
		}
	}
	if lines != nil {
		lines.write(out)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// lineWriter writes a streamed answer, one JSON object per line, each sent
// at once. The status and type go out with the first line, so a turn that
// fails before it still answers with an error status.
type lineWriter struct {
	w     http.ResponseWriter
	begun bool
}

func (l *lineWriter) write(v any) {
	if !l.begun {
		l.w.Header().Set("Content-Type", "application/x-ndjson")
		l.w.WriteHeader(http.StatusOK)
		l.begun = true
	}
	_ = json.NewEncoder(l.w).Encode(v)
	if f, ok := l.w.(http.Flusher); ok {
		f.Flush()
	}
}

func (l *lineWriter) started() bool { return l != nil && l.begun }

// EvalReset is POST /v1/eval/reset's body: the facts a scenario starts
// with; the body may be empty.
type EvalReset struct {
	Facts []EvalFact `json:"facts"`
	// RoutineDossiers are the dossiers routine_dossiers gives instead of
	// searching the house (docs/spec/evals.md, Routines); none: it searches.
	RoutineDossiers json.RawMessage `json:"routine_dossiers,omitempty"`
	// TalkingPoints are open talking points a scenario starts with, due now
	// for three days (docs/spec/getting-to-know.md).
	TalkingPoints []EvalTalkingPoint `json:"talking_points,omitempty"`
	// LearningLog are rows of the learning log a scenario starts with, at
	// the reset's time (docs/spec/getting-to-know.md, step 8).
	LearningLog []EvalLearningRow `json:"learning_log,omitempty"`
}

// EvalLearningRow is one row of the learning log; Source is "turn"
// (default) or "thread", whose Said is the thread's summary.
type EvalLearningRow struct {
	Owner  string `json:"owner"`
	Source string `json:"source,omitempty"`
	Said   string `json:"said"`
	Answer string `json:"answer,omitempty"`
	Did    string `json:"did,omitempty"`
}

// EvalTalkingPoint is one talking point of a person; Source is "told" or
// "curiosity" (default told).
type EvalTalkingPoint struct {
	Owner  string `json:"owner"`
	Line   string `json:"line"`
	Source string `json:"source,omitempty"`
}

// EvalFact is one fact; without an owner it is the house's. Presumed makes
// it one of Mira's presumptions (docs/spec/getting-to-know.md, decision 16).
type EvalFact struct {
	Owner    string `json:"owner"`
	Text     string `json:"text"`
	Presumed bool   `json:"presumed,omitempty"`
}

// Done is an answer that says what happened: "reset".
type Done struct {
	Status string `json:"status"`
}

// evalReset empties Mira's state between eval scenarios (conversations,
// threads, memory, messages) and puts in the facts a scenario starts with.
// Only in eval mode.
func (s *Server) evalReset(w http.ResponseWriter, r *http.Request) {
	var req EvalReset
	if r.ContentLength != 0 {
		if err := decode(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	ctx := r.Context()
	if err := s.opts.Store.ResetForEval(ctx); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i, f := range req.Facts {
		owner := f.Owner
		if owner == "" {
			owner = store.OwnerHouse
		}
		fact := store.Fact{ID: fmt.Sprintf("eval-%d", i), Text: f.Text, Owner: owner, Author: "eval"}
		if f.Presumed {
			fact.Author, fact.Certainty = store.AuthorMira, store.CertaintyPresumed
		}
		if _, err := s.opts.Store.SaveFact(ctx, fact); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	for i, tp := range req.TalkingPoints {
		src := tp.Source
		if src == "" {
			src = store.TalkingPointTold
		}
		now := s.opts.Store.Now()
		if err := s.opts.Store.ApplyLearned(ctx, store.Learned{Person: tp.Owner, TalkingPoints: []store.TalkingPoint{{
			ID: fmt.Sprintf("eval-tp-%d", i), Line: tp.Line, Source: src, From: now.Add(-time.Minute), Until: now.Add(72 * time.Hour)}}}); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	for _, row := range req.LearningLog {
		src := row.Source
		if src == "" {
			src = store.LearningSourceTurn
		}
		if err := s.opts.Store.AddLearningRow(ctx, store.LearningRow{At: s.opts.Store.Now(), Person: row.Owner, Source: src,
			Channel: "voice", Said: row.Said, Answer: row.Answer, Did: row.Did}); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if s.opts.EvalRoutines != nil {
		if err := s.opts.EvalRoutines(ctx, req.RoutineDossiers); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	writeJSON(w, http.StatusOK, Done{Status: "reset"})
}

// resetter starts a conversation afresh ("/neu" on Telegram).
type resetter interface {
	ResetSession(ctx context.Context, ch config.Channel, conversationID string) error
}

// ConversationReset is POST /v1/conversation/reset's body: the channel
// (telegram or voice) and the conversation.
type ConversationReset struct {
	Channel        string `json:"channel"`
	ConversationID string `json:"conversation_id"`
}

// ResetDone is POST /v1/conversation/reset's answer.
type ResetDone struct {
	Reset bool `json:"reset"`
}

func (s *Server) resetConversation(w http.ResponseWriter, r *http.Request) {
	var req ConversationReset
	if err := decode(r, &req); err != nil || req.ConversationID == "" {
		writeError(w, http.StatusBadRequest, `body must be {"channel", "conversation_id"}`)
		return
	}
	reset, ok := s.opts.Conversation.(resetter)
	if !ok || (req.Channel != string(config.ChannelTelegram) && req.Channel != string(config.ChannelVoice)) {
		writeError(w, http.StatusBadRequest, "cannot reset that conversation")
		return
	}
	if err := reset.ResetSession(r.Context(), config.Channel(req.Channel), req.ConversationID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ResetDone{Reset: true})
}

// Status is GET /v1/status: what waits, quiet mode, the problems the
// integration shows as repairs, the version, and the lists the integration
// checks against Home Assistant.
type Status struct {
	// ExposedHash is the fingerprint of the entities exposed to Assist;
	// present whenever the service keeps that list.
	ExposedHash *string `json:"exposed_hash,omitempty"`
	// HATokenRefused: Home Assistant refused Mira's token on a route to
	// Home Assistant (docs/spec/ha-api.md, decision 10); absent when not.
	HATokenRefused  bool      `json:"ha_token_refused,omitempty"`
	InboxApps       []string  `json:"inbox_apps"`
	MailApps        []string  `json:"mail_apps"`
	PendingMessages int       `json:"pending_messages"`
	Problems        []Problem `json:"problems"`
	QuietMode       bool      `json:"quiet_mode"`
	// QuietRooms are the rooms (area ids) in quiet mode of their own
	// (docs/spec/room-quiet.md, decision 6); an older service sends none.
	QuietRooms []string `json:"quiet_rooms"`
	// MinIntegration is the oldest integration the service works with
	// (docs/spec/versions.md, decision 4); an older service sends none.
	MinIntegration string `json:"min_integration"`
	Version        string `json:"version"`
	// Characters are Mira's characters beside herself, one agent each in
	// Home Assistant (docs/spec/characters.md); an older service sends none.
	Characters []StatusCharacter `json:"characters"`
	// AITaskModels are offered as ai_task entities, each with the features
	// of its kind (docs/spec/generation-tasks.md, decision 4); an older
	// service sends none.
	AITaskModels []StatusModel `json:"ai_task_models"`
	// RunsAsApp, LatestVersion and LatestRelease show a newer service in
	// Home Assistant (docs/spec/service-update.md, step 5); an older
	// service sends none of them.
	RunsAsApp     bool           `json:"runs_as_app,omitempty"`
	LatestVersion string         `json:"latest_version,omitempty"`
	LatestRelease *StatusRelease `json:"latest_release,omitempty"`
}

// StatusRelease is the newest release's title and page.
type StatusRelease struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	if c, ok := access.CallerFrom(r.Context()); ok && c.Integration() {
		q := r.URL.Query()
		if s.opts.IntegrationVersions != nil {
			s.opts.IntegrationVersions(r.Header.Get(headerIntegration), q.Get("music_assistant"), q.Get("fritz"))
		}
		if s.opts.Recorder != nil {
			s.opts.Recorder(q.Get("recorder_keep_days"), q.Get("recorder_auto_purge"), q.Get("recorder_oldest"))
		}
	}
	pending, err := s.opts.Store.CountPendingMessages(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	quiet, err := s.opts.Store.GetBool(r.Context(), store.KeyQuietMode, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	quietRooms, err := s.opts.Store.QuietRooms(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	problems := []Problem{}
	if s.opts.Problems != nil {
		problems = append(problems, s.opts.Problems()...)
	}
	if s.opts.RepairLang != nil {
		l := s.opts.RepairLang()
		for i := range problems {
			problems[i] = problems[i].Whole(l)
		}
	}
	// version lets the integration say when it and the service do not match
	// (docs/spec/versions.md).
	status := Status{PendingMessages: pending, QuietMode: quiet, QuietRooms: quietRooms, Problems: problems, Version: s.opts.Version,
		MinIntegration: updates.MinIntegration,
		HATokenRefused: s.opts.HATokenRepair && s.haRefused.Load()}
	if s.opts.ExposedHash != nil {
		hash := s.opts.ExposedHash(r.Context())
		status.ExposedHash = &hash
	}
	apps := []string{}
	if s.opts.Mail != nil {
		apps = append(apps, s.opts.Mail.AppNames()...)
	}
	status.MailApps = apps
	// The inbox needs no calendar, so it has a list of its own: the
	// integration's repair for a missing calendar stays with mail_apps
	// (docs/spec/inbox.md, step 6).
	inboxApps := []string{}
	if s.opts.MailInbox != nil {
		inboxApps = append(inboxApps, MailInboxApp)
	}
	status.InboxApps = inboxApps
	status.Characters = []StatusCharacter{}
	if s.opts.Characters != nil {
		for _, c := range s.opts.Characters() {
			status.Characters = append(status.Characters, StatusCharacter{ID: c.ID, Name: c.Name, TelegramBot: strings.TrimSpace(c.TelegramBot)})
		}
	}
	status.AITaskModels = []StatusModel{}
	if s.opts.AITaskModels != nil {
		status.AITaskModels = append(status.AITaskModels, s.opts.AITaskModels()...)
	}
	status.RunsAsApp = s.opts.RunsAsApp
	if s.opts.LatestRelease != nil {
		if rel, ok := s.opts.LatestRelease(); ok {
			status.LatestVersion = rel.Version
			status.LatestRelease = &StatusRelease{Title: rel.Title, URL: rel.URL}
		}
	}
	writeJSON(w, http.StatusOK, status)
}

// MailQueued is POST /v1/mail's answer (202) for a mail of the inbox:
// whether it was queued for reading.
type MailQueued struct {
	Queued bool `json:"queued"`
}

// mail takes one mail of an IMAP entry and keeps its calendar entry. The
// answer says what the mail did; it waits for the model.
func (s *Server) mail(w http.ResponseWriter, r *http.Request) {
	var m mailcal.Mail
	if err := decode(r, &m); err != nil || strings.TrimSpace(m.Entry) == "" {
		writeError(w, http.StatusBadRequest, `body must be {"entry", "sender", "subject", "date", "text"}`)
		return
	}
	// A mail of the inbox is answered at once and read afterwards
	// (docs/spec/inbox.md, step 6).
	if s.opts.MailInbox != nil && s.opts.MailInbox.Owns(m.Entry) {
		queued := s.opts.MailInbox.EnqueueMail(context.WithoutCancel(r.Context()), m)
		writeJSON(w, http.StatusAccepted, MailQueued{Queued: queued})
		return
	}
	if s.opts.Mail == nil {
		writeError(w, http.StatusNotFound, "no mail calendar")
		return
	}
	// Reading and matching, each tried twice at most (mailcal.Options).
	// real time: a bound of a request of the integration or of a turn; no test waits for it
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	out, err := s.opts.Mail.Handle(ctx, m)
	switch {
	case errors.Is(err, mailcal.ErrNoApp):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	case err != nil: // logged by the mail calendar
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// QuietModeRequest is PUT /v1/quiet_mode's body; enabled is required.
type QuietModeRequest struct {
	Enabled *bool `json:"enabled"`
}

// QuietMode is PUT /v1/quiet_mode's answer: quiet mode as it is now.
type QuietMode struct {
	QuietMode bool `json:"quiet_mode"`
}

func (s *Server) quietMode(w http.ResponseWriter, r *http.Request) {
	var req QuietModeRequest
	if err := decode(r, &req); err != nil || req.Enabled == nil {
		writeError(w, http.StatusBadRequest, `body must be {"enabled": true|false}`)
		return
	}
	if err := s.opts.Store.SetBool(r.Context(), store.KeyQuietMode, *req.Enabled); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, QuietMode{QuietMode: *req.Enabled})
}

// RoomQuietMode is PUT /v1/rooms/{area}/quiet_mode's answer: the room's
// quiet mode as it is now.
type RoomQuietMode struct {
	Area      string `json:"area"`
	QuietMode bool   `json:"quiet_mode"`
}

// roomQuietMode switches a room's quiet mode (docs/spec/room-quiet.md,
// step 2); an area that is no room is 404, naming it.
func (s *Server) roomQuietMode(w http.ResponseWriter, r *http.Request) {
	area := r.PathValue("area")
	if !slices.Contains(s.opts.Rooms(), area) {
		writeError(w, http.StatusNotFound, fmt.Sprintf("area %q is no room of Mira's (a room is an area with a satellite)", area))
		return
	}
	var req QuietModeRequest
	if err := decode(r, &req); err != nil || req.Enabled == nil {
		writeError(w, http.StatusBadRequest, `body must be {"enabled": true|false}`)
		return
	}
	if err := s.opts.Store.SetBool(r.Context(), store.QuietRoomKey(area), *req.Enabled); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("quiet mode of room %s not saved: %v", area, err))
		return
	}
	s.log.Info("quiet mode of a room switched", "area", area, "on", *req.Enabled)
	writeJSON(w, http.StatusOK, RoomQuietMode{Area: area, QuietMode: *req.Enabled})
}

type messageRequest struct {
	Text       string `json:"text"`
	Details    string `json:"details"`
	Importance int    `json:"importance"`
	Receiver   string `json:"receiver"`
	// Area, Floor and Label name a part of the house as the receiver, at
	// most one of them and without a person as Receiver
	// (docs/spec/room-receiver.md, decision 10).
	Area      string `json:"area,omitempty"`
	Floor     string `json:"floor,omitempty"`
	Label     string `json:"label,omitempty"`
	DedupeKey string `json:"dedupe_key"`
	// Confidentiality is "normal" (default) or "confidential".
	Confidentiality string `json:"confidentiality"`
	// ExpiresIn is a Go duration such as "12h". Default 24h.
	ExpiresIn string `json:"expires_in"`
	// Task is the automation that sent it, when it is one of Mira's tasks
	// ({{ this.attributes.id }}): the message then counts as the task's and
	// shows in its log.
	Task string `json:"task"`
}

// MessageMade is POST /v1/messages's answer: the message's id, and whether
// it was made now (201) or was there already (200).
type MessageMade struct {
	Created bool   `json:"created"`
	ID      string `json:"id"`
}

func (s *Server) addMessage(w http.ResponseWriter, r *http.Request) {
	var req messageRequest
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeError(w, http.StatusBadRequest, "text is required")
		return
	}
	if c := req.Confidentiality; c != "" && c != store.ConfidentialityNormal && c != store.ConfidentialityConfidential {
		writeError(w, http.StatusBadRequest, "confidentiality must be normal or confidential")
		return
	}
	// "persons": every person with a channel, privately (docs/spec/group-watch.md,
	// decision 20). Without one, nobody would get it: refused, so the
	// automation's trace shows it.
	persons := req.Receiver == store.ReceiverPersons
	if persons {
		n := 0
		if s.opts.Persons != nil {
			for _, p := range s.opts.Persons() {
				if len(p.Channels) > 0 {
					n++
				}
			}
		}
		if n == 0 {
			s.log.Warn("a message for every person was refused: no person has a channel", "text", excerpt.Of(req.Text), "task", req.Task)
			writeError(w, http.StatusBadRequest, "receiver persons: no person has a channel")
			return
		}
	}
	var pl places.Places
	if s.opts.Places != nil {
		pl = s.opts.Places()
	}
	named := places.Named{Receiver: req.Receiver, Area: req.Area, Floor: req.Floor, Label: req.Label,
		Confidentiality: req.Confidentiality}
	to, err := pl.Choose(named)
	if err != nil {
		s.log.Info("a message was refused: its receiver", "receiver", req.Receiver, "area", req.Area, "floor", req.Floor,
			"label", req.Label, "text", excerpt.Of(req.Text), "task", req.Task, "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if p := to.Person(); p != "" && !persons {
		var known map[string]config.Person
		if s.opts.Persons != nil {
			known = s.opts.Persons()
		}
		if _, ok := known[p]; !ok {
			writeError(w, http.StatusBadRequest, "receiver must be house or a person")
			return
		}
	}
	if req.Importance < 0 || req.Importance > 3 {
		writeError(w, http.StatusBadRequest, "importance must be between 0 and 3")
		return
	}
	ttl := 24 * time.Hour
	if req.ExpiresIn != "" {
		d, err := time.ParseDuration(req.ExpiresIn)
		if err != nil || d <= 0 {
			writeError(w, http.StatusBadRequest, "expires_in must be a positive duration like 12h")
			return
		}
		ttl = d
	}
	source := store.SourceExternal
	if req.Task != "" {
		source = store.SourceTask
	}
	msg := store.Message{
		ID: ulid.Make().String(), Kind: store.KindFor(req.Importance, req.Confidentiality), Source: source,
		DedupeKey: req.DedupeKey, Importance: req.Importance, Receiver: to, Spoken: strings.TrimSpace(req.Text),
		Details: req.Details, ExpiresAt: s.opts.Store.Now().Add(ttl),
	}
	if persons {
		// A private message of the house goes out over every person's
		// channels at once; each call is sent, none replaces the last (a
		// key would only find one already sent).
		msg.Kind, msg.Receiver, msg.DedupeKey = store.KindPrivate, store.ReceiverHouse, ""
	}
	n, created, err := s.opts.Store.PutMessage(r.Context(), msg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if req.Task != "" {
		if err := s.opts.Store.AddAssessment(r.Context(), store.Assessment{ID: ulid.Make().String(), Task: req.Task,
			Kind: store.AssessmentMessage, Goal: req.Text, Importance: req.Importance, Spoken: n.Spoken, MessageID: n.ID}); err != nil {
			s.log.Warn("could not log a task's message", "task", req.Task, "error", err)
		}
	}
	code := http.StatusOK
	if created {
		code = http.StatusCreated
	}
	writeJSON(w, code, MessageMade{ID: n.ID, Created: created})
}

// check is mira.check (docs/spec/group-watch.md, C2): the watch group
// checked once, an entry for the receiver when something is open (unless
// notify is false), the result as the answer. A request naming what does
// not exist is 400 with what there is; Home Assistant failing to render is
// 502 with its answer (the action's error, the automation's trace).
func (s *Server) check(w http.ResponseWriter, r *http.Request) {
	var req tasks.CheckCall
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ans, err := s.opts.Tasks.Check(r.Context(), req)
	var bad watch.ErrBadCheck
	switch {
	case errors.As(err, &bad):
		s.log.Info("check refused", "scope", req.Scope, "areas", req.Areas, "floors", req.Floors, "error", err)
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, tasks.ErrNoWatch):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case err != nil:
		s.log.Warn("check failed", "scope", req.Scope, "areas", req.Areas, "floors", req.Floors, "error", err)
		writeError(w, http.StatusBadGateway, err.Error())
	default:
		writeJSON(w, http.StatusOK, ans)
	}
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err := dec.Decode(v); err != nil {
		return errors.New("invalid JSON body: " + err.Error())
	}
	return nil
}

func (s *Server) diagnostics(w http.ResponseWriter, r *http.Request) {
	if s.opts.Diagnostics == nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, s.opts.Diagnostics(r.Context()))
}

// cleanup is POST /v1/cleanup (docs/spec/removal.md): it answers when done.
func (s *Server) cleanup(w http.ResponseWriter, r *http.Request) {
	if s.opts.Cleanup == nil {
		http.NotFound(w, r)
		return
	}
	res, err := s.opts.Cleanup(r.Context())
	if err != nil {
		s.log.Warn("the integration asked mira to clean up home assistant, but she cannot reach it; nothing deleted", "error", err)
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// backup streams the snapshot. An error before the first byte is an
// answer; after it the archive breaks off, which the integration sees.
func (s *Server) backup(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/gzip")
	if err := s.opts.Backup(r.Context(), w); err != nil {
		s.log.Error("backup failed", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

// restore takes a snapshot; a refused one is 400 with the reason.
func (s *Server) restore(w http.ResponseWriter, r *http.Request) {
	res, err := s.opts.Restore(r.Context(), r.Body)
	var refused RefusedError
	switch {
	case errors.As(err, &refused):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		s.log.Error("restore failed", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusOK, res)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		if s.opts.Restored != nil {
			go s.opts.Restored()
		}
	}
}

// headerIntegration is the integration's version on its every call
// (docs/spec/versions.md).
const headerIntegration = "X-Mira-Integration"
