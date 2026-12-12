package main

import (
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
)

// RO-13 (the repair): a recorder that keeps less than 3 weeks makes a repair
// with its days and the next step; a long enough one takes it away.
func TestRO13_TheRepairOfARecorderThatKeepsTooLittle(t *testing.T) {
	var p routineProblem
	p.set(true, 10*24*time.Hour+3*time.Hour, i18n.DE)
	got, ok := p.problem()
	if !ok || got.Source != "routines" || !strings.Contains(got.Text, "nur 10 Tage") || !strings.Contains(got.Text, "purge_keep_days") {
		t.Fatalf("problem %+v %v", got, ok)
	}
	p.set(false, 30*24*time.Hour, i18n.DE)
	if _, ok := p.problem(); ok {
		t.Error("the repair stays with a recorder that keeps enough")
	}
}
