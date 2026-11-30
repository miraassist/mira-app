package rules_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Each of Mira's own rules (rules/rules.go) finds what it is for in the
// example package, which breaks each once (docs/spec/linting.md, decision 7).
func TestEachRuleFindsItsCase(t *testing.T) {
	bin, err := exec.LookPath("golangci-lint")
	if err != nil {
		t.Skip("golangci-lint is not installed; scripts/check.sh and the CI have it")
	}
	cmd := exec.Command(bin, "run", "--build-tags", "rulesexample", "--enable-only", "gocritic", "./example/")
	out, _ := cmd.CombinedOutput() // its findings make it fail; they are what is read
	for _, want := range []string{
		"a test waits in real time",
		"a JSON that does not parse is returned bare",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("no finding %q:\n%s", want, out)
		}
	}
}
