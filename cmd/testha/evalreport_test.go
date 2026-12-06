package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if err := writeOverview(dir, &warn); err != nil {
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
	got := runAll(ctx, scenarios, 3, func(sc Scenario, i int) RunResult {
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
