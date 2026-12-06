package main

import (
	"testing"
	"time"
)

// The eval service gathers found devices for 2 s, a real service keeps the
// noticing's own 60 s (docs/spec/evals.md, messages and their kinds,
// decision 7).
func TestFoundGatherShortOnlyInEvalMode(t *testing.T) {
	if got := foundGather(true); got != 2*time.Second {
		t.Errorf("eval mode: gather %v, want 2s", got)
	}
	if got := foundGather(false); got != 0 {
		t.Errorf("real service: gather %v, want 0 (the noticing's 60 s)", got)
	}
}
