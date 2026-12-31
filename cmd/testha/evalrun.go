package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/trace"
)

// Expect is what a step must lead to (docs/spec/evals.md): the result and
// the behaviour decide; the answer is reported.
type Expect struct {
	Result    []ResultCheck `yaml:"result"`
	Behaviour Behaviour     `yaml:"behaviour"`
	Answer    AnswerCheck   `yaml:"answer"`
}

// ResultCheck is one check of the state afterwards; exactly one is set.
type ResultCheck struct {
	EventExists   *EventCheck `yaml:"event_exists"`
	CalendarEmpty *EventCheck `yaml:"calendar_empty"`
	TodoItem      *TodoCheck  `yaml:"todo_item"`
	AlarmSet      *AlarmCheck `yaml:"alarm_set"`
	// MiraAlarm wants Mira's alarm, an automation labelled "Mira: Wecker"
	// (docs/spec/alarm.md), at this time and on these days.
	MiraAlarm   *MiraAlarmCheck `yaml:"mira_alarm"`
	FactSaved   *FactCheck      `yaml:"fact_saved"`
	MessageFor  *MessageCheck   `yaml:"message_for"`
	EntityState *StateCheck     `yaml:"entity_state"`
	TaskExists  *TaskCheck      `yaml:"task_exists"`
	Plan        *PlanCheck      `yaml:"plan"`
	NoMessage   *NoMessage      `yaml:"no_message"`
	// RemoteReceived wants a message to the fake A2A agent whose text
	// contains this (docs/spec/evals.md, Remote agents and delegate).
	RemoteReceived *RemoteCheck `yaml:"remote_received"`
	// ReweBasket and ReweOrders read korb's basket and open orders at
	// korb-fake (docs/spec/evals.md, REWE shopping).
	ReweBasket *ReweBasketCheck `yaml:"rewe_basket"`
	ReweOrders *ReweOrderCheck  `yaml:"rewe_orders"`
	// RoutineKept wants the last job to have kept a routine whose key
	// contains this; with Not, none such (none at all without Contains) (docs/spec/evals.md,
	// Routines).
	RoutineKept *RoutineCheck `yaml:"routine_kept"`
	// RoutineTask wants the task the last job offered (the service's line
	// "routines: a routine offered") to contain each of Contains in its
	// automation config, and with Off to be switched off
	// (docs/spec/evals.md, Routines).
	RoutineTask *RoutineTaskCheck `yaml:"routine_task"`
	// TalkingPoint reads the open talking points (docs/spec/getting-to-know.md).
	TalkingPoint *TalkingPointCheck `yaml:"talking_point"`
	// GitHubPosted and GitHubNotPosted read what the fake GitHub received;
	// ThreadField a field of a target's last thread (docs/spec/evals.md,
	// Requests on GitHub).
	GitHubPosted    *GitHubPostCheck  `yaml:"github_posted"`
	GitHubNotPosted *GitHubPostCheck  `yaml:"github_not_posted"`
	ThreadField     *ThreadFieldCheck `yaml:"thread_field"`
	// RuleSaved reads the rules the eval service saved (docs/spec/evals.md,
	// Rules).
	RuleSaved *RuleCheck `yaml:"rule_saved"`
}

type RoutineTaskCheck struct {
	// Contains are texts the config must hold, case ignored; an entry may
	// give alternatives with "|".
	Contains []string `yaml:"contains"`
	Off      bool     `yaml:"off"`
}

type RoutineCheck struct {
	Contains string `yaml:"contains"`
	Not      bool   `yaml:"not"`
}

type RemoteCheck struct {
	Contains string `yaml:"contains"`
}

type EventCheck struct {
	Calendar string `yaml:"calendar"`
	Day      string `yaml:"day"`
	Start    string `yaml:"start"`
	Title    string `yaml:"title"`
}

type TodoCheck struct {
	List     string `yaml:"list"`
	Contains string `yaml:"contains"`
	Due      string `yaml:"due"`
	// Status wants the item checked off (completed) or still open
	// (needs_action); empty is either.
	Status string `yaml:"status"`
	// Not wants no item containing Contains on the list.
	Not bool `yaml:"not"`
}

type AlarmCheck struct {
	Device string `yaml:"device"`
	Time   string `yaml:"time"`
	Not    bool   `yaml:"not"`
}

type MiraAlarmCheck struct {
	Time string `yaml:"time"`
	// Days as the automation keeps them ("mon,tue"); empty is any.
	Days string `yaml:"days"`
	Not  bool   `yaml:"not"`
}

type FactCheck struct {
	Owner    string `yaml:"owner"`
	Contains string `yaml:"contains"`
	// Presumed wants the fact to be one of Mira's presumptions (true) or
	// not (false); nil checks nothing (docs/spec/getting-to-know.md).
	Presumed *bool `yaml:"presumed"`
	// Not wants no such fact.
	Not bool `yaml:"not"`
}

// TalkingPointCheck wants an open talking point of Owner whose line contains
// Contains (alternatives with "|"); with Not, none such, and without
// Contains none at all (docs/spec/getting-to-know.md).
type TalkingPointCheck struct {
	Owner    string `yaml:"owner"`
	Contains string `yaml:"contains"`
	// Source is "told" or "curiosity"; empty checks nothing.
	Source string `yaml:"source"`
	Not    bool   `yaml:"not"`
}

// MessageCheck wants a message whose text contains Contains; for
// Receiver (empty: anyone); with Day and Time, a reminder due then ("+1",
// "07:30").
type MessageCheck struct {
	Receiver string `yaml:"receiver"`
	Contains string `yaml:"contains"`
	Day      string `yaml:"day"`
	Time     string `yaml:"time"`
}

// findMessage is "" when one of the messages fits c, else what is missing.
func findMessage(items []map[string]any, c MessageCheck) string {
	due := ""
	if c.Day != "" || c.Time != "" {
		d, err := day(c.Day)
		if err != nil {
			return err.Error()
		}
		due = d.Format(time.DateOnly) + " " + c.Time
	}
	for _, m := range items {
		if (c.Receiver == "" || fmt.Sprint(m["receiver"]) == c.Receiver) &&
			containsOne(fmt.Sprint(m["spoken"]), c.Contains) &&
			(due == "" || fmt.Sprint(m["deliver_at"]) == due) {
			return ""
		}
	}
	if due != "" {
		return fmt.Sprintf("no message for %q with %q due %s", c.Receiver, c.Contains, due)
	}
	return fmt.Sprintf("no message for %s with %q", c.Receiver, c.Contains)
}

// containsOne: text contains one of the alternatives of want ("a|b"), in any
// case.
func containsOne(text, want string) bool {
	low := strings.ToLower(text)
	return slices.ContainsFunc(strings.Split(want, "|"), func(alt string) bool {
		return strings.Contains(low, strings.ToLower(strings.TrimSpace(alt)))
	})
}

// StateCheck wants an entity in a state; "opening|open" allows either.
// Volume wants a media player at this volume in percent; with it, State may
// be left out.
type StateCheck struct {
	Entity string   `yaml:"entity"`
	State  string   `yaml:"state"`
	Volume *float64 `yaml:"volume"`
}

// entityState is an entity's state as the REST API gives it, as far as the
// checks read it.
type entityState struct {
	State      string `json:"state"`
	Attributes struct {
		Volume *float64 `json:"volume_level"`
	} `json:"attributes"`
}

// findState says what is wrong with an entity's state; "" when it is as wanted.
func findState(st entityState, c StateCheck) string {
	if (c.State != "" || c.Volume == nil) && !slices.Contains(strings.Split(c.State, "|"), st.State) {
		return fmt.Sprintf("%s is %s, not %s", c.Entity, st.State, c.State)
	}
	if c.Volume == nil {
		return ""
	}
	if st.Attributes.Volume == nil {
		return fmt.Sprintf("%s (%s) has no volume, wanted %.0f %%", c.Entity, st.State, *c.Volume)
	}
	if got := *st.Attributes.Volume * 100; math.Abs(got-*c.Volume) > 0.5 {
		return fmt.Sprintf("%s is at %.0f %%, not %.0f %%", c.Entity, got, *c.Volume)
	}
	return ""
}

type TaskCheck struct {
	Contains string `yaml:"contains"`
	// Config are texts the task's automation must hold, case ignored; an
	// entry may give alternatives with "|" (a receiver's field,
	// docs/spec/room-receiver.md, RE-14).
	Config []string `yaml:"config"`
}

// Behaviour checks the turn's trace. An entry is "tool:NAME" (for
// skill_open "tool:skill_open:SKILL"), "thread:TARGET[:STATE]",
// "action:NAME" or "blocked:NAME", matched as a prefix. An entry of Must may
// give alternatives with "|": one of them is enough.
type Behaviour struct {
	Must      []string `yaml:"must"`
	MustNot   []string `yaml:"must_not"`
	MaxRounds int      `yaml:"max_rounds"`
}

// AnswerCheck checks what was said. An entry of Contains may give
// alternatives with "|".
type AnswerCheck struct {
	Contains    []string `yaml:"contains"`
	NotContains []string `yaml:"not_contains"`
}

// RunResult is one run of a scenario.
type RunResult struct {
	Passed   bool         `json:"passed"`
	AnswerOK bool         `json:"answer_ok"`
	Failures []string     `json:"failures,omitempty"`
	Answers  []string     `json:"answer_notes,omitempty"`
	Steps    []StepResult `json:"steps"`
	// serviceError: a step got the eval service's 5xx (the provider is
	// checked again then).
	serviceError bool
}

type StepResult struct {
	Say     string   `json:"say"`
	Text    string   `json:"text"`
	Seconds float64  `json:"seconds"`
	ModelMs int64    `json:"model_ms"`
	Rounds  int      `json:"rounds"`
	Tokens  int      `json:"tokens"`
	Trace   []string `json:"trace"`
}

func (r RunResult) summary() string {
	state := "ok"
	if !r.Passed {
		state = "FAIL " + strings.Join(r.Failures, "; ")
	}
	var times []string
	for _, s := range r.Steps {
		times = append(times, fmt.Sprintf("%.1fs", s.Seconds))
	}
	answer := ""
	if !r.AnswerOK {
		answer = "; answer: " + strings.Join(r.Answers, "; ")
	}
	return fmt.Sprintf("%s (%s)%s", state, strings.Join(times, ", "), answer)
}

func (r *evalRun) runScenario(ctx context.Context, sc Scenario, run int) RunResult {
	var res RunResult
	fail := func(format string, args ...any) { res.Failures = append(res.Failures, fmt.Sprintf(format, args...)) }
	r.answer, r.plans = "", map[string]string{}
	before, err := r.snapshot(ctx, sc)
	if err != nil {
		fail("snapshot: %v", err)
		return res
	}
	defer func() {
		if err := r.restore(ctx, before); err != nil {
			fmt.Printf("  cleanup: %v\n", err)
		}
	}()
	defer func() {
		if err := r.removeRules(ctx, clock.Real()); err != nil {
			fmt.Printf("  cleanup: the rules: %v\n", err)
		}
	}()
	if len(sc.Setup.Persons) > 0 {
		defer func() {
			if err := r.resetPersons(ctx); err != nil {
				fmt.Printf("  cleanup: the person settings: %v\n", err)
			}
		}()
	}
	if err := r.setUp(ctx, sc); err != nil {
		fail("setup: %v", err)
		return res
	}
	conv := fmt.Sprintf("eval-%s-%d-%d", sc.Name, run, time.Now().Unix())
	answerOK := true
	var devices []string
	recordings := false
	defer func() {
		if err := r.cleanKinds(ctx, recordings, devices); err != nil {
			fmt.Printf("  cleanup: %v\n", err)
		}
	}()
	for i, step := range sc.Steps {
		if step.Message != nil || len(step.Devices) > 0 || len(step.Recordings) > 0 {
			started := time.Now()
			var err error
			var what string
			switch {
			case step.Message != nil:
				what = "Nachricht: " + step.Message.Text
				err = r.postMessage(ctx, *step.Message)
			case len(step.Devices) > 0:
				names := make([]string, len(step.Devices))
				for j, d := range step.Devices {
					names[j] = d.Name
				}
				what = "Geräte: " + strings.Join(names, ", ")
				err = r.addDevices(ctx, step.Devices, &devices)
			default:
				recordings = true
				what = "Aufnahmen: " + strings.Join(step.Recordings, ", ")
				err = r.addRecordings(ctx, step.Recordings)
			}
			res.Steps = append(res.Steps, StepResult{Say: what, Seconds: time.Since(started).Seconds()})
			if err != nil {
				fail("step %d: %v", i+1, err)
				break
			}
			continue
		}
		if step.Job != nil {
			started := time.Now()
			err := r.runJob(ctx, *step.Job)
			res.Steps = append(res.Steps, StepResult{Say: "Aufgabe: " + step.Job.Skill + "/" + step.Job.Name,
				Seconds: time.Since(started).Seconds()})
			if err != nil {
				fail("step %d: %v", i+1, err)
				break
			}
			for _, c := range step.Expect.Result {
				if f := r.checkResult(ctx, c); f != "" {
					fail("step %d: %s", i+1, f)
				}
			}
			continue
		}
		from, logErr := logSize(r.agentLog)
		if step.AwaitThread != "" && logErr != nil {
			fail("step %d: the eval service's log: %v", i+1, logErr)
			break
		}
		if step.Mail != nil {
			started := time.Now()
			err := r.sendMail(ctx, *step.Mail)
			if err == nil && step.AwaitThread != "" {
				err = r.awaitThread(ctx, from, step.AwaitThread, clock.Real(), awaitThreadWait)
			}
			res.Steps = append(res.Steps, StepResult{Say: "Mail: " + fillDays(step.Mail.Subject),
				Seconds: time.Since(started).Seconds()})
			if err != nil {
				fail("step %d: %v", i+1, err)
				break
			}
			for _, c := range step.Expect.Result {
				if f := r.checkResult(ctx, c); f != "" {
					fail("step %d: %s", i+1, f)
				}
			}
			continue
		}
		if step.At == "" && step.Channel == "" {
			// The fake Show (testenv/techo5_fake): evals run without hardware.
			step.At = "schlafzimmer"
		}
		// Days relative to today, as in a mail: {{+40}}.
		step.Say = fillDays(step.Say)
		t, err := r.say(ctx, step, conv)
		sr := StepResult{Say: step.Say, Text: t.Text, Seconds: t.Took.Seconds()}
		for _, e := range t.Trace {
			if e.Kind == trace.Round {
				sr.Rounds++
				sr.ModelMs += e.Ms
				sr.Tokens += e.Tokens
			}
			sr.Trace = append(sr.Trace, traceKey(e))
		}
		res.Steps = append(res.Steps, sr)
		if err != nil {
			fail("step %d: %v", i+1, err)
			res.serviceError = res.serviceError || serviceFailed(err)
			break
		}
		limit := voiceLimit
		if step.Channel == "telegram" {
			limit = telegramLimit
		}
		if step.MaxSeconds > 0 {
			limit = time.Duration(step.MaxSeconds * float64(time.Second))
		}
		if t.Took > limit {
			fail("step %d took %.1fs, over %s", i+1, t.Took.Seconds(), limit)
		}
		if step.AwaitThread != "" {
			// The background is measured apart from the answer's time
			// (docs/spec/evals.md, Time).
			if err := r.awaitThread(ctx, from, step.AwaitThread, clock.Real(), awaitThreadWait); err != nil {
				fail("step %d: %v", i+1, err)
				break
			}
		}
		for _, f := range checkBehaviour(step.Expect.Behaviour, sr) {
			fail("step %d: %s", i+1, f)
		}
		r.answer = t.Text
		for _, c := range step.Expect.Result {
			if f := r.checkResult(ctx, c); f != "" {
				fail("step %d: %s", i+1, f)
			}
		}
		for _, f := range checkAnswer(step, t.Text) {
			answerOK = false
			res.Answers = append(res.Answers, fmt.Sprintf("step %d: %s", i+1, f))
		}
	}
	res.Passed = len(res.Failures) == 0
	res.AnswerOK = answerOK
	return res
}

func traceKey(e trace.Event) string {
	switch e.Kind {
	case trace.Thread:
		return "thread:" + e.Name + ":" + e.Detail
	case trace.Round:
		return fmt.Sprintf("round:%s:%dms", e.Name, e.Ms)
	case trace.Tool:
		// Which skill was opened, so a scenario can forbid one.
		var a struct {
			Name string `json:"name"`
		}
		if e.Name == "skill_open" && json.Unmarshal([]byte(e.Detail), &a) == nil && a.Name != "" {
			return "tool:skill_open:" + a.Name
		}
	}
	return e.Kind + ":" + e.Name
}

func checkBehaviour(b Behaviour, s StepResult) []string {
	var out []string
	has := func(want string) bool {
		for _, k := range s.Trace {
			if strings.HasPrefix(k, want) {
				return true
			}
		}
		return false
	}
	for _, m := range b.Must {
		if !slices.ContainsFunc(strings.Split(m, "|"), func(alt string) bool { return has(strings.TrimSpace(alt)) }) {
			out = append(out, "missing "+m)
		}
	}
	for _, m := range b.MustNot {
		if has(m) {
			out = append(out, "must not "+m)
		}
	}
	if b.MaxRounds > 0 && s.Rounds > b.MaxRounds {
		out = append(out, fmt.Sprintf("%d model rounds, at most %d", s.Rounds, b.MaxRounds))
	}
	return out
}

var (
	markdown = regexp.MustCompile("\\*\\*|^#|`|^\\s*[-*] ")
	entityID = regexp.MustCompile(`\b(light|switch|sensor|binary_sensor|calendar|todo|cover|climate|assist_satellite|media_player)\.[a-z0-9_]+`)
)

func checkAnswer(step Step, text string) []string {
	var out []string
	low := strings.ToLower(text)
	for _, c := range step.Expect.Answer.Contains {
		ok := false
		for _, alt := range strings.Split(c, "|") {
			if strings.Contains(low, strings.ToLower(strings.TrimSpace(alt))) {
				ok = true
			}
		}
		if !ok {
			out = append(out, fmt.Sprintf("answer lacks %q", c))
		}
	}
	for _, c := range step.Expect.Answer.NotContains {
		if strings.Contains(low, strings.ToLower(c)) {
			out = append(out, fmt.Sprintf("answer has %q", c))
		}
	}
	if step.Channel != "telegram" {
		for _, line := range strings.Split(text, "\n") {
			if markdown.MatchString(line) {
				out = append(out, "Markdown in a spoken answer")
				break
			}
		}
		if entityID.MatchString(text) {
			out = append(out, "entity id in a spoken answer")
		}
	}
	return out
}

// day turns "+3" into the date three days from today.
func day(rel string) (time.Time, error) {
	n := 0
	if rel != "" {
		v, err := strconv.Atoi(strings.TrimPrefix(rel, "+"))
		if err != nil {
			return time.Time{}, fmt.Errorf("day %q is not like +3", rel)
		}
		n = v
	}
	y, m, d := time.Now().AddDate(0, 0, n).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local), nil
}

type calEvent struct {
	Summary string            `json:"summary"`
	UID     string            `json:"uid"`
	Start   map[string]string `json:"start"`
}

func (r *evalRun) events(ctx context.Context, calendar string, from, to time.Time) ([]calEvent, error) {
	var out []calEvent
	path := fmt.Sprintf("/api/calendars/%s?start=%s&end=%s", calendar,
		url.QueryEscape(from.Format(time.RFC3339)), url.QueryEscape(to.Format(time.RFC3339)))
	err := r.ha(ctx, "GET", path, nil, &out)
	return out, err
}

func (r *evalRun) checkResult(ctx context.Context, c ResultCheck) string {
	switch {
	case c.EventExists != nil, c.CalendarEmpty != nil:
		ec, want := c.EventExists, true
		if ec == nil {
			ec, want = c.CalendarEmpty, false
		}
		d, err := day(ec.Day)
		if err != nil {
			return err.Error()
		}
		evs, err := r.events(ctx, ec.Calendar, d, d.AddDate(0, 0, 1))
		if err != nil {
			return err.Error()
		}
		found := false
		for _, e := range evs {
			start := e.Start["dateTime"]
			if ec.Title != "" && !strings.Contains(strings.ToLower(e.Summary), strings.ToLower(ec.Title)) {
				continue
			}
			if ec.Start != "" && !strings.Contains(start, "T"+ec.Start) {
				continue
			}
			found = true
		}
		if want && !found {
			return fmt.Sprintf("no event %q at %s %s in %s", ec.Title, ec.Day, ec.Start, ec.Calendar)
		}
		if !want && found {
			return fmt.Sprintf("event %q still in %s on %s", ec.Title, ec.Calendar, ec.Day)
		}
	case c.TodoItem != nil:
		items, err := r.todoItems(ctx, c.TodoItem.List)
		if err != nil {
			return err.Error()
		}
		for _, it := range items {
			if !strings.Contains(strings.ToLower(it.Summary), strings.ToLower(c.TodoItem.Contains)) {
				continue
			}
			if c.TodoItem.Not {
				return fmt.Sprintf("%q is still on %s", it.Summary, c.TodoItem.List)
			}
			if c.TodoItem.Status != "" && it.Status != c.TodoItem.Status {
				return fmt.Sprintf("%q is %s, not %s", it.Summary, it.Status, c.TodoItem.Status)
			}
			if c.TodoItem.Due != "" {
				d, err := day(c.TodoItem.Due)
				if err != nil {
					return err.Error()
				}
				if !strings.HasPrefix(it.Due, d.Format("2006-01-02")) {
					return fmt.Sprintf("%q is due %q, not %s", it.Summary, it.Due, d.Format("2006-01-02"))
				}
			}
			return ""
		}
		if c.TodoItem.Not {
			return ""
		}
		return fmt.Sprintf("no item %q on %s", c.TodoItem.Contains, c.TodoItem.List)
	case c.AlarmSet != nil:
		alarms, err := r.alarms(ctx, c.AlarmSet.Device)
		if err != nil {
			return err.Error()
		}
		found := false
		for _, a := range alarms {
			if a.Time == c.AlarmSet.Time {
				found = true
			}
		}
		if found == c.AlarmSet.Not {
			if c.AlarmSet.Not {
				return fmt.Sprintf("an alarm at %s is still on %s", c.AlarmSet.Time, c.AlarmSet.Device)
			}
			return fmt.Sprintf("no alarm at %s on %s", c.AlarmSet.Time, c.AlarmSet.Device)
		}
	case c.MiraAlarm != nil:
		alarms, err := r.miraAlarms(ctx)
		if err != nil {
			return err.Error()
		}
		found := false
		for _, a := range alarms {
			if a.time == c.MiraAlarm.Time && (c.MiraAlarm.Days == "" || a.days == c.MiraAlarm.Days) {
				found = true
			}
		}
		if found == c.MiraAlarm.Not {
			if c.MiraAlarm.Not {
				return fmt.Sprintf("Mira still has an alarm at %s", c.MiraAlarm.Time)
			}
			return fmt.Sprintf("Mira has no alarm at %s %s (has %v)", c.MiraAlarm.Time, c.MiraAlarm.Days, alarms)
		}
	case c.FactSaved != nil:
		var mem struct {
			Memories []struct {
				Owner string `json:"owner"`
				Facts []struct {
					Text     string `json:"text"`
					Presumed bool   `json:"presumed"`
				} `json:"facts"`
			} `json:"memories"`
		}
		if err := r.agent(ctx, "GET", "/v1/ui/memory", nil, &mem); err != nil {
			return err.Error()
		}
		fc := c.FactSaved
		var all []string
		for _, m := range mem.Memories {
			if m.Owner != fc.Owner {
				continue
			}
			for _, f := range m.Facts {
				all = append(all, f.Text)
				if !containsOne(f.Text, fc.Contains) || (fc.Presumed != nil && *fc.Presumed != f.Presumed) {
					continue
				}
				if fc.Not {
					return fmt.Sprintf("a fact like %q in the memory of %s, want none: %q", fc.Contains, fc.Owner, f.Text)
				}
				return ""
			}
		}
		if fc.Not {
			return ""
		}
		kind := ""
		if fc.Presumed != nil {
			kind = map[bool]string{true: " (presumed)", false: " (certain)"}[*fc.Presumed]
		}
		return fmt.Sprintf("no fact %q%s in the memory of %s (has: %s)", fc.Contains, kind, fc.Owner, strings.Join(all, "; "))
	case c.TalkingPoint != nil:
		var tps struct {
			Persons []struct {
				Person        string `json:"person"`
				TalkingPoints []struct {
					Line   string `json:"line"`
					Source string `json:"source"`
				} `json:"talking_points"`
			} `json:"persons"`
		}
		if err := r.agent(ctx, "GET", "/v1/ui/talking-points", nil, &tps); err != nil {
			return err.Error()
		}
		tc := c.TalkingPoint
		var lines []string
		for _, p := range tps.Persons {
			if p.Person != tc.Owner {
				continue
			}
			for _, tp := range p.TalkingPoints {
				lines = append(lines, tp.Line)
				if (tc.Contains == "" || containsOne(tp.Line, tc.Contains)) && (tc.Source == "" || tc.Source == tp.Source) {
					if tc.Not {
						return fmt.Sprintf("a talking point like %q of %s, want none: %q", tc.Contains, tc.Owner, tp.Line)
					}
					return ""
				}
			}
		}
		if tc.Not {
			return ""
		}
		return fmt.Sprintf("no talking point %q of %s (has: %s)", tc.Contains, tc.Owner, strings.Join(lines, "; "))
	case c.MessageFor != nil:
		var msgs struct {
			Items []map[string]any `json:"items"`
		}
		if err := r.agent(ctx, "GET", "/v1/ui/messages", nil, &msgs); err != nil {
			return err.Error()
		}
		return findMessage(msgs.Items, *c.MessageFor)
	case c.EntityState != nil:
		var st entityState
		if err := r.ha(ctx, "GET", "/api/states/"+c.EntityState.Entity, nil, &st); err != nil {
			return err.Error()
		}
		return findState(st, *c.EntityState)
	case c.TaskExists != nil:
		var tpl string
		if err := r.ha(ctx, "POST", "/api/template", map[string]any{"template": `{% for e in label_entities('mira') %}{{ state_attr(e, 'friendly_name') }};{% endfor %}`}, &tpl); err != nil {
			return err.Error()
		}
		if !strings.Contains(strings.ToLower(tpl), strings.ToLower(c.TaskExists.Contains)) {
			return fmt.Sprintf("no task like %q (have %s)", c.TaskExists.Contains, tpl)
		}
		if len(c.TaskExists.Config) > 0 {
			return r.checkTaskConfig(ctx, *c.TaskExists)
		}
	case c.Plan != nil:
		return r.checkPlan(ctx, *c.Plan)
	case c.NoMessage != nil:
		return r.checkNoMessage(ctx, *c.NoMessage)
	case c.RoutineKept != nil:
		return checkRoutineKept(r.jobLines, *c.RoutineKept)
	case c.RoutineTask != nil:
		return r.checkRoutineTask(ctx, *c.RoutineTask)
	case c.ReweBasket != nil, c.ReweOrders != nil:
		if r.rewe == nil {
			return "no korb in this run"
		}
		if c.ReweBasket != nil {
			return r.rewe.checkBasket(ctx, *c.ReweBasket)
		}
		return r.rewe.checkOrders(ctx, *c.ReweOrders)
	case c.RemoteReceived != nil:
		var got []struct {
			Kind string `json:"kind"`
			Text string `json:"text"`
		}
		if err := r.call(ctx, "GET", a2aFakeURL+"/fake/received", "", nil, &got); err != nil {
			return "the fake A2A agent: " + err.Error()
		}
		var texts []string
		for _, g := range got {
			if g.Kind != "SendMessage" && g.Kind != "SendStreamingMessage" {
				continue
			}
			if strings.Contains(strings.ToLower(g.Text), strings.ToLower(c.RemoteReceived.Contains)) {
				return ""
			}
			texts = append(texts, fmt.Sprintf("%q", g.Text))
		}
		return fmt.Sprintf("the fake A2A agent received no message with %q (got %d: %s)", c.RemoteReceived.Contains,
			len(texts), strings.Join(texts, ", "))
	case c.GitHubPosted != nil:
		return r.checkGitHub(ctx, *c.GitHubPosted, true)
	case c.GitHubNotPosted != nil:
		return r.checkGitHub(ctx, *c.GitHubNotPosted, false)
	case c.ThreadField != nil:
		return r.checkThreadField(ctx, *c.ThreadField)
	case c.RuleSaved != nil:
		return checkRule(r.hooksDir, *c.RuleSaved)
	default:
		return "empty result check"
	}
	return ""
}
