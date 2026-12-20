package tools

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
)

func noMessages(context.Context, Invocation) ([]store.Message, []string, error) { return nil, nil, nil }

// perLangRegistry is a registry with Mira's own tools built in German, as
// after a start while the house last spoke German.
func perLangRegistry() *Registry {
	return NewRegistry(nil, append(Internal(i18n.DE, nil), MessagesList(i18n.DE, noMessages))...)
}

func defOf(t *testing.T, r *Registry, l i18n.Lang, name string) (string, string) {
	t.Helper()
	for _, d := range r.Defs(l, false) {
		if d.Name == name {
			return d.Description, string(d.Schema)
		}
	}
	t.Fatalf("%s is missing", name)
	return "", ""
}

// LG-24 Mira's tool descriptions follow the turn.
func TestLG24_MirasToolDescriptionsFollowTheTurn(t *testing.T) {
	r := perLangRegistry()
	enDesc, enSchema := defOf(t, r, i18n.EN, ToolMemorySave)
	deDesc, deSchema := defOf(t, r, i18n.DE, ToolMemorySave)
	if enDesc != textsFor(i18n.EN).memorySaveDesc || deDesc != textsFor(i18n.DE).memorySaveDesc {
		t.Errorf("descriptions: %q / %q", enDesc, deDesc)
	}
	var en, de struct {
		Properties map[string]struct{ Description string } `json:"properties"`
	}
	if json.Unmarshal([]byte(enSchema), &en) != nil || json.Unmarshal([]byte(deSchema), &de) != nil ||
		en.Properties["text"].Description != textsFor(i18n.EN).memorySaveText ||
		de.Properties["text"].Description != textsFor(i18n.DE).memorySaveText {
		t.Errorf("schemas:\n%s\n%s", enSchema, deSchema)
	}
	if d, _ := defOf(t, r, i18n.EN, ToolMessagesList); d != textsFor(i18n.EN).messagesListDesc {
		t.Errorf("messages_list: %q", d)
	}
}

// LG-25 A tool's result follows the turn.
func TestLG25_AToolsResultFollowsTheTurn(t *testing.T) {
	tool := MessagesList(i18n.DE, noMessages)
	for _, c := range []struct {
		ctx  context.Context
		want string
	}{
		{i18n.WithLang(context.Background(), i18n.EN), textsFor(i18n.EN).noMessages},
		{i18n.WithLang(context.Background(), i18n.DE), textsFor(i18n.DE).noMessages},
		{context.Background(), textsFor(i18n.DE).noMessages},
	} {
		got, err := tool.Run(c.ctx, Invocation{})
		if err != nil || got != c.want {
			t.Errorf("%q %v, want %q", got, err, c.want)
		}
	}
	if textsFor(i18n.EN).noMessages == textsFor(i18n.DE).noMessages {
		t.Fatal("the test needs different texts")
	}
}

// LG-27 Staying in one language changes nothing.
func TestLG27_StayingInOneLanguageChangesNothing(t *testing.T) {
	r := perLangRegistry()
	started, turn := r.Defs("", false), r.Defs(i18n.DE, false)
	if len(started) != len(turn) {
		t.Fatalf("%d tools, %d in a German turn", len(started), len(turn))
	}
	for i := range started {
		if started[i].Name != turn[i].Name || started[i].Description != turn[i].Description ||
			string(started[i].Schema) != string(turn[i].Schema) {
			t.Errorf("%s differs in a German turn", started[i].Name)
		}
	}
}
