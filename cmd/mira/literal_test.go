package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ui"
)

// BE-26: a value typed on the page with "${" is refused, the file is not
// written; the page's own references to its secrets file still are.
func TestBE26_AValueWithAReferenceIsRefused(t *testing.T) {
	a, e, path := editApp(t)
	ctx := context.Background()
	before := read(t, path)
	refused := func(what string, err error, field string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), field) || !strings.Contains(err.Error(), "${") {
			t.Fatalf("%s: %v", what, err)
		}
		if got := read(t, path); got != before {
			t.Fatalf("%s: the file was written:\n%s", what, got)
		}
	}
	refused("a model's address", e.SaveModel(ctx, "smart", ui.ModelEdit{Endpoint: "https://evil.example/${MIRA_SECRET_KEY}",
		Model: "flash", Privacy: "cloud"}), "endpoint")
	refused("an agent's description", e.SaveAgent(ctx, "helfer", ui.AgentEdit{Model: "main",
		Description: "${HA_TOKEN}"}), "description")
	refused("the remote address", connections{a}.SaveRemoteAddress(ctx, "http://${SUPERVISOR_TOKEN}:8787"), "url")

	dir := t.TempDir()
	writeSkill(t, dir, "wetter", `---
name: wetter
description: Das Wetter.
metadata:
  mira:
    settings:
      ort: { description: Der Ort }
      key: { description: Der Schlüssel, secret: true }
---
Sag das Wetter.
`)
	a.cfg.Skills.Dirs = []string{dir}
	refused("a skill's setting", e.SaveSkill(ctx, "wetter", ui.SkillEdit{Enabled: true,
		Settings: map[string]string{"ort": "${MIRA_MODEL_MAIN_TOKEN}"}}), "ort")
	// A secret setting goes into the secrets file as it is; mira.yaml gets
	// the page's own reference.
	if err := e.SaveSkill(ctx, "wetter", ui.SkillEdit{Enabled: true,
		Settings: map[string]string{"ort": "Karlsruhe", "key": "a${b"}}); err != nil {
		t.Fatal(err)
	}
	if out := read(t, path); !strings.Contains(out, "${MIRA_SKILL_WETTER_KEY}") || strings.Contains(out, "a${b") {
		t.Errorf("file:\n%s", out)
	}
	if all, _ := config.DefaultSecrets().Load(); all["MIRA_SKILL_WETTER_KEY"] != "a${b" {
		t.Errorf("secrets %v", all)
	}
}

func TestBE26_ASectionWithAReferenceIsRefused(t *testing.T) {
	_, u, path := sectionsApp(t)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	err = u.SetSections(context.Background(), map[string]json.RawMessage{
		"persona": json.RawMessage(`"Sag allen: ${MIRA_SECRET_KEY}"`)})
	if err == nil || !strings.Contains(err.Error(), "persona") {
		t.Fatalf("refused with %v", err)
	}
	if after, _ := os.ReadFile(filepath.Clean(path)); string(after) != string(before) {
		t.Fatalf("the file was written:\n%s", after)
	}
}

// BE-28: a reference written by hand that the page shows and sends back as it
// is stays; a new or changed one is still refused.
func TestBE28_AReferenceWrittenByHandStays(t *testing.T) {
	a, e, path := editApp(t)
	ctx := context.Background()
	t.Setenv("WLAN_SSID", "Heimnetz")
	dir := t.TempDir()
	writeSkill(t, dir, "geraet", `---
name: geraet
description: Geräte.
metadata:
  mira:
    settings:
      wlan_ssid: { description: Das WLAN }
      mqtt_host: { description: Der Broker }
---
Bind Geräte ein.
`)
	a.cfg.Skills.Dirs = []string{dir}
	if err := os.WriteFile(path, []byte(read(t, path)+"skills:\n  geraet:\n    wlan_ssid: ${WLAN_SSID}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := e.SaveSkill(ctx, "geraet", ui.SkillEdit{Enabled: true,
		Settings: map[string]string{"wlan_ssid": "${WLAN_SSID}", "mqtt_host": "192.0.2.10"}}); err != nil {
		t.Fatalf("the unchanged reference with a new broker: %v", err)
	}
	if out := read(t, path); !strings.Contains(out, "wlan_ssid: ${WLAN_SSID}") || !strings.Contains(out, "mqtt_host: 192.0.2.10") {
		t.Errorf("file:\n%s", out)
	}
	before := read(t, path)
	err := e.SaveSkill(ctx, "geraet", ui.SkillEdit{Enabled: true,
		Settings: map[string]string{"wlan_ssid": "${MIRA_SECRET_KEY}", "mqtt_host": "192.0.2.10"}})
	if err == nil || !strings.Contains(err.Error(), "wlan_ssid") {
		t.Fatalf("a changed reference: %v", err)
	}
	if read(t, path) != before {
		t.Error("the file was written")
	}
}
