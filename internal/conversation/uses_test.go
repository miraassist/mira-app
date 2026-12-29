package conversation_test

import (
	"context"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
)

// KU-11 A job's run gets the tools of the skills it uses
// (docs/spec/kurioses.md, decision 10).
func TestKU11_AJobsRunGetsTheToolsOfTheSkillsItUses(t *testing.T) {
	// Given a job template that uses a skill with tools (here paperless's),
	// and that skill is switched on
	p := newPaperless(t,
		fakellm.Step{ToolCalls: []llm.ToolCall{fakellm.ToolCall("q", "paperless__query_documents", `{"query":"x"}`)}},
		fakellm.Step{Content: `{"importance":0,"spoken":""}`})
	if _, _, err := p.engine.RunTask(context.Background(), "abfall", "", "", []string{"paperless"}, "Prüf den Kalender."); err != nil {
		t.Fatal(err)
	}
	// Then its run is offered that skill's tools
	if got := offered(p.llm.Last().Request); len(got) != 2 {
		t.Errorf("offered %v", got)
	}
	// And a call of one runs it
	if len(p.server.Calls()) != 1 {
		t.Errorf("the used skill's tool ran %d times, want 1", len(p.server.Calls()))
	}
}

// SJ-25 (the run's side): a job whose model was removed does not run; its
// run ends with the missing model named.
func TestSJ25_ARemovedModelStopsTheJob(t *testing.T) {
	p := newPaperless(t, fakellm.Step{Content: `{"importance":0,"spoken":""}`})
	_, _, err := p.engine.RunTask(context.Background(), "abfall", "", "weg", nil, "Prüf den Kalender.")
	if err == nil || !strings.Contains(err.Error(), `"weg"`) {
		t.Fatalf("run: %v", err)
	}
	if n := len(p.llm.Requests()); n != 0 {
		t.Errorf("%d model calls for a job without its model", n)
	}
}
