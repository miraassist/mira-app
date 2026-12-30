package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
)

func saveRule(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "no_garage_at_night.star")
	if err := os.WriteFile(path, []byte("DESCRIPTION = \"Das Garagentor bleibt nach 23 Uhr zu.\"\nACTIVE = True\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// RV-01 rule_saved reads the rules the eval service saved
func TestRV01_RuleSavedReadsTheRulesTheEvalServiceSaved(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "hooks")
	r := &evalRun{hooksDir: dir}
	check := func(c RuleCheck) string { return r.checkResult(context.Background(), ResultCheck{RuleSaved: &c}) }
	// And without the folder no rule is saved
	if f := check(RuleCheck{Not: true}); f != "" {
		t.Errorf("no folder: %s", f)
	}
	if f := check(RuleCheck{Contains: []string{"23"}}); f == "" {
		t.Error("a rule without a folder")
	}
	// Given the eval service's folder hooks with one rule
	saveRule(t, dir)
	// When a step checks rule_saved
	// Then texts of the rule pass
	if f := check(RuleCheck{Contains: []string{"garage|tor", "active = true"}}); f != "" {
		t.Error(f)
	}
	// other texts fail
	if f := check(RuleCheck{Contains: []string{"garage", "22 Uhr"}}); !strings.Contains(f, "22 Uhr") || !strings.Contains(f, "no_garage_at_night.star") {
		t.Errorf("other texts: %q", f)
	}
	// and not: true fails while the rule is there
	if f := check(RuleCheck{Not: true}); !strings.Contains(f, "no_garage_at_night.star") {
		t.Errorf("not: %q", f)
	}
}

// RV-02 A run's rules are gone before the next run
func TestRV02_ARunsRulesAreGoneBeforeTheNextRun(t *testing.T) {
	tmp := t.TempDir()
	r := &evalRun{hooksDir: filepath.Join(tmp, "hooks"), agentLog: filepath.Join(tmp, "agent.log")}
	clk := clock.NewFake(time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC))
	// And without a rule it waits for nothing
	if err := r.removeRules(context.Background(), clk); err != nil {
		t.Fatal(err)
	}
	// Given a run that saved a rule
	path := saveRule(t, r.hooksDir)
	line := `time=1 level=INFO msg="hooks folder changed, loading anew" dir=hooks` + "\n"
	writeLog(t, r.agentLog, line) // of an earlier change
	// When the runner cleans up
	done := make(chan error, 1)
	go func() { done <- r.removeRules(context.Background(), clk) }()
	<-clk.AwaitWaiters(1)
	// Then the rule's file is deleted
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the rule is still there: %v", err)
	}
	select {
	case err := <-done:
		t.Fatalf("it went on before the service loaded its rules anew: %v", err)
	default:
	}
	// and the runner goes on once the service has loaded its rules anew
	writeLog(t, r.agentLog, line)
	clk.Advance(200 * time.Millisecond)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
