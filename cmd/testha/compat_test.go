package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/mcp"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/testsupport/fakemcp"
)

// compatHost is Mira's MCP host connected to a fake server as "ha".
func compatHost(t *testing.T, srv *fakemcp.Server) *mcp.Host {
	t.Helper()
	t.Cleanup(srv.Close)
	h := mcp.New(mcp.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Servers: []config.MCPServer{
		{Name: "ha", Transport: config.TransportHTTP, URL: srv.Endpoint()},
	}})
	t.Cleanup(h.Close)
	if err := h.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	return h
}

func noTool(map[string]any) (string, bool) { return "", false }

// HC-01 A missing tool fails the check and names it
func TestHC01_AMissingToolFailsTheCheckAndNamesIt(t *testing.T) {
	// Given Home Assistant's MCP server serves GetLiveContext and HassTurnOn only
	srv := fakemcp.New("home-assistant")
	srv.AddTool("homeassistant__GetLiveContext", "live context", `{"type":"object"}`, true, noTool)
	srv.AddTool("intent__HassTurnOn", "turn on", `{"type":"object"}`, false, noTool)
	h := compatHost(t, srv)
	// When the tools are checked
	r := checkTools(h.Tools())
	// Then the check fails and names GetDateTime and HassTurnOff
	if r.ok || !strings.Contains(r.detail, "GetDateTime") || !strings.Contains(r.detail, "HassTurnOff") {
		t.Errorf("check = %s", r)
	}
	// With all of them, the reading ones marked read-only, it passes.
	all := fakemcp.New("home-assistant")
	all.AddTool("homeassistant__GetLiveContext", "live context", `{"type":"object"}`, true, noTool)
	all.AddTool("llm__GetDateTime", "date", `{"type":"object"}`, true, noTool)
	all.AddTool("intent__HassTurnOn", "turn on", `{"type":"object"}`, false, noTool)
	all.AddTool("intent__HassTurnOff", "turn off", `{"type":"object"}`, false, noTool)
	if r := checkTools(compatHost(t, all).Tools()); !r.ok {
		t.Errorf("all tools there: %s", r)
	}
}

// HC-02 A missing prompt fails the check
func TestHC02_AMissingPromptFailsTheCheck(t *testing.T) {
	// Given Home Assistant's MCP server serves no prompt
	h := compatHost(t, fakemcp.Search("ok"))
	// When the prompt is checked
	r := checkPrompt(context.Background(), h, nil)
	// Then the check fails with the reason
	if r.ok || r.detail == "" {
		t.Errorf("check = %s", r)
	}
	if r := checkPrompt(context.Background(), compatHost(t, fakemcp.HA("ok")), nil); !r.ok {
		t.Errorf("Home Assistant's prompt is there: %s", r)
	}
}

// HC-03 A missing action fails the check and names it
func TestHC03_AMissingActionFailsTheCheckAndNamesIt(t *testing.T) {
	all := map[string]map[string][]string{}
	for _, a := range compatActions {
		domain, name, _ := strings.Cut(a, ".")
		if all[domain] == nil {
			all[domain] = map[string][]string{}
		}
		all[domain][name] = nil
	}
	if r := checkActions(all); !r.ok {
		t.Fatalf("all actions there: %s", r)
	}
	// Given Home Assistant has no action assist_satellite.start_conversation
	delete(all["assist_satellite"], "start_conversation")
	// When the actions are checked
	r := checkActions(all)
	// Then the check fails and names it
	if r.ok || !strings.Contains(r.detail, "assist_satellite.start_conversation") {
		t.Errorf("check = %s", r)
	}
}

// HC-04 A warning of the integration in Home Assistant's log fails the check
func TestHC04_AWarningOfTheIntegrationInTheLogFailsTheCheck(t *testing.T) {
	// Given Home Assistant's log has a deprecation warning from custom_components.mira
	deprecated := "\x1b[33m2026-11-05 00:22:25.233+01:00 WARNING (MainThread) [homeassistant.helpers.frame] Detected that custom integration 'mira' uses `device_registry.devices` as a mapping, which is deprecated; at custom_components/mira/managed.py, line 151. This will stop working in Home Assistant 2027.9.0\x1b[0m"
	unreachable := "2026-11-05 00:21:25.949+01:00 ERROR (MainThread) [custom_components.mira.coordinator] Error fetching mira data: GET /v1/status: ClientConnectorError"
	// When the log is checked
	r := checkLog(unreachable + "\n" + deprecated + "\n")
	// Then the check fails and shows the line
	if r.ok || !strings.Contains(r.detail, "managed.py, line 151") || strings.Contains(r.detail, "\x1b") {
		t.Errorf("check = %s", r)
	}
	// The Mira service being away for a while is no matter of compatibility.
	if r := checkLog(unreachable); !r.ok {
		t.Errorf("an unreachable service failed the check: %s", r)
	}
}

// threadHA answers the Thread and Matter commands; refuse names the one that
// fails. noThread is a Home Assistant without the thread integration,
// noNetwork one that knows no Thread network.
type threadHA struct {
	refuse              string
	noThread, noNetwork bool
}

func (f threadHA) Call(_ context.Context, cmd map[string]any) (json.RawMessage, error) {
	kind := cmd["type"].(string)
	if kind == f.refuse {
		return nil, errors.New("Unknown command.")
	}
	switch kind {
	case "get_config":
		if f.noThread {
			return json.RawMessage(`{"components":["matter","mcp_server"]}`), nil
		}
		return json.RawMessage(`{"components":["matter","mcp_server","thread"]}`), nil
	case "thread/list_datasets":
		if f.noNetwork {
			return json.RawMessage(`{"datasets":[]}`), nil
		}
		return json.RawMessage(`{"datasets":[{"dataset_id":"A","network_name":"home-thread","preferred":true}]}`), nil
	case "thread/get_dataset_tlv":
		return json.RawMessage(`{"tlv":"0e08SECRETKEY"}`), nil
	}
	return json.RawMessage(`null`), nil
}

// HC-05 A missing command of Matter over Thread fails the check and names it
func TestHC05_AMissingCommandOfMatterOverThreadFailsTheCheckAndNamesIt(t *testing.T) {
	if r := checkThread(context.Background(), threadHA{}); !r.ok || !strings.Contains(r.detail, "home-thread") {
		t.Fatalf("all there: %v", r)
	}
	for _, missing := range []string{"thread/list_datasets", "thread/get_dataset_tlv", "matter/set_thread"} {
		r := checkThread(context.Background(), threadHA{refuse: missing})
		if r.ok || !strings.Contains(r.detail, missing) || strings.Contains(r.String(), "SECRETKEY") {
			t.Errorf("%s missing: %v", missing, r)
		}
	}
}

// HC-09 Without a Thread network the check of Matter over Thread is skipped
func TestHC09_WithoutAThreadNetworkTheCheckOfMatterOverThreadIsSkipped(t *testing.T) {
	for name, ha := range map[string]threadHA{
		"thread not set up": {noThread: true, refuse: "thread/list_datasets"},
		"no network":        {noNetwork: true},
	} {
		r := checkThread(context.Background(), ha)
		if !r.ok || !r.skipped || !strings.HasPrefix(r.String(), "skip HC-08") || !strings.Contains(r.detail, "no Thread network") {
			t.Errorf("%s: %v", name, r)
		}
	}
	if r := checkThread(context.Background(), threadHA{}); r.skipped {
		t.Errorf("skipped with a network: %v", r)
	}
}

// weatherHA answers one weather entity's states and its forecasts.
type weatherHA struct {
	features float64
	answer   string
	asked    []string
}

func (w *weatherHA) GetStates(context.Context, haws.StateFilter) ([]haws.State, error) {
	return []haws.State{{EntityID: "weather.forecast_home", State: "cloudy", Attributes: map[string]any{
		"friendly_name": "Forecast Home", "supported_features": w.features, "temperature_unit": "°C"}}}, nil
}

func (w *weatherHA) CallServiceResponse(_ context.Context, domain, service string, data map[string]any) (json.RawMessage, error) {
	w.asked = append(w.asked, fmt.Sprintf("%s.%s %v %v", domain, service, data["entity_id"], data["type"]))
	return json.RawMessage(w.answer), nil
}

// HC-10: the check passes with a forecast Mira's tool reads, per day and
// hour by hour, and names the entity when it cannot read one.
func TestHC10_WeatherForecastsReadByTheTool(t *testing.T) {
	now := clock.NewFake(time.Date(2026, 12, 5, 9, 0, 0, 0, time.Local))
	tomorrow := time.Date(2026, 12, 6, 12, 0, 0, 0, time.Local).Format(time.RFC3339)
	ha := &weatherHA{features: 3, answer: `{"weather.forecast_home":{"forecast":[{"datetime":"` + tomorrow + `","condition":"rainy","temperature":5}]}}`}
	r := checkWeather(context.Background(), ha, now)
	if !r.ok || r.detail != "weather.forecast_home" {
		t.Errorf("check %v", r)
	}
	if len(ha.asked) != 2 || !strings.HasSuffix(ha.asked[0], "daily") || !strings.HasSuffix(ha.asked[1], "hourly") {
		t.Errorf("asked %v, want daily and hourly", ha.asked)
	}
	ha = &weatherHA{features: 1, answer: `{"weather.other":{}}`}
	if r := checkWeather(context.Background(), ha, now); r.ok || !strings.Contains(r.detail, "weather.forecast_home") {
		t.Errorf("an answer that cannot be read passed: %v", r)
	}
}

// blueprintFake is Home Assistant's blueprint and automation side for
// HC-11: an automation uses the blueprint until it is deleted and the
// automations reloaded; ignoresUse makes it delete a blueprint in use.
type blueprintFake struct {
	blueprint, automation, loaded, ignoresUse bool
}

func (b *blueprintFake) Call(_ context.Context, cmd map[string]any) (json.RawMessage, error) {
	switch cmd["type"] {
	case "blueprint/save":
		b.blueprint = true
	case "blueprint/delete":
		if !b.blueprint {
			return nil, &haws.Error{Command: "blueprint/delete", Code: "unknown_error", Message: "No such file"}
		}
		if b.loaded && !b.ignoresUse {
			return nil, &haws.Error{Command: "blueprint/delete", Code: "home_assistant_error", Message: "Blueprint in use"}
		}
		b.blueprint = false
	}
	return json.RawMessage(`null`), nil
}

func (b *blueprintFake) CallService(_ context.Context, domain, service string, _ map[string]any, _ *haws.Target) error {
	b.loaded = b.automation
	return nil
}

func (b *blueprintFake) SaveAutomationConfig(context.Context, string, map[string]any) error {
	b.automation = true
	return nil
}

func (b *blueprintFake) DeleteAutomationConfig(context.Context, string) error {
	if !b.automation {
		return haws.ErrNoAutomation
	}
	b.automation = false
	return nil
}

// HC-11: the check passes when Home Assistant refuses a blueprint in use
// and deletes it after its automation, and fails when it deletes one in
// use; the probe is gone afterwards either way.
func TestHC11_ABlueprintInUseIsRefusedAndFreedAfterItsAutomation(t *testing.T) {
	ha := &blueprintFake{}
	if r := checkBlueprintRemoval(context.Background(), ha); !r.ok {
		t.Errorf("check %v", r)
	}
	if ha.blueprint || ha.automation {
		t.Errorf("probe left: %+v", ha)
	}
	ha = &blueprintFake{ignoresUse: true}
	if r := checkBlueprintRemoval(context.Background(), ha); r.ok || !strings.Contains(r.detail, "while in use") {
		t.Errorf("a blueprint deleted in use passed: %v", r)
	}
	if ha.blueprint || ha.automation {
		t.Errorf("probe left: %+v", ha)
	}
}

// usersFake is Home Assistant's users for HC-12: it reports an update as
// user_updated unless silent.
type usersFake struct {
	silent  bool
	users   map[string]bool // id → is admin
	handler haws.EventHandler
}

func (f *usersFake) Call(_ context.Context, cmd map[string]any) (json.RawMessage, error) {
	switch cmd["type"] {
	case "config/auth/create":
		f.users = map[string]bool{"probe": false}
		return json.RawMessage(`{"user":{"id":"probe"}}`), nil
	case "config/auth/update":
		f.users["probe"] = true
		if !f.silent && f.handler != nil {
			f.handler(haws.Event{EventType: "user_updated", Data: json.RawMessage(`{"user_id":"probe"}`)})
		}
		return json.RawMessage(`{}`), nil
	case "config/auth/list":
		out := []map[string]any{}
		for id, admin := range f.users {
			groups := []string{"system-users"}
			if admin {
				groups = []string{"system-admin"}
			}
			out = append(out, map[string]any{"id": id, "is_owner": false, "is_active": true, "group_ids": groups})
		}
		raw, _ := json.Marshal(out)
		return raw, nil
	case "config/auth/delete":
		delete(f.users, "probe")
		return json.RawMessage(`null`), nil
	}
	return nil, fmt.Errorf("unexpected %v", cmd["type"])
}

func (f *usersFake) Subscribe(_ context.Context, _ string, h haws.EventHandler) (func(), error) {
	f.handler = h
	return func() { f.handler = nil }, nil
}

func TestHC12_AUserMadeAdminIsReportedAsUserUpdated(t *testing.T) {
	ha := &usersFake{}
	if r := checkUserEvents(context.Background(), ha); !r.ok {
		t.Fatalf("check %v", r)
	}
	if len(ha.users) != 0 {
		t.Errorf("probe user left: %v", ha.users)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // the wait ends at once: no event is coming
	if r := checkUserEvents(ctx, &usersFake{silent: true}); r.ok || !strings.Contains(r.detail, "no user_updated") {
		t.Errorf("a silent Home Assistant passed: %v", r)
	}
}

// HC-14 Mira's code knows Home Assistant's tools by their real names
func TestHC14_MirasCodeKnowsHomeAssistantsToolsByTheirRealNames(t *testing.T) {
	tool := func(name string) mcp.Tool { return mcp.Tool{ToolDef: prompt.ToolDef{Server: "ha", Name: name}} }
	snap := structure.Build(structure.Registry{Entities: []haws.Entity{
		{EntityID: "script.umbenannt", UniqueID: "alles_auf", Platform: "script", Name: "Alles auf"}}})
	ctx := context.Background()
	if r := checkQuestions(ctx, []mcp.Tool{tool("intent__HassTurnOff"), tool("script__alles_auf")}, snap); !r.ok {
		t.Errorf("the names of now: %s", r)
	}
	for name, list := range map[string][]mcp.Tool{
		"another name for switching off": {tool("intent__TurnOff")},
		"a script without its entity":    {tool("intent__HassTurnOff"), tool("script__weg")},
	} {
		if r := checkQuestions(ctx, list, snap); r.ok || r.detail == "" {
			t.Errorf("%s: %s", name, r)
		}
	}
}
