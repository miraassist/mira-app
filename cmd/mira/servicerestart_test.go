package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/testsupport/fakeha"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
	"github.com/miraassist/mira-app/internal/testsupport/fakemcp"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// BS-48: a restart asked for while a turn is on its way lets the turn
// finish with its whole answer; run ends with errRestart only then
// (docs/spec/companions.md, decision 62).
func TestBS48_ARestartLetsACallOnItsWayFinish(t *testing.T) {
	warmed := []chan struct{}{make(chan struct{}), make(chan struct{}), make(chan struct{})}
	taken, hold := make(chan struct{}), make(chan struct{})
	model := fakellm.New(
		fakellm.Step{Content: ".", Taken: warmed[0]}, fakellm.Step{Content: ".", Taken: warmed[1]},
		fakellm.Step{Content: ".", Taken: warmed[2]}, // startup warmups
		// held while the restart is asked for; then a tool of Home Assistant,
		// whose connection lives as long as the service's loops
		fakellm.Step{ToolCalls: []llm.ToolCall{fakellm.ToolCall("c1", "ha__intent__HassTurnOn", `{"name":"Küchenlicht"}`)}, Taken: taken, Hold: hold},
		fakellm.Step{Content: "Fertig."},
	)
	t.Cleanup(model.Close)
	ha := fakeha.New()
	t.Cleanup(ha.Close)
	ha.SetRegistry([]haws.Area{{AreaID: "kueche", Name: "Küche"}},
		[]haws.Device{{ID: "sat-kueche", AreaID: "kueche", Name: "Satellit"}},
		[]haws.Entity{{EntityID: "light.kueche", AreaID: "kueche", Name: "Küchenlicht"}})
	haMCP := fakemcp.HA("Küchenlicht: aus")
	haMCP.Token = ha.Token
	t.Cleanup(haMCP.Close)

	cfg := config.Default()
	cfg.Server = config.Server{Listen: anyPort, Token: "api-token"}
	setMain(&cfg, func(m *config.LLM) {
		m.BaseURL, m.CachePrompt, m.WarmupOnStart, m.WarmupOnPrefixChange = model.BaseURL(), true, true, true
		m.PinSlots = map[config.Channel]int{config.ChannelVoice: 0, config.ChannelTelegram: 1, config.ChannelBackground: 2}
	})
	cfg.Store.Path = filepath.Join(t.TempDir(), "mira.db")
	cfg.HA = config.HA{URL: ha.URL, Token: ha.Token, StructureDebounce: config.Duration(time.Second)}
	cfg.MCPServers = []config.MCPServer{{Name: "ha", Transport: config.TransportHTTP, URL: haMCP.Endpoint(), Token: ha.Token}}
	cfg.Telemetry.LogLevel = "debug"
	seedExposed(t, cfg.Store.Path, "light.kueche")

	lines := &logcap.Lines{}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	done := make(chan error, 1)
	go func() { done <- runAgent(ctx, cfg, prepared{logTo: lines}) }()
	select {
	case <-lines.Await(`msg="mira is up"`):
	case err := <-done:
		t.Fatalf("runAgent ended: %v", err)
	}
	for _, w := range warmed {
		select {
		case <-w:
		case err := <-done:
			t.Fatalf("runAgent ended before the warmups: %v\n%s", err, lines.String())
		}
	}
	base := servedAt(t, lines)
	call := func(method, path, body string) (*http.Response, error) {
		req, err := http.NewRequest(method, base+path, strings.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer api-token")
		return http.DefaultClient.Do(req)
	}

	// The turn is on its way: the model holds its answer.
	type answer struct {
		status int
		body   []byte
		err    error
	}
	turn := make(chan answer, 1)
	go func() {
		resp, err := call(http.MethodPost, "/v1/conversation", `{"text":"Mach das Licht an","device_id":"sat-kueche","language":"de"}`)
		if err != nil {
			turn <- answer{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		turn <- answer{status: resp.StatusCode, body: b, err: err}
	}()
	select {
	case <-taken:
	case a := <-turn:
		t.Fatalf("the turn ended before the model was asked: %d %s %v", a.status, a.body, a.err)
	}

	resp, err := call(http.MethodPost, "/v1/skills/reload", "")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("reload = %d", resp.StatusCode)
	}
	<-lines.Await(`msg="restarting: the calls on their way finish first"`)
	close(hold)

	a := <-turn
	if a.err != nil {
		t.Fatalf("the turn lost its answer to the restart: %v", a.err)
	}
	var out map[string]any
	if err := json.Unmarshal(a.body, &out); err != nil || a.status != http.StatusOK || out["text"] != "Fertig." {
		t.Fatalf("turn = %d %s", a.status, a.body)
	}
	if calls := haMCP.Calls(); len(calls) != 1 || calls[0].Tool != "intent__HassTurnOn" {
		t.Fatalf("the turn's tool did not reach Home Assistant: %+v", calls)
	}
	if err := <-done; !errors.Is(err, errRestart) {
		t.Fatalf("runAgent = %v, want errRestart", err)
	}
	if strings.Contains(lines.String(), "calls still on their way at the stop") {
		t.Error("the turn was cut by the bound, not finished")
	}
}
