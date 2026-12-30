package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
)

// The rules a scenario saves (docs/spec/evals.md, Rules).

// ruleReload is the safety net for the service's line that it loaded its
// rules anew; it looks at the folder every two seconds.
const ruleReload = 30 * time.Second

// RuleCheck wants a saved rule whose file has each of Contains (an entry may
// give alternatives with "|"); with Not, none such, and without Contains
// none at all.
type RuleCheck struct {
	Contains []string `yaml:"contains"`
	Not      bool     `yaml:"not"`
}

// ruleFiles are the household's rules in dir; none without the folder, which
// the service makes with its first rule.
func ruleFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".star") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out, nil
}

// checkRule is what the rules in dir miss of c ("" when nothing).
func checkRule(dir string, c RuleCheck) string {
	files, err := ruleFiles(dir)
	if err != nil {
		return "the saved rules: " + err.Error()
	}
	var seen []string
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return "the saved rules: " + err.Error()
		}
		if !slices.ContainsFunc(c.Contains, func(want string) bool { return !containsOne(string(raw), want) }) {
			if c.Not {
				return fmt.Sprintf("a rule was saved: %s", filepath.Base(f))
			}
			return ""
		}
		seen = append(seen, fmt.Sprintf("%s %q", filepath.Base(f), cutPlan(string(raw))))
	}
	if c.Not {
		return ""
	}
	return fmt.Sprintf("no saved rule with %q (saved: %s)", c.Contains, strings.Join(seen, ", "))
}

// removeRules deletes the rules a run saved and waits until the service has
// loaded its rules anew, so that none holds in the next run.
func (r *evalRun) removeRules(ctx context.Context, clk clock.Clock) error {
	files, err := ruleFiles(r.hooksDir)
	if err != nil || len(files) == 0 {
		return err
	}
	from, err := logSize(r.agentLog)
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := os.Remove(f); err != nil {
			return err
		}
	}
	return waitLog(ctx, clk, r.agentLog, from, ruleReload, func(line string) (bool, error) {
		return fields(line)["msg"] == "hooks folder changed, loading anew", nil
	})
}
