package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A report is named after its setup only and replaces the last one; the
// overview links it without a date in the name.
func TestReportNamedAfterSetup(t *testing.T) {
	dir := t.TempDir()
	r := Report{Setup: "qwen-lokal", Models: []string{"main: qwen"}, Mira: "0.6.19", Date: "2026-10-17 12:00", Runs: 3,
		Scenarios: []ScenarioResult{{Name: "licht", Core: true, Passed: true, PassedRuns: 3, Runs: []RunResult{{Passed: true}}}}}
	for _, date := range []string{"2026-10-17 12:00", "2026-10-18 09:00"} {
		r.Date = date
		if err := r.write(dir); err != nil {
			t.Fatal(err)
		}
	}
	files, _ := filepath.Glob(filepath.Join(dir, "results", "*"))
	if len(files) != 2 || filepath.Base(files[0]) != "qwen-lokal.json" || filepath.Base(files[1]) != "qwen-lokal.md" {
		t.Errorf("files: %v", files)
	}
	readme, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	if !strings.Contains(string(readme), "[qwen-lokal.md](results/qwen-lokal.md)") || !strings.Contains(string(readme), "2026-10-18 09:00") ||
		!strings.Contains(string(readme), "main: qwen") || !strings.Contains(string(readme), "[models.md](models.md)") {
		t.Errorf("overview:\n%s", readme)
	}
}

// The overview has a table scenario × setup from each setup's last report:
// passed runs, ✗ when not passed, – when not in the run, core in bold.
func TestOverviewByScenario(t *testing.T) {
	dir := t.TempDir()
	three := []RunResult{{Passed: true}, {Passed: true}, {Passed: false}}
	a := Report{Setup: "alpha", Runs: 3, Scenarios: []ScenarioResult{
		{Name: "licht", Core: true, Passed: false, PassedRuns: 2, Runs: three},
		{Name: "wetter", Passed: true, PassedRuns: 2, Runs: three},
	}}
	b := Report{Setup: "beta", Runs: 3, Scenarios: []ScenarioResult{
		{Name: "licht", Core: true, Passed: true, PassedRuns: 3, Runs: three},
	}}
	for _, r := range []Report{a, b} {
		if err := r.write(dir); err != nil {
			t.Fatal(err)
		}
	}
	readme, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	for _, want := range []string{
		"| Scenario | alpha | beta |",
		"| **licht** | 2/3 ✗ | 3/3 |",
		"| wetter | 2/3 | – |",
	} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("lacks %q:\n%s", want, readme)
		}
	}
}

// A report that does not parse is left out of the overview with a warning
// naming its file; the others are still shown.
func TestOverviewWarnsOfAReportThatDoesNotParse(t *testing.T) {
	dir := t.TempDir()
	good := Report{Setup: "alpha", Runs: 3, Scenarios: []ScenarioResult{{Name: "licht", Passed: true, PassedRuns: 3}}}
	if err := good.write(dir); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(dir, "results", "beta.json")
	if err := os.WriteFile(bad, []byte(`{"setup": "beta", `), 0o644); err != nil {
		t.Fatal(err)
	}
	var warn bytes.Buffer
	if err := writeOverview(dir, &warn, time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(warn.String(), bad) {
		t.Errorf("warning: %q", warn.String())
	}
	readme, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	if !strings.Contains(string(readme), "| alpha |") || strings.Contains(string(readme), "beta") {
		t.Errorf("overview:\n%s", readme)
	}
}

// An interrupted run: the scenario it was in and the later ones are not
// run, neither passed nor failed, shown as such, and a run measured again
// on its own keeps the last report's result for them (docs/spec/evals.md,
// decided 2026-12-06).
func TestAnInterruptedRunMarksTheScenariosItDidNotFinishNotRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	scenarios := []Scenario{{Name: "a"}, {Name: "b", Core: true}, {Name: "c"}}
	got := runAll(ctx, scenarios, 3, func() bool { return false }, func(sc Scenario, i int) RunResult {
		if sc.Name == "b" && i == 1 {
			cancel() // interrupted in b's second run
		}
		return RunResult{Passed: true}
	})
	if len(got) != 3 || got[0].NotRun || !got[0].Passed || !got[1].NotRun || got[1].Passed || !got[2].NotRun {
		t.Fatalf("results: %+v", got)
	}
	r := Report{Setup: "s", Runs: 3, Scenarios: got}
	if p, n, notRun := r.passed(); p != 1 || n != 1 || notRun != 2 {
		t.Errorf("passed %d of %d, not run %d", p, n, notRun)
	}
	md := r.markdown()
	if !strings.Contains(md, "**1 of 1 scenarios passed** · 2 not run (the run was interrupted)") ||
		!strings.Contains(md, "| b | yes | – | not run |") {
		t.Errorf("markdown:\n%s", md)
	}
	if cell := byScenario(map[string]Report{"s": r}); strings.Contains(cell, "| c | 0/") {
		t.Errorf("a scenario not run shows runs:\n%s", cell)
	}
	// Merged into the last report, a scenario not run keeps its old result.
	dir := t.TempDir()
	last := Report{Setup: "s", Runs: 3, Scenarios: []ScenarioResult{{Name: "b", PassedRuns: 3, Passed: true}, {Name: "c", PassedRuns: 2, Passed: true}}}
	if err := last.write(dir); err != nil {
		t.Fatal(err)
	}
	merged, err := r.into(dir)
	if err != nil {
		t.Fatal(err)
	}
	if p, n, notRun := merged.passed(); p != 3 || n != 3 || notRun != 0 {
		t.Errorf("merged: passed %d of %d, not run %d: %+v", p, n, notRun, merged.Scenarios)
	}
}

// The overview page (docs/spec/evals.md, the overview page): the picture
// with the current setups by share passed, the answer times and the topics;
// the verdict by hand and the one from the reports; a run older than 30
// days folded away.
func TestTheOverviewShowsThePictureTheVerdictAndFoldsOlderRuns(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "scenarios"), 0o755)
	for name, topic := range map[string]string{"licht": "Home control", "termin": "Calendar", "post": "Mail and post"} {
		os.WriteFile(filepath.Join(dir, "scenarios", name+".yaml"), []byte("name: "+name+"\ntopic: "+topic+"\nsteps: []\n"), 0o644)
	}
	os.WriteFile(filepath.Join(dir, "conclusion.md"), []byte("Haiku is the best model for Mira today.\n"), 0o644)
	turn := []StepTimes{{Say: "x", Median: 2.0, ModelMs: 1500}, {Say: "Mail: y", Median: 9.0}}
	for _, r := range []Report{
		{Setup: "haiku", Models: []string{"main: claude-haiku-5-5"}, Mira: "0.47.0", Date: "2026-12-06 10:00", Runs: 3, Scenarios: []ScenarioResult{
			{Name: "licht", Core: true, Passed: true, PassedRuns: 3, StepTimes: turn}, {Name: "termin", Passed: true, PassedRuns: 3, StepTimes: turn},
			{Name: "post", Passed: false, PassedRuns: 1, StepTimes: turn}}},
		{Setup: "luna", Models: []string{"main: gpt-6-luna"}, Mira: "0.47.0", Date: "2026-12-06 11:00", Runs: 3, Scenarios: []ScenarioResult{
			{Name: "licht", Core: true, Passed: false, PassedRuns: 2, StepTimes: []StepTimes{{Say: "x", Median: 4.0, ModelMs: 3000}}},
			{Name: "termin", Passed: true, PassedRuns: 3}, {Name: "post", NotRun: true}}},
		{Setup: "strata", Models: []string{"main: qwen-old"}, Mira: "0.6.58", Date: "2026-10-22 09:11", Runs: 1, Scenarios: []ScenarioResult{{Name: "licht", Passed: true, PassedRuns: 1}}},
	} {
		raw, _ := json.Marshal(r)
		os.MkdirAll(filepath.Join(dir, "results"), 0o755)
		os.WriteFile(filepath.Join(dir, "results", r.Setup+".json"), raw, 0o644)
	}
	if err := writeOverview(dir, io.Discard, time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	readme, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	svg, _ := os.ReadFile(filepath.Join(dir, "overview.svg"))
	md, pic := string(readme), string(svg)
	for _, want := range []string{
		"![How well does Mira", "(overview.svg)", "Haiku is the best model for Mira today.",
		"**Best result:** claude-haiku-5-5 with 2 of 3 scenarios (67 %), core scenarios 1 of 1.",
		"**Fastest answers:** claude-haiku-5-5, median 2.0 s.",
		"**gpt-6-luna misses core scenarios:** `licht`.",
		"<details><summary>Older runs (over 30 days, older code): 1 setups</summary>", "| strata |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("README lacks %q:\n%s", want, md)
		}
	}
	// The picture: current setups in order of the share passed, the turn
	// times only, the topics with passed/measured, no older setup.
	if i, j := strings.Index(pic, "claude-haiku-5-5"), strings.Index(pic, "gpt-6-luna"); i < 0 || j < 0 || i > j {
		t.Errorf("order in the picture: haiku at %d, luna at %d", i, j)
	}
	for _, want := range []string{">67 %<", "2/3", "core 1/1", "core 0/1", ">2.0 s<", ">4.0 s<", ">Mail and post<", ">Calendar<", ">0/1<"} {
		if !strings.Contains(pic, want) {
			t.Errorf("picture lacks %q", want)
		}
	}
	if strings.Contains(pic, "qwen-old") || strings.Contains(pic, ">9.0 s<") {
		t.Error("an older setup or a step without model time is in the picture")
	}
}

// A setup whose model names no reasoning_effort is refused, naming the model
// (docs/spec/evals.md, Model setups).
func TestASetupWithoutReasoningEffortIsRefused(t *testing.T) {
	ok := map[string]any{"models": map[string]any{"main": map[string]any{"model": "x", "reasoning_effort": "low"}}}
	if err := checkReasoning(ok); err != nil {
		t.Errorf("refused: %v", err)
	}
	bad := map[string]any{"models": map[string]any{"main": map[string]any{"model": "x", "reasoning_effort": "low"}, "voice": map[string]any{"model": "y"}}}
	if err := checkReasoning(bad); err == nil || !strings.Contains(err.Error(), "voice") {
		t.Errorf("err = %v", err)
	}
}
