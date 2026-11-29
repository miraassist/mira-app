package notifier

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// docs/spec/characters.md, step 5: what is said unasked is worded by the
// character of the satellite it is spoken at.

// CR-15 What is said unasked is worded by the satellite's character
func TestCR15_WhatIsSaidUnaskedIsWordedByTheSatellitesCharacter(t *testing.T) {
	e := newEnv(t, nil)
	e.clk.Set(at("12:00"))
	e.n.character = func(sat string) (string, string) {
		if sat == "assist_satellite.bad" {
			return "Billy", "Du bist ein singender Fisch und reimst gern."
		}
		return "", ""
	}
	var asked []string
	e.n.composer = func(ctx context.Context, instruction string, schema json.RawMessage) (string, error) {
		asked = append(asked, instruction)
		return echoComposer(ctx, instruction, schema)
	}
	// A reminder spoken in the bathroom, where Billy stands
	e.message("m1", 2, nil)
	if out := e.presence("bad"); len(out.Announced) != 1 || len(asked) != 1 {
		t.Fatalf("announced %v, asked %d", out.Announced, len(asked))
	}
	if !strings.Contains(asked[0], "An diesem Satelliten spricht Billy. Formuliere die Ansage so, wie Billy spricht") ||
		!strings.Contains(asked[0], "Du bist ein singender Fisch und reimst gern.") {
		t.Errorf("Billy's announcement:\n%s", asked[0])
	}
	// In the kitchen Mira stands: her own words.
	e.message("m2", 2, nil)
	if out := e.presence("kueche"); len(out.Announced) != 1 || len(asked) != 2 {
		t.Fatalf("announced %v, asked %d", out.Announced, len(asked))
	}
	if strings.Contains(asked[1], "An diesem Satelliten spricht") {
		t.Errorf("Mira's announcement:\n%s", asked[1])
	}
	// An urgent one everywhere is Mira's in every room (decision 9).
	asked = nil
	e.message("leak", 3, nil)
	e.tick()
	if len(asked) == 0 {
		t.Fatal("the urgent message was not worded")
	}
	for _, a := range asked {
		if strings.Contains(a, "An diesem Satelliten spricht") {
			t.Errorf("an urgent announcement worded as a character:\n%s", a)
		}
	}
}
