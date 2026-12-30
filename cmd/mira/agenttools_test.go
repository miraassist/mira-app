package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/calc"
	"github.com/miraassist/mira-app/internal/hooks"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/mealplan"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/websearch"
)

// SM-20 Every shipped skill's agent is offered the tools its list names
// (docs/spec/skill-mcp.md). A skill whose agent lists a tool of a package not
// added here fails the test: add the package's tools as build does.
func TestSM20_EveryShippedSkillsAgentIsOfferedTheToolsItsListNames(t *testing.T) {
	const root = "../../skills"
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	checked := map[string]bool{}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(root, e.Name(), "SKILL.md"))
		if err != nil {
			continue // no skill's folder
		}
		// Given the shipped skills
		settings := map[string]any{"url": "http://skill.example", "token": "t"}
		loaded, _ := skills.Load([]string{root}, map[string]map[string]any{e.Name(): settings})
		if len(loaded) == 0 {
			loaded, _ = skills.Load([]string{root}, map[string]map[string]any{e.Name(): nil})
		}
		if len(loaded) != 1 {
			// One with settings of its own; it only matters with agents.
			if strings.Contains(string(raw), "\n    agents:") {
				t.Errorf("%s has agents and does not load here: give it its settings", e.Name())
			}
			continue
		}
		sk := loaded[0]
		for _, name := range sortedNames(sk.Agents) {
			def := sk.Agents[name]
			if len(def.Tools.Names) == 0 {
				continue
			}
			checked[name] = true
			t.Run(name, func(t *testing.T) {
				a, _, model := deliveryApp(t, fakellm.Step{Content: "ok"})
				a.skills = &skills.Set{Skills: loaded}
				// with Mira's own tools, their tools.star and their MCP servers
				a.tools.Add(calc.New(calc.Options{Lang: i18n.DE}).Tool())
				a.tools.Add(websearch.New(websearch.Options{Lang: i18n.DE, Logger: a.log}).Tools()...)
				a.tools.Add(hooks.Load("", i18n.DE, nil).Tools("regel", nil)...)
				a.tools.Add(mealplan.New(mealplan.Options{Lang: i18n.DE, Logger: a.log}).Tools()...)
				a.tools.Add(skills.StarlarkTools(loaded, nil, &a.reader, a.log)...)
				if sk.MCP != nil {
					// The way of a server's tools into a run is SM-12's.
					for _, n := range sk.MCP.Tools {
						a.tools.Add(tools.InternalTool{Name: sk.Name + "__" + n, Description: n, Skill: sk.Name, Background: true,
							ReadOnly: true, Schema: `{"type":"object","properties":{}}`})
					}
				}
				a.registerAgents(a.tools)
				// When a skill's background agent with a tools list runs
				input := `{"input":"x"}`
				if name == "essensplan.zutaten" { // it has an input schema of its own
					input = `{"adresse":"https://example.org/gulasch","portionen":4}`
				}
				_, err := a.agents.CallByName(context.Background(), name, json.RawMessage(input), agent.CallContext{})
				// (the model's "ok" may not be the answer the agent wants; what it was offered counts)
				if len(model.Requests()) == 0 {
					t.Fatalf("no run: %v", err)
				}
				// Then every tool of that list is offered to it
				req := model.Last().Request
				var got []string
				for _, tl := range req.Tools {
					got = append(got, tl.Function.Name)
				}
				if req.ToolChoice == "none" {
					t.Fatalf("no tool of %v is offered", def.Tools.Names)
				}
				for _, want := range def.Tools.Names {
					if !slices.Contains(got, want) {
						t.Errorf("%s is not offered, only %v", want, got)
					}
				}
			})
		}
	}
	// The two of issue #30, so that the walk over the folder cannot miss them.
	for _, name := range []string{"regel.schreiben", "kochen.rezept"} {
		if !checked[name] {
			t.Errorf("%s was not checked", name)
		}
	}
}
