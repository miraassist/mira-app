package haconv

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// LG-37 A problem comes with a title and a text in the server language.
func TestLG37_AProblemComesWithATitleAndATextInTheServerLanguage(t *testing.T) {
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	srv := httptest.NewServer(New(Options{Token: "secret", Store: st,
		Problems: func() []Problem {
			return []Problem{{Source: "skill", Name: "abfall", Text: "The setting calendar is missing."},
				{Source: "urgent_call", Name: "Anna", Kind: "several", Args: map[string]string{"names": "Anna M., Anna K."}},
				{Source: "new_thing", Name: "x", Text: "Something."}}
		},
		RepairLang: func() i18n.Lang { return i18n.EN }}))
	t.Cleanup(srv.Close)
	_, status := do(t, srv, "GET", "/v1/status", "secret", "")
	problems, _ := status["problems"].([]any)
	if len(problems) != 3 {
		t.Fatalf("problems %v", status["problems"])
	}
	want := []struct{ title, desc, text string }{
		{"The skill abfall is not running", "Mira started without it. The setting calendar is missing.", "The setting calendar is missing."},
		{"Mira cannot phone Anna for urgent messages", "several contacts in the FRITZ!Box's phone book fit: Anna M., Anna K.", ""},
		{"Mira reports a problem: x", "Something.", "Something."},
	}
	for i, w := range want {
		p := problems[i].(map[string]any)
		if p["title"] != w.title || !strings.Contains(p["description"].(string), w.desc) {
			t.Errorf("%d: %v", i, p)
		}
		// Text stays the problem alone, for an integration of before.
		if text, _ := p["text"].(string); text != w.text {
			t.Errorf("%d: text %q", i, text)
		}
	}
	// Without the server language, no title: as before.
	plain := httptest.NewServer(New(Options{Token: "secret", Store: st,
		Problems: func() []Problem { return []Problem{{Source: "skill", Name: "abfall", Text: "x"}} }}))
	t.Cleanup(plain.Close)
	_, status = do(t, plain, "GET", "/v1/status", "secret", "")
	if p := status["problems"].([]any)[0].(map[string]any); p["title"] != nil || p["description"] != nil {
		t.Errorf("without a language: %v", p)
	}
	// Every repair has both languages.
	for _, l := range i18n.All {
		if len(repairs[l]) != len(repairs[i18n.DE]) {
			t.Errorf("%s has %d repairs, German %d", l, len(repairs[l]), len(repairs[i18n.DE]))
		}
	}
}
