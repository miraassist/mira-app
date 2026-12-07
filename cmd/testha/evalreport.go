package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

// Report is one eval run of a model setup (docs/spec/evals.md).
type Report struct {
	Setup     string           `json:"setup"`
	Models    []string         `json:"models"`
	Mira      string           `json:"mira"`
	Date      string           `json:"date"`
	Runs      int              `json:"runs"`
	Scenarios []ScenarioResult `json:"scenarios"`
	// LeftOut are skills not in the run, a variable missing (docs/spec/evals.md).
	LeftOut []string `json:"left_out,omitempty"`
	// Again are scenarios measured again on their own, with when.
	Again []string `json:"again,omitempty"`
	// Stopped is why the run stopped early: a model no longer answered
	// (docs/spec/evals.md, Run).
	Stopped string `json:"stopped,omitempty"`
}

type ScenarioResult struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Core        bool        `json:"core"`
	PassedRuns  int         `json:"passed_runs"`
	AnswerRuns  int         `json:"answer_ok_runs"`
	Passed      bool        `json:"passed"`
	StepTimes   []StepTimes `json:"step_times"`
	Tokens      int         `json:"tokens"`
	Runs        []RunResult `json:"runs"`
	// NotRun: the run was interrupted before this scenario was done
	// (docs/spec/evals.md, decided 2026-12-06): neither passed nor failed.
	NotRun bool `json:"not_run,omitempty"`
}

// StepTimes is a step's answer time over the runs.
type StepTimes struct {
	Say     string  `json:"say"`
	Median  float64 `json:"median_seconds"`
	Max     float64 `json:"max_seconds"`
	ModelMs int64   `json:"model_ms_median"`
	Rating  string  `json:"rating"`
}

func (s *ScenarioResult) finish(runs int) {
	for _, r := range s.Runs {
		if r.Passed {
			s.PassedRuns++
		}
		if r.AnswerOK {
			s.AnswerRuns++
		}
		for _, st := range r.Steps {
			s.Tokens += st.Tokens
		}
	}
	need := runs
	if !s.Core {
		need = (runs*2 + 2) / 3 // 2 of 3
	}
	s.Passed = s.PassedRuns >= need
	steps := 0
	for _, r := range s.Runs {
		steps = max(steps, len(r.Steps))
	}
	for i := 0; i < steps; i++ {
		var secs []float64
		var model []int64
		say := ""
		for _, r := range s.Runs {
			if i < len(r.Steps) {
				secs = append(secs, r.Steps[i].Seconds)
				model = append(model, r.Steps[i].ModelMs)
				say = r.Steps[i].Say
			}
		}
		sort.Float64s(secs)
		sort.Slice(model, func(a, b int) bool { return model[a] < model[b] })
		st := StepTimes{Say: say, Median: secs[len(secs)/2], Max: secs[len(secs)-1], ModelMs: model[len(model)/2]}
		st.Rating = rating(st.Median)
		s.StepTimes = append(s.StepTimes, st)
	}
}

// rating sorts a spoken answer's time: good up to 3 s, usable up to 8 s.
func rating(sec float64) string {
	switch {
	case sec <= 3:
		return "good"
	case sec <= 8:
		return "usable"
	}
	return "slow"
}

// into puts r's scenarios, measured again on their own, into the setup's
// last stored report, replacing the ones of the same name; the report keeps
// its date and notes which were measured again and when. Without a stored
// report, r stays as it is.
func (r Report) into(dir string) (Report, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "results", r.Setup+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	var last Report
	if err := json.Unmarshal(raw, &last); err != nil {
		return r, fmt.Errorf("the last report does not parse: %w (%.200q)", err, string(raw))
	}
	for _, s := range r.Scenarios {
		if s.NotRun {
			continue // an interrupted run keeps what the last report says
		}
		i := slices.IndexFunc(last.Scenarios, func(o ScenarioResult) bool { return o.Name == s.Name })
		if i < 0 {
			last.Scenarios = append(last.Scenarios, s)
		} else {
			last.Scenarios[i] = s
		}
		last.Again = append(last.Again, fmt.Sprintf("%s (%s, Mira %s, %d runs)", s.Name, r.Date, r.Mira, r.Runs))
	}
	if r.Stopped != "" {
		last.Stopped = r.Stopped
	}
	return last, nil
}

// passed counts the scenarios that ran and those that passed; notRun
// those an interrupted run did not reach.
func (r Report) passed() (passed, total, notRun int) {
	for _, s := range r.Scenarios {
		if s.NotRun {
			notRun++
			continue
		}
		total++
		if s.Passed {
			passed++
		}
	}
	return
}

// notRunText is the note on scenarios an interrupted run did not reach.
func notRunText(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(" · %d not run (the run was interrupted)", n)
}

func (r Report) print() {
	p, t, n := r.passed()
	fmt.Printf("\n%s: %d of %d scenarios passed%s\n", r.Setup, p, t, notRunText(n))
	if r.Stopped != "" {
		fmt.Printf("stopped early: %s\n", r.Stopped)
	}
}

func (r Report) markdown() string {
	var b strings.Builder
	p, t, n := r.passed()
	fmt.Fprintf(&b, "# Eval %s – %s\n\n", r.Setup, r.Date)
	fmt.Fprintf(&b, "Mira %s · %d runs per scenario · **%d of %d scenarios passed**%s\n\n", r.Mira, r.Runs, p, t, notRunText(n))
	b.WriteString("Models:\n")
	for _, m := range r.Models {
		fmt.Fprintf(&b, "- %s\n", m)
	}
	if len(r.Again) > 0 {
		fmt.Fprintf(&b, "\nMeasured again on their own: %s\n", strings.Join(r.Again, "; "))
	}
	if r.Stopped != "" {
		fmt.Fprintf(&b, "\n**Stopped early:** %s\n", r.Stopped)
	}
	if len(r.LeftOut) > 0 {
		fmt.Fprintf(&b, "\nWithout these skills (variable missing in testenv/.env): %s\n", strings.Join(r.LeftOut, "; "))
	}
	b.WriteString("\n| Scenario | Core | Passed | Result + behaviour | Answer | Time per step (median / max, model) | Tokens |\n|---|---|---|---|---|---|---|\n")
	for _, s := range r.Scenarios {
		if s.NotRun {
			core := ""
			if s.Core {
				core = "yes"
			}
			fmt.Fprintf(&b, "| %s | %s | – | not run | – | – | – |\n", s.Name, core)
			continue
		}
		var times []string
		for _, st := range s.StepTimes {
			times = append(times, fmt.Sprintf("%.1f / %.1f s, %.1f s (%s)", st.Median, st.Max, float64(st.ModelMs)/1000, st.Rating))
		}
		core, ok := "", "✗"
		if s.Core {
			core = "yes"
		}
		if s.Passed {
			ok = "✓"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d/%d | %d/%d | %s | %d |\n", s.Name, core, ok, s.PassedRuns, len(s.Runs), s.AnswerRuns, len(s.Runs), strings.Join(times, "<br>"), s.Tokens)
	}
	var notes []string
	for _, s := range r.Scenarios {
		for i, run := range s.Runs {
			for _, f := range run.Failures {
				notes = append(notes, fmt.Sprintf("- %s, run %d: %s", s.Name, i+1, f))
			}
			for _, f := range run.Answers {
				notes = append(notes, fmt.Sprintf("- %s, run %d (answer): %s", s.Name, i+1, f))
			}
		}
	}
	if len(notes) > 0 {
		b.WriteString("\n## Findings\n\n" + strings.Join(notes, "\n") + "\n")
	}
	return b.String()
}

// write stores the report as evals/results/<setup>.md and .json, replacing
// the setup's last one (earlier runs are in git's history), and renews the
// overview in evals/README.md.
func (r Report) write(dir string) error {
	results := filepath.Join(dir, "results")
	if err := os.MkdirAll(results, 0o755); err != nil {
		return err
	}
	base := filepath.Join(results, r.Setup)
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(base+".json", raw, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(base+".md", []byte(r.markdown()), 0o644); err != nil {
		return err
	}
	fmt.Printf("report: %s.md\n", base)
	return writeOverview(dir, os.Stderr, time.Now())
}

// writeOverview writes evals/README.md and evals/overview.svg from the
// reports in results (docs/spec/evals.md, the overview page); a report that
// does not parse is left out with a warning to warn that names it, the
// others still tell the truth. now tells older runs from current ones.
func writeOverview(dir string, warn io.Writer, now time.Time) error {
	files, err := filepath.Glob(filepath.Join(dir, "results", "*.json"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	latest := map[string]Report{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var r Report
		if err := json.Unmarshal(raw, &r); err != nil {
			_, _ = fmt.Fprintf(warn, "warning: %s left out of the overview: %v\n", f, err)
			continue
		}
		latest[r.Setup] = r
	}
	// The topics come from the scenario files; without them the table of
	// topics stays empty and a warning says why.
	scenarios, err := loadScenarios(filepath.Join(dir, "scenarios"), "")
	if err != nil {
		_, _ = fmt.Fprintf(warn, "warning: the overview has no topics: %v\n", err)
	}
	topicOf := map[string]string{}
	for _, sc := range scenarios {
		topicOf[sc.Name] = sc.Topic
	}
	current, older := splitOlder(latest, now)
	var views []setupView
	for _, name := range current {
		views = append(views, viewOf(latest[name]))
	}
	sort.SliceStable(views, func(i, j int) bool { return views[i].Pct > views[j].Pct })
	ordered := make([]string, len(views))
	for i, v := range views {
		ordered[i] = v.Setup
	}
	topics, cells := topicCells(latest, ordered, topicOf)
	if err := os.WriteFile(filepath.Join(dir, "overview.svg"), []byte(overviewSVG(views, topics, cells)), 0o644); err != nil {
		return err
	}
	verdict, err := conclusion(dir)
	if err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# Evals: what Mira is checked with\n\n")
	b.WriteString("![How well does Mira work with each model? Scenarios passed, answer times and topics per model](overview.svg)\n\n")
	b.WriteString("## Verdict\n\n")
	if verdict != "" {
		b.WriteString(verdict + "\n\n")
	}
	b.WriteString(figures(views, latest, current) + "\n")
	b.WriteString(`## How it is measured

Scenarios end to end with a real model and the test Home Assistant, without speech
(docs/spec/evals.md). 3 runs per scenario; core scenarios pass at 3 of 3, the others
at 2 of 3. A step over the answer timeout (voice 15 s) counts as not passed.

Run: ` + "`go run ./cmd/testha eval --setup evals/setups/<setup>.yaml`" + `

Each setup shows its last run; earlier runs are in git's history.
Models tried only by hand (without an eval run): [models.md](models.md).

`)
	b.WriteString(setupTable(latest, current))
	if len(older) > 0 {
		fmt.Fprintf(&b, "\n<details><summary>Older runs (over 30 days, older code): %d setups</summary>\n\n%s\n</details>\n", len(older), setupTable(latest, older))
	}
	b.WriteString("\n<details><summary>Every scenario</summary>\n")
	b.WriteString(byScenario(latest))
	b.WriteString("\n</details>\n")
	return os.WriteFile(filepath.Join(dir, "README.md"), []byte(b.String()), 0o644)
}

// setupTable lists setups with their last report.
func setupTable(latest map[string]Report, names []string) string {
	var b strings.Builder
	b.WriteString("| Setup | Models | Date | Mira | Passed | Report |\n|---|---|---|---|---|---|\n")
	for _, name := range names {
		r := latest[name]
		p, t, n := r.passed()
		notRun := ""
		if n > 0 {
			notRun = fmt.Sprintf(" (%d not run)", n)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %d of %d%s | [%s.md](results/%s.md) |\n",
			name, strings.Join(r.Models, "<br>"), r.Date, r.Mira, p, t, notRun, name, name)
	}
	return b.String()
}

// byScenario is the table scenario × setup of the overview: per cell the
// passed runs of the setup's last report, ✗ when the scenario did not pass,
// – when it was not in the run; core scenarios are marked
// (docs/spec/evals.md, Results in the repo).
func byScenario(latest map[string]Report) string {
	setups := keys(latest)
	cells := map[string]map[string]string{}
	core := map[string]bool{}
	for _, name := range setups {
		r := latest[name]
		for _, s := range r.Scenarios {
			if cells[s.Name] == nil {
				cells[s.Name] = map[string]string{}
			}
			if s.NotRun {
				continue // shown as not in the run
			}
			runs := len(s.Runs)
			if runs == 0 {
				runs = r.Runs
			}
			cell := fmt.Sprintf("%d/%d", s.PassedRuns, runs)
			if !s.Passed {
				cell += " ✗"
			}
			cells[s.Name][name] = cell
			core[s.Name] = core[s.Name] || s.Core
		}
	}
	if len(cells) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n## By scenario\n\nPassed runs per scenario in each setup's last run; ✗ not passed, – not in the run, " +
		"**bold** a core scenario.\n\n| Scenario | " + strings.Join(setups, " | ") + " |\n|---|" +
		strings.Repeat("---|", len(setups)) + "\n")
	for _, sc := range keys(cells) {
		label := sc
		if core[sc] {
			label = "**" + sc + "**"
		}
		b.WriteString("| " + label + " |")
		for _, name := range setups {
			cell, ok := cells[sc][name]
			if !ok {
				cell = "–"
			}
			b.WriteString(" " + cell + " |")
		}
		b.WriteString("\n")
	}
	return b.String()
}
