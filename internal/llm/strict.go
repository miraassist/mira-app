package llm

import (
	"encoding/json"
	"fmt"

	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/jsonschema"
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
// left out, the keys in their order. Any other response_format comes back as it is.
func strictFormat(rf any) (any, error) {
	raw, err := json.Marshal(rf)
	if err != nil {
		return nil, fmt.Errorf("response_format for %s: %w", anthropicHost, err)
	}
	v, err := jsonschema.Ordered(raw) // the schema's keys keep their order (docs/spec/schemas.md, decision 13)
	if err != nil {
		return nil, fmt.Errorf("response_format for %s: %w", anthropicHost, err)
	}
	f, ok := v.(jsonschema.Props)
	if !ok {
		return nil, fmt.Errorf("response_format for %s is not an object: %q", anthropicHost, excerpt.Bytes(raw))
	}
	if t, _ := f.Get("type"); t != "json_schema" {
		return rf, nil
	}
	inner, _ := f.Get("json_schema")
	js, ok := inner.(jsonschema.Props)
	if !ok {
		return nil, fmt.Errorf("response_format for %s: json_schema is not an object: %q", anthropicHost, excerpt.Bytes(raw))
	}
	js.Set("strict", true)
	if s, ok := js.Get("schema"); ok {
		js.Set("schema", strictSchema(s))
	}
	f.Set("json_schema", js)
	return f, nil
}

// strictSchema adapts one schema and the schemas within it; it goes only
// where schemas stand, so a property named like a keyword stays.
func strictSchema(v any) any {
	n, ok := v.(jsonschema.Props)
	if !ok {
		return v
	}
	for _, k := range strictDrop {
		n.Delete(k)
	}
	if m, _ := n.Get("minItems"); m != nil {
		if num, ok := m.(json.Number); ok {
			if f, err := num.Float64(); err == nil && f > 1 {
				n.Delete("minItems")
			}
		}
	}
	_, isObject := n.Get("properties")
	if t, _ := n.Get("type"); isObject || t == "object" {
		if _, said := n.Get("additionalProperties"); !said {
			n.Set("additionalProperties", false)
		}
	}
	for _, k := range []string{"properties", "patternProperties", "$defs", "definitions"} {
		c, _ := n.Get(k)
		if m, ok := c.(jsonschema.Props); ok {
			for i := range m {
				m[i].Value = strictSchema(m[i].Value)
			}
		}
	}
	for _, k := range []string{"items", "additionalProperties", "not"} {
		c, _ := n.Get(k)
		if m, ok := c.(jsonschema.Props); ok {
			n.Set(k, strictSchema(m))
		}
	}
	for _, k := range []string{"anyOf", "allOf", "oneOf", "prefixItems"} {
		c, _ := n.Get(k)
		if l, ok := c.([]any); ok {
			for i := range l {
				l[i] = strictSchema(l[i])
			}
		}
	}
	return n
}
