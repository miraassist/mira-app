package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/i18n"
	"gopkg.in/yaml.v3"
)

// literalTexts is the page's answer to a value with "${" (docs/spec/editing.md,
// decision 11).
var literalTexts = map[i18n.Lang]string{
	i18n.DE: "„%s“ darf kein „${“ enthalten: Mira läse es beim Start als Verweis auf ein Geheimnis oder eine Umgebungsvariable.",
	i18n.EN: "\"%s\" may not contain \"${\": at her start Mira would read it as a reference to a secret or an environment variable.",
	i18n.IT: "«%s» non può contenere «${»: all'avvio Mira lo leggerebbe come riferimento a un segreto o a una variabile d'ambiente.",
}

// literal refuses a value the page writes into mira.yaml as it is typed
// when it holds "${": Mira reads the file with ${NAME} replaced from the
// secrets file and the environment, so such a value would bring a secret
// onto the page or to an address of the writer's choice (decision 11). The
// references the page makes itself to its secrets file are not written
// through here; YAML text an admin writes (agents, thread, MCP) is not
// checked. fields maps a field's name to its value; was holds the values the
// file has now (nil for none): a value that stands there as it is passes, so a
// reference written by hand, which the page shows and sends back, can stay
// (decision 12).
func literal(lang i18n.Lang, fields, was map[string]string) error {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if v := fields[name]; strings.Contains(v, "${") && v != was[name] {
			return fmt.Errorf(i18n.Pick(literalTexts, lang), name)
		}
	}
	return nil
}

// literalJSON is literal for a settings section the page sends whole: the
// first string in it with "${" is refused, named by its path in the section.
func literalJSON(lang i18n.Lang, section string, raw json.RawMessage) error {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil //nolint:nilerr // the section's own check names what does not parse
	}
	if path, ok := findRef(v, section); ok {
		return fmt.Errorf(i18n.Pick(literalTexts, lang), path)
	}
	return nil
}

// raw is what the file has now under path (models, main): its scalar values
// as they are written, references unreplaced; nil when the file or the entry
// cannot be read, so nothing passes that would not pass without it.
func (e *editor) raw(path ...string) map[string]string {
	doc, err := e.file.Read()
	if err != nil {
		return nil
	}
	n := doc.Content[0]
	for _, k := range path {
		if n = config.MapGet(n, k); n == nil || n.Kind != yaml.MappingNode {
			return nil
		}
	}
	out := map[string]string{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if v := n.Content[i+1]; v.Kind == yaml.ScalarNode {
			out[n.Content[i].Value] = v.Value
		}
	}
	return out
}

func findRef(v any, path string) (string, bool) {
	switch t := v.(type) {
	case string:
		return path, strings.Contains(t, "${")
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if strings.Contains(k, "${") {
				return path + "." + k, true
			}
			if p, ok := findRef(t[k], path+"."+k); ok {
				return p, true
			}
		}
	case []any:
		for i, e := range t {
			if p, ok := findRef(e, fmt.Sprintf("%s[%d]", path, i)); ok {
				return p, true
			}
		}
	}
	return "", false
}
