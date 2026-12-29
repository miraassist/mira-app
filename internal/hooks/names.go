package hooks

import (
	"strings"

	"go.starlark.net/syntax"

	"github.com/miraassist/mira-app/internal/tools"
)

// A tool's name for a hook (docs/spec/hooks.md, A tool's name): Home
// Assistant puts the integration before it since 2026.10.

const (
	haServer     = "ha" // as in system/whole_area.star
	integration  = "__" // between the integration and the name
	scriptPrefix = "script__"
)

// shortName is a tool's name without the integration before it. A script's
// keeps it: "script__" tells a script from a tool of the same name.
func shortName(s tools.Spec) string {
	if s.Server != haServer || strings.HasPrefix(s.Name, scriptPrefix) {
		return s.Name
	}
	if _, name, ok := strings.Cut(s.Name, integration); ok {
		return name
	}
	return s.Name
}

// namesLong says whether the hook's code names this tool by its long name,
// or by how that begins with its integration: then it sees the long one.
func (h *hook) namesLong(s tools.Spec) bool {
	if shortName(s) == s.Name {
		return false
	}
	for _, lit := range h.strings {
		if strings.Contains(lit, integration) && strings.HasPrefix(s.Name, lit) {
			return true
		}
	}
	return false
}

// literals are the string literals of a hook's code. It has been loaded
// already, so it parses.
func literals(name string, src []byte) ([]string, error) {
	f, err := (&syntax.FileOptions{}).Parse(name, src, 0)
	if err != nil {
		return nil, err
	}
	var out []string
	syntax.Walk(f, func(n syntax.Node) bool {
		if l, ok := n.(*syntax.Literal); ok && l.Token == syntax.STRING {
			if s, ok := l.Value.(string); ok {
				out = append(out, s)
			}
		}
		return true
	})
	return out, nil
}
