package ws_test

import (
	"context"
	"errors"
	"testing"

	haws "github.com/miraassist/mira-app/internal/ha/ws"
)

// A call or a subscription that ends while the client waits for its
// connection names both: not connected, and why the wait ended. A task that
// ends with the service then counts as cancelled, not as failed
// (cmd/mira's goRun logs an error only for the latter).
func TestNotConnectedKeepsWhyTheWaitEnded(t *testing.T) {
	c, err := haws.New(haws.Options{URL: "http://ha.invalid:8123", Token: "t", Logger: quietLogger()})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = c.Call(ctx, map[string]any{"type": "get_states"})
	if !errors.Is(err, haws.ErrNotConnected) || !errors.Is(err, context.Canceled) {
		t.Errorf("call: %v", err)
	}
	_, err = c.Subscribe(ctx, "state_changed", func(haws.Event) {})
	if !errors.Is(err, haws.ErrNotConnected) || !errors.Is(err, context.Canceled) {
		t.Errorf("subscribe: %v", err)
	}
}
