package agent

import (
	"context"
	"strings"
	"testing"
)

// SM-21 A listed tool the agent does not get leaves a trace
// (docs/spec/skill-mcp.md).
func TestSM21_AListedToolTheAgentDoesNotGetLeavesATrace(t *testing.T) {
	e := setup(t)
	e.rt.Register(Spec{Name: "house.check", Description: "prüft das Haus", Profile: Background})
	// Given a background agent whose tools list names a tool that is offered and one that is not
	// (and another agent, whose name as a tool has no dot)
	spec := background("regel.schreiben", AllRights)
	spec.Tools = Tools{Kind: ListedTools, Names: []string{"look", "hook_try", "house.check"}}
	// When it runs
	if _, err := e.rt.Call(context.Background(), spec, "x", CallContext{Rights: AllRights, Skill: "regel"}); err != nil {
		t.Fatal(err)
	}
	// Then it runs with the first
	var got []string
	for _, tl := range e.main.reqs[0].Tools {
		got = append(got, tl.Function.Name)
	}
	if strings.Join(got, " ") != "look house_check" {
		t.Errorf("offered %v", got)
	}
	// And Mira logs one warning with the agent, the missing tool and the run's skill
	const msg = "the agent's list names tools it does not get; it runs without them"
	lines := e.logLines(t, msg)
	if len(lines) != 1 || !strings.Contains(lines[0], "level=WARN") || !strings.Contains(lines[0], "agent=regel.schreiben") ||
		!strings.Contains(lines[0], "tools=[hook_try]") || !strings.Contains(lines[0], "skill=regel") {
		t.Errorf("log %q", lines)
	}
	// With every tool there, none.
	spec.Tools.Names = []string{"look"}
	if _, err := e.rt.Call(context.Background(), spec, "x", CallContext{Rights: AllRights, Skill: "regel"}); err != nil {
		t.Fatal(err)
	}
	if lines := e.logLines(t, msg); len(lines) != 1 {
		t.Errorf("log %q", lines)
	}
}
