package conversation_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	fakeclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/hooks"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/tools"
)

// The tests of docs/spec/context-history.md: what a history keeps, and the
// semantic context log.

// ctxModel calls a personal and a shared tool together when it hears
// "Schau", a shared one alone when it hears "Teile", and else answers.
type ctxModel struct {
	mu   sync.Mutex
	reqs [][]llm.Message
}

func (m *ctxModel) Chat(_ context.Context, req llm.ChatRequest) (*llm.ChatResponse, error) {
	m.mu.Lock()
	m.reqs = append(m.reqs, req.Messages)
	m.mu.Unlock()
	last := req.Messages[len(req.Messages)-1]
	call := func(id, name string) llm.ToolCall {
		return llm.ToolCall{ID: id, Type: "function", Function: llm.FunctionCall{Name: name, Arguments: `{}`}}
	}
	if last.Role == llm.RoleUser && strings.Contains(last.Content, "Schau") {
		return &llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Role: llm.RoleAssistant,
			ToolCalls: []llm.ToolCall{call("p1", "geheim"), call("s1", "teilen")}}}}}, nil
	}
	return &llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Role: llm.RoleAssistant, Content: "Gut."}}}}, nil
}

func (m *ctxModel) Warmup(context.Context, llm.ChatRequest) error { return nil }

// seen is everything the last request showed the model.
func (m *ctxModel) seen() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []string
	for _, msg := range m.reqs[len(m.reqs)-1] {
		all = append(all, msg.Content)
		for _, c := range msg.ToolCalls {
			all = append(all, "call:"+c.Function.Name)
		}
	}
	return strings.Join(all, "\n")
}

type ctxHouse struct {
	engine  *conversation.Engine
	model   *ctxModel
	st      *store.Store
	threads *threads.Manager
	person  string
	log     *bytes.Buffer
	logMu   sync.Mutex
}

func (h *ctxHouse) Write(p []byte) (int, error) {
	h.logMu.Lock()
	defer h.logMu.Unlock()
	return h.log.Write(p)
}

func (h *ctxHouse) logged() string {
	h.logMu.Lock()
	defer h.logMu.Unlock()
	return h.log.String()
}

func newCtxHouse(t *testing.T, level slog.Level) *ctxHouse {
	t.Helper()
	h := &ctxHouse{model: &ctxModel{}, log: &bytes.Buffer{}}
	clk := fakeclock.NewFake(time.Date(2026, 12, 21, 12, 3, 0, 0, time.UTC))
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h.st = st
	kochen := skills.Skill{Name: "kochen", Description: "Kochen", Body: "Koch Schritt für Schritt.", Target: &skills.Target{Plan: true, Bound: skills.BoundRoom}}
	h.threads = threads.New(threads.Options{Lang: i18n.DE, Store: st, Targets: []skills.Skill{kochen},
		Clock: clk, Logger: quietLogger()})
	geheim := tools.InternalTool{Name: "geheim", Description: "liest Persönliches", Schema: `{"type":"object","properties":{}}`,
		ReadOnly: true, Personal: true,
		Run: func(context.Context, tools.Invocation) (string, error) { return "Annas Geheimnis", nil }}
	teilen := tools.InternalTool{Name: "teilen", Description: "liest Gemeinsames", Schema: `{"type":"object","properties":{}}`,
		ReadOnly: true,
		Run:      func(context.Context, tools.Invocation) (string, error) { return "Gemeinsames Ergebnis", nil }}
	snap := structure.Build(structure.Registry{
		Areas:   []haws.Area{{AreaID: "wohnzimmer", Name: "Wohnzimmer"}},
		Devices: []haws.Device{{ID: "sat-wohnzimmer", AreaID: "wohnzimmer"}},
		Exposed: map[string]bool{},
	})
	cfg := config.Default()
	h.engine = conversation.New(conversation.Options{StructurePrompt: func() string { return harnessHousePrompt },
		Config: cfg, LLM: h.model, Store: st, Tools: tools.NewRegistry(nil, append(h.threads.Tools(), geheim, teilen)...),
		Guard:     tools.NewGuard(i18n.DE, cfg.Security, st, houseSnapshot, hooks.Load("", i18n.DE, nil)),
		Structure: func() structure.Snapshot { return snap },
		Identify:  func(context.Context, conversation.Request) (string, string) { return h.person, "" },
		Thread:    h.threads.Context, JoinThread: h.threads.Join, SummarizeThread: h.threads.Summarize,
		HoldThread: h.threads.Hold, Clock: clk.Now, Location: time.UTC,
		Logger: slog.New(slog.NewTextHandler(h, &slog.HandlerOptions{Level: level})),
	})
	return h
}

func (h *ctxHouse) say(t *testing.T, person, conversationID, text string) {
	t.Helper()
	h.person = person
	if _, err := h.engine.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice,
		DeviceID: "sat-wohnzimmer", ConversationID: conversationID, Text: text}); err != nil {
		t.Fatal(err)
	}
}

// cookingThread starts a room's cooking thread and links conversation c1 to
// it, so every turn of c1 runs in the thread's history.
func (h *ctxHouse) cookingThread(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	if _, err := h.st.UpsertSession(ctx, store.Session{Key: "voice:starter", Channel: "voice", AreaID: "wohnzimmer"}, time.Hour); err != nil {
		t.Fatal(err)
	}
	inv := tools.Invocation{SessionKey: "voice:starter", Channel: config.ChannelVoice, Area: "wohnzimmer", Place: "area:wohnzimmer"}
	if _, err := h.threads.Start(ctx, inv, "kochen", "Pfannkuchen"); err != nil {
		t.Fatal(err)
	}
	open, _ := h.st.OpenThreads(ctx, "")
	if len(open) != 1 {
		t.Fatalf("open threads: %v", open)
	}
	if err := h.st.LinkConversation(ctx, "voice", "c1", open[0].ID); err != nil {
		t.Fatal(err)
	}
	return open[0].ID
}

func (h *ctxHouse) rows(t *testing.T, key string) []store.ChatMessage {
	t.Helper()
	msgs, err := h.st.ChatMessages(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	return msgs
}

func lastUserRow(rows []store.ChatMessage) store.ChatMessage {
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].Role == llm.RoleUser {
			return rows[i]
		}
	}
	return store.ChatMessage{}
}

// CX-01 The semantic context log names every layer
func TestCX01_TheSemanticContextLogNamesEveryLayer(t *testing.T) {
	h := newCtxHouse(t, slog.LevelDebug)
	if err := h.st.SetProfile(context.Background(), "anna", "Anna trinkt morgens Tee."); err != nil {
		t.Fatal(err)
	}
	h.say(t, "anna", "c1", "Hallo")
	h.say(t, "anna", "c1", "Wie spät ist es?")
	log := h.logged()
	for _, want := range []string{
		"context session=voice:person:anna exchange 2",
		"prefix: rules ", "house structure ", " chars #", // one line, size and hash
		"history: 2 messages, 1 exchanges",
		"12:03 anna: Hallo",
		"memory profile (person anna)", "Anna trinkt morgens Tee.",
		"text (the speaker)", "Wie spät ist es?",
	} {
		if !strings.Contains(log, want) {
			t.Errorf("the log lacks %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "Küchenlicht") {
		t.Errorf("the house structure is in the log as text:\n%s", log)
	}
}

// CX-02 The semantic context log names a speaker change
func TestCX02_TheSemanticContextLogNamesASpeakerChange(t *testing.T) {
	h := newCtxHouse(t, slog.LevelDebug)
	h.cookingThread(t)
	h.say(t, "anna", "c1", "Erster Schritt")
	h.say(t, "", "c1", "Und weiter?")
	if log := h.logged(); !strings.Contains(log, "speaker: unknown") || !strings.Contains(log, "previous: anna — speaker change") {
		t.Errorf("no speaker change in the log:\n%s", log)
	}

	quiet := newCtxHouse(t, slog.LevelInfo)
	quiet.say(t, "anna", "c1", "Hallo")
	if strings.Contains(quiet.logged(), "msg=context ") {
		t.Errorf("a context record at info level:\n%s", quiet.logged())
	}
}

// CX-03 The history keeps only time, speaker and text of a request
func TestCX03_TheHistoryKeepsOnlyTimeSpeakerAndTextOfARequest(t *testing.T) {
	h := newCtxHouse(t, slog.LevelInfo)
	if err := h.st.SetProfile(context.Background(), "anna", "Anna trinkt morgens Tee."); err != nil {
		t.Fatal(err)
	}
	th := h.cookingThread(t)
	h.say(t, "anna", "c1", "Was kommt jetzt?")
	if seen := h.model.seen(); !strings.Contains(seen, "Anna trinkt morgens Tee.") || !strings.Contains(seen, "Koch Schritt für Schritt.") {
		t.Fatalf("the request lacks the profile or the thread:\n%s", seen)
	}
	user := lastUserRow(h.rows(t, "voice:thread:"+th))
	for _, want := range []string{"Zeit: ", "Gesagt von: anna", "## Nachricht\nWas kommt jetzt?"} {
		if !strings.Contains(user.Content, want) {
			t.Errorf("the stored request lacks %q:\n%s", want, user.Content)
		}
	}
	for _, not := range []string{"Anna trinkt morgens Tee.", "Koch Schritt für Schritt.", "Pfannkuchen", "Kanal", "Static Context"} {
		if strings.Contains(user.Content, not) {
			t.Errorf("the stored request keeps %q:\n%s", not, user.Content)
		}
	}
	if user.Speaker != "anna" {
		t.Errorf("speaker %q", user.Speaker)
	}
}

// CX-04 Events of an exchange stay in the history
func TestCX04_EventsOfAnExchangeStayInTheHistory(t *testing.T) {
	h := newCtxHouse(t, slog.LevelInfo)
	h.person = "anna"
	if _, err := h.engine.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice,
		DeviceID: "sat-wohnzimmer", ConversationID: "c1", Text: "Ja", Extra: "Die Automation fragt: Licht aus?"}); err != nil {
		t.Fatal(err)
	}
	user := lastUserRow(h.rows(t, "voice:person:anna"))
	if !strings.Contains(user.Content, "Die Automation fragt: Licht aus?") {
		t.Errorf("the extra_system_prompt is not kept:\n%s", user.Content)
	}
}

// CX-05 A personal tool's call is the speaker's
func TestCX05_APersonalToolsCallIsTheSpeakers(t *testing.T) {
	h := newCtxHouse(t, slog.LevelInfo)
	th := h.cookingThread(t)
	h.say(t, "anna", "c1", "Schau nach")
	rows := h.rows(t, "voice:thread:"+th)
	var shared, owned []string
	for _, r := range rows {
		desc := r.Role + ":" + string(r.ToolCalls) + r.Content
		if r.Owner == "anna" {
			owned = append(owned, desc)
		} else {
			shared = append(shared, desc)
		}
	}
	if !strings.Contains(strings.Join(owned, "|"), "geheim") || !strings.Contains(strings.Join(owned, "|"), "Annas Geheimnis") {
		t.Errorf("the personal call and result are not Anna's: %v", owned)
	}
	if strings.Contains(strings.Join(owned, "|"), "teilen") || !strings.Contains(strings.Join(shared, "|"), "Gemeinsames Ergebnis") {
		t.Errorf("the shared call is not shared: shared %v, owned %v", shared, owned)
	}
	// Every call keeps its result right after its model answer.
	for i, r := range rows {
		if r.Role == llm.RoleTool && (i == 0 || (rows[i-1].Role != llm.RoleAssistant && rows[i-1].Role != llm.RoleTool)) {
			t.Errorf("a result without its call before it: %d %+v", i, r)
		}
	}
}

// CX-06 Another speaker does not see Anna's personal calls
func TestCX06_AnotherSpeakerDoesNotSeeAnnasPersonalCalls(t *testing.T) {
	h := newCtxHouse(t, slog.LevelInfo)
	h.cookingThread(t)
	h.say(t, "anna", "c1", "Schau nach")
	for _, who := range []string{"martin", ""} {
		h.say(t, who, "c1", "Und jetzt?")
		seen := h.model.seen()
		if strings.Contains(seen, "Annas Geheimnis") || strings.Contains(seen, "call:geheim") {
			t.Errorf("%q sees Anna's personal call:\n%s", who, seen)
		}
		if !strings.Contains(seen, "Gemeinsames Ergebnis") {
			t.Errorf("%q does not see the shared result:\n%s", who, seen)
		}
	}
	h.say(t, "anna", "c1", "Nochmal?")
	if seen := h.model.seen(); !strings.Contains(seen, "Annas Geheimnis") {
		t.Errorf("Anna does not see her personal call:\n%s", seen)
	}
}

// CX-08 An own history keeps all its messages
func TestCX08_AnOwnHistoryKeepsAllItsMessages(t *testing.T) {
	h := newCtxHouse(t, slog.LevelInfo)
	h.say(t, "anna", "c1", "Schau nach")
	h.say(t, "anna", "c1", "Und?")
	if seen := h.model.seen(); !strings.Contains(seen, "Annas Geheimnis") {
		t.Errorf("Anna's own history lacks her personal call:\n%s", seen)
	}
}
