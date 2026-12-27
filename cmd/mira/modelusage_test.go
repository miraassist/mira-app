package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/decide"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/modelusage"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/telemetry"
)

// usageApp is an app that counts, its model main at a server that answers
// with answer.
func usageApp(t *testing.T, clk clock.Clock, answer http.HandlerFunc) (*app, *bytes.Buffer) {
	t.Helper()
	srv := httptest.NewServer(answer)
	t.Cleanup(srv.Close)
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clk.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, nil))
	cfg := config.Default()
	setMain(&cfg, func(m *config.LLM) { m.BaseURL, m.Model = srv.URL, "gemini-3.5-flash" })
	a := &app{cfg: cfg, live: cfg, log: logger, store: st, modelUsage: modelusage.New(st, clk, time.Local, logger)}
	m, _ := cfg.Model(config.MainModel)
	a.models = map[string]*llm.Client{config.MainModel: a.modelClient(config.MainModel, m, telemetry.NewTestProvider())}
	return a, &log
}

func chatAnswer(usage string) string {
	return `{"model":"x","choices":[{"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]` + usage + `}`
}

const fullUsage = `,"usage":{"prompt_tokens":1000,"completion_tokens":50,"total_tokens":1050,"prompt_tokens_details":{"cached_tokens":800}}`

func askMain(a *app) error {
	_, err := a.models[config.MainModel].Chat(context.Background(), llm.ChatRequest{Messages: []llm.Message{{Role: "user", Content: "Hallo"}}})
	return err
}

func usageOf(t *testing.T, a *app) []modelusage.Entry {
	t.Helper()
	v, err := a.modelUsageView(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return v.Entries
}

func say(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }
}

var usageNoon = time.Date(2026, 12, 18, 12, 0, 0, 0, time.Local)

// TU-01 A model call is added to its entry's day, a second one on top; a
// streamed answer counts the same.
func TestTU01_AModelCallIsAddedToItsEntrysDay(t *testing.T) {
	a, _ := usageApp(t, clock.NewFake(usageNoon), say(chatAnswer(fullUsage)))
	for n := int64(1); n <= 2; n++ {
		if err := askMain(a); err != nil {
			t.Fatal(err)
		}
		got := usageOf(t, a)
		if len(got) != 1 || got[0].Name != "main" || got[0].Model != "gemini-3.5-flash" || got[0].Gone ||
			got[0].Today != (modelusage.Sums{Calls: n, Prompt: 1000 * n, Cached: 800 * n, Completion: 50 * n}) {
			t.Fatalf("after %d calls: %+v", n, got)
		}
	}
	s, _ := usageApp(t, clock.NewFake(usageNoon), func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"choices":[{"delta":{"content":"OK"},"finish_reason":"stop"}]}`+"\n\n"+
			`data: {"choices":[]`+fullUsage+"}\n\ndata: [DONE]\n\n")
	})
	if _, err := s.models[config.MainModel].ChatStream(context.Background(), llm.ChatRequest{Messages: []llm.Message{{Role: "user", Content: "Hallo"}}},
		func(string) {}); err != nil {
		t.Fatal(err)
	}
	if got := usageOf(t, s); len(got) != 1 || got[0].Today.Cached != 800 || got[0].Today.NoUsage != 0 {
		t.Errorf("streamed: %+v", got)
	}
}

// TU-02 An answer without usage is counted as such, not as a quiet 0.
func TestTU02_AnAnswerWithoutUsageIsCountedAsSuch(t *testing.T) {
	a, _ := usageApp(t, clock.NewFake(usageNoon), say(chatAnswer("")))
	if err := askMain(a); err != nil {
		t.Fatal(err)
	}
	if got := usageOf(t, a); len(got) != 1 || got[0].Today != (modelusage.Sums{Calls: 1, NoUsage: 1}) {
		t.Errorf("usage %+v", got)
	}
}

// TU-03 A call that fails counts nothing, nor does the page's check of a
// model.
func TestTU03_AFailedCallAndThePagesCheckCountNothing(t *testing.T) {
	status := http.StatusBadRequest
	a, _ := usageApp(t, clock.NewFake(usageNoon), func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, chatAnswer(fullUsage))
	})
	if err := askMain(a); err == nil {
		t.Fatal("the call did not fail")
	}
	status = http.StatusOK
	if res := a.checkModel(context.Background(), config.MainModel); !res.OK {
		t.Fatalf("check %+v", res)
	}
	if got := usageOf(t, a); len(got) != 0 {
		t.Errorf("counted %+v", got)
	}
}

// TU-04 A call counts on the local day its answer came.
func TestTU04_ACallCountsOnTheDayItsAnswerCame(t *testing.T) {
	clk := clock.NewFake(time.Date(2026, 12, 18, 23, 59, 59, 0, time.Local))
	a, _ := usageApp(t, clk, func(w http.ResponseWriter, _ *http.Request) {
		clk.Set(time.Date(2026, 12, 19, 0, 0, 1, 0, time.Local))
		_, _ = io.WriteString(w, chatAnswer(fullUsage))
	})
	if err := askMain(a); err != nil {
		t.Fatal(err)
	}
	if got := usageOf(t, a); len(got) != 1 || got[0].Today.Calls != 1 || got[0].Yesterday.Calls != 0 {
		t.Errorf("usage %+v", got)
	}
}

// TU-07 A write that fails: the caller gets the answer unchanged.
func TestTU07_TheAnswerGoesOnWhenTheWriteFails(t *testing.T) {
	a, log := usageApp(t, clock.NewFake(usageNoon), say(chatAnswer(fullUsage)))
	a.store.Close() // the database refuses
	resp, err := a.models[config.MainModel].Chat(context.Background(), llm.ChatRequest{Messages: []llm.Message{{Role: "user", Content: "Hallo"}}})
	if err != nil || resp.Message().Content != "OK" {
		t.Fatalf("answer %+v %v", resp, err)
	}
	if !strings.Contains(log.String(), "level=WARN") || !strings.Contains(log.String(), "prompt_tokens=1000") {
		t.Errorf("log %s", log.String())
	}
}

// TU-06 (the service's part) countDecision adds to the entry's day.
func TestTU06_ADecisionIsAddedToItsEntrysDay(t *testing.T) {
	a, _ := usageApp(t, clock.NewFake(usageNoon), say(""))
	res, err := decide.ReadSystemOne([]byte(`{"model":"x","answers":{"q":{"type":"noul","noul":0.9}},"usage":{"input_tokens":431,"output_tokens":72}}`),
		decide.Request{State: "s", Questions: map[string]decide.Question{"q": {Kind: decide.YesNo, Instructions: "?"}}})
	if err != nil {
		t.Fatal(err)
	}
	a.countDecision(context.Background(), "jev", llm.CallUsage{Model: "typesafe/jev-1.14", Prompt: res.InputTokens, Completion: res.OutputTokens, NoUsage: res.NoUsage})
	if got := usageOf(t, a); len(got) != 1 || got[0].Name != "jev" || got[0].Today != (modelusage.Sums{Calls: 1, Prompt: 431, Completion: 72}) {
		t.Errorf("usage %+v", got)
	}
}
