package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/channels/haconv"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
	"github.com/miraassist/mira-app/internal/ui"
)

// Starting a scheduled job from Home Assistant (docs/spec/run-job.md, step 1).

// startJob is POST /v1/jobs/{skill}/{job}/run as the integration calls it.
func startJob(t *testing.T, a *app, skill, job string) *httptest.ResponseRecorder {
	t.Helper()
	srv := haconv.New(haconv.Options{RunJob: a.jobStarter()})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/jobs/"+skill+"/"+job+"/run", nil))
	return rec
}

// RJ-01 An automation starts a job
func TestRJ01_AnAutomationStartsAJob(t *testing.T) {
	// Given the skill plan with the job morgen, on at its time
	a, s, _ := scheduleApp(t)
	log, lines := logcap.Logger()
	a.runner.Logger = log
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- a.runner.Run(ctx) }()
	defer func() { cancel(); <-done }()
	// When the route is called
	rec := startJob(t, a, "plan", "morgen")
	// Then it answers 202 with started true at once
	var out haconv.JobStarted
	if rec.Code != http.StatusAccepted || json.Unmarshal(rec.Body.Bytes(), &out) != nil || !out.Started {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	// And the job runs as at its time, and its result is its message
	<-lines.AwaitN(1, "scheduled task done", "skill=plan")
	if it := item(t, s, "plan", "morgen"); len(it.Last) != 1 || it.Last[0].Status != store.RunDone {
		t.Errorf("last run %+v", it.Last)
	}
	msgs, err := a.store.ListMessages(context.Background(), store.MessageFilter{States: []string{store.MessagePending}, IncludeExpired: true})
	if err != nil || len(msgs) != 1 || !strings.Contains(msgs[0].Spoken, "Guten Morgen.") {
		t.Errorf("messages %+v (%v)", msgs, err)
	}
}

// RJ-02 A job that is off runs when started
func TestRJ02_AJobThatIsOffRunsWhenStarted(t *testing.T) {
	// Given the job morgen is off
	a, s, _ := scheduleApp(t)
	if err := s.Change(context.Background(), "plan", "morgen", ui.ScheduleEdit{Enabled: on(false)}); err != nil {
		t.Fatal(err)
	}
	// When it is started from Home Assistant
	if rec := startJob(t, a, "plan", "morgen"); rec.Code != http.StatusAccepted {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	// Then it waits to run, and it still does not run at its time
	if st := a.runner.State("plan", "morgen"); st != skills.StateWaiting {
		t.Errorf("state %q", st)
	}
	if it := item(t, s, "plan", "morgen"); it.Enabled || it.Next != "" {
		t.Errorf("still off: %+v", it)
	}
}

// RJ-03 Unknown, broken or running
func TestRJ03_UnknownBrokenOrRunning(t *testing.T) {
	a, _, _ := scheduleApp(t) // the scheduler does not run: a started job waits
	// An unknown skill or job is 404 naming both
	for _, c := range [][2]string{{"keiner", "morgen"}, {"plan", "nachts"}} {
		rec := startJob(t, a, c[0], c[1])
		if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), c[0]) || !strings.Contains(rec.Body.String(), c[1]) {
			t.Errorf("%v: %d %s", c, rec.Code, rec.Body)
		}
	}
	// A job with an issue is 400 with the issue's text: here its skill is off
	if rec := startJob(t, a, "aus", "frueh"); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "the skill aus is off") {
		t.Errorf("skill off: %d %s", rec.Code, rec.Body)
	}
	// And a job with an issue of its own: a parameter missing
	issue := skills.NewProblem("plan", "the parameter ort is missing")
	a.skills.Skills[0].Schedules[1].Issue = &issue // abend
	if rec := startJob(t, a, "plan", "abend"); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "the parameter ort is missing") {
		t.Errorf("issue: %d %s", rec.Code, rec.Body)
	}
	// A job that waits already is 409 and is not queued twice
	if rec := startJob(t, a, "plan", "morgen"); rec.Code != http.StatusAccepted {
		t.Fatalf("first: %d %s", rec.Code, rec.Body)
	}
	if rec := startJob(t, a, "plan", "morgen"); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "runs already") {
		t.Errorf("second: %d %s", rec.Code, rec.Body)
	}
}
