package tasks

import (
	"strings"
	"testing"
)

// CR-22 (the tasks' judge) The code names no one (docs/spec/characters.md,
// decision 13).
func TestCR22_TheTasksJudgeNamesNoOne(t *testing.T) {
	for l, texts := range catalog {
		if s := texts.judgeSystem; strings.Contains(s, "Mira") || s == "" {
			t.Errorf("%s: %q", l, s)
		}
	}
}
