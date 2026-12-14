// Package docs embeds the user guide, so the web UI shows the same text as
// the repository.
package docs

import (
	"embed"
	"fmt"
	"io/fs"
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
