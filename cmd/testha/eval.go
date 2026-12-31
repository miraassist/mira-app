package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/trace"
)

// The eval runner (docs/spec/evals.md): it plays fixed scenarios end to end
// against its own service, with a real model and the test HA, and reports per
// model setup what works and how fast.

// Scenario is one file in evals/scenarios/.
type Scenario struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	// Topic is what the scenario is about, for the overview's table of
	// topics (docs/spec/evals.md, the overview page); required.
	Topic string `yaml:"topic"`
	// Core scenarios pass at 3 of 3 runs, the others at 2 of 3.
	Core  bool          `yaml:"core"`
	Setup ScenarioSetup `yaml:"setup"`
	// Skills are eval skills (evals/skills) the scenario needs; the run
	// switches on those of its scenarios (docs/spec/evals.md, Remote agents
	// and delegate).
	Skills []string `yaml:"skills"`
	Steps  []Step   `yaml:"steps"`
}

type ScenarioSetup struct {
	Events []SetupEvent `yaml:"events"`
	Todo   []SetupTodo  `yaml:"todo"`
	Facts  []SetupFact  `yaml:"facts"`
	// Home lists who is at home (the test HA's sim switches); nil leaves
	// presence as it is.
	Home []string `yaml:"home"`
	// States sets entities before the scenario; they are restored after.
	States map[string]string `yaml:"states"`
	// Volumes sets media players to a volume in percent before the
	// scenario; it is restored after.
	Volumes map[string]float64 `yaml:"volumes"`
	// Restore are further entities the scenario may change.
	Restore []string `yaml:"restore"`
	// Rewe is korb's state at the fake for a scenario with the skill rewe
	// (evalrewe.go).
	Rewe *SetupRewe `yaml:"rewe"`
	// RoutineDossiers is a JSON file under evals/scenarios with the dossiers
	// routine_dossiers gives instead of searching (docs/spec/evals.md,
	// Routines).
	RoutineDossiers string `yaml:"routine_dossiers"`
	// GettingToKnow switches getting to know on for the run's service
	// (docs/spec/getting-to-know.md): the learning log takes the turns, the
	// learning job (job: {skill: mira, name: learning}) learns from them.
	GettingToKnow bool `yaml:"getting_to_know"`
	// TalkingPoints are open talking points the scenario starts with.
	TalkingPoints []SetupTalkingPoint `yaml:"talking_points"`
	// LearningLog are rows of the learning log the scenario starts with.
	LearningLog []SetupLearningRow `yaml:"learning_log"`
	// GitHub is the fake GitHub's seed (issues, discussions, releases), set
	// before each run (docs/spec/evals.md, Requests on GitHub).
	GitHub map[string]any `yaml:"github"`
	// Persons are, per person key, the own calendars and lists for this
	// scenario (docs/spec/evals.md, A person's own calendars).
	Persons map[string]SetupPerson `yaml:"persons"`
}

// SetupPerson is what a scenario sets of a person: their own calendars and
// to-do lists (docs/spec/personal-calendars.md).
type SetupPerson struct {
	Calendars []string `yaml:"calendars"`
	TodoLists []string `yaml:"todo_lists"`
}

type SetupEvent struct {
	Calendar string `yaml:"calendar"`
	Summary  string `yaml:"summary"`
	Day      string `yaml:"day"`   // "+3"
	Start    string `yaml:"start"` // "15:00"; empty is all day
	End      string `yaml:"end"`
	// Description is the event's text, e.g. a meal plan entry's recipe line.
	Description string `yaml:"description"`
}

type SetupTodo struct {
	List string `yaml:"list"`
	Item string `yaml:"item"`
	Due  string `yaml:"due"`
}

// SetupLearningRow is one row of the learning log.
type SetupLearningRow struct {
	Owner  string `yaml:"owner" json:"owner"`
	Source string `yaml:"source,omitempty" json:"source,omitempty"`
	Said   string `yaml:"said" json:"said"`
	Answer string `yaml:"answer,omitempty" json:"answer,omitempty"`
	Did    string `yaml:"did,omitempty" json:"did,omitempty"`
}

// SetupTalkingPoint is one open talking point, due now.
type SetupTalkingPoint struct {
	Owner  string `yaml:"owner" json:"owner"`
	Line   string `yaml:"line" json:"line"`
	Source string `yaml:"source,omitempty" json:"source,omitempty"`
}

type SetupFact struct {
	Owner string `yaml:"owner" json:"owner"`
	Text  string `yaml:"text" json:"text"`
	// Presumed makes it one of Mira's presumptions
	// (docs/spec/getting-to-know.md, decision 16).
	Presumed bool `yaml:"presumed,omitempty" json:"presumed,omitempty"`
}

// Step is one thing said. At is the area of the satellite it is said at,
// with Person as who speaks there; otherwise Person on Channel (telegram). A step with Mail says nothing: it
// puts a mail into Mira's inbox and waits until it is read; so do the steps with Message, Devices and Recordings.
type Step struct {
	Mail *StepMail `yaml:"mail"`
	// Job runs a skill's scheduled job now and waits for its end.
	Job *StepJob `yaml:"job"`
	// Message, Devices and Recordings put a waiting message of a kind
	// (docs/spec/evals.md, Messages and their kinds) and say nothing.
	Message    *StepMessage `yaml:"message"`
	Devices    []StepDevice `yaml:"devices"`
	Recordings []string     `yaml:"recordings"`
	Say        string       `yaml:"say"`
	At         string       `yaml:"at"`
	Person     string       `yaml:"person"`
	Channel    string       `yaml:"channel"`
	MaxSeconds float64      `yaml:"max_seconds"`
	// AwaitThread waits after the step for the thread of this target that
	// started since to be proposed or to end (docs/spec/evals.md, Requests
	// on GitHub, decision 2).
	AwaitThread string `yaml:"await_thread"`
	Expect      Expect `yaml:"expect"`
}

// Time limits at which a turn fails for the user: the integration's answer
// timeout for voice, a generous minute for Telegram.
const (
	voiceLimit    = 15 * time.Second
	telegramLimit = 60 * time.Second
	runsDefault   = 3
)

type evalRun struct {
	// jobLines are the service's log lines of the last job step.
	jobLines  []string
	dir, root string
	env       env
	agentURL  string
	token     string
	haToken   string
	setupName string
	setup     map[string]any
	devices   map[string]string // area -> satellite device id
	client    *http.Client
	agentLog  string
	version   string
	// keep leaves the eval service's folder (database, log) in place.
	keep bool
	// leftOut are the skills left out of the run because a variable their
	// settings need is not in testenv/.env, with that variable.
	leftOut []string
	// evalSkills are the eval skills the run's scenarios need, from
	// skillsDir (evalSkillsDir, or the skills of --evals).
	evalSkills []string
	skillsDir  string
	// partners are the shipped skills that may not be on together, both
	// ways; switched those the group being run switches on
	// (docs/spec/mealie-cooking.md, step 7).
	partners map[string][]string
	switched []string
	// answer is the answer of the step being checked; plans the last plan
	// text the scenario's run read per target (answer_names, answer_hides).
	answer string
	plans  map[string]string
	// needRewe: the group being run needs the skill rewe; rewe is its korb
	// and korb-fake (evalrewe.go), nil in a group without.
	needRewe bool
	rewe     *reweEnv
	// gettingToKnow: a scenario needs getting to know switched on
	// (docs/spec/getting-to-know.md); the run's service then has it on.
	gettingToKnow bool
	// overlay is the evals folder's config.yaml (docs/spec/evals.md, Evals
	// of private skills, decision 4); dbPath the eval service's database;
	// githubURL the fake GitHub, githubFakeURL when empty.
	overlay   map[string]any
	dbPath    string
	githubURL string
	// hooksDir is the eval service's folder of rules, beside its mira.yaml.
	hooksDir string
	// managed are the settings prepare handed the eval service, which a
	// scenario's persons go over and which come back after it.
	managed map[string]any
}

// evalsFolders gives the folder of the scenarios and results and the folder
// of the eval skills: evals/ of the repository at root, or the folder flag
// names, which must hold scenarios/.
func evalsFolders(root, flag string) (evalsDir, skillsDir string, err error) {
	if flag == "" {
		return filepath.Join(root, "evals"), evalSkillsDir, nil
	}
	abs, err := filepath.Abs(flag)
	if err != nil {
		return "", "", fmt.Errorf("--evals %s: %w", flag, err)
	}
	if st, err := os.Stat(filepath.Join(abs, "scenarios")); err != nil || !st.IsDir() {
		return "", "", fmt.Errorf("--evals %s: no folder scenarios in it", abs)
	}
	return abs, filepath.Join(abs, "skills"), nil
}

// evalSkillsDir holds the skills only evals use, relative to the repo.
const evalSkillsDir = "evals/skills"

// a2aFakeURL is the fake A2A agent's container (testenv/compose.yaml).
const a2aFakeURL = "http://127.0.0.1:8791"

func evalCmd(ctx context.Context, dir string, args []string) error {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	setupPath := fs.String("setup", "", "model setup, e.g. evals/setups/gemini-flash.yaml")
	only := fs.String("scenario", "", "only these scenarios, comma-separated")
	runs := fs.Int("runs", runsDefault, "runs per scenario")
	keep := fs.Bool("no-report", false, "do not write a report")
	overview := fs.Bool("overview", false, "only renew evals/README.md from the stored results")
	keepAgent := fs.Bool("keep", false, "keep the eval service's database and log, to look into a failure")
	evalsFlag := fs.String("evals", "", "a folder laid out as evals/ (scenarios, skills, results), e.g. a private repository's")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// The scenarios, eval skills and results: evals/ of this repository, or
	// the folder --evals names (docs/spec/evals.md, Evals of private skills).
	evalsDir, skillsDir, err := evalsFolders(filepath.Dir(dir), *evalsFlag)
	if err != nil {
		return err
	}
	if *overview {
		return writeOverview(evalsDir, os.Stderr, time.Now())
	}
	if *setupPath == "" {
		return fmt.Errorf("usage: testha eval --setup evals/setups/NAME.yaml [--scenario a,b] [--runs 3]")
	}
	root := filepath.Dir(dir)
	r := &evalRun{dir: dir, root: root, env: loadEnv(dir), client: &http.Client{Timeout: 2 * time.Minute}, keep: *keepAgent, skillsDir: skillsDir}
	if r.overlay, err = loadOverlay(evalsDir); err != nil {
		return err
	}
	r.haToken = r.env["TESTHA_ADMIN_TOKEN"]
	raw, err := os.ReadFile(filepath.Join(root, *setupPath))
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(raw, &r.setup); err != nil {
		return fmt.Errorf("%s: %w", *setupPath, err)
	}
	r.setupName = strings.TrimSuffix(filepath.Base(*setupPath), filepath.Ext(*setupPath))
	if err := checkReasoning(r.setup); err != nil {
		return fmt.Errorf("%s: %w", *setupPath, err)
	}

	scenarios, err := loadScenarios(filepath.Join(evalsDir, "scenarios"), *only)
	if err != nil {
		return err
	}
	// Shipped skills that may not be on together with another
	// (docs/spec/mealie-cooking.md, step 7): a scenario naming one runs in
	// a service of its own with it on and the others off.
	r.partners = skills.Partners(skills.Roots([]string{filepath.Join(root, "skills")}))
	for _, sc := range scenarios {
		r.gettingToKnow = r.gettingToKnow || sc.Setup.GettingToKnow
		for _, s := range sc.Skills {
			// rewe is a shipped skill with settings of the run's own.
			if s != "rewe" && r.partners[s] == nil && !slices.Contains(r.evalSkills, s) {
				r.evalSkills = append(r.evalSkills, s)
			}
		}
	}
	// Every model answers before the run spends anything on it.
	if err := probeModels(ctx, r.setup, r.env); err != nil {
		return fmt.Errorf("no run: %w", err)
	}
	report := Report{Setup: r.setupName, Models: modelsOf(r.setup), Date: time.Now().Format("2006-01-02 15:04"), Runs: *runs}
	var halt stopReason
	for _, g := range byExclusive(scenarios, r.partners) {
		r.switched, r.needRewe = g.on, g.rewe
		results, err := r.runGroup(ctx, g.scenarios, *runs, &halt)
		if err != nil {
			return err
		}
		report.Scenarios = append(report.Scenarios, results...)
		report.Mira, report.LeftOut = r.version, r.leftOut
	}
	report.Scenarios = inOrder(report.Scenarios, scenarios)
	report.Stopped = halt.reason
	if *only != "" {
		// A scenario measured again goes into the setup's last report; the
		// others stay as they were (docs/spec/evals.md).
		merged, err := report.into(evalsDir)
		if err != nil {
			return err
		}
		report = merged
	}
	report.print()
	if *keep {
		return nil
	}
	return report.write(evalsDir)
}

// runGroup runs scenarios in an eval service of their own.
func (r *evalRun) runGroup(ctx context.Context, scenarios []Scenario, runs int, halt *stopReason) ([]ScenarioResult, error) {
	stop, err := r.startAgent(ctx)
	if err != nil {
		return nil, err
	}
	defer stop()
	if err := r.prepare(ctx); err != nil {
		r.printLogTail()
		return nil, err
	}
	return runAll(ctx, scenarios, runs, halt.stopped, func(sc Scenario, i int) RunResult {
		run := r.runScenario(ctx, sc, i)
		if run.serviceError && ctx.Err() == nil {
			// The service could not answer: is it the provider? Then
			// the rest is not run (docs/spec/evals.md, Run).
			if err := probeModels(ctx, r.setup, r.env); err != nil {
				halt.set(err.Error())
				fmt.Printf("%-28s run %d: stopped, %v\n", sc.Name, i+1, err)
				return run
			}
		}
		if ctx.Err() == nil {
			fmt.Printf("%-28s run %d: %s\n", sc.Name, i+1, run.summary())
			if !run.Passed {
				for _, st := range run.Steps {
					fmt.Printf("    » %s\n    « %s\n      %s\n", st.Say, st.Text, strings.Join(st.Trace, " "))
				}
			}
		}
		return run
	}), nil
}

// group is scenarios that run in one eval service, with the shipped skills
// on that may not be on together with another, and rewe on or off.
type group struct {
	on        []string
	rewe      bool
	scenarios []Scenario
}

// byExclusive puts the scenarios into groups by the skills with partners
// they name: those naming none first, then one group per set (ML-17). The
// scenarios of rewe run apart too: its setting liste is also the list
// essensplan fills (docs/spec/evals.md, REWE shopping, decision 3).
func byExclusive(scenarios []Scenario, partners map[string][]string) []group {
	var out []group
	index := map[string]int{}
	for _, sc := range scenarios {
		var on []string
		for _, s := range sc.Skills {
			if partners[s] != nil {
				on = append(on, s)
			}
		}
		slices.Sort(on)
		rewe := sc.usesRewe()
		key := fmt.Sprintf("%s rewe=%t", strings.Join(on, ","), rewe)
		i, ok := index[key]
		if !ok {
			i = len(out)
			index[key] = i
			out = append(out, group{on: on, rewe: rewe})
		}
		out[i].scenarios = append(out[i].scenarios, sc)
	}
	switched := func(g group) int {
		if g.rewe {
			return len(g.on) + 1
		}
		return len(g.on)
	}
	slices.SortStableFunc(out, func(a, b group) int { return switched(a) - switched(b) })
	return out
}

// inOrder puts results in the order of the scenarios.
func inOrder(results []ScenarioResult, scenarios []Scenario) []ScenarioResult {
	pos := map[string]int{}
	for i, sc := range scenarios {
		pos[sc.Name] = i
	}
	slices.SortStableFunc(results, func(a, b ScenarioResult) int { return pos[a.Name] - pos[b.Name] })
	return results
}

// withSwitched switches on the skills of a group and off those that may not
// be on together with them, keeping their settings (ML-17).
func withSwitched(cfg map[string]any, on []string, partners map[string][]string) {
	if len(on) == 0 {
		return
	}
	entries, _ := cfg["skills"].(map[string]any)
	if entries == nil {
		entries = map[string]any{}
		cfg["skills"] = entries
	}
	entry := func(name string) map[string]any {
		e, _ := entries[name].(map[string]any)
		if e == nil {
			e = map[string]any{}
		}
		entries[name] = e
		return e
	}
	for _, s := range on {
		for _, p := range partners[s] {
			entry(p)["enabled"] = false
		}
	}
	for _, s := range on {
		delete(entry(s), "enabled")
	}
}

// runAll runs every scenario runs times. When the run is interrupted (ctx
// ends) or stopped (a model no longer answers), the scenario it was in and
// every later one are not run, neither passed nor failed
// (docs/spec/evals.md, decided 2026-12-06): a run that is cut off says
// nothing about them. A stop comes between two runs, so a scenario's
// cleanup is done.
func runAll(ctx context.Context, scenarios []Scenario, runs int, stopped func() bool, run func(Scenario, int) RunResult) []ScenarioResult {
	halted := func() bool { return ctx.Err() != nil || stopped() }
	out := make([]ScenarioResult, 0, len(scenarios))
	for _, sc := range scenarios {
		res := ScenarioResult{Name: sc.Name, Description: sc.Description, Core: sc.Core}
		for i := 0; i < runs && !halted(); i++ {
			res.Runs = append(res.Runs, run(sc, i))
		}
		if halted() {
			out = append(out, ScenarioResult{Name: sc.Name, Description: sc.Description, Core: sc.Core, NotRun: true})
			continue
		}
		res.finish(runs)
		out = append(out, res)
	}
	return out
}

func loadScenarios(dir, only string) ([]Scenario, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	want := map[string]bool{}
	for _, n := range strings.Split(only, ",") {
		if n = strings.TrimSpace(n); n != "" {
			want[n] = true
		}
	}
	var out []Scenario
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var sc Scenario
		dec := yaml.NewDecoder(bytes.NewReader(raw))
		dec.KnownFields(true)
		if err := dec.Decode(&sc); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(f), err)
		}
		if strings.TrimSpace(sc.Topic) == "" {
			return nil, fmt.Errorf("%s: no topic (docs/spec/evals.md, the overview page)", filepath.Base(f))
		}
		if len(want) > 0 && !want[sc.Name] {
			continue
		}
		out = append(out, sc)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no scenarios in %s", dir)
	}
	return out, nil
}

// checkReasoning wants every model of a setup to name its reasoning_effort
// (docs/spec/evals.md, Model setups, decided 2026-12-06): models differ in
// what they do without it, and the runs would not compare.
func checkReasoning(setup map[string]any) error {
	models, _ := setup["models"].(map[string]any)
	for _, name := range keys(models) {
		m, _ := models[name].(map[string]any)
		if v, ok := m["reasoning_effort"]; !ok || strings.TrimSpace(fmt.Sprint(v)) == "" {
			return fmt.Errorf("the model %s names no reasoning_effort (low, or none for a model that cannot reason)", name)
		}
	}
	return nil
}

func modelsOf(setup map[string]any) []string {
	var out []string
	if models, ok := setup["models"].(map[string]any); ok {
		names := make([]string, 0, len(models))
		for n := range models {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if m, ok := models[n].(map[string]any); ok {
				out = append(out, fmt.Sprintf("%s: %v", n, m["model"]))
			}
		}
	}
	if agents, ok := setup["agents"].(map[string]any); ok {
		keys := make([]string, 0, len(agents))
		for k := range agents {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var parts []string
		for _, k := range keys {
			if a, ok := agents[k].(map[string]any); ok && a["model"] != nil {
				parts = append(parts, fmt.Sprintf("%s=%v", k, a["model"]))
			}
		}
		out = append(out, "agents: "+strings.Join(parts, ", "))
	}
	return out
}

// startAgent builds Mira and runs it with the test config, the setup's
// models, eval mode and a fresh database.
func (r *evalRun) startAgent(ctx context.Context) (func(), error) {
	tmp, err := os.MkdirTemp("", "mira-eval-")
	if err != nil {
		return nil, err
	}
	bin := filepath.Join(tmp, "mira")
	build := exec.CommandContext(ctx, "go", "build", "-o", bin, "./cmd/mira")
	build.Dir, build.Stdout, build.Stderr = r.root, os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return nil, fmt.Errorf("build: %w", err)
	}
	raw, err := os.ReadFile(filepath.Join(r.dir, "mira.yaml"))
	if err != nil {
		return nil, err
	}
	var cfg map[string]any
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	// The setup's models replace the test config's, and so do its agents'
	// models: the test config's entries that only name a model go.
	if v, ok := r.setup["models"]; ok {
		cfg["models"] = v
		agents, _ := cfg["agents"].(map[string]any)
		for k, v := range agents {
			if entry, ok := v.(map[string]any); ok && onlyModel(entry) {
				delete(agents, k)
			}
		}
	}
	if setupAgents, ok := r.setup["agents"].(map[string]any); ok {
		agents, _ := cfg["agents"].(map[string]any)
		if agents == nil {
			agents = map[string]any{}
		}
		for k, v := range setupAgents {
			agents[k] = v
		}
		cfg["agents"] = agents
	}
	r.rewe = nil // the group before may have had one
	if r.needRewe {
		r.rewe = newReweEnv(tmp)
		if r.rewe.err != nil {
			fmt.Printf("REWE scenarios cannot run: %v\n", r.rewe.err)
		}
	}
	withRewe(cfg, r.rewe)
	withOverlay(cfg, r.overlay)
	withEvalSkills(cfg, r.evalSkills, r.skillsDir)
	withSwitched(cfg, r.switched, r.partners)
	for _, s := range withoutRealRemoteAgents(cfg) {
		fmt.Printf("skill left out, its agent researches for real: %s\n", s)
	}
	r.leftOut = r.withoutUnsetSkills(cfg)
	for _, s := range r.leftOut {
		fmt.Printf("skill left out, a variable is missing in testenv/.env: %s\n", s)
	}
	server, _ := cfg["server"].(map[string]any)
	if server == nil {
		server = map[string]any{}
	}
	server["listen"] = "127.0.0.1:8790"
	server["eval"] = true
	server["announce"] = false
	cfg["server"] = server
	r.dbPath = filepath.Join(tmp, "eval.db")
	cfg["store"] = map[string]any{"path": r.dbPath}
	if r.gettingToKnow {
		memory, _ := cfg["memory"].(map[string]any)
		if memory == nil {
			memory = map[string]any{}
		}
		memory["getting_to_know"] = true
		cfg["memory"] = memory
	}
	// The eval service announces nothing on its own: the test Mira does that.
	delete(cfg, "notifier")
	out, err := yaml.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	cfgPath := filepath.Join(tmp, "mira.yaml")
	if err := os.WriteFile(cfgPath, out, 0o600); err != nil {
		return nil, err
	}
	r.hooksDir = filepath.Join(tmp, "hooks")
	r.agentLog = filepath.Join(tmp, "agent.log")
	logFile, err := os.Create(r.agentLog)
	if err != nil {
		return nil, err
	}
	//nolint:noctx // the eval's Mira lives until its stop, which interrupts it
	cmd := exec.Command(bin, "-config", cfgPath, "run")
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.root, logFile, logFile
	cmd.Env, err = r.agentEnv(string(out))
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	stop := func() {
		if r.rewe != nil {
			r.rewe.stop()
		}
		_ = cmd.Process.Signal(os.Interrupt)
		done := make(chan struct{})
		go func() { _ = cmd.Wait(); close(done) }() // interrupted on purpose: its exit says nothing
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill() // the last resort after the interrupt
		}
		_ = logFile.Close()
		if r.keep {
			fmt.Printf("eval agent kept: %s (eval.db, agent.log)\n", tmp)
			return
		}
		if err := os.RemoveAll(tmp); err != nil {
			fmt.Printf("eval: the temporary folder %s stays: %v\n", tmp, err)
		}
	}
	r.agentURL = "http://127.0.0.1:8790"
	r.token = r.env["MIRA_API_TOKEN"]
	deadline := time.Now().Add(90 * time.Second)
	for {
		var h struct {
			Status  string `json:"status"`
			Version string `json:"version"`
		}
		if err := r.agent(ctx, "GET", "/v1/health", nil, &h); err == nil && h.Status != "" {
			r.version = h.Version
			break
		}
		if time.Now().After(deadline) {
			stop()
			return nil, fmt.Errorf("the eval service did not come up; log: %s", r.agentLog)
		}
		time.Sleep(time.Second)
	}
	fmt.Printf("eval service %s on %s, setup %s\n", r.version, r.agentURL, r.setupName)
	return stop, nil
}

// prepare hands the eval service the satellites and person settings the
// integration gave the test Mira, finds the satellites' devices, and warms
// the model: a turn per channel that does not count.
func (r *evalRun) prepare(ctx context.Context) error {
	// Through the integration's page proxy, as the test HA's admin: the
	// integration signs the call, which the test Mira wants once the
	// integration's key is pinned (docs/spec/permissions.md); the
	// integration's token alone is refused then.
	var managed json.RawMessage
	if err := r.ha(ctx, "GET", "/api/mira/proxy/v1/ui/ha", nil, &managed); err != nil {
		return fmt.Errorf("read the test Mira's settings from Home Assistant through the integration's page proxy: %w", err)
	}
	// The test Mira's settings do not carry what Assist sees (the integration
	// sends that list itself); without it the eval service switches nothing.
	exposed, err := r.exposed(ctx)
	if err != nil {
		return fmt.Errorf("read what Assist sees: %w", err)
	}
	var settings map[string]any
	if err := json.Unmarshal(managed, &settings); err != nil {
		return fmt.Errorf("the managed settings do not parse: %w (%.200q)", err, string(managed))
	}
	settings["exposed"] = exposed
	if err := r.agent(ctx, "PUT", "/v1/ui/ha", settings, nil); err != nil {
		return fmt.Errorf("hand the settings to the eval service: %w", err)
	}
	r.managed = settings
	var tpl string
	if err := r.ha(ctx, "POST", "/api/template", map[string]any{"template": `{% for s in states.assist_satellite %}{{ area_id(s.entity_id) }}={{ device_id(s.entity_id) }};{% endfor %}`}, &tpl); err != nil {
		return err
	}
	r.devices = map[string]string{}
	for _, part := range strings.Split(tpl, ";") {
		if area, dev, ok := strings.Cut(part, "="); ok && area != "None" && dev != "None" {
			r.devices[area] = dev
		}
	}
	if err := r.agent(ctx, "POST", "/v1/eval/reset", nil, nil); err != nil {
		return err
	}
	fmt.Print("warmup …")
	started := time.Now()
	// The service takes the list of what Assist sees on its next rebuild of
	// the house (structure_debounce); until then it answers that it waits
	// for Home Assistant, without asking the model. That costs nothing.
	for area := range r.devices {
		deadline := time.Now().Add(90 * time.Second)
		for {
			t, err := r.say(ctx, Step{Say: "Hallo", At: area}, "warmup-voice")
			if err != nil {
				return fmt.Errorf("warmup: %w", err)
			}
			if !strings.Contains(t.Text, "Ich warte noch auf die Verbindung") {
				break
			}
			if time.Now().After(deadline) {
				return fmt.Errorf("the eval service never learned what Assist sees")
			}
			time.Sleep(time.Second)
		}
		break
	}
	if _, err := r.say(ctx, Step{Say: "Hallo", Person: "anna", Channel: "telegram"}, "warmup-telegram"); err != nil {
		return fmt.Errorf("warmup: %w", err)
	}
	fmt.Printf(" %s\n", time.Since(started).Round(100*time.Millisecond))
	return nil
}

// turn is what one step got back.
type turn struct {
	Text  string        `json:"text"`
	Trace []trace.Event `json:"trace"`
	Took  time.Duration `json:"-"`
}

func (r *evalRun) say(ctx context.Context, s Step, conversation string) (turn, error) {
	body := map[string]any{"text": s.Say, "conversation_id": conversation, "language": "de"}
	switch {
	case s.Channel == "telegram":
		body["channel"], body["person"] = "telegram", s.Person
	default:
		dev, ok := r.devices[s.At]
		if !ok {
			return turn{}, fmt.Errorf("no satellite in area %q (have %v)", s.At, keys(r.devices))
		}
		body["device_id"] = dev
		if s.Person != "" {
			// Who speaks at the satellite: without a voice the eval names the
			// person's Home Assistant user, as the HA app does.
			user, err := r.haUserOf(ctx, s.Person)
			if err != nil {
				return turn{}, err
			}
			body["user_id"] = user
		}
	}
	var t turn
	started := time.Now()
	err := r.agent(ctx, "POST", "/v1/conversation", body, &t)
	t.Took = time.Since(started)
	return t, err
}

// haUserOf is the Home Assistant user of a person (person.<name>).
func (r *evalRun) haUserOf(ctx context.Context, person string) (string, error) {
	var user string
	tpl := fmt.Sprintf(`{{ state_attr('person.%s', 'user_id') or '' }}`, person)
	if err := r.ha(ctx, "POST", "/api/template", map[string]any{"template": tpl}, &user); err != nil {
		return "", err
	}
	if user = strings.TrimSpace(user); user == "" {
		return "", fmt.Errorf("person.%s has no Home Assistant user", person)
	}
	return user, nil
}

func (r *evalRun) agent(ctx context.Context, method, path string, body, out any) error {
	return r.call(ctx, method, r.agentURL+path, r.token, body, out)
}

func (r *evalRun) ha(ctx context.Context, method, path string, body, out any) error {
	return r.call(ctx, method, haURL+path, r.haToken, body, out)
}

func (r *evalRun) call(ctx context.Context, method, url, token string, body, out any) error {
	var rd io.Reader
	if body != nil {
		raw, ok := body.(json.RawMessage)
		if !ok {
			var err error
			if raw, err = json.Marshal(body); err != nil {
				return err
			}
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return &httpError{Method: method, URL: url, Status: resp.StatusCode, Body: strings.TrimSpace(string(raw))}
	}
	if out == nil {
		return nil
	}
	if s, ok := out.(*string); ok {
		*s = string(raw)
		return nil
	}
	return json.Unmarshal(raw, out)
}

var envRef = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(:-[^}]*)?\}`)

// agentEnv is the eval service's whole environment: a few harmless basics
// and exactly the variables its config refers to, from testenv/.env only.
// Nothing else reaches it, least of all the live instance's secrets.
func (r *evalRun) agentEnv(config string) ([]string, error) {
	var env []string
	for _, k := range []string{"PATH", "HOME", "LANG", "TZ"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	var missing []string
	seen := map[string]bool{}
	for _, m := range envRef.FindAllStringSubmatch(config, -1) {
		name := m[1]
		if seen[name] {
			continue
		}
		seen[name] = true
		v, ok := r.env[name]
		if !ok || v == "" {
			// A reference with a fallback (${NAME:-x}) is not missing: the
			// service takes the fallback, as config.expandEnv does.
			if m[2] == "" {
				missing = append(missing, name)
			}
			continue
		}
		env = append(env, name+"="+v)
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing in testenv/.env: %s", strings.Join(missing, ", "))
	}
	return env, nil
}

// withoutUnsetSkills removes the skills whose settings refer to a variable
// testenv/.env does not have, and names them with it (docs/spec/evals.md):
// no scenario may need them, and one that does fails on its own.
func (r *evalRun) withoutUnsetSkills(cfg map[string]any) []string {
	skills, _ := cfg["skills"].(map[string]any)
	var out []string
	for name, settings := range skills {
		if name == "dirs" || name == "enabled" || name == "source" {
			continue
		}
		raw, err := yaml.Marshal(settings)
		if err != nil {
			continue
		}
		var missing []string
		for _, m := range envRef.FindAllStringSubmatch(string(raw), -1) {
			if v, ok := r.env[m[1]]; (!ok || v == "") && m[2] == "" && !slices.Contains(missing, m[1]) {
				missing = append(missing, m[1])
			}
		}
		if len(missing) > 0 {
			delete(skills, name)
			out = append(out, name+" ("+strings.Join(missing, ", ")+")")
		}
	}
	sort.Strings(out)
	return out
}

// realRemoteAgents are the shipped skills whose remote agent works for
// real, minutes at a time and with its own model: an eval run never has
// them, so it offers one research skill only, the eval skill hermes
// (docs/spec/evals.md, Remote agents and delegate, decision 5).
var realRemoteAgents = []string{"recherche"}

// withoutRealRemoteAgents removes those skills from the test config and
// names the ones it removed.
func withoutRealRemoteAgents(cfg map[string]any) []string {
	skills, _ := cfg["skills"].(map[string]any)
	var out []string
	for _, name := range realRemoteAgents {
		if _, ok := skills[name]; ok {
			delete(skills, name)
			out = append(out, name)
		}
	}
	return out
}

// withEvalSkills switches on the eval skills named, from dir after
// the config's own folders, without settings.
func withEvalSkills(cfg map[string]any, names []string, dir string) {
	if len(names) == 0 {
		return
	}
	skills, _ := cfg["skills"].(map[string]any)
	if skills == nil {
		skills = map[string]any{}
		cfg["skills"] = skills
	}
	dirs, _ := skills["dirs"].([]any)
	skills["dirs"] = append(dirs, dir)
	for _, n := range names {
		if _, ok := skills[n]; !ok {
			skills[n] = map[string]any{}
		}
	}
}

// printLogTail shows the end of the eval service's log, for a failure.
func (r *evalRun) printLogTail() {
	raw, err := os.ReadFile(r.agentLog)
	if err != nil {
		return
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) > 25 {
		lines = lines[len(lines)-25:]
	}
	fmt.Println("--- eval service log ---\n" + strings.Join(lines, "\n"))
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// exposed is what the test Home Assistant exposes to Assist, as the Mira
// integration would send it (testha up sets it for every entity).
func (r *evalRun) exposed(ctx context.Context) ([]string, error) {
	admin, stop, err := connect(ctx, r.env["TESTHA_ADMIN_TOKEN"])
	if err != nil {
		return nil, err
	}
	defer stop()
	var out struct {
		Exposed map[string]map[string]bool `json:"exposed_entities"`
	}
	if err := call(ctx, admin, map[string]any{"type": "homeassistant/expose_entity/list"}, &out); err != nil {
		return nil, err
	}
	ids := []string{}
	for id, by := range out.Exposed {
		if by["conversation"] {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids, nil
}

// onlyModel: an agent entry that names only a model (and privacy), as
// Mira's own agents have them.
func onlyModel(entry map[string]any) bool {
	for k := range entry {
		if k != "model" && k != "privacy" {
			return false
		}
	}
	return true
}
