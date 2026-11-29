package conversation_test

import (
	"context"
	"testing"

	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
)

// KU-11 A job's run gets the tools of the skills it uses
// (docs/spec/kurioses.md, decision 10).
func TestKU11_AJobsRunGetsTheToolsOfTheSkillsItUses(t *testing.T) {
	// Given a job template that uses a skill with tools (here paperless's),
	// and that skill is switched on
	p := newPaperless(t, fakellm.Step{Content: `{"importance":0,"spoken":""}`})
	if _, err := p.engine.RunTask(context.Background(), "abfall", []string{"paperless"}, "Prüf den Kalender."); err != nil {
		t.Fatal(err)
	}
	// Then its run is offered that skill's tools
	if got := offered(p.llm.Last().Request); len(got) != 2 {
		t.Errorf("offered %v", got)
	}
}
