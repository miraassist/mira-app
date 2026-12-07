package threads

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/store"
)

// withComposer gives the agents' env a composer that answers text, or
// fails with err, and records the instructions it got; and a log.
func withComposer(e *agentEnv, text string, err error) (*[]string, *bytes.Buffer) {
	var asked []string
	var log bytes.Buffer
	opts := e.m.opts
	opts.Compose = func(_ context.Context, instruction string, _ json.RawMessage) (string, error) {
		asked = append(asked, instruction)
		if err != nil {
			return "", err
		}
		out, _ := json.Marshal(map[string]string{"text": text})
		return string(out), nil
	}
	opts.Logger = slog.New(slog.NewTextHandler(&log, nil))
	e.m = New(opts)
	return &asked, &log
}

// AG-124 The question for a field an agent could not fill is worded by a model
func TestAG124_TheQuestionForAFieldAnAgentCouldNotFillIsWordedByAModel(t *testing.T) {
	e := setupAgents(t)
	asked, _ := withComposer(e, "Welche Spiele sollen es sein?", nil)
	// Given a thread whose field an agent fills, and no turn waiting for it
	_, th := e.birthday(t)
	s, _ := e.startedFor("spiele")
	// When the agent fails
	e.m.AgentResult(context.Background(), th.ID, "spiele", store.AgentRun{CallID: s.callID, Agent: "spielideen",
		Status: "failed", Error: "kein Modell"})
	// Then Mira's composer is asked with the thread's request and the field's description
	if len(*asked) != 1 || !strings.Contains((*asked)[0], "Spielideen") || !strings.Contains((*asked)[0], th.Request) {
		t.Fatalf("composer asked %q", *asked)
	}
	// And the thread's message is the composer's question, not the field's description
	if n := e.next(t); n.ThreadID != th.ID || n.Spoken != "Welche Spiele sollen es sein?" {
		t.Errorf("message %+v", n)
	}
}

// AG-125 Without a worded question Mira says a fixed sentence with the request
func TestAG125_WithoutAWordedQuestionMiraSaysAFixedSentenceWithTheRequest(t *testing.T) {
	e := setupAgents(t)
	_, log := withComposer(e, "", errors.New("model down"))
	// Given a thread whose field an agent fills, and no turn waiting for it
	_, th := e.birthday(t)
	s, _ := e.startedFor("spiele")
	// When the agent fails and the composer fails too
	e.m.AgentResult(context.Background(), th.ID, "spiele", store.AgentRun{CallID: s.callID, Agent: "spielideen",
		Status: "failed", Error: "kein Modell"})
	// Then the thread's message is the fixed sentence with the thread's request
	n := e.next(t)
	if n.ThreadID != th.ID || !strings.Contains(n.Spoken, "„"+th.Request+"“") || strings.Contains(n.Spoken, "Spielideen") {
		t.Errorf("message %+v", n)
	}
	// And a log line names the thread, the field and the composer's error
	if l := log.String(); !strings.Contains(l, th.ID) || !strings.Contains(l, "field=spiele") || !strings.Contains(l, "model down") {
		t.Errorf("log:\n%s", l)
	}
}
