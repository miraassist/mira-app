package main

import (
	"context"
	"testing"

	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/ui"
)

const labelSkill = `---
name: geraet
description: Geräte.
metadata:
  mira:
    settings:
      mqtt_host: { label: MQTT-Broker, description: Der Broker }
      ohne: { description: Ohne Label }
    jobs:
      liste:
        description: Eine Liste
        parameters:
          themen: { label: Themen, description: Die Themen }
        task: Liste {{themen}}.
---
Bind Geräte ein.
`

// LB-01: the card, the form and the job templates carry a setting's label.
func TestLB01_ThePageGetsASettingsLabel(t *testing.T) {
	a, e, _ := editApp(t)
	dir := t.TempDir()
	writeSkill(t, dir, "geraet", labelSkill)
	a.cfg.Skills.Dirs = []string{dir}
	loaded, problems := skills.Load([]string{dir}, map[string]map[string]any{"geraet": {}})
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	a.skills = &skills.Set{Skills: loaded}
	a.runner = &skills.Runner{Set: a.skills, Store: a.store, Logger: a.log}

	card := a.skillInfo(loaded[0], "")
	labels := map[string]string{}
	for _, s := range card.Settings {
		labels[s.Name] = s.Label
	}
	if labels["mqtt_host"] != "MQTT-Broker" || len(labels) != 2 {
		t.Errorf("card settings %+v", card.Settings)
	}
	if len(card.Templates) != 1 || len(card.Templates[0].Parameters) != 1 || card.Templates[0].Parameters[0].Label != "Themen" {
		t.Errorf("templates %+v", card.Templates)
	}

	form := e.State(context.Background()).Skills["geraet"]
	defs := map[string]ui.SettingDef{}
	for _, d := range form.SettingDefs {
		defs[d.Name] = d
	}
	if defs["mqtt_host"].Label != "MQTT-Broker" {
		t.Errorf("form %+v", form.SettingDefs)
	}
}

// LB-03: a setting without a label loads without a problem, and the page
// gets its key alone.
func TestLB03_ASettingWithoutALabelLoadsAsBefore(t *testing.T) {
	a, e, _ := editApp(t)
	dir := t.TempDir()
	writeSkill(t, dir, "geraet", labelSkill)
	a.cfg.Skills.Dirs = []string{dir}
	loaded, problems := skills.Load([]string{dir}, map[string]map[string]any{"geraet": {}})
	if len(problems) > 0 || len(loaded) != 1 {
		t.Fatalf("loaded %d, problems %v", len(loaded), problems)
	}
	for _, s := range a.skillInfo(loaded[0], "").Settings {
		if s.Name == "ohne" && s.Label != "" {
			t.Errorf("card %+v", s)
		}
	}
	for _, d := range e.State(context.Background()).Skills["geraet"].SettingDefs {
		if d.Name == "ohne" && d.Label != "" {
			t.Errorf("form %+v", d)
		}
	}
}

// LB-02: every setting and job value of the skills that come with Mira has a
// label.
func TestLB02_EveryBundledSkillNamesItsSettings(t *testing.T) {
	bundled := skills.Available([]string{"../../skills"}, nil)
	if len(bundled) < 40 {
		t.Fatalf("only %d bundled skills found", len(bundled))
	}
	for _, info := range bundled {
		f, err := skills.ReadFile(skills.Find([]string{"../../skills"}, info.Name))
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.SettingDecls() {
			if d.Label == "" {
				t.Errorf("%s: the setting %s has no label", info.Name, d.Name)
			}
		}
		tpls, err := f.Templates()
		if err != nil {
			t.Fatalf("%s: %v", info.Name, err)
		}
		for _, tpl := range tpls {
			for name, p := range tpl.Parameters {
				if p.Label == "" {
					t.Errorf("%s: the job value %s of %s has no label", info.Name, name, tpl.Key)
				}
			}
		}
	}
}
