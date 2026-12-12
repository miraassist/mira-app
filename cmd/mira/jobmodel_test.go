package main

import (
	"context"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ui"
)

// SJ-25 (the page's side): a job's model must be one of the configured
// models; one that is saves as the job's key "model".
func TestSJ25_AModelThatIsNotConfiguredIsRefused(t *testing.T) {
	a, path, _ := jobsApp(t, "skills:\n  liste: {}\n")
	if a.cfg.Models == nil {
		a.cfg.Models = map[string]config.LLM{}
	}
	a.cfg.Models["smart"] = config.LLM{Model: "flash"}
	j := jobs{a}
	edit := func(model string) ui.JobEdit {
		return ui.JobEdit{Template: "liste", Time: "03:45", Days: []int{0, 1, 2, 3, 4, 5, 6}, Enabled: true,
			Params: map[string]string{"themen": "A"}, Model: model}
	}
	before := read(t, path)
	if err := j.SaveJob(context.Background(), "liste", "nachts", edit("gross")); err == nil || !strings.Contains(err.Error(), "„gross“") {
		t.Fatalf("an unknown model: %v", err)
	}
	if read(t, path) != before {
		t.Fatal("the file was written for an unknown model")
	}
	if err := j.SaveJob(context.Background(), "liste", "nachts", edit("smart")); err != nil {
		t.Fatal(err)
	}
	if out := read(t, path); !strings.Contains(out, "model: smart") {
		t.Errorf("mira.yaml:\n%s", out)
	}
}
