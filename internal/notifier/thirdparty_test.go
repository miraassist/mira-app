package notifier

import (
	"context"
	"testing"

	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
)

// FT-22 A message with an agent's result from the web marks the turn that
// reads it: read out on request, or added to an answer
func TestFT22_AMarkedMessageMarksTheTurnItIsReadIn(t *testing.T) {
	for name, read := range map[string]func(*env, context.Context) error{
		"read out": func(e *env, ctx context.Context) error {
			_, err := e.n.ReadOut(ctx, "kueche", "", "")
			return err
		},
		"added to an answer": func(e *env, ctx context.Context) error {
			e.n.Afterword(ctx, "kueche", "", "")
			return nil
		},
	} {
		for _, foreign := range []bool{true, false} {
			e := indicateEnv(t)
			e.message("n1", 1, func(n *store.Message) { n.Foreign = foreign })
			ts := &tools.TurnState{}
			if err := read(e, tools.WithTurn(context.Background(), ts)); err != nil {
				t.Fatal(err)
			}
			if ts.Foreign() != foreign || e.state("n1") != store.MessageDelivered {
				t.Errorf("%s, marked %v: the turn is marked %v, state %s", name, foreign, ts.Foreign(), e.state("n1"))
			}
		}
	}
}

// What Mira sends into a chat takes its mark into the chat's history.
func TestADeliveryRecordedInAChatKeepsItsMark(t *testing.T) {
	e := newEnv(t, nil)
	f := withChat(t, e, true)
	e.message("posts", 1, func(n *store.Message) {
		private("ben")(n)
		n.Foreign = true
	})
	e.clk.Set(at("08:00"))
	e.tick()
	if len(f.got) != 1 || !f.got[0].foreign {
		t.Fatalf("records: %+v", f.got)
	}
}
