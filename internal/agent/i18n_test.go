package agent

import (
	"context"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/llm"
)

// LG-20 An agent runs in the turn's language.
func TestLG20_AnAgentRunsInTheTurnsLanguage(t *testing.T) {
	e := setup(t)
	def := config.AgentDef{Description: "Hilft.", Instructions: "Antworte kurz."}
	in := func(l i18n.Lang) (string, string) {
		if l == i18n.EN {
			return "Helps.", "Answer briefly."
		}
		return "", ""
	}
	if problems := e.rt.RegisterDefined([]Defined{{Name: "helfer", Skill: "alles", Def: def, In: in}}, e.cfg.Model); len(problems) > 0 {
		t.Fatalf("problems %+v", problems)
	}
	spec, ok := e.rt.lookup("helfer")
	if !ok {
		t.Fatal("not registered")
	}
	for lang, want := range map[string]string{"en": "Answer briefly.", "de": "Antworte kurz.", "": "Antworte kurz."} {
		e.main.steps = []step{{text: "ok"}}
		if _, err := e.rt.Call(context.Background(), spec, "x", CallContext{Rights: AllRights, Lang: lang}); err != nil {
			t.Fatal(err)
		}
		req := e.main.lastReq()
		if req.Messages[0].Role != llm.RoleSystem || req.Messages[0].Content != want {
			t.Errorf("%q: %+v", lang, req.Messages[0])
		}
	}
	if spec.DescriptionIn(i18n.EN) != "Helps." || spec.DescriptionIn(i18n.DE) != "Hilft." {
		t.Errorf("description: %q %q", spec.DescriptionIn(i18n.EN), spec.DescriptionIn(i18n.DE))
	}
}
