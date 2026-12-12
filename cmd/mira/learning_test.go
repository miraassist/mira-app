package main

import (
	"context"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
)

// KN-25 (the page's part) The switch writes memory.getting_to_know into
// mira.yaml, keeps the rest, and holds after a restart.
func TestKN25_TheSwitchWritesMiraYaml(t *testing.T) {
	_, e, path := editApp(t)
	ctx := context.Background()
	if e.State(ctx).GettingToKnow {
		t.Fatal("on before it was switched on")
	}
	if err := e.SaveGettingToKnow(ctx, true); err != nil {
		t.Fatal(err)
	}
	out := read(t, path)
	if !strings.Contains(out, "getting_to_know: true") || !strings.Contains(out, "# test house") {
		t.Errorf("file:\n%s", out)
	}
	st := e.State(ctx)
	if !st.GettingToKnow || !st.RestartNeeded {
		t.Errorf("state %+v", st)
	}
	cfg, err := config.Load(path)
	if err != nil || !cfg.Memory.GettingToKnow {
		t.Errorf("loaded %v %v", cfg.Memory, err)
	}
	if err := e.SaveGettingToKnow(ctx, false); err != nil || e.State(ctx).GettingToKnow {
		t.Errorf("switching off: %v", err)
	}
}
