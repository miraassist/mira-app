package config

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// UISections are the parts of the config the web UI may change. None of them
// holds a secret; tokens and URLs stay in the YAML file and the environment.
var UISections = []string{"notifier", "persons", "satellites", "persona", "web_search", "characters", "voice_model", "alarm"}

// voiceModel is the section of Mira's model as a character: the model of
// her voice agent (docs/spec/characters.md, decision 11).
type voiceModel struct{ c *Config }

// section returns a pointer to the named section inside c.
func (c *Config) section(name string) (any, error) {
	switch name {
	case "notifier":
		return &c.Notifier, nil
	case "persons":
		return &c.Persons, nil
	case "satellites":
		return &c.Satellites, nil
	case "persona":
		return &c.Prompt.Persona, nil
	case "web_search":
		return &c.WebSearch, nil
	case "characters":
		return &c.Characters, nil
	case "voice_model":
		return voiceModel{c}, nil
	case "alarm":
		return &c.Alarm, nil
	}
	return nil, fmt.Errorf("unknown or read-only config section %q", name)
}

// SectionPath is where a section stands in mira.yaml: most at the top, the
// persona under prompt.
func SectionPath(name string) []string {
	switch name {
	case "persona":
		return []string{"prompt", "persona"}
	case "voice_model":
		return []string{"agents", VoiceAgent, "model"}
	}
	return []string{name}
}

// SectionJSON renders one section as JSON with the YAML field names, so the
// UI sees the same keys and value formats ("30m", "22:30") as the file.
func (c Config) SectionJSON(name string) (json.RawMessage, error) {
	ptr, err := c.section(name)
	if err != nil {
		return nil, err
	}
	if v, ok := ptr.(voiceModel); ok {
		return json.Marshal(v.c.Agents.models[VoiceAgent])
	}
	raw, err := yaml.Marshal(ptr)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := yaml.Unmarshal(raw, &generic); err != nil {
		return nil, err
	}
	return json.Marshal(generic)
}

// WithoutDefaults leaves out of a section sent by the UI (JSON) what equals
// Mira's default, compared as Mira reads it ("30m" is "30m0s"), down into
// its parts; what is left goes into mira.yaml (docs/spec/editing.md,
// Settings sections). A section all at its defaults is null.
func WithoutDefaults(name string, raw json.RawMessage) (json.RawMessage, error) {
	if name == "voice_model" {
		// Its default is no model; the model named is checked against the
		// running config's models when it is applied.
		var v string
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("section %s: %w", name, err)
		}
		if strings.TrimSpace(v) == "" {
			return json.RawMessage("null"), nil
		}
		return json.Marshal(strings.TrimSpace(v))
	}
	y, err := SectionYAML(name, raw)
	if err != nil {
		return nil, err
	}
	read, def := Default(), Default()
	if err := read.ApplySection(name, y); err != nil {
		return nil, err
	}
	var in, got, want any
	for _, x := range []struct {
		from func() (json.RawMessage, error)
		to   *any
	}{
		{func() (json.RawMessage, error) { return raw, nil }, &in},
		{func() (json.RawMessage, error) { return read.SectionJSON(name) }, &got},
		{func() (json.RawMessage, error) { return def.SectionJSON(name) }, &want},
	} {
		b, err := x.from()
		if err == nil {
			err = json.Unmarshal(b, x.to)
		}
		if err != nil {
			return nil, fmt.Errorf("section %s: %w", name, err)
		}
	}
	out, _ := differing(in, got, want)
	return json.Marshal(out)
}

// differing is what of in (as sent) differs from the default, judged by got
// (in as Mira reads it) against want (the default); false when nothing does.
func differing(in, got, want any) (any, bool) {
	if reflect.DeepEqual(got, want) {
		return nil, false
	}
	inMap, ok1 := in.(map[string]any)
	gotMap, ok2 := got.(map[string]any)
	wantMap, ok3 := want.(map[string]any)
	if !ok1 || !ok2 || !ok3 {
		return in, true
	}
	out := map[string]any{}
	for k, v := range inMap {
		if d, ok := differing(v, gotMap[k], wantMap[k]); ok {
			out[k] = d
		}
	}
	return out, len(out) > 0
}

// SectionYAML converts a section sent by the UI (JSON) to YAML, the form it
// is stored in and applied from.
func SectionYAML(name string, raw json.RawMessage) ([]byte, error) {
	if !slices.Contains(UISections, name) {
		return nil, fmt.Errorf("unknown or read-only config section %q", name)
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, fmt.Errorf("section %s: %w", name, err)
	}
	return yaml.Marshal(generic)
}

// ApplySection replaces one section with the given YAML. Fields the YAML
// leaves out get their defaults, not the file's values: the UI always sends
// a whole section.
func (c *Config) ApplySection(name string, raw []byte) error {
	ptr, err := c.section(name)
	if err != nil {
		return err
	}
	def := Default()
	defPtr, _ := def.section(name)
	switch p := ptr.(type) {
	case *Notifier:
		v := *defPtr.(*Notifier)
		if err := yaml.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("section %s: %w", name, err)
		}
		*p = v
	case *map[string]Person:
		var v map[string]Person
		if err := yaml.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("section %s: %w", name, err)
		}
		*p = v
	case *map[string]Entities:
		var v map[string]Entities
		if err := yaml.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("section %s: %w", name, err)
		}
		*p = v
	case *Alarm:
		v := *defPtr.(*Alarm)
		if err := yaml.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("section %s: %w", name, err)
		}
		*p = v
	case *WebSearch:
		v := *defPtr.(*WebSearch)
		if err := yaml.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("section %s: %w", name, err)
		}
		*p = v
	case *string:
		var v string
		if err := yaml.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("section %s: %w", name, err)
		}
		*p = strings.TrimSpace(v)
	case *[]Character:
		var v []Character
		if err := yaml.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("section %s: %w", name, err)
		}
		for i := range v {
			v[i].ID, v[i].Name = strings.TrimSpace(v[i].ID), strings.TrimSpace(v[i].Name)
			v[i].Persona, v[i].Model = strings.TrimSpace(v[i].Persona), strings.TrimSpace(v[i].Model)
		}
		*p = v
	case voiceModel:
		var v string
		if err := yaml.Unmarshal(raw, &v); err != nil {
			return fmt.Errorf("section %s: %w", name, err)
		}
		v = strings.TrimSpace(v)
		if m, ok := p.c.Models[v]; v != "" && (!ok || m.IsDecision()) {
			return fmt.Errorf("section %s: %q is not one of the models that write texts", name, v)
		}
		p.c.Agents.setModel(VoiceAgent, v)
	}
	return nil
}

// setModel sets the model an agent's entry names ("" for none), on copies
// of the maps: a Config is copied by value, and the running one must not
// change under a reader. The entry in Defined keeps its other fields.
func (a *Agents) setModel(agent, model string) {
	models := make(map[string]string, len(a.models)+1)
	for k, v := range a.models {
		models[k] = v
	}
	privacy := make(map[string]string, len(a.privacy))
	for k, v := range a.privacy {
		privacy[k] = v
	}
	defined := make(map[string]yaml.Node, len(a.Defined)+1)
	for k, v := range a.Defined {
		defined[k] = v
	}
	entry, ok := defined[agent]
	if ok {
		entry = *cloneNode(&entry)
	} else {
		entry = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	}
	if model == "" {
		MapDelete(&entry, "model")
	} else {
		MapSet(&entry, "model", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: model})
	}
	models[agent] = model
	if len(entry.Content) == 0 {
		delete(defined, agent)
	} else {
		defined[agent] = entry
	}
	a.models, a.privacy, a.Defined = models, privacy, defined
}

// cloneNode is a deep copy of n.
func cloneNode(n *yaml.Node) *yaml.Node {
	c := *n
	c.Content = make([]*yaml.Node, len(n.Content))
	for i, k := range n.Content {
		c.Content[i] = cloneNode(k)
	}
	return &c
}
