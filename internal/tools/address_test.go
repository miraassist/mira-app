package tools

import (
	"slices"
	"testing"

	"github.com/miraassist/mira-app/internal/prompt"
)

func TestAddressesIn(t *testing.T) {
	for text, want := range map[string][]string{
		"nichts hier": nil,
		"Lies https://Example.org/a?b=C#teil, bitte.":          {"http://example.org/a?b=C"},
		"(https://de.example.org/wiki/Haus_(Bau)) und":         {"http://de.example.org/wiki/Haus_(Bau)"},
		`{"cover":"https:\/\/cdn.example.org\/a.jpg","x":1}`:   {"http://cdn.example.org/a.jpg"},
		`{"u":"https://example.org/?a=1\u0026b=2"}`:            {"http://example.org/?a=1&b=2"},
		`<a href="https://example.org/?a=1&amp;b=2">x</a>`:     {"http://example.org/?a=1&b=2"},
		"„https://example.org/“ http://example.org:80":         {"http://example.org"},
		"https://img.example.org/<format>/1.jpg":               {"http://img.example.org"},
		"https://example.org:8443/x http://192.168.1.20:9925…": {"http://example.org:8443/x", "http://192.168.1.20:9925"},
	} {
		if got := AddressesIn(text); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
}

func TestTheUserNamesADomain(t *testing.T) {
	ts := &TurnState{}
	ts.UserSaid("Was steht auf heise.de? Um 8.30 Uhr, z.B. so.")
	for a, want := range map[string]bool{"https://heise.de/": true, "https://www.heise.de": true, "https://heise.de/?d=anna": false,
		"https://heise.de.evil.example/": false} {
		if got := len(ts.KnownIn(a)) == 1; got != want {
			t.Errorf("%s: %v", a, got)
		}
	}
}

// An address that only looks like a known server's is another one.
func TestCanonicalKeepsTheServerApart(t *testing.T) {
	for a, host := range map[string]string{
		"https://api.example.org@evil.example/x": "evil.example",
		"https://evil.example#api.example.org":   "evil.example",
		"https://evil.example?api.example.org":   "evil.example",
		"HTTPS://API.example.org:443/x":          "api.example.org",
	} {
		if _, got, ok := canonical(a); !ok || got != host {
			t.Errorf("%s: %q, %v", a, got, ok)
		}
	}
	for _, a := range []string{`https://api.example.org\@evil.example/`, "https:///x", "https://a b/", ""} {
		if _, _, ok := canonical(a); ok {
			t.Errorf("%q parses", a)
		}
	}
}

// Only what a tool brings from outside makes an address known.
func TestWhichResultsMakeAnAddressKnown(t *testing.T) {
	const a = "https://example.org/x"
	web := Spec{Internal: true, WebContent: true}
	for name, c := range map[string]struct {
		spec Spec
		args string
		want bool
	}{
		"web content":               {web, `{"query":"x"}`, true},
		"its own argument again":    {web, `{"url":"` + a + `"}`, false},
		"an MCP server":             {Spec{ToolDef: prompt.ToolDef{Server: "docs"}}, `{}`, true},
		"what Mira keeps":           {Spec{Internal: true}, `{}`, false},
		"a helper's answer":         {Spec{Internal: true, WebContent: true, ByModel: true}, `{}`, false},
		"a calendar's entry":        {Spec{Internal: true, ThirdParty: true}, `{}`, true},
		"a web page, written first": {web, `wrote`, true},
		"a list, written first":     {Spec{ToolDef: prompt.ToolDef{Server: "ha"}}, `wrote`, false},
	} {
		ts := &TurnState{}
		if c.args == "wrote" {
			ts.ModelWrote("- " + a)
		}
		ts.ToolReturned(c.spec, c.args, "Siehe "+a)
		if got := len(ts.KnownIn(a)) == 1; got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
