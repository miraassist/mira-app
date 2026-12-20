package main

import (
	"context"
	"encoding/json"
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

// systemJob is the scheduler's name of one of Mira's own jobs in its line
// (job=mira/<name>).
var systemJob = regexp.MustCompile(` job=mira/(\S+)`)

// jobEnd reads a log line: whether it ends the job of skill, whether that
// left a message, and the error of a failed run. One of Mira's own jobs
// (skill "mira") leaves no message.
func jobEnd(line, skill string) (ended, message bool, err error) {
	m := jobEnded.FindStringSubmatch(line)
	if skill == "mira" && m != nil && systemJob.MatchString(line) {
		if m[1] == "failed" {
			e := ""
			if f := jobError.FindStringSubmatch(strings.TrimSpace(line)); f != nil {
				e = f[1]
			}
			return true, false, fmt.Errorf("Mira's job failed: %s", e)
		}
		return true, false, nil
	}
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

// routineOffered is the service's line for an offered routine with its
// task (cmd/mira/routineoffers.go); routineCannot for one whose task could
// not be drafted.
var (
	routineOffered = regexp.MustCompile(`msg="routines: a routine offered".* automation=(\S+)`)
	routineCannot  = regexp.MustCompile(`msg="routines: no task can be drafted for a routine.*`)
)

// offeredTask is the automation id of the task the job's lines offered;
// "" for none, with the reason when a task could not be drafted.
func offeredTask(lines []string) (id, why string) {
	for _, l := range lines {
		if m := routineOffered.FindStringSubmatch(l); m != nil {
			return m[1], ""
		}
		if routineCannot.MatchString(l) {
			why = strings.TrimSpace(l)
		}
	}
	return "", why
}

// containsAll says which of want (each with alternatives "|") text lacks,
// case ignored.
func containsAll(text string, want []string) []string {
	text = strings.ToLower(text)
	var missing []string
	for _, w := range want {
		found := false
		for _, alt := range strings.Split(w, "|") {
			if strings.Contains(text, strings.ToLower(strings.TrimSpace(alt))) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, w)
		}
	}
	return missing
}

// checkRoutineTask reads the offered task's config and state from the test
// HA.
func (r *evalRun) checkRoutineTask(ctx context.Context, c RoutineTaskCheck) string {
	id, why := offeredTask(r.jobLines)
	if id == "" {
		if why != "" {
			return "no routine offered: " + why
		}
		return "no routine offered by the job"
	}
	var config map[string]any
	if err := r.ha(ctx, "GET", "/api/config/automation/config/"+id, nil, &config); err != nil {
		return fmt.Sprintf("the task %s: %v", id, err)
	}
	raw, _ := json.Marshal(config)
	if missing := containsAll(string(raw), c.Contains); len(missing) > 0 {
		return fmt.Sprintf("the task %s lacks %s: %s", id, strings.Join(missing, ", "), raw)
	}
	if c.Off {
		var state string
		tpl := `{% for e in label_entities('mira') %}{% if state_attr(e, 'id') == '` + id + `' %}{{ states(e) }}{% endif %}{% endfor %}`
		if err := r.ha(ctx, "POST", "/api/template", map[string]any{"template": tpl}, &state); err != nil {
			return fmt.Sprintf("the state of the task %s: %v", id, err)
		}
		if strings.TrimSpace(state) != "off" {
			return fmt.Sprintf("the task %s is %q, want off", id, strings.TrimSpace(state))
		}
	}
	return ""
}

// checkTaskConfig reads the config of the task whose name holds c.Contains
// and wants c.Config in it.
func (r *evalRun) checkTaskConfig(ctx context.Context, c TaskCheck) string {
	var ids string
	tpl := `{% for e in label_entities('mira') %}{% if '` + strings.ReplaceAll(strings.ToLower(c.Contains), "'", "") +
		`' in (state_attr(e, 'friendly_name') or '') | lower %}{{ state_attr(e, 'id') }};{% endif %}{% endfor %}`
	if err := r.ha(ctx, "POST", "/api/template", map[string]any{"template": tpl}, &ids); err != nil {
		return fmt.Sprintf("the task like %q: %v", c.Contains, err)
	}
	var seen []string
	for _, id := range strings.Split(strings.TrimSpace(ids), ";") {
		if id == "" {
			continue
		}
		var config map[string]any
		if err := r.ha(ctx, "GET", "/api/config/automation/config/"+id, nil, &config); err != nil {
			return fmt.Sprintf("the task %s: %v", id, err)
		}
		raw, _ := json.Marshal(config)
		if len(containsAll(string(raw), c.Config)) == 0 {
			return ""
		}
		seen = append(seen, string(raw))
	}
	return fmt.Sprintf("no task like %q holds %s: %s", c.Contains, strings.Join(c.Config, ", "), strings.Join(seen, " | "))
}
