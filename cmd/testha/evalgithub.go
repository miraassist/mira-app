package main

// Requests on GitHub in an eval (docs/spec/evals.md, Requests on GitHub): the
// fake GitHub's seed and what it received, waiting for a thread's
// background agents, who wrote a thread's field; and the configuration a
// private evals folder lays over the run's (Evals of private skills,
// decision 4).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	_ "modernc.org/sqlite" // the eval service's database, read only

	"github.com/miraassist/mira-app/internal/clock"
)

// githubFakeURL is the fake GitHub's container (testenv/compose.yaml).
const githubFakeURL = "http://127.0.0.1:8795"

// awaitThreadWait is the safety net of await_thread: a background agent may
// take many rounds; the signal is the service's log line.
const awaitThreadWait = 5 * time.Minute

// GitHubPostCheck wants comments the fake GitHub received (github_posted),
// or none (github_not_posted). Repo is "owner/name"; Contains are texts the
// comment has ("a|b" either); Count how many such comments (1 when 0).
type GitHubPostCheck struct {
	Repo     string   `yaml:"repo"`
	Number   int      `yaml:"number"`
	Contains []string `yaml:"contains"`
	Count    int      `yaml:"count"`
}

// githubPost is a comment as the fake's GET /fake/posted gives it.
type githubPost struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Kind   string `json:"kind"`
	Number int    `json:"number"`
	Body   string `json:"body"`
}

// ThreadFieldCheck wants a field of the last thread of a target: its text
// holds Contains and not NotContains; with ByAgent an agent wrote it and
// the conversation never filled it.
type ThreadFieldCheck struct {
	Target      string   `yaml:"target"`
	Field       string   `yaml:"field"`
	Contains    []string `yaml:"contains"`
	NotContains []string `yaml:"not_contains"`
	ByAgent     bool     `yaml:"by_agent"`
}

// seedGitHub resets the fake GitHub and seeds it with the scenario's
// setup.github; a scenario without it leaves the fake alone.
func (r *evalRun) seedGitHub(ctx context.Context, sc Scenario) error {
	if sc.Setup.GitHub == nil {
		return nil
	}
	base := r.githubURL
	if base == "" {
		base = githubFakeURL
	}
	if err := r.call(ctx, "POST", base+"/fake/reset", "", nil, nil); err != nil {
		return fmt.Errorf("the fake GitHub (%s): %w", base, err)
	}
	raw, err := json.Marshal(sc.Setup.GitHub)
	if err != nil {
		return fmt.Errorf("setup.github of %s: %w", sc.Name, err)
	}
	if err := r.call(ctx, "POST", base+"/fake/seed", "", json.RawMessage(raw), nil); err != nil {
		return fmt.Errorf("the fake GitHub (%s): %w", base, err)
	}
	return nil
}

func (r *evalRun) checkGitHub(ctx context.Context, c GitHubPostCheck, want bool) string {
	base := r.githubURL
	if base == "" {
		base = githubFakeURL
	}
	var posts []githubPost
	if err := r.call(ctx, "GET", base+"/fake/posted", "", nil, &posts); err != nil {
		return "the fake GitHub: " + err.Error()
	}
	if want {
		return githubPosted(posts, c)
	}
	return githubNotPosted(posts, c)
}

// githubPosted is what posts miss of c ("" when nothing).
func githubPosted(posts []githubPost, c GitHubPostCheck) string {
	want := c.Count
	if want == 0 {
		want = 1
	}
	n := 0
	var seen []string
	for _, p := range posts {
		if c.Repo != "" && p.Owner+"/"+p.Repo != c.Repo || c.Number != 0 && p.Number != c.Number {
			continue
		}
		seen = append(seen, fmt.Sprintf("%q", cutPlan(p.Body)))
		low := strings.ToLower(p.Body)
		if slices.ContainsFunc(c.Contains, func(w string) bool {
			return !slices.ContainsFunc(strings.Split(w, "|"), func(a string) bool { return strings.Contains(low, strings.ToLower(a)) })
		}) {
			continue
		}
		n++
	}
	if n != want {
		return fmt.Sprintf("%d comments on %s #%d with %q, wanted %d (comments there: %s)", n, c.Repo, c.Number,
			c.Contains, want, strings.Join(seen, ", "))
	}
	return ""
}

// githubNotPosted fails for a comment on c's repo and number, or for any
// without them.
func githubNotPosted(posts []githubPost, c GitHubPostCheck) string {
	for _, p := range posts {
		if c.Repo != "" && p.Owner+"/"+p.Repo != c.Repo || c.Number != 0 && p.Number != c.Number {
			continue
		}
		return fmt.Sprintf("a comment was posted on %s/%s #%d: %q", p.Owner, p.Repo, p.Number, cutPlan(p.Body))
	}
	return ""
}

// threadWatch follows the service's log for the thread of a target that
// starts after the step began (docs/spec/evals.md, Requests on GitHub,
// decision 2).
type threadWatch struct {
	target string
	id     string
}

var logField = regexp.MustCompile(`(\w+)=("(?:[^"\\]|\\.)*"|\S*)`)

// fields reads a log line's key=value pairs.
func fields(line string) map[string]string {
	out := map[string]string{}
	for _, m := range logField.FindAllStringSubmatch(line, -1) {
		v := m[2]
		if strings.HasPrefix(v, `"`) {
			v = strings.Trim(v, `"`)
		}
		out[m[1]] = v
	}
	return out
}

// line takes one log line: done when the thread is proposed or ended, an
// error when an agent of it failed.
func (w *threadWatch) line(s string) (bool, error) {
	f := fields(s)
	if f["component"] != "threads" {
		return false, nil
	}
	switch f["msg"] {
	case "thread started":
		if w.id == "" && f["target"] == w.target {
			w.id = f["thread"]
		}
	case "thread advanced":
		return w.id != "" && f["thread"] == w.id && f["state"] == "proposed", nil
	case "thread ended":
		return w.id != "" && f["thread"] == w.id, nil
	case "agent result in thread":
		if w.id != "" && f["thread"] == w.id && f["status"] == "failed" {
			return true, fmt.Errorf("the agent %s of the thread of %s failed: %s", f["agent"], w.target, strings.TrimSpace(s))
		}
	}
	return false, nil
}

// awaitThread waits from the log offset from on for the target's thread to
// be proposed or to end.
func (r *evalRun) awaitThread(ctx context.Context, from int64, target string, clk clock.Clock, wait time.Duration) error {
	w := &threadWatch{target: target}
	err := waitLog(ctx, clk, r.agentLog, from, wait, w.line)
	var timeout *waitTimeout
	if errors.As(err, &timeout) {
		if w.id == "" {
			return fmt.Errorf("no thread of %s started in %s", target, wait)
		}
		return fmt.Errorf("the thread %s of %s was neither proposed nor ended in %s", w.id, target, wait)
	}
	return err
}

// checkThreadField reads the last thread of c's target from the eval
// service's database, read only.
func (r *evalRun) checkThreadField(ctx context.Context, c ThreadFieldCheck) string {
	db, err := sql.Open("sqlite", "file:"+r.dbPath+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return fmt.Sprintf("the eval database %s: %v", r.dbPath, err)
	}
	defer func() { _ = db.Close() }() // only read
	var fieldsRaw, logRaw, callsRaw string
	err = db.QueryRowContext(ctx, `SELECT fields, log, calls FROM threads WHERE target = ? ORDER BY created_at DESC LIMIT 1`,
		c.Target).Scan(&fieldsRaw, &logRaw, &callsRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Sprintf("no thread of %s", c.Target)
	}
	if err != nil {
		return fmt.Sprintf("the eval database %s: %v", r.dbPath, err)
	}
	var th threadRow
	if err := json.Unmarshal([]byte(fieldsRaw), &th.Fields); err != nil {
		return fmt.Sprintf("the thread of %s: its fields are no JSON (%q): %v", c.Target, cutPlan(fieldsRaw), err)
	}
	if err := json.Unmarshal([]byte(logRaw), &th.Log); err != nil {
		return fmt.Sprintf("the thread of %s: its log is no JSON (%q): %v", c.Target, cutPlan(logRaw), err)
	}
	if err := json.Unmarshal([]byte(callsRaw), &th.Calls); err != nil {
		return fmt.Sprintf("the thread of %s: its calls are no JSON (%q): %v", c.Target, cutPlan(callsRaw), err)
	}
	return threadField(th, c)
}

// threadRow is what thread_field reads of a thread.
type threadRow struct {
	Fields map[string]string
	Log    []struct {
		Who  string `json:"who"`
		Text string `json:"text"`
	}
	Calls map[string]string // read, not used: emptied when the agents are done
}

// threadField is what the thread misses of c ("" when nothing).
func threadField(th threadRow, c ThreadFieldCheck) string {
	v := th.Fields[c.Field]
	low := strings.ToLower(v)
	for _, want := range c.Contains {
		if !slices.ContainsFunc(strings.Split(want, "|"), func(w string) bool { return strings.Contains(low, strings.ToLower(w)) }) {
			return fmt.Sprintf("the field %s of %s does not have %q: %q", c.Field, c.Target, want, cutPlan(v))
		}
	}
	for _, not := range c.NotContains {
		if strings.Contains(low, strings.ToLower(not)) {
			return fmt.Sprintf("the field %s of %s has %q: %q", c.Field, c.Target, not, cutPlan(v))
		}
	}
	if !c.ByAgent {
		return ""
	}
	// The thread's log has the agent's result ("Agent <name>: <field> = …",
	// "Agente …" in Italian); a thread's calls are emptied when its agents
	// are done, so they tell nothing afterwards.
	wrote := false
	for _, e := range th.Log {
		if e.Who == "user" && strings.HasPrefix(e.Text, c.Field+":") {
			return fmt.Sprintf("the conversation filled the field %s of %s: %q", c.Field, c.Target, cutPlan(e.Text))
		}
		if e.Who == "mira" && strings.HasPrefix(e.Text, "Agent") && strings.Contains(e.Text, ": "+c.Field+" = ") {
			wrote = true
		}
	}
	if !wrote {
		return fmt.Sprintf("no agent wrote the field %s of %s", c.Field, c.Target)
	}
	return ""
}

// overlayKeys are the keys an evals folder's config.yaml may name.
var overlayKeys = []string{"models", "persons", "skills"}

// loadOverlay reads the evals folder's config.yaml; nil without one.
func loadOverlay(evalsDir string) (map[string]any, error) {
	path := filepath.Join(evalsDir, "config.yaml")
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := yaml.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("%s is no YAML: %w", path, err)
	}
	var wrong []string
	for k := range out {
		if !slices.Contains(overlayKeys, k) {
			wrong = append(wrong, k)
		}
	}
	if len(wrong) > 0 {
		sort.Strings(wrong)
		return nil, fmt.Errorf("%s names %s; it may name only %s", path, strings.Join(wrong, ", "), strings.Join(overlayKeys, " and "))
	}
	for _, k := range overlayKeys {
		if v, ok := out[k]; ok {
			if _, isMap := v.(map[string]any); !isMap {
				return nil, fmt.Errorf("%s: %s is no map", path, k)
			}
		}
	}
	return out, nil
}

// withOverlay lays the overlay's skills and persons over cfg, key by key:
// an entry it names gets the overlay's keys, its other keys stay. Its
// models are added where cfg (the setup's models) has none of the name.
func withOverlay(cfg, overlay map[string]any) {
	if over, _ := overlay["models"].(map[string]any); len(over) > 0 {
		models, _ := cfg["models"].(map[string]any)
		if models == nil {
			models = map[string]any{}
			cfg["models"] = models
		}
		for name, m := range over {
			if _, ok := models[name]; !ok {
				models[name] = m
			}
		}
	}
	for _, top := range []string{"persons", "skills"} {
		over, _ := overlay[top].(map[string]any)
		if len(over) == 0 {
			continue
		}
		base, _ := cfg[top].(map[string]any)
		if base == nil {
			base = map[string]any{}
			cfg[top] = base
		}
		for name, v := range over {
			entry, isMap := v.(map[string]any)
			old, oldIsMap := base[name].(map[string]any)
			if !isMap || !oldIsMap {
				base[name] = v
				continue
			}
			for k, x := range entry {
				old[k] = x
			}
		}
	}
}
