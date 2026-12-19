package main

import (
	"context"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ui"
)

// MU-93 The token is set on Mira's page
func TestMU93_TheTokenIsSetOnMirasPage(t *testing.T) {
	_, e, path := editApp(t)
	ctx := context.Background()
	if e.State(ctx).MusicAssistant.TokenSet {
		t.Fatal("set before it was saved")
	}
	if err := e.SaveMusicAssistant(ctx, ui.MusicAssistantEdit{}); err == nil {
		t.Error("an empty token was saved")
	}
	if err := e.SaveMusicAssistant(ctx, ui.MusicAssistantEdit{Token: " ma-secret "}); err != nil {
		t.Fatal(err)
	}
	out := read(t, path)
	ref := "${" + config.MusicAssistantTokenName + "}"
	if !strings.Contains(out, "music_assistant:") || !strings.Contains(out, ref) || strings.Contains(out, "ma-secret") ||
		!strings.Contains(out, "# test house") {
		t.Errorf("file:\n%s", out)
	}
	secrets, err := e.file.Secrets.Load()
	if err != nil || secrets[config.MusicAssistantTokenName] != "ma-secret" {
		t.Errorf("secrets %v %v", len(secrets), err)
	}
	st := e.State(ctx)
	if !st.MusicAssistant.TokenSet || st.MusicAssistant.Token != "" || !st.RestartNeeded {
		t.Errorf("state %+v", st.MusicAssistant)
	}
	raw := []byte(read(t, path))
	cfg, err := config.Parse(raw, e.file.Secrets.Lookup(config.OSLookup))
	if err != nil || cfg.MusicAssistant.Token != "ma-secret" {
		t.Errorf("loaded %q %v", cfg.MusicAssistant.Token, err)
	}
	// Removed: neither in the file nor in the secrets.
	if err := e.SaveMusicAssistant(ctx, ui.MusicAssistantEdit{Remove: true}); err != nil {
		t.Fatal(err)
	}
	secrets, _ = e.file.Secrets.Load()
	if out := read(t, path); strings.Contains(out, "music_assistant") || secrets[config.MusicAssistantTokenName] != "" || e.State(ctx).MusicAssistant.TokenSet {
		t.Errorf("after removing:\n%s", out)
	}
}
