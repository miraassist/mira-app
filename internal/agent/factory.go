package agent

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
)

// The factory (docs/spec/agents.md, Factory): agents described in YAML, in
// mira.yaml under agents and in skills under metadata.mira.agents. Each is
// checked on its own; one that does not fit is left out with a problem that
// says why, and Mira starts all the same.

// Defined is a YAML agent as it was found.
type Defined struct {
	Name string
	// Skill is the skill it comes from; empty for mira.yaml.
	Skill string
	Def   config.AgentDef
	// In gives a skill's agent's description and instructions in a language
	// (docs/spec/i18n.md, step 4); nil for mira.yaml's.
	In func(l i18n.Lang) (description, instructions string)
	// Err is why its YAML could not be read, if it could not.
	Err error
}

// FromConfig are the agents in mira.yaml, read one by one.
func FromConfig(nodes map[string]yaml.Node) []Defined {
	var out []Defined
	for _, name := range sortedKeys(nodes) {
		node := nodes[name]
		d, err := config.DecodeAgent(&node)
		out = append(out, Defined{Name: name, Def: d, Err: err})
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Problem is why a YAML agent did not start.
type Problem struct {
	Agent string
	// Skill is where it is described; empty for mira.yaml.
	Skill string
	kind  string
	args  []any
}

// Text is the problem in a language, without the agent's name.
func (p Problem) Text(l i18n.Lang) string {
	format, ok := i18n.Pick(problemTexts, l)[p.kind]
	if !ok {
		return p.kind
	}
	return fmt.Sprintf(format, p.args...)
}

// Callable are Mira's own agents with a fixed description, callable by
// name (Decided 12); cmd/mira registers exactly these.
var Callable = []string{"delegate", "skill.task", "notify.compose"}

// codeAgents are the agents of the code; a YAML agent may not take their
// names.
var codeAgents = []string{"conversation.voice", "conversation.telegram", "delegate", "skill.task", "notify.compose",
	"mail.read", "mail.match", "inbox.read", "tasks.assess", "tasks.decide", "tasks.plan", "profile.compact", "memory.learn", "talking_point.check"}

// OwnNames are Mira's own agents, in a fixed order.
func OwnNames() []string { return slices.Clone(codeAgents) }

// Own reports whether a name is one of Mira's own agents: its entry under
// agents names only its model and privacy.
func Own(name string) bool { return slices.Contains(codeAgents, name) }

var agentName = regexp.MustCompile(`^[a-z0-9]+([._-][a-z0-9]+)*$`)

// RegisterDefined checks the YAML agents and registers those that fit.
// models gives a model's settings by name.
func (r *Runtime) RegisterDefined(defs []Defined, models func(name string) (config.LLM, bool)) []Problem {
	var problems []Problem
	seen := map[string]bool{}
	for _, d := range defs {
		_, registered := r.lookup(d.Name)
		if !Own(d.Name) || d.Skill != "" {
			if seen[d.Name] || registered {
				problems = append(problems, Problem{Agent: d.Name, Skill: d.Skill, kind: "taken", args: []any{d.Name}})
				continue
			}
		}
		spec, p := check(d, models)
		if p != nil {
			problems = append(problems, *p)
			continue
		}
		if spec == nil {
			if d.Def.Remote != nil {
				seen[d.Name] = true
			}
			continue
		}
		seen[d.Name] = true
		r.Register(*spec)
	}
	return problems
}

// Check is what Mira says about a YAML agent when she starts, without
// registering it: nil when it fits (Mira's page checks before it writes).
func Check(d Defined, models func(name string) (config.LLM, bool)) *Problem {
	_, p := check(d, models)
	return p
}

// check reads one YAML agent: its spec, nil for an entry of one of Mira's
// own agents or a skill's remote agent, or what does not fit.
func check(d Defined, models func(name string) (config.LLM, bool)) (*Spec, *Problem) {
	fail := func(kind string, args ...any) (*Spec, *Problem) {
		return nil, &Problem{Agent: d.Name, Skill: d.Skill, kind: kind, args: args}
	}
	switch {
	case d.Err != nil:
		return fail("yaml", d.Err)
	case slices.Contains(codeAgents, d.Name) && d.Skill == "":
		// One of Mira's own agents: mira.yaml names only its model and
		// privacy (docs/spec/models.md).
		model, known := models(d.Def.Model)
		switch {
		case ownExtra(d.Def) != "":
			return fail("ownfields", ownExtra(d.Def))
		case d.Def.Model != "" && !known:
			return fail("ownmodel", d.Def.Model)
		case d.Def.Privacy != "" && d.Def.Privacy != config.PrivacyLocal:
			return fail("privacyword", d.Def.Privacy)
		case d.Def.Privacy == config.PrivacyLocal && model.Privacy != config.PrivacyLocal:
			return fail("ownprivacy", modelName(d.Def.Model), model.Privacy)
		case model.IsDecision() && !DecisionUse(d.Name):
			return fail("owndecision", d.Def.Model)
		}
		return nil, nil
	case !agentName.MatchString(d.Name):
		return fail("name", d.Name)
	case slices.Contains(codeAgents, d.Name):
		return fail("taken", d.Name)
	case d.Def.Remote != nil && d.Skill == "":
		return fail("remote")
	case d.Def.Name != "" && d.Def.Remote == nil:
		return fail("agentname")
	case d.Def.Remote != nil:
		// A remote agent: the skill checked it, its agent card describes it
		// (docs/spec/remote-agents.md); it is no model agent to register.
		return nil, nil
	}
	spec, kind, args := specOf(d, models)
	if kind != "" {
		return fail(kind, args...)
	}
	return &spec, nil
}

// modelName is a model's name as an agent's entry gives it; empty is main.
func modelName(name string) string {
	if name == "" {
		return config.MainModel
	}
	return name
}

// ownExtra names a field an entry for one of Mira's own agents may not set.
func ownExtra(d config.AgentDef) string {
	switch {
	case d.Description != "":
		return "description"
	case d.Instructions != "":
		return "instructions"
	case d.Context != "":
		return "context"
	case d.Tools.Word != "" || len(d.Tools.Names) > 0:
		return "tools"
	case len(d.Rights) > 0:
		return "rights"
	case len(d.Input) > 0:
		return "input"
	case len(d.Output) > 0:
		return "output"
	case d.Remote != nil:
		return "remote"
	case d.Name != "":
		return "name"
	}
	return ""
}

// specOf turns a YAML description into a Spec, or says what does not fit.
// maxRounds is the most tool rounds a YAML agent may ask for.
const maxRounds = 50

func specOf(d Defined, models func(string) (config.LLM, bool)) (Spec, string, []any) {
	def := d.Def
	spec := Spec{Name: d.Name, Description: strings.TrimSpace(def.Description),
		Instructions: strings.TrimSpace(def.Instructions), Model: def.Model, Skill: d.Skill, In: d.In}
	if spec.Description == "" {
		return spec, "nodesc", nil
	}
	if spec.Instructions == "" {
		return spec, "noinstructions", nil
	}
	switch def.Context {
	case "", "isolated":
		spec.Profile = Isolated
	case "background":
		spec.Profile = Background
	default:
		return spec, "context", []any{def.Context}
	}
	if slices.Contains(codeAgents, spec.Model) {
		// The model of one of Mira's own agents (model: delegate): whatever
		// mira.yaml names for it when the agent runs, without a setting of
		// its own.
		spec.ModelOf, spec.Model = spec.Model, ""
		switch def.Privacy {
		case "":
		case config.PrivacyLocal:
			spec.Privacy = config.PrivacyLocal
		default:
			return spec, "privacyword", []any{def.Privacy}
		}
	} else {
		if spec.Model == "" {
			spec.Model = config.MainModel
		}
		model, known := models(spec.Model)
		if !known {
			return spec, "model", []any{spec.Model}
		}
		if model.IsDecision() {
			return spec, "decisionmodel", []any{spec.Model}
		}
		switch def.Privacy {
		case "":
		case config.PrivacyLocal:
			if model.Privacy != config.PrivacyLocal {
				return spec, "privacy", []any{spec.Model, model.Privacy}
			}
			spec.Privacy = config.PrivacyLocal
		default:
			return spec, "privacyword", []any{def.Privacy}
		}
	}
	switch {
	case len(def.Tools.Names) > 0:
		spec.Tools = Tools{Kind: ListedTools, Names: def.Tools.Names}
	case def.Tools.Word == "" || def.Tools.Word == "none":
		spec.Tools = Tools{Kind: NoTools}
	case def.Tools.Word == "read_only":
		spec.Tools = Tools{Kind: ReadOnlyTools}
	default:
		return spec, "tools", []any{def.Tools.Word}
	}
	if spec.Profile == Isolated && spec.Tools.Kind != NoTools {
		return spec, "isolatedtools", nil
	}
	if def.MaxRounds < 0 || def.MaxRounds > maxRounds {
		return spec, "maxrounds", []any{def.MaxRounds, maxRounds}
	}
	spec.Limits.MaxRounds = def.MaxRounds
	spec.Rights = ReadHouse
	if len(def.Rights) > 0 {
		rights, unknown := ParseRights(def.Rights)
		if len(unknown) > 0 {
			return spec, "rights", []any{strings.Join(unknown, ", ")}
		}
		spec.Rights = rights
	}
	for _, part := range []struct {
		schema map[string]any
		into   *json.RawMessage
	}{{def.Input, &spec.Input}, {def.Output, &spec.Output}} {
		if len(part.schema) == 0 {
			continue
		}
		raw, err := json.Marshal(part.schema)
		if err != nil {
			return spec, "schema", []any{err}
		}
		*part.into = raw
	}
	return spec, "", nil
}

type problemTable map[string]string

var problemTexts = map[i18n.Lang]problemTable{
	i18n.DE: {
		"yaml":           "Die Beschreibung ist so nicht lesbar (%s). Meist ist ein Feldname falsch geschrieben oder eine Einrückung stimmt nicht.",
		"name":           "Der Name „%s“ geht nicht: kleine Wörter, verbunden mit Punkt, Bindestrich oder Unterstrich.",
		"taken":          "Den Namen „%s“ hat schon ein anderer Agent.",
		"nodesc":         "Es fehlt die Beschreibung (description): wann man diesen Agenten ruft.",
		"noinstructions": "Es fehlt die Anleitung (instructions): was der Agent tun soll.",
		"context":        "Der Kontext „%s“ geht hier nicht. Ein Agent aus YAML arbeitet isolated oder background; conversation bleibt bei den beiden Gesprächs-Agenten.",
		"model":          "Das Modell „%s“ gibt es nicht. Trag es unter models ein, oder lass model weg, dann nimmt der Agent main.",
		"tools":          "tools ist „%s“; möglich sind none, read_only oder eine Liste von Werkzeugen und Agenten.",
		"isolatedtools":  "Ein Agent mit context isolated hat keine Werkzeuge. Lass tools weg, oder nimm context background.",
		"maxrounds":      "max_rounds %d geht nicht: erlaubt sind 1 bis %d.",
		"rights":         "Diese Rechte gibt es nicht: %s. Möglich sind read_house, act_on_house, remember, messages, web.",
		"schema":         "input oder output ist kein gültiges Schema (%s).",
		"ownfields":      "Für Miras eigene Agenten gehen hier nur model und privacy, nicht %s.",
		"ownmodel":       "Das Modell „%s“ gibt es nicht; der Agent nimmt main. Trag es unter models ein.",
		"privacy":        "Der Agent muss lokal laufen (privacy: local), aber sein Modell „%s“ ist %s. Nimm ein Modell mit privacy: local.",
		"ownprivacy":     "Der Agent muss lokal laufen (privacy: local), aber sein Modell „%s“ ist %s; jeder Aufruf scheitert. Nimm ein Modell mit privacy: local.",
		"owndecision":    "„%s“ ist ein Entscheidungsmodell; dieser Agent schreibt Texte und nimmt main. Nimm ein Modell, das Texte schreibt.",
		"decisionmodel":  "„%s“ ist ein Entscheidungsmodell; ein Agent schreibt Texte. Nimm ein Modell, das Texte schreibt.",
		"privacyword":    "privacy ist „%s“; hier geht nur local.",
		"agentname":      "name gibt es nur für einen Agenten, der anderswo läuft (remote).",
		"remote":         "remote gibt es nur für den Agenten eines Skills: Adresse und Token sind Einstellungen des Skills.",
	},
	i18n.EN: {
		"yaml":           "The description cannot be read like this (%s). Usually a field name is misspelt or an indent is wrong.",
		"name":           "The name \"%s\" does not work: lower-case words joined by dot, hyphen or underscore.",
		"taken":          "Another agent already has the name \"%s\".",
		"nodesc":         "The description is missing: when to call this agent.",
		"noinstructions": "The instructions are missing: what the agent is to do.",
		"context":        "The context \"%s\" does not work here. An agent from YAML works isolated or background; conversation stays with the two conversation agents.",
		"model":          "There is no model \"%s\". Add it under models, or leave model out and the agent takes main.",
		"tools":          "tools is \"%s\"; possible are none, read_only or a list of tools and agents.",
		"isolatedtools":  "An agent with context isolated has no tools. Leave tools out, or take context background.",
		"maxrounds":      "max_rounds %d does not work: 1 to %d are allowed.",
		"rights":         "These rights do not exist: %s. Possible are read_house, act_on_house, remember, messages, web.",
		"schema":         "input or output is not a valid schema (%s).",
		"ownfields":      "For Mira's own agents only model and privacy go here, not %s.",
		"ownmodel":       "There is no model \"%s\"; the agent takes main. Add it under models.",
		"privacy":        "The agent must run locally (privacy: local), but its model \"%s\" is %s. Take a model with privacy: local.",
		"ownprivacy":     "The agent must run locally (privacy: local), but its model \"%s\" is %s; every call fails. Take a model with privacy: local.",
		"owndecision":    "\"%s\" is a decision model; this agent writes texts and takes main. Take a model that writes texts.",
		"decisionmodel":  "\"%s\" is a decision model; an agent writes texts. Take a model that writes texts.",
		"privacyword":    "privacy is \"%s\"; only local goes here.",
		"agentname":      "name is only for an agent that runs elsewhere (remote).",
		"remote":         "remote is only for the agent of a skill: its address and token are settings of the skill.",
	},
	i18n.IT: {
		"yaml":           "La descrizione non si può leggere così (%s). Di solito il nome di un campo è scritto male o un rientro non è corretto.",
		"name":           "Il nome «%s» non va bene: parole minuscole unite da punto, trattino o trattino basso.",
		"taken":          "Un altro agente ha già il nome «%s».",
		"nodesc":         "Manca la descrizione (description): quando chiamare questo agente.",
		"noinstructions": "Mancano le istruzioni (instructions): cosa deve fare l'agente.",
		"context":        "Il contesto «%s» qui non va bene. Un agente da YAML lavora isolated o background; conversation resta ai due agenti di conversazione.",
		"model":          "Il modello «%s» non esiste. Aggiungilo sotto models, oppure ometti model e l'agente userà main.",
		"tools":          "tools è «%s»; sono possibili none, read_only o un elenco di strumenti e agenti.",
		"isolatedtools":  "Un agente con context isolated non ha strumenti. Ometti tools, oppure usa context background.",
		"maxrounds":      "max_rounds %d non va bene: sono ammessi valori da 1 a %d.",
		"rights":         "Questi permessi non esistono: %s. Sono possibili read_house, act_on_house, remember, messages, web.",
		"schema":         "input o output non è uno schema valido (%s).",
		"ownfields":      "Per gli agenti di Mira qui vanno solo model e privacy, non %s.",
		"ownmodel":       "Il modello «%s» non esiste; l'agente usa main. Aggiungilo sotto models.",
		"privacy":        "L'agente deve funzionare in locale (privacy: local), ma il suo modello «%s» è %s. Usa un modello con privacy: local.",
		"ownprivacy":     "L'agente deve funzionare in locale (privacy: local), ma il suo modello «%s» è %s; ogni chiamata fallisce. Usa un modello con privacy: local.",
		"owndecision":    "«%s» è un modello decisionale; questo agente scrive testi e usa main. Usa un modello che scrive testi.",
		"decisionmodel":  "«%s» è un modello decisionale; un agente scrive testi. Usa un modello che scrive testi.",
		"privacyword":    "privacy è «%s»; qui va solo local.",
		"agentname":      "name esiste solo per un agente che funziona altrove (remote).",
		"remote":         "remote esiste solo per l'agente di una skill: indirizzo e token sono impostazioni della skill.",
	},
}
