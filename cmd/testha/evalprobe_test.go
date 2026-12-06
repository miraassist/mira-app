package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/testsupport/fakellm"
)

// The provider check before a run (docs/spec/evals.md, Run): a model that
// answers lets the run start; a fatal answer (no credit) ends it at once,
// with the provider's answer and the model; the token comes from the
// environment.
func TestTheProviderCheckEndsARunWhoseModelDoesNotAnswer(t *testing.T) {
	var auth string
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]}`))
	}))
	defer ok.Close()
	setup := map[string]any{"models": map[string]any{"main": map[string]any{
		"endpoint": ok.URL + "/v1", "model": "m", "token": "${KEY}", "reasoning_effort": "low"}}}
	if err := probeModels(context.Background(), setup, env{"KEY": "geheim"}); err != nil {
		t.Fatalf("a model that answers: %v", err)
	}
	if auth != "Bearer geheim" {
		t.Errorf("token sent: %q", auth)
	}
	broke := fakellm.New(fakellm.Step{Status: 400, Body: `{"error":{"message":"Your credit balance is too low"}}`})
	defer broke.Close()
	setup["models"].(map[string]any)["main"].(map[string]any)["endpoint"] = broke.BaseURL()
	err := probeModels(context.Background(), setup, env{"KEY": "geheim"})
	if err == nil || !strings.Contains(err.Error(), "credit balance is too low") || !strings.Contains(err.Error(), "the model main (m at") {
		t.Errorf("err = %v", err)
	}
	if n := len(broke.Requests()); n > 1 {
		t.Errorf("a fatal answer was asked %d times", n)
	}
}

// A run stopped because a model no longer answers: the scenario it was in
// and the later ones are not run; the stop comes between two runs.
func TestARunStoppedByTheProviderMarksTheRestNotRun(t *testing.T) {
	var halt stopReason
	scenarios := []Scenario{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	got := runAll(context.Background(), scenarios, 3, halt.stopped, func(sc Scenario, i int) RunResult {
		if sc.Name == "b" && i == 0 {
			halt.set("the model main does not answer: credit")
		}
		return RunResult{Passed: true}
	})
	if got[0].NotRun || !got[0].Passed || len(got[0].Runs) != 3 || !got[1].NotRun || !got[2].NotRun {
		t.Errorf("results: %+v", got)
	}
	r := Report{Setup: "s", Runs: 3, Scenarios: got, Stopped: halt.reason}
	if !strings.Contains(r.markdown(), "**Stopped early:** the model main does not answer: credit") {
		t.Errorf("markdown:\n%s", r.markdown())
	}
}

// The eval service's 5xx is told from other errors by its status.
func TestAServiceErrorIsToldByItsStatus(t *testing.T) {
	if !serviceFailed(&httpError{Status: 502}) || serviceFailed(&httpError{Status: 404}) || serviceFailed(errors.New("HTTP 502")) {
		t.Error("serviceFailed")
	}
}
