package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
)

// The tools name the others for the model, so it says only that something
// waits for them (docs/spec/whats-new-speaker.md, What the model is told).
func TestWN02_TheToolsNameTheOthers(t *testing.T) {
	read := func(r Reading) string {
		t.Helper()
		out, err := MessagesRead(i18n.DE, func(context.Context, Invocation) (Reading, error) { return r, nil }).Run(context.Background(), Invocation{})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := read(Reading{Text: "Dein Paket ist da.", Others: []string{"Anna"}}); !strings.Contains(got, "Dein Paket ist da.") ||
		!strings.Contains(got, "Für Anna wartet auch etwas; sag nur das, nicht was es ist.") {
		t.Errorf("read: %q", got)
	}
	if got := read(Reading{Others: []string{"Anna", "Ben"}}); !strings.Contains(got, "Für den Sprecher und das Haus gibt es nichts Neues.") ||
		!strings.Contains(got, "Für Anna, Ben wartet auch etwas") {
		t.Errorf("only others: %q", got)
	}
	list := MessagesList(i18n.DE, func(context.Context, Invocation) (Listing, error) {
		return Listing{Messages: []store.Message{{ID: "m1", Importance: 1, State: store.MessagePending, Spoken: "Dein Paket ist da."}}, Others: []string{"Anna"}}, nil
	})
	if got, err := list.Run(context.Background(), Invocation{}); err != nil || !strings.Contains(got, "m1") ||
		!strings.Contains(got, "Für Anna wartet auch etwas") {
		t.Errorf("list: %q, %v", got, err)
	}
}
