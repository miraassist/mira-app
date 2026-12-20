package conversation_test

import (
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
)

// toolDoneLine is the log line of the successful call of tool.
func toolDoneLine(h *harness, tool string) string {
	for _, l := range strings.Split(h.logs.String(), "\n") {
		if strings.Contains(l, "msg=\"tool done\"") && strings.Contains(l, "tool="+tool) && strings.Contains(l, "error=false") {
			return l
		}
	}
	return ""
}

func evalLogHarness(t *testing.T, eval bool) *harness {
	h := newHarnessWith(t, func(c *config.Config) { c.Server.Eval = eval },
		fakellm.Step{ToolCalls: []llm.ToolCall{fakellm.ToolCall("c1", "search__web_search", `{"query":"Pegel Rhein"}`)}},
		fakellm.Step{Content: "Der Pegel steht bei drei Metern."},
	)
	h.search.AddTool("web_search", "Searches the web.", `{"type":"object","properties":{"query":{"type":"string"}}}`, false,
		func(map[string]any) (string, bool) { return "3,02 m", false })
	h.say(t, config.ChannelVoice, "v1", "Wie hoch steht der Rhein?")
	return h
}

func TestET01_InEvalModeEveryToolCallIsLoggedWithItsArguments(t *testing.T) {
	h := evalLogHarness(t, true)
	line := toolDoneLine(h, "search__web_search")
	if line == "" || !strings.Contains(line, "Pegel Rhein") {
		t.Errorf("no tool line with its arguments:\n%s", h.logs.String())
	}
}

func TestET02_OutsideEvalModeASuccessfulCallIsLoggedWithoutThem(t *testing.T) {
	h := evalLogHarness(t, false)
	line := toolDoneLine(h, "search__web_search")
	if line == "" || strings.Contains(line, "args=") {
		t.Errorf("want the tool line without arguments, got %q", line)
	}
}
