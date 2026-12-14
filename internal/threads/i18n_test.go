package threads

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// LG-19 The fields' descriptions follow the turn.
func TestLG19_TheFieldsDescriptionsFollowTheTurn(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "notiz")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"SKILL.md": "---\nname: notiz\ndescription: Notizen.\nmetadata:\n  mira:\n    target:\n      fields:\n" +
			"        - { name: text, description: Der Text der Notiz }\n      finish: memory.save\n---\nSchreib es auf.\n",
		"SKILL.en.md": "---\ndescription: Notes.\ntarget:\n  fields:\n    text: { description: The note's text }\n---\nWrite it down.\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	loaded, problems := skills.Load([]string{filepath.Dir(dir)}, map[string]map[string]any{"notiz": nil})
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	m := New(Options{Lang: i18n.DE, Store: st, Targets: loaded})
	for lang, want := range map[i18n.Lang][]string{
		i18n.EN: {"The note's text", "Write it down."},
		i18n.DE: {"Der Text der Notiz", "Schreib es auf."},
	} {
		inv := voiceIn(t, st, "voice:"+string(lang), "kueche")
		out, err := m.Start(i18n.WithLang(context.Background(), lang), inv, "notiz", "Notiere Milch")
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%s: %q lacks %q", lang, out, w)
			}
		}
	}
}
