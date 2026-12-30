// Package tools is everything between the model asking for a tool and the
// tool running: the registry of MCP and internal tools, and the policy that
// decides whether a call may run at all.
//
// The policy is code, not prompt text. A web page that tells the model to
// unlock the front door can make the model ask for it, but it cannot make
// this package execute it.
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/jsonschema"
	"github.com/miraassist/mira-app/internal/mcp"
	"github.com/miraassist/mira-app/internal/prompt"
)

// Spec describes a tool to the policy and the prompt builder.
type Spec struct {
	prompt.ToolDef
	ReadOnly   bool
	WebContent bool
	// ThirdParty: the result is third-party text that is no web content, a
	// calendar's entries: the turn is third-party after it, not web read
	// (docs/spec/calendar.md, decision 7).
	ThirdParty bool
	Internal   bool
	// AskAfterWeb: the tool keeps or passes on what the model says (memory,
	// messages to others, ending a thread). After web content in the same
	// turn it runs only after the user's yes. So does a tool that takes away
	// or switches what Mira keeps (docs/spec/third-party-mark.md, decision 10).
	AskAfterWeb bool
	// AskAfterWebIf, when set, says it for one call: a reminder passes on
	// only when it is for someone else.
	AskAfterWebIf func(inv Invocation) bool
	// Skill is the skill whose MCP server offers the tool: it is in no list
	// until that skill is opened (docs/spec/skill-mcp.md).
	Skill string
	// Skills: a tool of Mira's that comes with any of these skills
	// (docs/spec/threads.md, Tools of a turn in a thread).
	Skills []string
	// AgentsOnly: a skill's tool that only its agents and schedules get, never
	// the conversation.
	AgentsOnly bool
	// PlaysAfter: the tool plays something at the satellite after the
	// answer (a recording); the turn never keeps the satellite listening,
	// or its microphone would hear what plays (docs/spec/satellite.md).
	PlaysAfter bool
	// Confirm: an MCP tool its server's entry (or skill) names under
	// confirm; default/skill_confirm.star asks for a yes (call.tool.confirm).
	Confirm bool
	// Personal: the result belongs to one person (their memory, messages,
	// calendars, lists); in a history its call and result are the speaker's
	// (docs/spec/context-history.md, decisions 5 to 7).
	Personal bool
	// Question words the fixed question for a call, none for the general
	// wording; Asked says that Mira's code has just asked about exactly this
	// call, so the user's yes counts at once (docs/spec/third-party-mark.md).
	Question func(ctx context.Context, inv Invocation) Question
	Asked    func(ctx context.Context, inv Invocation) bool
	// Loads names the argument that holds an address the tool has loaded;
	// ByModel says that a model wrote the result (a helper's answer), so its
	// addresses are not known by it (docs/spec/third-party-mark.md,
	// Addresses).
	Loads   Loads
	ByModel bool
}

// Invocation is a call as the conversation loop hands it over.
type Invocation struct {
	Name       string
	Args       json.RawMessage
	SessionKey string
	Channel    config.Channel
	// Person is who is speaking, when known (Telegram, the HA app, a
	// satellite under the "alone at home" rule); empty means anonymous.
	Person string
	// Area is the satellite's area of a voice turn.
	Area string
	// Place is where the turn's threads and plans live: "person:<key>",
	// "area:<id>" or the session key (docs/spec/agents.md, What a turn
	// belongs to). Empty for calls that are no conversation turn.
	Place string
	// DeviceID is the satellite's device id of a voice turn. Home Assistant's
	// tools get it, so they act as for its own conversation agents.
	DeviceID string
	// Foreign: third-party text is in the turn or before it
	// (TurnState.ForeignInPlay).
	Foreign bool
	// ContextTokens is the context window of the model that runs the call:
	// a result may take a quarter of it (docs/spec/context.md, 5.1).
	ContextTokens int
	// Lang is the language of the note on a result that was cut.
	Lang i18n.Lang
}

// Author is how a fact or message records who it came from: the person, else
// the satellite's area.
func (inv Invocation) Author() string {
	switch {
	case inv.Person != "":
		return inv.Person
	case inv.Area != "":
		return "area:" + inv.Area
	}
	return ""
}

// InternalTool is a tool implemented inside the service.
type InternalTool struct {
	Name        string
	Description string
	Schema      string
	ReadOnly    bool
	// WebContent: the result is untrusted third-party text (a web page);
	// the guard locks critical actions for the rest of the turn.
	WebContent bool
	// ThirdParty: see Spec.
	ThirdParty bool
	// AskAfterWeb: see Spec.
	AskAfterWeb   bool
	AskAfterWebIf func(inv Invocation) bool
	// Enabled, when set, decides at each turn whether the tool is offered;
	// a switched-off tool is unknown to the model.
	Enabled func() bool
	// Skill: the tool comes with that skill, as its MCP tools (a skill's agent
	// for the conversation, docs/spec/agents.md).
	Skill string
	// Skills: the tool comes with any of these skills, and with none of them
	// it is not offered (docs/spec/threads.md: a tool of several skills).
	Skills []string
	// Background: a skill's tool that its agents and schedules get too, as
	// its MCP tools (a skill's web API tool, docs/spec/oauth.md).
	Background bool
	// PlaysAfter: see Spec.
	PlaysAfter bool
	// Confirm: see Spec (a Starlark tool under tools.confirm,
	// docs/spec/api-tools.md, decision 15).
	Confirm bool
	// Personal: see Spec.
	Personal bool
	// Question, Asked: see Spec.
	Question func(ctx context.Context, inv Invocation) Question
	Asked    func(ctx context.Context, inv Invocation) bool
	// Loads, ByModel: see Spec.
	Loads   Loads
	ByModel bool
	// DescribeIn, when set, gives the description in a turn's language: for
	// tools that list skills, whose texts may come in several languages
	// (docs/spec/skill-languages.md). Description is then the one in the
	// language at the start.
	DescribeIn func(l i18n.Lang) string
	// SchemaIn, when set, gives the schema in a turn's language: a skill's
	// Starlark tool, whose arguments' texts come from the skill's
	// translation (docs/spec/i18n.md, decision 7). Schema is then the one in
	// the skill's own language.
	SchemaIn func(l i18n.Lang) string
	Run      func(ctx context.Context, inv Invocation) (string, error)
}

func (t InternalTool) on() bool { return t.Enabled == nil || t.Enabled() }

// MCPSource is the part of the MCP host the registry uses.
type MCPSource interface {
	Tools() []mcp.Tool
	Lookup(name string) (mcp.Tool, bool)
	Call(ctx context.Context, name string, args json.RawMessage) (mcp.Result, error)
}

// defaultContextTokens is the context of a model that names none (as the
// config's default), for a call that does not say.
const defaultContextTokens = 16384

// resultLimit is how many characters a tool result may have: a quarter of
// the model's context, at about four characters per token
// (docs/spec/context.md, 5.1).
func resultLimit(contextTokens int) int {
	if contextTokens <= 0 {
		contextTokens = defaultContextTokens
	}
	return contextTokens
}

var cutNotes = map[i18n.Lang]string{
	i18n.DE: "[Gekürzt: Du siehst %d von %d Zeichen; der Rest fehlt. Frag gezielter, etwa nach einem Bereich, einer Domain oder einem Namen.]",
	i18n.EN: "[Cut: you see %d of %d characters; the rest is missing. Ask more precisely, for example for an area, a domain or a name.]",
	i18n.IT: "[Tagliato: vedi %d di %d caratteri; il resto manca. Chiedi in modo più mirato, per esempio un'area, un dominio o un nome.]",
}

// Registry is the complete tool set: MCP tools plus internal ones.
type Registry struct {
	mcp      MCPSource
	mu       sync.RWMutex
	internal map[string]InternalTool
	// hidden say which MCP tools the model does not get (Hide).
	hidden []func(name string) bool
	// extra add to an MCP tool's answer (Supplement).
	extra []func(context.Context, Invocation, bool) string
	// replace put another answer in place of an MCP tool's (Replace).
	replace []func(context.Context, Invocation, string, bool) (string, bool)
}

func NewRegistry(src MCPSource, internal ...InternalTool) *Registry {
	r := &Registry{mcp: src, internal: map[string]InternalTool{}}
	for _, t := range internal {
		r.internal[t.Name] = t
	}
	return r
}

// Add adds internal tools after the start: the agents for the conversation,
// known once the agents are registered.
func (r *Registry) Add(tools ...InternalTool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range tools {
		r.internal[t.Name] = t
	}
}

// Supplement adds what f returns, when not empty, as a line to the answer
// of every MCP tool call, an error too; f decides by the tool's name
// (docs/spec/scheduled-actions.md: the sleep timers after HassTimerStatus).
func (r *Registry) Supplement(f func(ctx context.Context, inv Invocation, isError bool) string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.extra = append(r.extra, f)
}

// Replace puts what f returns in place of an MCP tool's answer when f says
// so (its second value); f decides by the tool's name and the answer, and
// gets the error flag, which stays as it is (docs/spec/intent-results.md,
// step 2: the empty answer of the countdown timer tools). Replacements run
// before the supplements.
func (r *Registry) Replace(f func(ctx context.Context, inv Invocation, text string, isError bool) (string, bool)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.replace = append(r.replace, f)
}

// Hide keeps the MCP tools for which f is true from the model: they are not
// listed, and a call of one is an unknown tool. f gets the qualified name
// (docs/spec/music-players.md, decision 55: Home Assistant's volume tools,
// which the tool volume replaces).
func (r *Registry) Hide(f func(name string) bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hidden = append(r.hidden, f)
}

// isHidden says whether an MCP tool is hidden.
func (r *Registry) isHidden(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, f := range r.hidden {
		if f(name) {
			return true
		}
	}
	return false
}

// internalTool is an internal tool by name.
func (r *Registry) internalTool(name string) (InternalTool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.internal[name]
	return t, ok
}

// internalTools are the internal tools.
func (r *Registry) internalTools() []InternalTool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]InternalTool, 0, len(r.internal))
	for _, t := range r.internal {
		out = append(out, t)
	}
	return out
}

// Specs lists every tool, sorted by (server, name) with internal tools first.
// With readOnly set, only tools safe for background jobs are listed.
func (r *Registry) Specs(readOnly bool) []Spec {
	var out []Spec
	for _, t := range r.internalTools() {
		// A skill's tools come only with the skill.
		if (readOnly && !t.ReadOnly) || !t.on() || t.skilled() {
			continue
		}
		out = append(out, internalSpec(t))
	}
	if r.mcp != nil {
		for _, t := range r.mcp.Tools() {
			// A skill's tools come only with the skill (SkillDefs).
			if (readOnly && !t.ReadOnly) || t.Skill != "" || r.isHidden(t.QualifiedName()) {
				continue
			}
			out = append(out, Spec{ToolDef: t.ToolDef, ReadOnly: t.ReadOnly, WebContent: t.WebContent, Confirm: t.Confirm})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Server != out[j].Server {
			return out[i].Server < out[j].Server
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Defs is Specs reduced to what the prompt builder needs, with the
// descriptions in lang where a tool has them per language; lang "" keeps the
// ones from the start.
func (r *Registry) Defs(lang i18n.Lang, readOnly bool) []prompt.ToolDef {
	specs := r.Specs(readOnly)
	byName := map[string]InternalTool{}
	if lang != "" {
		for _, t := range r.internalTools() {
			byName[t.Name] = t
		}
	}
	out := make([]prompt.ToolDef, len(specs))
	for i, s := range specs {
		out[i] = s.ToolDef
		if t, ok := byName[s.Name]; ok && s.Internal {
			out[i] = internalSpecIn(t, lang).ToolDef
		}
	}
	return out
}

// internalSpecIn is internalSpec with the description and the schema in
// lang where the tool has them per language; lang "" keeps the ones from
// the start.
func internalSpecIn(t InternalTool, lang i18n.Lang) Spec {
	s := internalSpec(t)
	if lang == "" {
		return s
	}
	if t.DescribeIn != nil {
		s.Description = t.DescribeIn(lang)
	}
	if t.SchemaIn != nil {
		s.Schema = json.RawMessage(t.SchemaIn(lang))
	}
	return s
}

func internalSpec(t InternalTool) Spec {
	return Spec{
		ToolDef:     prompt.ToolDef{Name: t.Name, Description: t.Description, Schema: json.RawMessage(t.Schema)},
		ReadOnly:    t.ReadOnly,
		WebContent:  t.WebContent,
		ThirdParty:  t.ThirdParty,
		Internal:    true,
		AskAfterWeb: t.AskAfterWeb, AskAfterWebIf: t.AskAfterWebIf,
		Skill:      t.Skill,
		Skills:     t.Skills,
		PlaysAfter: t.PlaysAfter,
		Confirm:    t.Confirm,
		Personal:   t.Personal,
		Question:   t.Question,
		Asked:      t.Asked,
		Loads:      t.Loads,
		ByModel:    t.ByModel,
	}
}

// SkillDefs are the tools of the skills' MCP servers, and Mira's own tools
// for them marked Background, in a fixed order: what the skills' agents and
// schedules get besides the shared tools.
// Their texts are in lang where a tool has them per language.
func (r *Registry) SkillDefs(lang i18n.Lang, skills ...string) []prompt.ToolDef {
	if len(skills) == 0 {
		return nil
	}
	var out []prompt.ToolDef
	var own []InternalTool
	for _, t := range r.internalTools() {
		if t.Background && t.within(skills) && t.on() {
			own = append(own, t)
		}
	}
	sort.Slice(own, func(i, j int) bool { return own[i].Name < own[j].Name })
	for _, t := range own {
		out = append(out, internalSpecIn(t, lang).ToolDef)
	}
	if r.mcp == nil {
		return out
	}
	for _, t := range r.mcp.Tools() {
		if t.Skill != "" && slices.Contains(skills, t.Skill) {
			out = append(out, t.ToolDef)
		}
	}
	return out
}

// ConversationSkillDefs are what a conversation that opened these skills gets
// besides the shared tools: their agents for the conversation, by name, and
// their MCP tools except those only for the skills' agents.
// Their texts are in lang where a tool has them per language.
func (r *Registry) ConversationSkillDefs(lang i18n.Lang, skills ...string) []prompt.ToolDef {
	if len(skills) == 0 {
		return nil
	}
	var out []prompt.ToolDef
	var agents []InternalTool
	for _, t := range r.internalTools() {
		if t.within(skills) && t.on() {
			agents = append(agents, t)
		}
	}
	sort.Slice(agents, func(i, j int) bool { return agents[i].Name < agents[j].Name })
	for _, t := range agents {
		out = append(out, internalSpecIn(t, lang).ToolDef)
	}
	if r.mcp != nil {
		for _, t := range r.mcp.Tools() {
			if t.Skill != "" && slices.Contains(skills, t.Skill) && !t.AgentsOnly {
				out = append(out, t.ToolDef)
			}
		}
	}
	return out
}

// Lookup finds a tool by the name the model used.
func (r *Registry) Lookup(name string) (Spec, bool) {
	if t, ok := r.internalTool(name); ok && t.on() {
		return internalSpec(t), true
	}
	if r.mcp != nil {
		if t, ok := r.mcp.Lookup(name); ok {
			return Spec{ToolDef: t.ToolDef, ReadOnly: t.ReadOnly, WebContent: t.WebContent, Skill: t.Skill,
				AgentsOnly: t.AgentsOnly, Confirm: t.Confirm, Personal: t.Personal}, true
		}
	}
	return Spec{}, false
}

// ErrUnknownTool is returned for names that are neither internal nor MCP.
var ErrUnknownTool = errors.New("unknown tool")

// Execute runs a tool without any policy check; callers go through the
// Guard first. The returned text is what the model reads; isError marks a
// failed call so the model does not claim success.
func (r *Registry) Execute(ctx context.Context, inv Invocation) (text string, isError bool, err error) {
	if t, ok := r.internalTool(inv.Name); ok && t.on() {
		if err := checkArgs(t, inv); err != nil {
			return failed(inv, err)
		}
		out, err := t.Run(ctx, inv)
		if err != nil {
			return failed(inv, err)
		}
		return clip(out, inv), false, nil
	}
	if r.mcp == nil || r.isHidden(inv.Name) {
		return "", true, fmt.Errorf("%w: %s", ErrUnknownTool, inv.Name)
	}
	callCtx := mcp.WithDevice(ctx, inv.DeviceID)
	if TurnOf(ctx) != nil {
		// A call of a turn says whether third-party text came before it
		// (docs/spec/skill-mcp.md, decision 8).
		callCtx = mcp.WithThirdParty(callCtx, inv.Foreign)
	}
	res, err := r.mcp.Call(callCtx, inv.Name, inv.Args)
	if errors.Is(err, mcp.ErrUnknownTool) {
		return "", true, fmt.Errorf("%w: %s", ErrUnknownTool, inv.Name)
	}
	if err != nil {
		return failed(inv, err)
	}
	r.mu.RLock()
	extra, replace := r.extra, r.replace
	r.mu.RUnlock()
	out := res.Text
	for _, f := range replace {
		if text, ok := f(ctx, inv, out, res.IsError); ok {
			out = text
		}
	}
	for _, f := range extra {
		if add := f(ctx, inv, res.IsError); add != "" {
			out = strings.TrimRight(out, "\n") + "\n" + add
		}
	}
	return clip(out, inv), res.IsError, nil
}

// clip cuts a result longer than the model may take, says so at its end for
// the model, and logs it.
func clip(s string, inv Invocation) string {
	limit := resultLimit(inv.ContextTokens)
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	slog.Warn("tool result cut", "tool", inv.Name, "chars", len(s), "kept", cut, "context_tokens", inv.ContextTokens)
	return s[:cut] + "\n" + fmt.Sprintf(i18n.Pick(cutNotes, inv.Lang), cut, len(s))
}

// skilled: the tool comes only with a skill.
func (t InternalTool) skilled() bool { return t.Skill != "" || len(t.Skills) > 0 }

// within: the tool comes with one of these skills.
func (t InternalTool) within(skills []string) bool {
	return internalSpec(t).Within(skills)
}

// Skilled: the tool comes only with a skill (one, or one of several).
func (s Spec) Skilled() bool { return s.Skill != "" || len(s.Skills) > 0 }

// Within: the tool comes with one of these open skills.
func (s Spec) Within(open []string) bool {
	if s.Skill != "" && slices.Contains(open, s.Skill) {
		return true
	}
	for _, sk := range s.Skills {
		if sk != "" && slices.Contains(open, sk) {
			return true
		}
	}
	return false
}

// checkArgs checks a call's arguments against the tool's schema before it
// runs (docs/spec/schemas.md, Mira's own check): a wrong argument is the
// tool's error to the model, which corrects it in the next round. An MCP
// server checks its own tools.
func checkArgs(t InternalTool, inv Invocation) error {
	if t.Schema == "" {
		return nil
	}
	args := inv.Args
	if len(bytes.TrimSpace(args)) == 0 {
		args = json.RawMessage("{}")
	}
	err := jsonschema.Check(json.RawMessage(t.Schema), args, "the arguments of "+inv.Name)
	if err != nil {
		slog.Warn("tool arguments do not follow its schema; the tool does not run, the model is told",
			"tool", inv.Name, "args", excerpt.Bytes(args), "error", err)
	}
	return err
}
