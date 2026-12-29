package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/assistprompt"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/massapi"
	"github.com/miraassist/mira-app/internal/mcp"
	"github.com/miraassist/mira-app/internal/removal"
	"github.com/miraassist/mira-app/internal/retry"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/weather"
)

// compat checks what Mira relies on against the running test Home Assistant,
// with Mira's own code and with Mira's token, the owner's (docs/spec/ha-compat.md).

// check is the outcome of one check: its id, whether it passed, and what
// came or was missing.
type check struct {
	id, what string
	ok       bool
	// skipped: the check had nothing to check here (ok, said apart).
	skipped bool
	detail  string
}

func (c check) String() string {
	state := "ok  "
	switch {
	case !c.ok:
		state = "FAIL"
	case c.skipped:
		state = "skip"
	}
	s := fmt.Sprintf("%s %s %s", state, c.id, c.what)
	if c.detail != "" {
		s += ": " + c.detail
	}
	return s
}

// The tools Mira relies on by name, and of them the ones Home Assistant must
// mark read-only.
var (
	compatTools    = []string{"GetLiveContext", "GetDateTime", "HassTurnOn", "HassTurnOff"}
	compatReadOnly = []string{"GetLiveContext", "GetDateTime"}
	// The actions Mira calls by name.
	compatActions = []string{"assist_satellite.announce", "assist_satellite.start_conversation", "tts.speak",
		"media_player.play_media", "media_player.media_stop", "notify.send_message", "light.turn_on", "light.turn_off"}
)

func compatCmd(ctx context.Context, dir string) error {
	e := loadEnv(dir)
	token := e["TESTHA_ADMIN_TOKEN"]
	if token == "" {
		return fmt.Errorf("no TESTHA_ADMIN_TOKEN in testenv/.env; run testha up first")
	}
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	var results []check

	host := mcp.New(mcp.Options{Logger: quiet, Servers: []config.MCPServer{
		{Name: "ha", Transport: config.TransportHTTP, URL: haURL + "/api/mcp/assist", Token: token},
	}})
	defer host.Close()
	err := host.Start(ctx)
	results = append(results, check{id: "HC-01", what: "MCP server answers Mira's token", ok: err == nil, detail: errText(err)})

	c, stop, err := connect(ctx, token)
	if err != nil {
		return fmt.Errorf("websocket with Mira's token: %w", err)
	}
	defer stop()
	ws, snap := checkWebsocket(ctx, c)
	if results[0].ok {
		results = append(results, checkTools(host.Tools()), checkQuestions(ctx, host.Tools(), snap), checkPrompt(ctx, host, snap.SatelliteDevices))
	}
	results = append(results, ws, checkThread(ctx, c), checkWeather(ctx, c, clock.Real()), checkBlueprintRemoval(ctx, c),
		checkUserEvents(ctx, c),
		checkMusicAssistant(ctx, snap, maClient{&massapi.Client{Token: e["MA_TOKEN"], Log: quiet}}, e["MA_TOKEN"] != ""))
	services, err := c.Services(ctx)
	if err != nil {
		results = append(results, check{id: "HC-05", what: "actions Mira calls", detail: err.Error()})
	} else {
		results = append(results, checkActions(services))
	}
	// The log since the container's last start.
	started, err := exec.CommandContext(ctx, "docker", "inspect", "-f", "{{.State.StartedAt}}", "mira-test-ha").Output()
	var logs []byte
	if err == nil {
		logs, err = exec.CommandContext(ctx, "docker", "logs", "--since", strings.TrimSpace(string(started)), "mira-test-ha").CombinedOutput()
	}
	if err != nil {
		results = append(results, check{id: "HC-06", what: "integration loads cleanly", detail: "docker logs: " + err.Error()})
	} else {
		results = append(results, checkLog(string(logs)))
	}
	out, err := exec.CommandContext(ctx, "docker", "exec", "mira-test-ha", "python3", "-c",
		"from homeassistant.helpers import config_entry_oauth2_flow as f; print(hasattr(f.LocalOAuth2Implementation, 'token_auth_method'))").CombinedOutput()
	results = append(results, checkOAuth(string(out), err))
	results = append(results, checkMealie(ctx, e)...)

	failed := 0
	for _, r := range results {
		fmt.Println(r)
		if !r.ok {
			failed++
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d checks failed", failed, len(results))
	}
	return nil
}

// checkTools: HC-02. The tools Mira names are there with any prefix, and Home
// Assistant marks the reading ones read-only itself.
func checkTools(tools []mcp.Tool) check {
	r := check{id: "HC-02", what: "tools Mira relies on"}
	var missing, writable []string
	for _, name := range compatTools {
		i := slices.IndexFunc(tools, func(t mcp.Tool) bool { return t.Name == name || strings.HasSuffix(t.Name, "__"+name) })
		switch {
		case i < 0:
			missing = append(missing, name)
		case slices.Contains(compatReadOnly, name) && !tools[i].ReadOnly:
			writable = append(writable, tools[i].Name)
		}
	}
	switch {
	case len(missing) > 0:
		r.detail = "missing " + strings.Join(missing, ", ")
	case len(writable) > 0:
		r.detail = "not read-only by Home Assistant: " + strings.Join(writable, ", ")
	default:
		r.ok = true
		r.detail = fmt.Sprintf("%d tools", len(tools))
	}
	return r
}

// checkQuestions: HC-14. Mira's code knows Home Assistant's tools by the names
// it really gives them: the question for a lock is worded, not the general
// one, and each script's tool is found in the house (docs/spec/hooks.md, A
// script called as a tool).
func checkQuestions(ctx context.Context, list []mcp.Tool, snap structure.Snapshot) check {
	r := check{id: "HC-14", what: "the names of Home Assistant's tools in Mira's questions"}
	house := structure.Build(structure.Registry{Entities: []haws.Entity{{EntityID: "lock.probe", Name: "Probe"}},
		Exposed: map[string]bool{"lock.probe": true}})
	guard := tools.NewGuard(i18n.DE, config.Default().Security, nil, func() structure.Snapshot { return house }, alwaysAsk{})
	worded, scripts := false, 0
	for _, t := range list {
		if script, ok := strings.CutPrefix(t.Name, "script__"); ok {
			if _, known := snap.Script(script); !known {
				r.detail = fmt.Sprintf("no script entity for the tool %s", t.Name)
				return r
			}
			scripts++
		}
		spec := tools.Spec{ToolDef: t.ToolDef}
		if spec.BareName() != "HassTurnOff" {
			continue
		}
		ts := &tools.TurnState{ForeignBefore: true}
		guard.Check(ctx, ts, spec, json.RawMessage(`{"name":"Probe"}`))
		if q := ts.FixedQuestion(); q != "Soll ich Probe aufschließen?" {
			r.detail = fmt.Sprintf("%s asks %q", t.Name, q)
			return r
		}
		worded = true
	}
	if !worded {
		r.detail = "no tool HassTurnOff"
		return r
	}
	r.ok = true
	r.detail = fmt.Sprintf("a lock is worded, %d scripts found", scripts)
	return r
}

type alwaysAsk struct{}

func (alwaysAsk) Decide(context.Context, tools.Call) tools.Decision {
	return tools.Decision{Outcome: tools.NeedsConfirmation}
}

// checkPrompt: HC-03. Mira's prompt cache gets a prompt, and each satellite's
// own lines are a small part at its end.
func checkPrompt(ctx context.Context, src assistprompt.Source, satellites []string) check {
	r := check{id: "HC-03", what: "Home Assistant's prompt"}
	cache := assistprompt.New(assistprompt.Options{Source: src, Server: "ha",
		Devices: func() []string { return satellites }, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if _, err := cache.Refresh(ctx); err != nil {
		r.detail = err.Error()
		return r
	}
	if err := cache.Problem(); err != nil {
		r.detail = err.Error()
		return r
	}
	text := cache.Text()
	for _, dev := range satellites {
		if tail := cache.Tail(dev); len(tail)*10 > len(text) {
			r.detail = fmt.Sprintf("the lines of satellite %s are %d of %d characters", dev, len(tail), len(text))
			return r
		}
	}
	r.ok = true
	r.detail = fmt.Sprintf("%d characters, %d satellites", len(text), len(satellites))
	return r
}

// checkWebsocket: HC-04. The commands the service sends answer Mira's token.
// It returns the house structure built from the registries, as Mira builds it.
func checkWebsocket(ctx context.Context, c *haws.Client) (check, structure.Snapshot) {
	r := check{id: "HC-04", what: "websocket commands of the service"}
	areas, err := c.Areas(ctx)
	if err != nil || len(areas) == 0 {
		r.detail = fmt.Sprintf("areas: %d, %v", len(areas), err)
		return r, structure.Snapshot{}
	}
	devices, err := c.Devices(ctx)
	if err != nil || len(devices) == 0 {
		r.detail = fmt.Sprintf("devices: %d, %v", len(devices), err)
		return r, structure.Snapshot{}
	}
	entities, err := c.Entities(ctx)
	if err != nil || len(entities) == 0 {
		r.detail = fmt.Sprintf("entities: %d, %v", len(entities), err)
		return r, structure.Snapshot{}
	}
	snap := structure.Build(structure.Registry{Areas: areas, Devices: devices, Entities: entities})
	states, err := c.GetStates(ctx, haws.StateFilter{Domains: []string{"sensor"}})
	if err != nil || len(states) == 0 {
		r.detail = fmt.Sprintf("states: %d, %v", len(states), err)
		return r, snap
	}
	now := time.Now()
	if _, err := c.History(ctx, states[0].EntityID, now.Add(-time.Hour), now); err != nil {
		r.detail = "history: " + err.Error()
		return r, snap
	}
	if _, err := c.Statistics(ctx, []string{states[0].EntityID}, now.Add(-24*time.Hour), "hour"); err != nil {
		r.detail = "statistics: " + err.Error()
		return r, snap
	}
	// The recorded action calls, which the routines read covers from
	// (docs/spec/routines.md, decision 24).
	if _, err := c.ActionCalls(ctx, "cover", now.Add(-24*time.Hour), now); err != nil {
		r.detail = "recorded action calls: " + err.Error()
		return r, snap
	}
	r.ok = true
	r.detail = fmt.Sprintf("%d areas, %d devices, %d entities, %d sensors", len(areas), len(devices), len(entities), len(states))
	return r, snap
}

// caller is a websocket command with its answer.
type caller interface {
	Call(ctx context.Context, command map[string]any) (json.RawMessage, error)
}

// checkThread: HC-08. The commands of Matter over Thread
// (docs/spec/device-onboarding.md, rows T1 to T3) answer: the Thread
// networks, the credentials of the preferred one (or the only one), and the
// Matter server takes them. The credentials are never printed: they hold the
// network's key. A Home Assistant without a Thread network (the thread
// integration not set up, or no network known) skips it: the border router
// is only in a private compose file.
func checkThread(ctx context.Context, c caller) check {
	r := check{id: "HC-08", what: "thread and matter commands of the onboarding"}
	raw, err := c.Call(ctx, map[string]any{"type": "get_config"})
	if err != nil {
		r.detail = "get_config: " + err.Error()
		return r
	}
	var config struct {
		Components []string `json:"components"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		r.detail = fmt.Sprintf("get_config: %v in %q", err, cut(string(raw), 120))
		return r
	}
	if !slices.Contains(config.Components, "thread") {
		r.ok, r.skipped, r.detail = true, true, "no Thread network: the thread integration is not set up"
		return r
	}
	raw, err = c.Call(ctx, map[string]any{"type": "thread/list_datasets"})
	if err != nil {
		r.detail = "thread/list_datasets: " + err.Error()
		return r
	}
	var list struct {
		Datasets []struct {
			ID        string `json:"dataset_id"`
			Name      string `json:"network_name"`
			Preferred bool   `json:"preferred"`
		} `json:"datasets"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		r.detail = fmt.Sprintf("thread/list_datasets: %v in %q", err, cut(string(raw), 120))
		return r
	}
	if len(list.Datasets) == 0 {
		r.ok, r.skipped, r.detail = true, true, "no Thread network: thread/list_datasets names none"
		return r
	}
	net := list.Datasets[0]
	for _, d := range list.Datasets {
		if d.Preferred {
			net = d
		}
	}
	raw, err = c.Call(ctx, map[string]any{"type": "thread/get_dataset_tlv", "dataset_id": net.ID})
	if err != nil {
		r.detail = "thread/get_dataset_tlv of " + net.Name + ": " + err.Error()
		return r
	}
	var tlv struct {
		TLV string `json:"tlv"`
	}
	if json.Unmarshal(raw, &tlv) != nil || tlv.TLV == "" {
		r.detail = fmt.Sprintf("thread/get_dataset_tlv of %s: an answer of %d bytes without credentials", net.Name, len(raw))
		return r
	}
	if _, err := c.Call(ctx, map[string]any{"type": "matter/set_thread", "thread_operation_dataset": tlv.TLV}); err != nil {
		r.detail = "matter/set_thread: " + err.Error()
		return r
	}
	r.ok = true
	r.detail = fmt.Sprintf("%d networks, %s given to the matter server", len(list.Datasets), net.Name)
	return r
}

// blueprintHA is what HC-11 needs of Home Assistant.
type blueprintHA interface {
	removal.Caller
	CallService(ctx context.Context, domain, service string, data map[string]any, target *haws.Target) error
	SaveAutomationConfig(ctx context.Context, id string, config map[string]any) error
	DeleteAutomationConfig(ctx context.Context, id string) error
}

// The probe of HC-11: a blueprint outside Mira's folders, so a cleanup
// never takes it, and an automation made from it.
const (
	probeBlueprint  = "mira_compat/removal_probe.yaml"
	probeAutomation = "mira_compat_removal_probe"
	probeYAML       = `blueprint:
  name: Mira compat removal probe
  domain: automation
  input: {}
triggers:
  - trigger: event
    event_type: mira_compat_removal_probe
actions: []
`
)

// checkBlueprintRemoval: HC-11. The order Mira's cleanup relies on
// (docs/spec/removal.md): a blueprint in use is refused as "Blueprint in
// use"; once its automation is deleted and the automations reloaded, it is
// deleted. The probe is removed in any case.
func checkBlueprintRemoval(ctx context.Context, c blueprintHA) check {
	r := check{id: "HC-11", what: "a blueprint is refused while in use, deleted after its automation"}
	noRetry := retry.Policy{Attempts: 1}
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	defer func() {
		_ = c.DeleteAutomationConfig(ctx, probeAutomation)
		_, _ = c.Call(ctx, map[string]any{"type": "blueprint/delete", "domain": "automation", "path": probeBlueprint})
	}()
	if _, err := c.Call(ctx, map[string]any{"type": "blueprint/save", "domain": "automation",
		"path": strings.TrimSuffix(probeBlueprint, ".yaml"), "yaml": probeYAML, "allow_override": true}); err != nil {
		r.detail = "blueprint/save: " + err.Error()
		return r
	}
	if err := c.SaveAutomationConfig(ctx, probeAutomation, map[string]any{"alias": "Mira compat removal probe",
		"use_blueprint": map[string]any{"path": probeBlueprint, "input": map[string]any{}}}); err != nil {
		r.detail = "saving the automation: " + err.Error()
		return r
	}
	if err := c.CallService(ctx, "automation", "reload", map[string]any{"id": probeAutomation}, nil); err != nil {
		r.detail = "automation.reload of the probe: " + err.Error()
		return r
	}
	err := removal.DeleteBlueprint(ctx, c, noRetry, quiet, "automation", probeBlueprint)
	if !errors.Is(err, removal.ErrInUse) {
		r.detail = fmt.Sprintf("blueprint/delete while in use answered %v, want \"Blueprint in use\"", err)
		return r
	}
	if err := c.DeleteAutomationConfig(ctx, probeAutomation); err != nil {
		r.detail = "deleting the automation: " + err.Error()
		return r
	}
	if err := c.CallService(ctx, "automation", "reload", map[string]any{}, nil); err != nil {
		r.detail = "automation.reload: " + err.Error()
		return r
	}
	if err := removal.DeleteBlueprint(ctx, c, noRetry, quiet, "automation", probeBlueprint); err != nil {
		r.detail = "blueprint/delete after the automation: " + err.Error()
		return r
	}
	r.ok = true
	return r
}

// forecaster is what HC-10 needs of Home Assistant.
type forecaster interface {
	GetStates(ctx context.Context, f haws.StateFilter) ([]haws.State, error)
	CallServiceResponse(ctx context.Context, domain, service string, data map[string]any) (json.RawMessage, error)
}

// checkWeather: HC-10. weather.get_forecasts of every weather entity of the
// test HA, read by Mira's own tool (docs/spec/weather.md, step 3): per day,
// and hour by hour where the entity offers it.
func checkWeather(ctx context.Context, c forecaster, clk clock.Clock) check {
	r := check{id: "HC-10", what: "weather forecasts read by weather_forecast"}
	states, err := c.GetStates(ctx, haws.StateFilter{Domains: []string{"weather"}})
	if err != nil {
		r.detail = "weather states: " + err.Error()
		return r
	}
	var entities []weather.Entity
	for _, s := range states {
		f, _ := s.Attributes["supported_features"].(float64)
		entities = append(entities, weather.Entity{ID: s.EntityID, Name: s.FriendlyName(), State: s.State,
			Features: int(f), Attributes: s.Attributes})
	}
	if len(entities) == 0 {
		r.detail = "no weather entity"
		return r
	}
	tool := weather.New(weather.Options{Lang: i18n.DE, Clock: clk, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Entities: func(context.Context) ([]weather.Entity, error) { return entities, nil },
		Forecast: func(ctx context.Context, entity, form string) (json.RawMessage, error) {
			return c.CallServiceResponse(ctx, "weather", "get_forecasts", map[string]any{"entity_id": entity, "type": form})
		}}).Tool()
	var read []string
	for _, e := range entities {
		forms := []bool{false}
		if e.Features&2 != 0 {
			forms = append(forms, true)
		}
		for _, hourly := range forms {
			args, _ := json.Marshal(map[string]any{"weather": e.ID, "from": "+0", "to": "+1", "hourly": hourly})
			out, err := tool.Run(ctx, tools.Invocation{Args: args})
			if err == nil && !strings.Contains(out, "(morgen)") {
				err = fmt.Errorf("no line of tomorrow in %q", cut(out, 200))
			}
			if err != nil {
				r.detail = fmt.Sprintf("%s (hourly %v): %v", e.ID, hourly, err)
				return r
			}
		}
		read = append(read, e.ID)
	}
	r.ok = true
	r.detail = strings.Join(read, ", ")
	return r
}

func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// checkActions: HC-05. The actions Mira calls by name exist.
func checkActions(services map[string]map[string][]string) check {
	r := check{id: "HC-05", what: "actions Mira calls"}
	var missing []string
	for _, a := range compatActions {
		domain, name, _ := strings.Cut(a, ".")
		if _, ok := services[domain][name]; !ok {
			missing = append(missing, a)
		}
	}
	if len(missing) > 0 {
		r.detail = "missing " + strings.Join(missing, ", ")
		return r
	}
	r.ok = true
	return r
}

// checkLog: HC-06. Home Assistant's log (since its last start) has no
// deprecation of the integration's use of Home Assistant and no failed setup.
// That the Mira service was not reachable for a while is no matter of
// compatibility.
func checkLog(log string) check {
	r := check{id: "HC-06", what: "integration loads cleanly"}
	var bad []string
	for _, l := range strings.Split(log, "\n") {
		mira := strings.Contains(l, "custom_components.mira") || strings.Contains(l, "custom_components/mira") ||
			strings.Contains(l, "custom integration 'mira'") || strings.Contains(l, "integration mira")
		if !mira {
			continue
		}
		low := strings.ToLower(l)
		if strings.Contains(low, "deprecated") || strings.Contains(low, "breaks in") || strings.Contains(low, "will stop working") ||
			strings.Contains(low, "error setting up") || strings.Contains(low, "setup failed") || strings.Contains(low, "error loading") {
			bad = append(bad, "\n     "+strings.TrimSpace(ansi.ReplaceAllString(l, "")))
		}
	}
	if len(bad) > 0 {
		r.detail = fmt.Sprintf("%d lines:%s", len(bad), strings.Join(bad, ""))
		return r
	}
	r.ok = true
	return r
}

// checkOAuth: HC-07. Home Assistant's OAuth helper can send the secret as
// HTTP Basic (2026.11).
func checkOAuth(out string, err error) check {
	r := check{id: "HC-07", what: "OAuth helper sends the secret as HTTP Basic"}
	if err != nil {
		r.detail = strings.TrimSpace(out + " " + err.Error())
		return r
	}
	r.ok = strings.TrimSpace(out) == "True"
	if !r.ok {
		r.detail = "token_auth_method is missing"
	}
	return r
}

// ansi are the colour codes of Home Assistant's log.
var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// usersHA is what HC-12 needs of Home Assistant.
type usersHA interface {
	caller
	Subscribe(ctx context.Context, eventType string, handler haws.EventHandler) (func(), error)
}

// checkUserEvents: HC-12. A user made admin is reported as the event
// user_updated with its user id, and config/auth/list then shows it as Home
// Assistant counts an admin (User.is_admin: the owner, or active and in the
// group system-admin) (docs/spec/permissions.md, Open 2): the service can
// keep Home Assistant's users without asking again. A probe user is made and
// deleted.
func checkUserEvents(ctx context.Context, c usersHA) check {
	r := check{id: "HC-12", what: "a user made admin is reported as user_updated"}
	raw, err := c.Call(ctx, map[string]any{"type": "config/auth/create", "name": "Mira compat probe",
		"group_ids": []string{"system-users"}, "local_only": true})
	if err != nil {
		r.detail = "config/auth/create: " + err.Error()
		return r
	}
	var made struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(raw, &made); err != nil || made.User.ID == "" {
		r.detail = "config/auth/create answered " + cut(string(raw), 200)
		return r
	}
	id := made.User.ID
	defer func() { _, _ = c.Call(ctx, map[string]any{"type": "config/auth/delete", "user_id": id}) }()
	updated := make(chan string, 4)
	stop, err := c.Subscribe(ctx, "user_updated", func(e haws.Event) {
		var d struct {
			UserID string `json:"user_id"`
		}
		_ = json.Unmarshal(e.Data, &d)
		select {
		case updated <- d.UserID:
		default:
		}
	})
	if err != nil {
		r.detail = "subscribing to user_updated: " + err.Error()
		return r
	}
	defer stop()
	if _, err := c.Call(ctx, map[string]any{"type": "config/auth/update", "user_id": id,
		"group_ids": []string{"system-admin"}}); err != nil {
		r.detail = "config/auth/update: " + err.Error()
		return r
	}
	// real time: a bound of waiting for Home Assistant's event; the check runs against the real test HA
	wait, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for {
		select {
		case got := <-updated:
			if got != id {
				continue
			}
		case <-wait.Done():
			r.detail = "no user_updated for the probe user within 10 s"
			return r
		}
		break
	}
	raw, err = c.Call(ctx, map[string]any{"type": "config/auth/list"})
	if err != nil {
		r.detail = "config/auth/list: " + err.Error()
		return r
	}
	var users []struct {
		ID       string   `json:"id"`
		IsOwner  bool     `json:"is_owner"`
		IsActive bool     `json:"is_active"`
		GroupIDs []string `json:"group_ids"`
	}
	if err := json.Unmarshal(raw, &users); err != nil {
		r.detail = "config/auth/list answered " + cut(string(raw), 200)
		return r
	}
	for _, u := range users {
		if u.ID == id {
			if !u.IsOwner && !(u.IsActive && slices.Contains(u.GroupIDs, "system-admin")) {
				r.detail = fmt.Sprintf("config/auth/list does not show the probe as an admin after the update: active %v, groups %v", u.IsActive, u.GroupIDs)
				return r
			}
			r.ok = true
			return r
		}
	}
	r.detail = "the probe user is not in config/auth/list"
	return r
}
