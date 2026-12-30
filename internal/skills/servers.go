package skills

import (
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

// Servers are the servers the skill names with http:// or https:// in its
// guide, its agents, its jobs, its web API or its MCP server, with the
// settings filled in: once it is open, addresses there may be loaded after
// third-party text too (docs/spec/third-party-mark.md, Addresses).
func (s Skill) Servers() []string {
	var b strings.Builder
	add := func(texts ...string) {
		for _, t := range texts {
			b.WriteString(t + "\n")
		}
	}
	for _, l := range i18n.All {
		add(s.BodyIn(l))
		for name := range s.Agents {
			if d, ok := s.AgentIn(l, name); ok {
				add(d.Description, d.Instructions)
			}
		}
		for _, tpl := range s.Templates {
			if t, ok := s.TemplateIn(l, tpl.Key); ok {
				add(t.Task)
			}
		}
	}
	for _, p := range s.APIPrefixes() {
		add(p.URL)
	}
	if s.MCP != nil {
		add(s.MCP.URL)
	}
	return tools.HostsIn(b.String())
}

// DescribedServers are the servers the skill's description names: the model
// always has it, also before the skill is open.
func (s Skill) DescribedServers() []string {
	var b strings.Builder
	for _, l := range i18n.All {
		b.WriteString(s.DescriptionIn(l) + "\n")
	}
	return tools.HostsIn(b.String())
}
