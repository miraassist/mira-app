// Package docs embeds the user guide, so the web UI shows the same text as
// the repository.
package docs

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"sync"
)

//go:embed guide/*.md guide/img
var guide embed.FS

// Guide returns the user guide in a language ("de", "en"), falling back to
// German.
//
// A language without a guide of its own gets the English one, with a line
// above it in its language that says so (docs/spec/i18n.md, step 10; the
// maintainer, 2026-12-14); never another guide in silence.
func Guide(lang string) ([]byte, error) {
	b, err := guide.ReadFile(fmt.Sprintf("guide/%s.md", lang))
	if err == nil {
		return b, nil
	}
	en, err := guide.ReadFile("guide/en.md")
	if err != nil {
		return nil, err
	}
	note, ok := noGuide[lang]
	if !ok {
		note = noGuide["en"]
	}
	return append([]byte("*"+note+"*\n\n"), en...), nil
}

// noGuide says that the guide is not in the reader's language yet.
var noGuide = map[string]string{
	"en": "This guide is not in your language yet; here it is in English.",
	"it": "Questa guida non è ancora disponibile in italiano; eccola in inglese.",
}

// GuideFile returns a picture or recording of the guide (guide/img/<name>);
// name may hold folders below img ("paperless/tags.png"), never "..".
func GuideFile(name string) ([]byte, error) {
	if name == "" || !fs.ValidPath(name) {
		return nil, fmt.Errorf("bad name %q", name)
	}
	return guide.ReadFile("guide/img/" + name)
}

// GuideHeadings are the guide's headings with a key, in a language (as Guide
// serves it): the key of the line `<!-- id: <key> -->` and the title of the
// heading on the line below it (docs/spec/i18n.md, decision 23). A key
// without a heading below it is an error naming the key and the language;
// a key twice too.
func GuideHeadings(lang string) (map[string]string, error) {
	if h, ok := headings.Load(lang); ok {
		return h.(map[string]string), nil
	}
	h, err := readHeadings(lang)
	if err != nil {
		return nil, err
	}
	headings.Store(lang, h)
	return h, nil
}

// headings are GuideHeadings by language, read once: the guide is part of
// the program.
var headings sync.Map

func readHeadings(lang string) (map[string]string, error) {
	b, err := Guide(lang)
	if err != nil {
		return nil, err
	}
	return parseHeadings(lang, b)
}

// parseHeadings reads the keys and their headings out of a guide's text.
func parseHeadings(lang string, b []byte) (map[string]string, error) {
	lines := strings.Split(string(b), "\n")
	out := map[string]string{}
	for i, line := range lines {
		key, ok := strings.CutPrefix(strings.TrimSpace(line), "<!-- id: ")
		if !ok {
			continue
		}
		key, ok = strings.CutSuffix(key, " -->")
		if !ok || key == "" {
			return nil, fmt.Errorf("guide %s, line %d: a key is written <!-- id: <key> -->, not %q", lang, i+1, line)
		}
		if _, twice := out[key]; twice {
			return nil, fmt.Errorf("guide %s, line %d: the key %q is there twice", lang, i+1, key)
		}
		var title string
		if i+1 < len(lines) {
			if t, ok := strings.CutPrefix(lines[i+1], "## "); ok {
				title = t
			} else if t, ok := strings.CutPrefix(lines[i+1], "### "); ok {
				title = t
			}
		}
		if strings.TrimSpace(title) == "" {
			return nil, fmt.Errorf("guide %s, line %d: the key %q has no heading (## or ###) on the next line", lang, i+1, key)
		}
		out[key] = strings.TrimSpace(title)
	}
	return out, nil
}
