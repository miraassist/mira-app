package llm

import (
	"encoding/json"
	"fmt"

	"github.com/miraassist/mira-app/internal/excerpt"
)

// anthropicHost is Anthropic's own server; only it gets the strict form of
// a structured answer (docs/spec/models.md, decision 12).
const anthropicHost = "api.anthropic.com"

// strictDrop are the keywords the structured outputs' limits do not take;
// minItems is left out above 1 only.
var strictDrop = []string{"minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "multipleOf",
	"minLength", "maxLength", "maxItems"}

// strictFormat turns a response_format of the type json_schema into the
// form Anthropic's OpenAI SDK compatibility takes (docs/spec/models.md,
// decision 12): strict true, every object without a word on further keys
// closed with additionalProperties false, the keywords it does not take
// left out. Any other response_format comes back as it is.
func strictFormat(rf any) (any, error) {
	raw, err := json.Marshal(rf)
	if err != nil {
		return nil, fmt.Errorf("response_format for %s: %w", anthropicHost, err)
	}
	var f map[string]any
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("response_format for %s %q not understood: %w", anthropicHost, excerpt.Bytes(raw), err)
	}
	if f["type"] != "json_schema" {
		return rf, nil
	}
	js, ok := f["json_schema"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("response_format for %s: json_schema is not an object: %q", anthropicHost, excerpt.Bytes(raw))
	}
	js["strict"] = true
	if s, ok := js["schema"]; ok {
		js["schema"] = strictSchema(s)
	}
	return f, nil
}

// strictSchema adapts one schema and the schemas within it; it goes only
// where schemas stand, so a property named like a keyword stays.
func strictSchema(v any) any {
	n, ok := v.(map[string]any)
	if !ok {
		return v
	}
	for _, k := range strictDrop {
		delete(n, k)
	}
	if m, ok := n["minItems"].(float64); ok && m > 1 {
		delete(n, "minItems")
	}
	if _, isObject := n["properties"]; isObject || n["type"] == "object" {
		if _, said := n["additionalProperties"]; !said {
			n["additionalProperties"] = false
		}
	}
	for _, k := range []string{"properties", "patternProperties", "$defs", "definitions"} {
		if m, ok := n[k].(map[string]any); ok {
			for name, c := range m {
				m[name] = strictSchema(c)
			}
		}
	}
	for _, k := range []string{"items", "additionalProperties", "not"} {
		if c, ok := n[k].(map[string]any); ok {
			n[k] = strictSchema(c)
		}
	}
	for _, k := range []string{"anyOf", "allOf", "oneOf", "prefixItems"} {
		if l, ok := n[k].([]any); ok {
			for i, c := range l {
				l[i] = strictSchema(c)
			}
		}
	}
	return n
}
