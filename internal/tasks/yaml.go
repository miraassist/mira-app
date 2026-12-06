package tasks

import (
	"fmt"
	"strconv"

	"gopkg.in/yaml.v3"

	"github.com/miraassist/mira-app/internal/excerpt"
)

// automationFromYAML reads the planner's automation, written as Home
// Assistant YAML (docs/spec/schemas.md, decision 3), into the values the
// code had from JSON: mappings with text keys, lists, texts, float64
// numbers, booleans and null. A date stays the text it was written as. An
// error names what did not fit and the text's start.
func automationFromYAML(text string) (map[string]any, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return nil, fmt.Errorf("the automation is no YAML: %w; it starts %q", err, excerpt.Of(text))
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return nil, fmt.Errorf("the automation is empty; it starts %q", excerpt.Of(text))
	}
	v, err := yamlValue(doc.Content[0])
	if err != nil {
		return nil, fmt.Errorf("the automation: %w; it starts %q", err, excerpt.Of(text))
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the automation is no mapping; it starts %q", excerpt.Of(text))
	}
	return m, nil
}

func yamlValue(n *yaml.Node) (any, error) {
	switch n.Kind {
	case yaml.AliasNode:
		return yamlValue(n.Alias)
	case yaml.MappingNode:
		m := make(map[string]any, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			if k.Kind != yaml.ScalarNode {
				return nil, fmt.Errorf("line %d: a key is no text", k.Line)
			}
			if k.Tag == "!!merge" {
				return nil, fmt.Errorf("line %d: merge keys (<<) are not taken", k.Line)
			}
			v, err := yamlValue(n.Content[i+1])
			if err != nil {
				return nil, err
			}
			m[k.Value] = v
		}
		return m, nil
	case yaml.SequenceNode:
		l := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := yamlValue(c)
			if err != nil {
				return nil, err
			}
			l = append(l, v)
		}
		return l, nil
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!int", "!!float":
			f, err := strconv.ParseFloat(n.Value, 64)
			if err != nil {
				var i int64
				if err := n.Decode(&i); err != nil {
					return nil, fmt.Errorf("line %d: %q is no number", n.Line, n.Value)
				}
				return float64(i), nil
			}
			return f, nil
		case "!!bool":
			var b bool
			if err := n.Decode(&b); err != nil {
				return nil, fmt.Errorf("line %d: %q is no boolean", n.Line, n.Value)
			}
			return b, nil
		case "!!null":
			return nil, nil
		}
		return n.Value, nil // texts, and dates and times as written
	}
	return nil, fmt.Errorf("line %d: a node Mira does not read", n.Line)
}
