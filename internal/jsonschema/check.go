// Package jsonschema is Mira's own check of a JSON value against a JSON
// schema (docs/spec/schemas.md, decision 2; before: docs/spec/agents.md,
// Decided 15): the parts of JSON Schema Mira's schemas use. Other keywords
// are ignored; Unknown names them.
package jsonschema

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/miraassist/mira-app/internal/excerpt"
)

type schema struct {
	Type       any                `json:"type"`
	Properties map[string]*schema `json:"properties"`
	Required   []string           `json:"required"`
	Enum       []any              `json:"enum"`
	Const      *json.RawMessage   `json:"const"`
	Items      *schema            `json:"items"`
	// Additional is additionalProperties: false, true or a schema.
	Additional json.RawMessage `json:"additionalProperties"`
	AnyOf      []*schema       `json:"anyOf"`
	Minimum    *float64        `json:"minimum"`
	Maximum    *float64        `json:"maximum"`
	MinItems   *int            `json:"minItems"`
	MaxItems   *int            `json:"maxItems"`
	MinLength  *int            `json:"minLength"`
	MaxLength  *int            `json:"maxLength"`
}

// Check reports where a JSON value does not follow a schema; nil when it
// does. what names the value in the error ("the answer", "the arguments");
// the value itself is the caller's to name (its start).
func Check(rawSchema, rawValue json.RawMessage, what string) error {
	var s schema
	if err := json.Unmarshal(rawSchema, &s); err != nil {
		return fmt.Errorf("unreadable schema %q: %w", excerpt.Bytes(rawSchema), err)
	}
	var v any
	if err := json.Unmarshal(rawValue, &v); err != nil {
		return fmt.Errorf("%s is not JSON: %w", what, err)
	}
	return s.check(what, "", v)
}

func (s *schema) check(what, path string, v any) error {
	at := path
	if at == "" {
		at = what
	}
	if s.Type != nil && !s.typeOK(v) {
		return fmt.Errorf("%s is not of type %v", at, s.Type)
	}
	if s.Const != nil {
		var c any
		if err := json.Unmarshal(*s.Const, &c); err == nil && fmt.Sprint(c) != fmt.Sprint(v) {
			return fmt.Errorf("%s is not %v", at, c)
		}
	}
	if len(s.Enum) > 0 {
		ok := false
		for _, e := range s.Enum {
			if fmt.Sprint(e) == fmt.Sprint(v) {
				ok = true
				break
			}
		}
		if !ok {
			return fmt.Errorf("%s is not one of %v", at, s.Enum)
		}
	}
	if len(s.AnyOf) > 0 {
		if err := s.anyOf(what, path, at, v); err != nil {
			return err
		}
	}
	switch x := v.(type) {
	case map[string]any:
		return s.object(what, path, at, x)
	case []any:
		if s.MinItems != nil && len(x) < *s.MinItems {
			return fmt.Errorf("%s has %d items, at least %d wanted", at, len(x), *s.MinItems)
		}
		if s.MaxItems != nil && len(x) > *s.MaxItems {
			return fmt.Errorf("%s has %d items, at most %d wanted", at, len(x), *s.MaxItems)
		}
		if s.Items != nil {
			for i, item := range x {
				if err := s.Items.check(what, fmt.Sprintf("%s[%d]", path, i), item); err != nil {
					return err
				}
			}
		}
	case float64:
		if s.Minimum != nil && x < *s.Minimum {
			return fmt.Errorf("%s is %v, at least %v wanted", at, x, *s.Minimum)
		}
		if s.Maximum != nil && x > *s.Maximum {
			return fmt.Errorf("%s is %v, at most %v wanted", at, x, *s.Maximum)
		}
	case string:
		n := len([]rune(x))
		if s.MinLength != nil && n < *s.MinLength {
			return fmt.Errorf("%s has %d characters, at least %d wanted", at, n, *s.MinLength)
		}
		if s.MaxLength != nil && n > *s.MaxLength {
			return fmt.Errorf("%s has %d characters, at most %d wanted", at, n, *s.MaxLength)
		}
	}
	return nil
}

func (s *schema) object(what, path, at string, x map[string]any) error {
	for _, name := range s.Required {
		if _, ok := x[name]; !ok {
			return fmt.Errorf("%s lacks %q", at, name)
		}
	}
	names := make([]string, 0, len(x))
	for name := range x {
		names = append(names, name)
	}
	sort.Strings(names)
	var extra *schema
	closed := false
	if a := strings.TrimSpace(string(s.Additional)); a == "false" {
		closed = true
	} else if strings.HasPrefix(a, "{") {
		extra = &schema{}
		if err := json.Unmarshal(s.Additional, extra); err != nil {
			return fmt.Errorf("unreadable additionalProperties %q: %w", excerpt.Bytes(s.Additional), err)
		}
	}
	for _, name := range names {
		if p, ok := s.Properties[name]; ok {
			if err := p.check(what, join(path, name), x[name]); err != nil {
				return err
			}
			continue
		}
		if closed {
			return fmt.Errorf("%s has %q, which is not allowed; allowed: %s", at, name, s.allowed())
		}
		if extra != nil {
			if err := extra.check(what, join(path, name), x[name]); err != nil {
				return err
			}
		}
	}
	return nil
}

// allowed lists the property names of a closed object.
func (s *schema) allowed() string {
	names := make([]string, 0, len(s.Properties))
	for name := range s.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

// anyOf wants one alternative to fit; it reports the closest: the one
// whose const property matched the value, else the one sharing the most
// keys with it, else the first. A const that matches no alternative is
// named with the values allowed.
func (s *schema) anyOf(what, path, at string, v any) error {
	var closest *schema
	for _, alt := range s.AnyOf {
		if alt.check(what, path, v) == nil {
			return nil
		}
		if closest == nil && alt.constMatches(v) {
			closest = alt
		}
	}
	if closest == nil {
		best := -1
		for _, alt := range s.AnyOf {
			if n := alt.shared(v); n > best {
				closest, best = alt, n
			}
		}
	}
	if x, ok := v.(map[string]any); ok {
		for name, p := range closest.Properties {
			if p.Const == nil {
				continue
			}
			if got, has := x[name]; has && !closest.constMatches(v) {
				return fmt.Errorf("%s has %s %v, which is none of: %s", at, name, got, strings.Join(s.consts(name), ", "))
			}
		}
	}
	err := closest.check(what, path, v)
	if name := closest.constName(); name != "" {
		return fmt.Errorf("%s follows none of the alternatives; as %s: %w", at, name, err)
	}
	return fmt.Errorf("%s follows none of the alternatives; as the closest: %w", at, err)
}

// shared counts the value's keys an object alternative names.
func (s *schema) shared(v any) int {
	x, ok := v.(map[string]any)
	if !ok {
		return 0
	}
	n := 0
	for name := range x {
		if _, ok := s.Properties[name]; ok {
			n++
		}
	}
	return n
}

// consts are the values the alternatives allow for a const property.
func (s *schema) consts(name string) []string {
	var out []string
	for _, alt := range s.AnyOf {
		if p, ok := alt.Properties[name]; ok && p.Const != nil {
			var c any
			if json.Unmarshal(*p.Const, &c) == nil {
				out = append(out, fmt.Sprint(c))
			}
		}
	}
	return out
}

// constMatches: an object alternative one of whose const properties has
// the value's value (the kind of an item).
func (s *schema) constMatches(v any) bool {
	x, ok := v.(map[string]any)
	if !ok {
		return false
	}
	for name, p := range s.Properties {
		if p.Const == nil {
			continue
		}
		var c any
		if json.Unmarshal(*p.Const, &c) == nil && fmt.Sprint(c) == fmt.Sprint(x[name]) {
			return true
		}
	}
	return false
}

// constName is the value of an alternative's first const property, by
// name, for the error.
func (s *schema) constName() string {
	names := make([]string, 0, len(s.Properties))
	for name, p := range s.Properties {
		if p.Const != nil {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return ""
	}
	raw := *s.Properties[names[0]].Const
	var c any
	if err := json.Unmarshal(raw, &c); err != nil {
		return string(raw) // shown as written: it only names the alternative
	}
	return fmt.Sprint(c)
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// typeOK checks a value against "type", a name or a list of names.
func (s *schema) typeOK(v any) bool {
	var types []string
	switch t := s.Type.(type) {
	case string:
		types = []string{t}
	case []any:
		for _, x := range t {
			types = append(types, fmt.Sprint(x))
		}
	default:
		return true
	}
	for _, t := range types {
		if is(strings.TrimSpace(t), v) {
			return true
		}
	}
	return false
}

func is(t string, v any) bool {
	switch t {
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "string":
		_, ok := v.(string)
		return ok
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "number":
		_, ok := v.(float64)
		return ok
	case "integer":
		f, ok := v.(float64)
		return ok && f == math.Trunc(f)
	case "null":
		return v == nil
	}
	return true
}

// known are the keywords Check reads and the annotations that check
// nothing.
var known = map[string]bool{
	"type": true, "properties": true, "required": true, "enum": true, "const": true, "items": true,
	"additionalProperties": true, "anyOf": true, "minimum": true, "maximum": true, "minItems": true,
	"maxItems": true, "minLength": true, "maxLength": true,
	"description": true, "title": true, "default": true, "examples": true, "$schema": true,
}

// Unknown names the keywords of a schema Check does not read, sorted and
// once each; nil for an unreadable schema (Check reports that).
func Unknown(rawSchema json.RawMessage) []string {
	var v any
	if json.Unmarshal(rawSchema, &v) != nil {
		return nil
	}
	seen := map[string]bool{}
	var walk func(any)
	walk = func(v any) {
		n, ok := v.(map[string]any)
		if !ok {
			return
		}
		for k, c := range n {
			if !known[k] {
				seen[k] = true
			}
			switch k {
			case "properties":
				if m, ok := c.(map[string]any); ok {
					for _, p := range m {
						walk(p)
					}
				}
			case "items", "additionalProperties":
				walk(c)
			case "anyOf":
				if l, ok := c.([]any); ok {
					for _, a := range l {
						walk(a)
					}
				}
			}
		}
	}
	walk(v)
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
