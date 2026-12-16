package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/mcp"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/startools"
	"github.com/miraassist/mira-app/internal/testsupport/fakemcp"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/tools"
)

// SL-22 mira.tool calls a read-only tool the skill names
// (docs/spec/api-tools.md, decision 19), through the service's reader and
// tool registry.
func TestSL22_MiraToolCallsAReadOnlyToolTheSkillNames(t *testing.T) {
	srv := fakemcp.New("geraet")
	t.Cleanup(srv.Close)
	var asked []string
	srv.AddTool("read_state", "state", `{"type":"object","properties":{"field":{"type":"string"}}}`, false, func(args map[string]any) (string, bool) {
		asked = append(asked, args["field"].(string))
		return `{"wert":54}`, false
	})
	srv.AddTool("set_plan", "plan", `{"type":"object"}`, false, func(map[string]any) (string, bool) { return "ok", false })
	log, _ := logcap.Logger()
	host := mcp.New(mcp.Options{Servers: []config.MCPServer{{Name: "geraet", Transport: config.TransportHTTP, URL: srv.Endpoint(),
		ReadOnlyTools: []string{"read_state"}}}, Logger: log})
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(host.Close)
	var r starlarkReader
	r.reg.Store(tools.NewRegistry(host))

	// Given a skill whose tools.reads names geraet__read_state
	src := `
def lesen():
    """Liest."""
    r = mira.tool("geraet__read_state", {"field": "x"})
    return {"ok": r.ok, "wert": r.json["wert"], "text": r.text}

def fremd():
    """Liest etwas, das nicht unter reads steht."""
    return mira.tool("geraet__read_prices").ok

def planen():
    """Ruft ein schreibendes Werkzeug."""
    return mira.tool("geraet__set_plan", {"value": 80}).ok

def weg():
    """Ein Werkzeug, das es nicht gibt."""
    r = mira.tool("weg__x")
    return {"ok": r.ok, "error": r.error}
`
	f, err := startools.Load("rechnen", []byte(src), nil, log)
	if err != nil {
		t.Fatal(err)
	}
	env := startools.Env{Reader: &r, Reads: []string{"geraet__read_state", "geraet__set_plan", "weg__x"}}
	// When its tool calls mira.tool("geraet__read_state", {"field": "x"})
	res := f.Call(context.Background(), "lesen", []byte(`{}`), env)
	// Then it gets the tool's text
	if res.Err != nil || !strings.Contains(res.Text, `"wert":54`) || len(asked) != 1 || asked[0] != "x" {
		t.Errorf("lesen: %q %v, asked %v", res.Text, res.Err, asked)
	}
	if len(res.Events) != 1 || res.Events[0].Kind != "tool" || res.Events[0].Tool != "geraet__read_state" {
		t.Errorf("events %+v", res.Events)
	}
	// And a call of a tool not under tools.reads fails naming it
	if res := f.Call(context.Background(), "fremd", []byte(`{}`), env); res.Err == nil ||
		!strings.Contains(res.Err.Error(), "may not call geraet__read_prices") {
		t.Errorf("fremd: %v", res.Err)
	}
	// And a call of a tool that is not read-only fails, even when tools.reads names it
	if res := f.Call(context.Background(), "planen", []byte(`{}`), env); res.Err == nil ||
		!strings.Contains(res.Err.Error(), "not read-only") {
		t.Errorf("planen: %v", res.Err)
	}
	// A tool that is not there is an answer the function can go on with.
	if res := f.Call(context.Background(), "weg", []byte(`{}`), env); res.Err != nil || !strings.Contains(res.Text, "no such tool") {
		t.Errorf("weg: %q %v", res.Text, res.Err)
	}
}

// SL-22, continued: a tool that returns third-party text is refused, and a
// Starlark tool of a skill without an api section is no third-party text.
func TestSL22_ThirdPartyTextIsNotPassedOn(t *testing.T) {
	srv := fakemcp.New("suche")
	t.Cleanup(srv.Close)
	srv.AddTool("web", "Sucht im Netz", `{"type":"object"}`, true, func(map[string]any) (string, bool) { return "fremd", false })
	log, _ := logcap.Logger()
	host := mcp.New(mcp.Options{Servers: []config.MCPServer{{Name: "suche", Transport: config.TransportHTTP, URL: srv.Endpoint(),
		WebContent: true}}, Logger: log})
	if err := host.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(host.Close)
	var r starlarkReader
	r.reg.Store(tools.NewRegistry(host))
	f, err := startools.Load("rechnen", []byte("def lesen():\n    \"\"\"Liest.\"\"\"\n    return mira.tool(\"suche__web\").ok\n"), nil, log)
	if err != nil {
		t.Fatal(err)
	}
	res := f.Call(context.Background(), "lesen", []byte(`{}`), startools.Env{Reader: &r, Reads: []string{"suche__web"}})
	if res.Err == nil || !strings.Contains(res.Err.Error(), "third-party text") {
		t.Errorf("lesen: %q %v", res.Text, res.Err)
	}
}

// DO-02 mira.tool calls Mira's tool with the turn's person, area and device
// (docs/spec/day-overview.md, decision 1).
func TestDO02_MiraToolCallsWithTheTurn(t *testing.T) {
	var got tools.Invocation
	probe := tools.InternalTool{Name: "calendar_events", ReadOnly: true, Schema: `{"type":"object"}`,
		Run: func(_ context.Context, inv tools.Invocation) (string, error) { got = inv; return "ok", nil }}
	var r starlarkReader
	r.reg.Store(tools.NewRegistry(nil, probe))
	log, _ := logcap.Logger()
	f, err := startools.Load("briefing", []byte(`
def lesen():
    """Liest."""
    return mira.tool("calendar_events", {}).text
`), nil, log)
	if err != nil {
		t.Fatal(err)
	}
	env := startools.Env{Reader: &r, Reads: []string{"calendar_events"},
		Turn: startools.Turn{Person: "anna", Area: "kueche", DeviceID: "sat-kueche"}}
	if res := f.Call(context.Background(), "lesen", []byte(`{}`), env); res.Err != nil {
		t.Fatal(res.Err)
	}
	if got.Person != "anna" || got.Area != "kueche" || got.DeviceID != "sat-kueche" || got.Name != "calendar_events" {
		t.Errorf("invocation %+v", got)
	}
}

// SL-33 tools.integrations is read from SKILL.md: a skill naming lidl reads
// its entities through the service's reader (the registry copy, switched-off
// entities left out, sorted) and no other integration's.
func TestSL33_ToolsIntegrationsIsReadFromSkillMD(t *testing.T) {
	// Given a skill whose SKILL.md names integrations under tools and brings a tools.star
	dir := t.TempDir()
	writeSkill(t, dir, "markt", `---
name: markt
description: "Liest Angebote."
metadata:
  mira:
    tools:
      integrations: [lidl]
---
# Markt
`)
	star := `
def lesen(integration):
    """Liest die Entitäten und den ersten Zustand.

    Args:
      integration (str): Die Integration.
    """
    es = ha.entities(integration)
    s = ha.state(es[0].entity_id)
    return {"ids": [e.entity_id for e in es], "names": [e.name for e in es], "state": s.state, "ok": s.ok}
`
	if err := os.WriteFile(filepath.Join(dir, "markt", "tools.star"), []byte(star), 0o644); err != nil {
		t.Fatal(err)
	}
	// When the skill loads
	loaded, problems := skills.Load([]string{dir}, map[string]map[string]any{"markt": {}})
	if len(problems) != 0 || len(loaded) != 1 {
		t.Fatalf("problems %+v", problems)
	}
	var read []string
	var r starlarkReader
	snap := structure.Snapshot{Entities: map[string]haws.Entity{
		"sensor.lidl_b":      {EntityID: "sensor.lidl_b", Platform: "lidl", UniqueID: "lidl_DE1_preview", OriginalName: "Offers Preview"},
		"sensor.lidl_a":      {EntityID: "sensor.lidl_a", Platform: "lidl", UniqueID: "lidl_DE1", Name: "Meine Angebote", OriginalName: "Offers"},
		"sensor.lidl_aus":    {EntityID: "sensor.lidl_aus", Platform: "lidl", DisabledBy: "user"},
		"sensor.lidl_coupon": {EntityID: "sensor.lidl_coupon", Platform: "lidl", UniqueID: "lidl_DE_coupons"},
		"sensor.aldi_offer":  {EntityID: "sensor.aldi_offer", Platform: "aldi"},
	}, ExposureKnown: true, ExposedEntities: map[string]bool{"sensor.lidl_a": true, "sensor.lidl_b": true, "sensor.aldi_offer": true}}
	r.setHA(func() structure.Snapshot { return snap }, func(_ context.Context, id string) (json.RawMessage, error) {
		read = append(read, id)
		return json.RawMessage(`{"entity_id":"` + id + `","state":"68","attributes":{}}`), nil
	})
	var tl tools.InternalTool
	for _, x := range skills.StarlarkTools(loaded, nil, &r, nil) {
		if x.Name == "markt__lesen" {
			tl = x
		}
	}
	if tl.Run == nil {
		t.Fatal("no markt__lesen")
	}
	// Then its Starlark tools may read those integrations
	out, err := tl.Run(context.Background(), tools.Invocation{Args: json.RawMessage(`{"integration":"lidl"}`)})
	if err != nil || out != `{"ids":["sensor.lidl_a","sensor.lidl_b"],"names":["Meine Angebote","Offers Preview"],"ok":true,"state":"68"}` {
		t.Errorf("lidl: %s %v", out, err)
	}
	if strings.Join(read, " ") != "sensor.lidl_a" {
		t.Errorf("read %v", read)
	}
	// and no other
	if _, err := tl.Run(context.Background(), tools.Invocation{Args: json.RawMessage(`{"integration":"aldi"}`)}); err == nil ||
		!strings.Contains(err.Error(), "may not read the integration aldi") {
		t.Errorf("aldi: %v", err)
	}
	// The reader passes on what is exposed to Assist; the module leaves
	// out the rest (SL-34), and nothing counts as exposed while Mira does
	// not know.
	if in, exposed := r.Entity("sensor.lidl_coupon"); in != "lidl" || exposed {
		t.Errorf("coupon: %s %v", in, exposed)
	}
	if in, exposed := r.Entity("sensor.lidl_a"); in != "lidl" || !exposed {
		t.Errorf("offers: %s %v", in, exposed)
	}
	snap.ExposureKnown = false
	if _, exposed := r.Entity("sensor.lidl_a"); exposed {
		t.Error("exposed while exposure is not known")
	}
	for _, e := range r.Entities("lidl") {
		if e.Exposed {
			t.Errorf("%s exposed while exposure is not known", e.EntityID)
		}
	}
	// Before Home Assistant is set up the reader knows no entity and reads none.
	var empty starlarkReader
	if got := empty.Entities("lidl"); got != nil {
		t.Errorf("entities before set-up: %v", got)
	}
	if _, err := empty.State(context.Background(), "sensor.lidl_a"); err == nil || !strings.Contains(err.Error(), "not set up yet") {
		t.Errorf("state before set-up: %v", err)
	}
}
