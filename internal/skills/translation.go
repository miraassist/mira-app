package skills

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/startools"
)

// translation is a skill's texts in another language than its own
// (docs/spec/i18n.md, decision 6): every text of SKILL.md under the same
// keys, the guide as its body. A text it leaves out keeps the skill's own.
type translation struct {
	Label, Description, Body, Chapter string
	// Random replaces the skill's axes as a whole: their names and values
	// are all text (docs/spec/random-pick.md).
	Random   []Axis
	Settings map[string]Texts
	Jobs     map[string]jobTexts
	// Fields are the target's fields' descriptions by the field's name.
	Fields       map[string]string
	Agents       map[string]agentTexts
	MailExtract  string
	InboxExtract string
	Announce     string
	InboxFields  map[string]string
	// Setup are the server's setup tools' texts by the tool.
	Setup       map[string]Texts
	Automations map[string]Texts
	Scripts     map[string]Texts
	Tools       map[string]toolTexts
}

// Texts are a label (a display name, an automation's alias) and a
// description in one language; Inputs are an automation's or a script's
// inputs whose value is text (a sentence Mira is told).
type Texts struct {
	Label, Description string
	Inputs             map[string]string
}

type jobTexts struct {
	Label, Description, Task string
	Parameters               map[string]Texts
}

type agentTexts struct {
	Description, Instructions string
}

type toolTexts struct {
	Description string
	Args        map[string]string
}

// translationKeys are the problems of a translation's key: one the skill does
// not have, or one that is no text.
const (
	kindTranslationUnknown = "translationunknown"
	kindTranslationNoText  = "translationnotext"
)

// readTranslation reads SKILL.<lang>.md of a loaded skill: frontmatter with
// the translated texts by the keys of SKILL.md, the translated guide as its
// body, filled like the skill's own. A key the skill does not have, or one
// that is no text, is a problem naming the file and the key.
func readTranslation(files fs.FS, l i18n.Lang, s *Skill, vals map[string]string, decl map[string]Setting) (translation, bool, *Problem) {
	name := "SKILL." + string(l) + ".md"
	raw, err := fs.ReadFile(files, name)
	if errors.Is(err, fs.ErrNotExist) {
		return translation{}, false, nil
	}
	if err != nil {
		return translation{}, false, problem("translation", name, err)
	}
	fm, body, p := split(raw)
	if p != nil {
		return translation{}, false, problem("translation", name, p.kind)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(fm, &doc); err != nil {
		return translation{}, false, problem("translation", name, err)
	}
	r := reader{file: name, skill: s, fill: func(t string) string { return fill(t, vals, decl) },
		fillAll: func(t string) string { return fillAll(t, vals, decl) }}
	t := translation{Body: fill(strings.TrimSpace(string(body)), vals, decl)}
	if len(doc.Content) == 0 {
		return t, true, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return translation{}, false, problem("translation", name, "the frontmatter is no mapping")
	}
	if p := r.top(root, &t); p != nil {
		return translation{}, false, p
	}
	return t, true, nil
}

// head is what the list of skills not switched on shows of a translation:
// its display name, description and chapter.
type head struct {
	Label, Description, Chapter string
	// Settings are the settings' texts, for the form that edits them.
	Settings map[string]Texts
}

// readHead reads the head of SKILL.<lang>.md of a skill not switched on,
// without checking it against the skill: that happens when it is loaded.
// A translation that cannot be read has no head.
func readHead(files fs.FS, l i18n.Lang) (head, bool) {
	raw, err := fs.ReadFile(files, "SKILL."+string(l)+".md")
	if err != nil {
		return head{}, false
	}
	fm, _, p := split(raw)
	if p != nil {
		return head{}, false
	}
	var h head
	var meta struct {
		Label       string `yaml:"label"`
		Description string `yaml:"description"`
		Chapter     string `yaml:"chapter"`
		Settings    map[string]struct {
			Label       string `yaml:"label"`
			Description string `yaml:"description"`
		} `yaml:"settings"`
	}
	if yaml.Unmarshal(fm, &meta) != nil {
		return head{}, false
	}
	h.Label, h.Description, h.Chapter = strings.TrimSpace(meta.Label), strings.TrimSpace(meta.Description), strings.TrimSpace(meta.Chapter)
	for name, x := range meta.Settings {
		if h.Settings == nil {
			h.Settings = map[string]Texts{}
		}
		h.Settings[name] = Texts{Label: strings.TrimSpace(x.Label), Description: strings.TrimSpace(x.Description)}
	}
	return h, true
}

// SettingTextsIn are the settings' texts of the skill in dir in l, from its
// translation, for the form that edits them while the skill may not be
// loaded; nil without a translation.
func SettingTextsIn(dir string, l i18n.Lang) map[string]Texts {
	if dir == "" || l == "" {
		return nil
	}
	h, _ := readHead(os.DirFS(dir), l)
	return h.Settings
}

// reader walks a translation's frontmatter against the skill it translates.
type reader struct {
	file  string
	skill *Skill
	fill  func(string) string
	// fillAll fills secret settings too: for an automation's inputs, which
	// go to Home Assistant, never to a prompt.
	fillAll func(string) string
}

func (r reader) unknown(key string) *Problem {
	return problem(kindTranslationUnknown, r.file, key)
}

func (r reader) noText(key string) *Problem {
	return problem(kindTranslationNoText, r.file, key)
}

// text is a scalar's text, trimmed; anything else is no text.
func (r reader) text(n *yaml.Node, key string) (string, *Problem) {
	if n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return "", r.noText(key)
	}
	return strings.TrimSpace(n.Value), nil
}

// each calls f for every key of a mapping, in order; a node that is no
// mapping is no text.
func (r reader) each(n *yaml.Node, key string, f func(k string, v *yaml.Node, path string) *Problem) *Problem {
	if n.Kind != yaml.MappingNode {
		return r.noText(key)
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i].Value
		path := k
		if key != "" {
			path = key + "." + k
		}
		if p := f(k, n.Content[i+1], path); p != nil {
			return p
		}
	}
	return nil
}

// texts reads a mapping of the given text keys into a Texts; label may be
// named alias (automations).
func (r reader) texts(n *yaml.Node, key, labelKey string, extra func(k string, v *yaml.Node, path string) *Problem) (Texts, *Problem) {
	var out Texts
	p := r.each(n, key, func(k string, v *yaml.Node, path string) *Problem {
		switch k {
		case labelKey:
			t, p := r.text(v, path)
			out.Label = t
			return p
		case "description":
			t, p := r.text(v, path)
			out.Description = t
			return p
		}
		if extra != nil {
			return extra(k, v, path)
		}
		return r.noText(path)
	})
	return out, p
}

func (r reader) top(root *yaml.Node, t *translation) *Problem {
	s := r.skill
	return r.each(root, "", func(k string, v *yaml.Node, path string) *Problem {
		var p *Problem
		switch k {
		case "label":
			t.Label, p = r.text(v, path)
		case "description":
			t.Description, p = r.text(v, path)
		case "chapter":
			t.Chapter, p = r.text(v, path)
		case "announce":
			if s.Announce == "" {
				return r.unknown(path)
			}
			var text string
			text, p = r.text(v, path)
			t.Announce = r.fill(text)
		case "random":
			t.Random, p = parseRandom(v, r.file)
		case "settings":
			t.Settings = map[string]Texts{}
			p = r.each(v, path, func(name string, v *yaml.Node, path string) *Problem {
				if _, ok := s.Settings[name]; !ok || builtin(name) {
					return r.unknown(path)
				}
				x, p := r.texts(v, path, "label", nil)
				t.Settings[name] = x
				return p
			})
		case "jobs":
			t.Jobs = map[string]jobTexts{}
			p = r.each(v, path, func(name string, v *yaml.Node, path string) *Problem {
				tpl, ok := s.Template(name)
				if !ok || tpl.Legacy {
					return r.unknown(path)
				}
				j := jobTexts{Parameters: map[string]Texts{}}
				x, p := r.texts(v, path, "label", func(k string, v *yaml.Node, path string) *Problem {
					switch k {
					case "task":
						text, p := r.text(v, path)
						j.Task = text
						return p
					case "parameters":
						return r.each(v, path, func(param string, v *yaml.Node, path string) *Problem {
							if _, ok := tpl.Parameters[param]; !ok {
								return r.unknown(path)
							}
							x, p := r.texts(v, path, "label", nil)
							j.Parameters[param] = x
							return p
						})
					}
					return r.noText(path)
				})
				j.Label, j.Description = x.Label, x.Description
				t.Jobs[name] = j
				return p
			})
		case "target":
			t.Fields = map[string]string{}
			p = r.each(v, path, func(k string, v *yaml.Node, path string) *Problem {
				if k != "fields" {
					return r.noText(path)
				}
				return r.each(v, path, func(field string, v *yaml.Node, path string) *Problem {
					if !s.hasField(field) {
						return r.unknown(path)
					}
					x, p := r.texts(v, path, "", nil)
					t.Fields[field] = x.Description
					return p
				})
			})
		case "agents":
			t.Agents = map[string]agentTexts{}
			p = r.each(v, path, func(name string, v *yaml.Node, path string) *Problem {
				if _, ok := s.Agents[name]; !ok {
					return r.unknown(path)
				}
				var a agentTexts
				x, p := r.texts(v, path, "", func(k string, v *yaml.Node, path string) *Problem {
					if k != "instructions" {
						return r.noText(path)
					}
					text, p := r.text(v, path)
					a.Instructions = r.fill(text)
					return p
				})
				a.Description = r.fill(x.Description)
				t.Agents[name] = a
				return p
			})
		case "mail":
			if s.Mail == nil {
				return r.unknown(path)
			}
			p = r.each(v, path, func(k string, v *yaml.Node, path string) *Problem {
				if k != "extract" {
					return r.noText(path)
				}
				text, p := r.text(v, path)
				t.MailExtract = r.fill(text)
				return p
			})
		case "inbox":
			if s.Inbox == nil {
				return r.unknown(path)
			}
			t.InboxFields = map[string]string{}
			p = r.each(v, path, func(k string, v *yaml.Node, path string) *Problem {
				switch k {
				case "extract":
					text, p := r.text(v, path)
					t.InboxExtract = r.fill(text)
					return p
				case "fields":
					return r.each(v, path, func(field string, v *yaml.Node, path string) *Problem {
						if _, ok := s.Inbox.Fields[field]; !ok {
							return r.unknown(path)
						}
						text, p := r.text(v, path)
						t.InboxFields[field] = text
						return p
					})
				}
				return r.noText(path)
			})
		case "mcp":
			if s.MCP == nil {
				return r.unknown(path)
			}
			t.Setup = map[string]Texts{}
			p = r.each(v, path, func(k string, v *yaml.Node, path string) *Problem {
				if k != "setup" {
					return r.noText(path)
				}
				return r.each(v, path, func(tool string, v *yaml.Node, path string) *Problem {
					if !s.MCP.IsSetup(tool) {
						return r.unknown(path)
					}
					x, p := r.texts(v, path, "label", nil)
					t.Setup[tool] = x
					return p
				})
			})
		case "automations", "scripts":
			list, out := s.Automations, map[string]Texts{}
			if k == "scripts" {
				list = s.Scripts
			}
			p = r.each(v, path, func(id string, v *yaml.Node, path string) *Problem {
				a, ok := automationOf(list, id)
				if !ok {
					return r.unknown(path)
				}
				inputs := map[string]string{}
				x, p := r.texts(v, path, "alias", func(k string, v *yaml.Node, path string) *Problem {
					if k != "inputs" {
						return r.noText(path)
					}
					return r.each(v, path, func(name string, v *yaml.Node, path string) *Problem {
						// Only an input the skill sets as text has a translation.
						if own, ok := a.Inputs[name].(string); !ok || own == "" {
							return r.unknown(path)
						}
						text, p := r.text(v, path)
						inputs[name] = r.fillAll(text)
						return p
					})
				})
				out[id] = Texts{Label: r.fill(x.Label), Description: r.fill(x.Description), Inputs: inputs}
				return p
			})
			if k == "scripts" {
				t.Scripts = out
			} else {
				t.Automations = out
			}
		case "tools":
			if s.Starlark == nil {
				return r.unknown(path)
			}
			t.Tools = map[string]toolTexts{}
			p = r.each(v, path, func(name string, v *yaml.Node, path string) *Problem {
				tool, ok := s.Starlark.Tool(name)
				if !ok {
					return r.unknown(path)
				}
				tt := toolTexts{Args: map[string]string{}}
				x, p := r.texts(v, path, "", func(k string, v *yaml.Node, path string) *Problem {
					if k != "args" {
						return r.noText(path)
					}
					return r.each(v, path, func(arg string, v *yaml.Node, path string) *Problem {
						if !hasParam(tool, arg) {
							return r.unknown(path)
						}
						text, p := r.text(v, path)
						tt.Args[arg] = text
						return p
					})
				})
				tt.Description = x.Description
				t.Tools[name] = tt
				return p
			})
		default:
			if r.known(k) {
				return r.noText(path)
			}
			return r.unknown(path)
		}
		return p
	})
}

// known are the keys of SKILL.md that are no text: in a translation they
// are a problem of their own kind.
func (r reader) known(k string) bool {
	switch k {
	case "name", "license", "language", "category", "privacy", "takes", "tier", "program", "oauth", "api",
		"countries", "metadata":
		return true
	}
	return false
}

func builtin(name string) bool { return name == placeholderData || name == placeholderArch }

func (s Skill) hasField(name string) bool {
	if s.Target == nil {
		return false
	}
	for _, f := range s.Target.Fields {
		if f.Name == name {
			return true
		}
	}
	return false
}

func automationOf(list []Automation, id string) (Automation, bool) {
	for _, a := range list {
		if a.ID == id {
			return a, true
		}
	}
	return Automation{}, false
}

func hasParam(t *startools.Tool, name string) bool {
	for _, p := range t.Params {
		if p.Name == name {
			return true
		}
	}
	return false
}

// tr is the skill's translation for l, and whether it has one.
func (s Skill) tr(l i18n.Lang) (translation, bool) {
	t, ok := s.translations[l]
	return t, ok
}

// pick is the translation's text when it has one, else the skill's own.
func pick(own, translated string) string {
	if translated != "" {
		return translated
	}
	return own
}

// DescriptionIn is the skill's description in l: its translation's, else
// its own.
func (s Skill) DescriptionIn(l i18n.Lang) string {
	t, _ := s.tr(l)
	return pick(s.Description, t.Description)
}

// LabelIn is the skill's display name in l (metadata.mira.label); empty
// when it has none.
func (s Skill) LabelIn(l i18n.Lang) string {
	t, _ := s.tr(l)
	return pick(s.Label, t.Label)
}

// AnnounceIn is how a message of the kind the skill takes is announced, in
// l: its translation's, else its own (docs/spec/messages.md, decision 34);
// "" when the skill has none.
func (s Skill) AnnounceIn(l i18n.Lang) string {
	t, _ := s.tr(l)
	return pick(s.Announce, t.Announce)
}

// BodyIn is the skill's guide in l: its translation's, else its own.
func (s Skill) BodyIn(l i18n.Lang) string {
	t, _ := s.tr(l)
	return pick(s.Body, t.Body)
}

// Chapters are the skill's chapter of Mira's guide by language: its own
// language's and its translations'; nil for none.
func (s Skill) Chapters() map[string]string {
	if s.Chapter == "" {
		return nil
	}
	out := map[string]string{string(s.Lang): s.Chapter}
	for l, t := range s.translations {
		if t.Chapter != "" {
			out[string(l)] = t.Chapter
		}
	}
	return out
}

// SettingIn is the setting's declaration with its texts in l.
func (s Skill) SettingIn(l i18n.Lang, name string) Setting {
	d := s.Settings[name]
	t, _ := s.tr(l)
	x := t.Settings[name]
	d.Label, d.Description = pick(d.Label, x.Label), pick(d.Description, x.Description)
	return d
}

// TemplateIn is the job template with its texts in l: its display name, its
// description, its task (unfilled, as the template has it) and its
// parameters'.
func (s Skill) TemplateIn(l i18n.Lang, key string) (JobTemplate, bool) {
	tpl, ok := s.Template(key)
	if !ok {
		return tpl, false
	}
	t, _ := s.tr(l)
	j, has := t.Jobs[key]
	if !has {
		return tpl, true
	}
	tpl.Label, tpl.Description, tpl.Task = pick(tpl.Label, j.Label), pick(tpl.Description, j.Description), pick(tpl.Task, j.Task)
	params := make(map[string]Setting, len(tpl.Parameters))
	for name, d := range tpl.Parameters {
		x := j.Parameters[name]
		d.Label, d.Description = pick(d.Label, x.Label), pick(d.Description, x.Description)
		params[name] = d
	}
	tpl.Parameters = params
	return tpl, true
}

// TaskIn is a scheduled job's task in l, filled like its own: the
// template's task in l with the job's parameters and the skill's settings.
func (sc Schedule) TaskIn(l i18n.Lang) string {
	if t, ok := sc.tasks[l]; ok {
		return t
	}
	return sc.Task
}

// TargetIn is the skill's target with its fields' descriptions in l; nil
// for a skill without one. The copy shares nothing it changes with the
// skill's own.
func (s Skill) TargetIn(l i18n.Lang) *Target {
	if s.Target == nil {
		return nil
	}
	t, _ := s.tr(l)
	if len(t.Fields) == 0 {
		return s.Target
	}
	c := *s.Target
	c.Fields = make([]TargetField, len(s.Target.Fields))
	for i, f := range s.Target.Fields {
		f.Description = pick(f.Description, t.Fields[f.Name])
		c.Fields[i] = f
	}
	return &c
}

// AgentIn is the skill's agent with its description and instructions in l.
func (s Skill) AgentIn(l i18n.Lang, name string) (config.AgentDef, bool) {
	d, ok := s.Agents[name]
	if !ok {
		return d, false
	}
	t, _ := s.tr(l)
	a := t.Agents[name]
	d.Description, d.Instructions = pick(d.Description, a.Description), pick(d.Instructions, a.Instructions)
	return d, true
}

// MailIn is the skill's mail part with its instructions in l; nil for none.
func (s Skill) MailIn(l i18n.Lang) *Mail {
	if s.Mail == nil {
		return nil
	}
	t, _ := s.tr(l)
	m := *s.Mail
	m.Extract = pick(m.Extract, t.MailExtract)
	return &m
}

// InboxIn is the skill's inbox part with its instructions and fields in l;
// nil for none.
func (s Skill) InboxIn(l i18n.Lang) *Inbox {
	if s.Inbox == nil {
		return nil
	}
	t, _ := s.tr(l)
	in := *s.Inbox
	in.Extract = pick(in.Extract, t.InboxExtract)
	in.Fields = make(map[string]string, len(s.Inbox.Fields))
	for k, v := range s.Inbox.Fields {
		in.Fields[k] = pick(v, t.InboxFields[k])
	}
	return &in
}

// SetupIn are the setup tools of the skill's server with their texts in l.
func (s Skill) SetupIn(l i18n.Lang) []config.SetupTool {
	if s.MCP == nil {
		return nil
	}
	t, _ := s.tr(l)
	out := make([]config.SetupTool, len(s.MCP.Setup))
	for i, st := range s.MCP.Setup {
		x := t.Setup[st.Tool]
		st.Label, st.Description = pick(st.Label, x.Label), pick(st.Description, x.Description)
		out[i] = st
	}
	return out
}

// AutomationsIn and ScriptsIn are the skill's automations and scripts with
// their alias and description in l.
func (s Skill) AutomationsIn(l i18n.Lang) []Automation {
	t, _ := s.tr(l)
	return automationsIn(s.Automations, t.Automations)
}

func (s Skill) ScriptsIn(l i18n.Lang) []Automation {
	t, _ := s.tr(l)
	return automationsIn(s.Scripts, t.Scripts)
}

func automationsIn(list []Automation, texts map[string]Texts) []Automation {
	out := make([]Automation, len(list))
	for i, a := range list {
		x := texts[a.ID]
		a.Alias, a.Description = pick(a.Alias, x.Label), pick(a.Description, x.Description)
		if len(x.Inputs) > 0 {
			inputs := make(map[string]any, len(a.Inputs))
			for k, v := range a.Inputs {
				inputs[k] = v
			}
			for k, v := range x.Inputs {
				inputs[k] = v
			}
			a.Inputs = inputs
		}
		out[i] = a
	}
	return out
}

// ToolIn is the skill's Starlark tool with its texts in l (decision 7).
func (s Skill) ToolIn(l i18n.Lang, name string) (*startools.Tool, bool) {
	if s.Starlark == nil {
		return nil, false
	}
	tool, ok := s.Starlark.Tool(name)
	if !ok {
		return nil, false
	}
	t, _ := s.tr(l)
	x, has := t.Tools[name]
	if !has {
		return tool, true
	}
	return tool.Translated(x.Description, x.Args), true
}

// Languages are the languages the skill has texts in: its own first, then
// its translations', sorted.
func (s Skill) Languages() []i18n.Lang {
	out := []i18n.Lang{s.Lang}
	var more []string
	for l := range s.translations {
		more = append(more, string(l))
	}
	sort.Strings(more)
	for _, l := range more {
		out = append(out, i18n.Lang(l))
	}
	return out
}

// MissingIn are the keys of the skill's texts its translation to l does not
// have (docs/spec/i18n.md, decision 10), sorted; every key for a language
// without a translation, none for the skill's own.
func (s Skill) MissingIn(l i18n.Lang) []string {
	if l == s.Lang {
		return nil
	}
	t, _ := s.tr(l)
	var out []string
	need := func(key, own, translated string) {
		if own != "" && translated == "" {
			out = append(out, key)
		}
	}
	need("label", s.Label, t.Label)
	need("description", s.Description, t.Description)
	need("body", s.Body, t.Body)
	need("chapter", s.Chapter, t.Chapter)
	need("announce", s.Announce, t.Announce)
	if len(s.Random) > 0 && len(t.Random) == 0 {
		out = append(out, "random")
	}
	for name, d := range s.Settings {
		x := t.Settings[name]
		need("settings."+name+".label", d.Label, x.Label)
		need("settings."+name+".description", d.Description, x.Description)
	}
	for _, tpl := range s.Templates {
		if tpl.Legacy {
			continue
		}
		j := t.Jobs[tpl.Key]
		key := "jobs." + tpl.Key
		need(key+".label", tpl.Label, j.Label)
		need(key+".description", tpl.Description, j.Description)
		need(key+".task", tpl.Task, j.Task)
		for name, d := range tpl.Parameters {
			x := j.Parameters[name]
			need(key+".parameters."+name+".label", d.Label, x.Label)
			need(key+".parameters."+name+".description", d.Description, x.Description)
		}
	}
	if s.Target != nil {
		for _, f := range s.Target.Fields {
			need("target.fields."+f.Name+".description", f.Description, t.Fields[f.Name])
		}
	}
	for name, a := range s.Agents {
		x := t.Agents[name]
		need("agents."+name+".description", a.Description, x.Description)
		need("agents."+name+".instructions", a.Instructions, x.Instructions)
	}
	if s.Mail != nil {
		need("mail.extract", s.Mail.Extract, t.MailExtract)
	}
	if s.Inbox != nil {
		need("inbox.extract", s.Inbox.Extract, t.InboxExtract)
		for name, d := range s.Inbox.Fields {
			need("inbox.fields."+name, d, t.InboxFields[name])
		}
	}
	if s.MCP != nil {
		for _, st := range s.MCP.Setup {
			x := t.Setup[st.Tool]
			need("mcp.setup."+st.Tool+".label", st.Label, x.Label)
			need("mcp.setup."+st.Tool+".description", st.Description, x.Description)
		}
	}
	for _, list := range []struct {
		key   string
		own   []Automation
		texts map[string]Texts
	}{{"automations", s.Automations, t.Automations}, {"scripts", s.Scripts, t.Scripts}} {
		for _, a := range list.own {
			x := list.texts[a.ID]
			need(list.key+"."+a.ID+".alias", a.Alias, x.Label)
			need(list.key+"."+a.ID+".description", a.Description, x.Description)
		}
	}
	if s.Starlark != nil {
		for _, tool := range s.Starlark.Tools {
			x := t.Tools[tool.Name]
			need("tools."+tool.Name+".description", tool.Description, x.Description)
			for _, p := range tool.Params {
				need("tools."+tool.Name+".args."+p.Name, p.Description, x.Args[p.Name])
			}
		}
	}
	sort.Strings(out)
	return out
}

// LabelIn and DescriptionIn are a skill's display name and description in l
// while it is not switched on: its translation's head, else its own.
func (i Info) LabelIn(l i18n.Lang) string { return pick(i.Label, i.heads[l].Label) }

func (i Info) DescriptionIn(l i18n.Lang) string { return pick(i.Description, i.heads[l].Description) }

// JobTitle is what the page shows as a scheduled job's title in l
// (docs/spec/i18n.md, decision 11): for a job made from one of its
// template's first entries the template's display name, for a job the user
// named that name. Empty for a job without a name or a display name.
func (s Skill) JobTitle(l i18n.Lang, sc Schedule) string {
	tpl, ok := s.TemplateIn(l, sc.Template)
	if !ok || sc.Name == "" {
		return sc.Name
	}
	for _, f := range tpl.First {
		if f.Name == sc.Name && tpl.Label != "" {
			return tpl.Label
		}
	}
	return sc.Name
}

// LangOf is the language of a page's request or a turn in ctx; ok false
// when there is none, and the texts are the skill's own.
func LangOf(ctx context.Context) i18n.Lang {
	l, _ := i18n.FromContext(ctx)
	return l
}
