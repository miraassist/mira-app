package main

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
)

// StepJob runs a skill's scheduled job now (docs/spec/evals.md, Scheduled
// jobs) and waits for its end.
type StepJob struct {
	Skill string `yaml:"skill"`
	Name  string `yaml:"name"`
	// Message is whether the run leaves a message (the job's importance
	// above 0); nil checks nothing.
	Message *bool `yaml:"message"`
}

// jobWait is the safety net of a job's run: a background agent run with its
// tool calls, a web page among them.
const jobWait = 3 * time.Minute

// The scheduler's line at the end of a skill's job: done with whether it
// left a message, or failed with its error (internal/skills, Runner.run).
var (
	jobEnded   = regexp.MustCompile(`msg="scheduled task (done|failed)"`)
	jobSkill   = regexp.MustCompile(` skill=(\S+)`)
	jobMessage = regexp.MustCompile(` message=(true|false)`)
	jobError   = regexp.MustCompile(` error=(.*)$`)
)

// jobEnd reads a log line: whether it ends the job of skill, whether that
// left a message, and the error of a failed run.
func jobEnd(line, skill string) (ended, message bool, err error) {
	m := jobEnded.FindStringSubmatch(line)
	s := jobSkill.FindStringSubmatch(line)
	if m == nil || s == nil || s[1] != skill {
		return false, false, nil
	}
	if m[1] == "failed" {
		e := ""
		if f := jobError.FindStringSubmatch(strings.TrimSpace(line)); f != nil {
			e = f[1]
		}
		return true, false, fmt.Errorf("the job of %s failed: %s", skill, e)
	}
	mm := jobMessage.FindStringSubmatch(line)
	return true, mm != nil && mm[1] == "true", nil
}

// runJob asks the eval service to run the job now and waits for the
// scheduler's line that it ended; it fails on a failed run and, with
// Message set, on a run that left a message or none against it.
func (r *evalRun) runJob(ctx context.Context, j StepJob) error {
	from, err := logSize(r.agentLog)
	if err != nil {
		return err
	}
	path := "/v1/ui/schedules/" + url.PathEscape(j.Skill) + "/" + url.PathEscape(j.Name) + "/run"
	if err := r.agent(ctx, "POST", path, map[string]any{}, nil); err != nil {
		return fmt.Errorf("run the job %s of %s: %w", j.Name, j.Skill, err)
	}
	var message bool
	r.jobLines = nil
	err = waitLog(ctx, clock.Real(), r.agentLog, from, jobWait, func(line string) (bool, error) {
		r.jobLines = append(r.jobLines, line)
		ended, m, err := jobEnd(line, j.Skill)
		message = m
		return ended, err
	})
	if err != nil {
		return err
	}
	if j.Message != nil && *j.Message != message {
		return fmt.Errorf("the job %s of %s left a message: %v, want %v", j.Name, j.Skill, message, *j.Message)
	}
	return nil
}

// routineKept is the service's line for a routine routine_found kept
// (cmd/mira/routines.go).
var routineKept = regexp.MustCompile(`msg="routines: a routine kept" key="?([^"]*?)"? person=`)

// checkRoutineKept looks through a job's log lines for the routines it
// kept: one whose key contains c.Contains, or with Not none such (none at
// all without Contains).
func checkRoutineKept(lines []string, c RoutineCheck) string {
	var kept []string
	for _, l := range lines {
		if m := routineKept.FindStringSubmatch(l); m != nil {
			kept = append(kept, m[1])
		}
	}
	if c.Not {
		for _, k := range kept {
			if strings.Contains(k, c.Contains) {
				return fmt.Sprintf("a routine like %q kept, want none: %s", c.Contains, strings.Join(kept, "; "))
			}
		}
		return ""
	}
	for _, k := range kept {
		if strings.Contains(k, c.Contains) {
			return ""
		}
	}
	return fmt.Sprintf("no routine like %q kept (kept: %s)", c.Contains, strings.Join(kept, "; "))
}
