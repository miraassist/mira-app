package conversation_test

import (
	"context"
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
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

// didModel switches a light and reads the weather in its first round, then
// answers.
type didModel struct{}

func (didModel) Chat(_ context.Context, req llm.ChatRequest) (*llm.ChatResponse, error) {
	if last := req.Messages[len(req.Messages)-1]; last.Role == llm.RoleUser {
		return &llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{
			{ID: "c1", Type: "function", Function: llm.FunctionCall{Name: "licht_an", Arguments: `{"name":"Leselicht","area":"Wohnzimmer"}`}},
			{ID: "c2", Type: "function", Function: llm.FunctionCall{Name: "wetter", Arguments: `{}`}},
			{ID: "c3", Type: "function", Function: llm.FunctionCall{Name: "kaputt", Arguments: `{"x":1}`}}}}}}}, nil
	}
	return &llm.ChatResponse{Choices: []llm.Choice{{Message: llm.Message{Role: llm.RoleAssistant, Content: "Ist an."}}}}, nil
}

func (didModel) Warmup(context.Context, llm.ChatRequest) error { return nil }

// KN-34 The row keeps what Mira did in the turn
func TestKN34_TheRowKeepsWhatMiraDidInTheTurn(t *testing.T) {
	log, _ := logcap.Logger()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: fakeclock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	ok := func(context.Context, tools.Invocation) (string, error) { return "erledigt", nil }
	reg := tools.NewRegistry(nil,
		tools.InternalTool{Name: "licht_an", Schema: `{"type":"object"}`, Run: ok},
		tools.InternalTool{Name: "wetter", Schema: `{"type":"object"}`, ReadOnly: true, Run: ok},
		tools.InternalTool{Name: "kaputt", Schema: `{"type":"object"}`, Run: func(context.Context, tools.Invocation) (string, error) {
			return "", context.DeadlineExceeded
		}})
	var mu sync.Mutex
	var got []conversation.LearnTurn
	snapshot := func() structure.Snapshot {
		return structure.Build(structure.Registry{Areas: []haws.Area{{AreaID: "kueche", Name: "Küche"}},
			Devices: []haws.Device{{ID: "sat-kueche", AreaID: "kueche"}}, Exposed: map[string]bool{}})
	}
	e := conversation.New(conversation.Options{StructurePrompt: func() string { return harnessHousePrompt },
		Config: config.Default(), LLM: didModel{}, Store: st, Tools: reg, Structure: snapshot,
		Guard:    tools.NewGuard(i18n.DE, config.Default().Security, st, snapshot, hooks.Load("", i18n.DE, nil)),
		Identify: func(context.Context, conversation.Request) (string, string) { return "anna", "" },
		Learn: func(_ context.Context, lt conversation.LearnTurn) {
			mu.Lock()
			defer mu.Unlock()
			got = append(got, lt)
		}, Logger: log, Location: time.UTC})
	// Given a turn of Anna in which Mira switched a light, read the weather and a call failed
	if _, err := e.Handle(context.Background(), conversation.Request{Channel: config.ChannelVoice, DeviceID: "sat-kueche",
		ConversationID: "c1", Text: "Mach das Leselicht an."}); err != nil {
		t.Fatal(err)
	}
	// Then its row has the switching call with its arguments, not the reading and not the failed call
	if len(got) != 1 || got[0].Did != `licht_an {"name":"Leselicht","area":"Wohnzimmer"}` {
		t.Fatalf("did %+v", got)
	}
}

// KN-34 (the cut) What Mira did is cut at 500 characters
func TestKN34_WhatMiraDidIsCut(t *testing.T) {
	ts := &tools.TurnState{}
	for range 30 {
		ts.NoteDid("licht_an", []byte(`{"name":"Leselicht im Wohnzimmer"}`))
	}
	line := ts.DidLine()
	if n := len([]rune(line)); n != tools.MaxDid || !strings.HasSuffix(line, "…") {
		t.Errorf("%d runes: %q", n, line)
	}
}
