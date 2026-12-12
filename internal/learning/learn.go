package learning

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
)

// The learning run (docs/spec/getting-to-know.md, decisions 7, 12 to 18):
// per person with new rows in the learning log, one isolated agent
// (memory.learn) answers JSON; the code checks it and writes what holds in
// one transaction.

// MaxPresumedADay bounds Mira's new presumptions per person and day
// (decision 14): against noise, which comes from conclusions.
const MaxPresumedADay = 5

// SourceLearning is the source of the facts a learning run keeps.
const SourceLearning = "learning"

// Asker asks the agent memory.learn one question and gives its JSON answer
// with the run's call id, so the refused parts can go onto the run.
type Asker interface {
	AskRun(ctx context.Context, system, instruction string, schema json.RawMessage) (text, callID string, err error)
}

// Learner runs the learning.
type Learner struct {
	Store *store.Store
	Ask   Asker
	// Step puts what the code refused onto the agent's run (the tab
	// Agenten, decision 27); nil: only the log line.
	Step func(ctx context.Context, callID, kind string, body json.RawMessage) error
	Now  func() time.Time
	Loc  *time.Location
	Lang i18n.Lang
	// Name names a person for the instruction.
	Name func(person string) string
	Log  *slog.Logger
}

// answer is what memory.learn returns.
type answer struct {
	Said []struct {
		Text string `json:"text"`
		Row  int64  `json:"row"`
	} `json:"said"`
	Presumptions []struct {
		Text string `json:"text"`
	} `json:"presumptions"`
	Drop    []string `json:"drop"`
	Confirm []struct {
		ID  string `json:"id"`
		Row int64  `json:"row"`
	} `json:"confirm"`
	TalkingPoints []struct {
		Line string `json:"line"`
		Day  string `json:"day"`
	} `json:"talking_points"`
	Curiosity []struct {
		Line string `json:"line"`
	} `json:"curiosity"`
}

var answerSchema = json.RawMessage(`{"type":"object","properties":{
"said":{"type":"array","items":{"type":"object","properties":{"text":{"type":"string"},"row":{"type":"integer"}},"required":["text","row"]}},
"presumptions":{"type":"array","items":{"type":"object","properties":{"text":{"type":"string"}},"required":["text"]}},
"drop":{"type":"array","items":{"type":"string"}},
"confirm":{"type":"array","items":{"type":"object","properties":{"id":{"type":"string"},"row":{"type":"integer"}},"required":["id","row"]}},
"talking_points":{"type":"array","items":{"type":"object","properties":{"line":{"type":"string"},"day":{"type":"string"}},"required":["line","day"]}},
"curiosity":{"type":"array","items":{"type":"object","properties":{"line":{"type":"string"}},"required":["line"]}}},
"required":["said","presumptions","drop","confirm","talking_points","curiosity"]}`)

// Refused is one part of an answer the code left out, and why.
type Refused struct {
	Part   string `json:"part"`
	Text   string `json:"text"`
	Reason string `json:"reason"`
}

// Result is what one run kept and left out.
type Result struct {
	Said, Presumed, Dropped, Confirmed, TalkingPoints, Curiosity int
	Refused                                                      []Refused
}

func (r Result) String() string {
	return fmt.Sprintf("%d gesagt, %d Vermutungen, %d verworfen, %d bestätigt, %d Gesprächspunkte, %d Neugierfragen, %d abgelehnt",
		r.Said, r.Presumed, r.Dropped, r.Confirmed, r.TalkingPoints, r.Curiosity, len(r.Refused))
}

// Hour is the hourly learning (decision 12): one run per person with rows in
// the log. A person whose run fails keeps their rows for the next hour; the
// others go on. It says what came of it, for the job's result.
func (l *Learner) Hour(ctx context.Context) (string, error) {
	rows, err := l.Store.LearningRows(ctx, "")
	if err != nil {
		return "", fmt.Errorf("read the learning log: %w", err)
	}
	if len(rows) == 0 {
		return "nichts Neues", nil
	}
	byPerson := map[string][]store.LearningRow{}
	var persons []string
	for _, r := range rows {
		if _, ok := byPerson[r.Person]; !ok {
			persons = append(persons, r.Person)
		}
		byPerson[r.Person] = append(byPerson[r.Person], r)
	}
	var lines []string
	var errs []error
	for _, p := range persons {
		res, err := l.run(ctx, p, byPerson[p])
		if err != nil {
			l.Log.Warn("learning run failed; its rows stay for the next hour", "person", p, "rows", len(byPerson[p]), "error", err)
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			continue
		}
		lines = append(lines, p+": "+res.String())
	}
	return strings.Join(lines, "; "), errors.Join(errs...)
}

// First is the run right after switching on (decision 13): no log yet, only
// what Mira knows; it keeps one curiosity question, due at once.
func (l *Learner) First(ctx context.Context, person string) error {
	off, err := l.Store.LearningOff(ctx, person)
	if err != nil {
		return err
	}
	if off {
		return l.Store.SetFirstRunDone(ctx, person)
	}
	if _, err := l.run(ctx, person, nil); err != nil {
		return err
	}
	return l.Store.SetFirstRunDone(ctx, person)
}

// run is one learning run for one person.
func (l *Learner) run(ctx context.Context, person string, rows []store.LearningRow) (Result, error) {
	now := l.Now().In(l.Loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, l.Loc)
	facts, err := l.Store.AllFacts(ctx, person)
	if err != nil {
		return Result{}, fmt.Errorf("read the facts: %w", err)
	}
	profile, _, err := l.Store.Profile(ctx, person)
	if err != nil {
		return Result{}, fmt.Errorf("read the profile: %w", err)
	}
	presumed, err := l.Store.PresumedSince(ctx, person, today)
	if err != nil {
		return Result{}, err
	}
	curious, err := l.Store.CuriositySince(ctx, person, today)
	if err != nil {
		return Result{}, err
	}
	quiet, err := l.Store.PersonQuiet(ctx, person)
	if err != nil {
		return Result{}, err
	}
	t := i18n.Pick(catalog, l.Lang)
	raw, callID, err := l.Ask.AskRun(ctx, t.system, l.instruction(person, now, facts, profile, rows,
		max(0, MaxPresumedADay-presumed), curious == 0), answerSchema)
	if err != nil {
		return Result{}, err
	}
	var a answer
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return Result{}, fmt.Errorf("the answer is no JSON of the learning run: %q: %w", excerpt.Of(raw), err)
	}
	learned, res := l.check(person, now, today, a, facts, rows, presumed, curious, quiet)
	if err := l.Store.ApplyLearned(ctx, learned); err != nil {
		return Result{}, fmt.Errorf("write what was learned: %w", err)
	}
	if len(res.Refused) > 0 {
		for _, r := range res.Refused {
			l.Log.Info("learning run: a part refused", "person", person, "part", r.Part, "text", excerpt.Of(r.Text), "reason", r.Reason)
		}
		if l.Step != nil && callID != "" {
			body, _ := json.Marshal(map[string]any{"refused": res.Refused})
			if err := l.Step(ctx, callID, "refused", body); err != nil {
				l.Log.Warn("learning run: the refused parts are not on the run; they are in the log", "person", person, "error", err)
			}
		}
	}
	l.Log.Info("learning run", "person", person, "rows", len(rows), "result", res.String())
	return res, nil
}

// check keeps what holds of an answer (decision 14) and names the rest.
func (l *Learner) check(person string, now, today time.Time, a answer, facts []store.Fact, rows []store.LearningRow,
	presumedToday, curiousToday int, quiet bool) (store.Learned, Result) {
	learned := store.Learned{Person: person}
	var res Result
	refuse := func(part, text, reason string) {
		res.Refused = append(res.Refused, Refused{Part: part, Text: text, Reason: reason})
	}
	known := map[string]bool{}
	mine := map[string]bool{}
	for _, f := range facts {
		known[key(f.Text)] = true
		if f.Presumed() && f.Author == store.AuthorMira {
			mine[f.ID] = true
		}
	}
	read := map[int64]bool{}
	for _, r := range rows {
		read[r.ID] = true
		learned.ReadRows = append(learned.ReadRows, r.ID)
	}
	newFact := func(part, text, author, certainty string) bool {
		text = strings.TrimSpace(text)
		switch {
		case text == "":
			refuse(part, text, "empty")
			return false
		case known[key(text)]:
			refuse(part, text, "already a fact of the person")
			return false
		}
		known[key(text)] = true
		learned.Facts = append(learned.Facts, store.Fact{ID: ulid.Make().String(), Text: text, Author: author,
			Certainty: certainty, Source: SourceLearning})
		return true
	}
	for _, s := range a.Said {
		if !read[s.Row] {
			refuse("said", s.Text, fmt.Sprintf("row %d is not one of this run's rows of the person", s.Row))
			continue
		}
		if newFact("said", s.Text, person, store.CertaintyCertain) {
			res.Said++
		}
	}
	for _, p := range a.Presumptions {
		if presumedToday+res.Presumed >= MaxPresumedADay {
			refuse("presumption", p.Text, fmt.Sprintf("more than %d presumptions today", MaxPresumedADay))
			continue
		}
		if newFact("presumption", p.Text, store.AuthorMira, store.CertaintyPresumed) {
			res.Presumed++
		}
	}
	for _, id := range a.Drop {
		if !mine[id] {
			refuse("drop", id, "not one of Mira's presumptions of the person")
			continue
		}
		learned.Drop = append(learned.Drop, id)
		res.Dropped++
	}
	for _, c := range a.Confirm {
		switch {
		case !mine[c.ID]:
			refuse("confirm", c.ID, "not one of Mira's presumptions of the person")
		case !read[c.Row]:
			refuse("confirm", c.ID, fmt.Sprintf("row %d is not one of this run's rows of the person", c.Row))
		case slices.Contains(learned.Drop, c.ID):
			refuse("confirm", c.ID, "dropped in the same answer")
		default:
			learned.Confirm = append(learned.Confirm, c.ID)
			res.Confirmed++
		}
	}
	end := func(d time.Time) time.Time { return d.Add(24*time.Hour - time.Second) }
	for _, tp := range a.TalkingPoints {
		line := strings.TrimSpace(tp.Line)
		day, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(tp.Day), l.Loc)
		switch {
		case quiet:
			refuse("talking_point", line, "the person switched talking points quiet")
		case line == "":
			refuse("talking_point", line, "empty")
		case err != nil:
			refuse("talking_point", line, fmt.Sprintf("the day %q is not a date", tp.Day))
		case day.Before(today):
			refuse("talking_point", line, "the day is past")
		default:
			learned.TalkingPoints = append(learned.TalkingPoints, store.TalkingPoint{ID: ulid.Make().String(), Line: line,
				Source: store.TalkingPointTold, About: day.Format("2006-01-02"), From: day.AddDate(0, 0, 1), Until: end(day.AddDate(0, 0, 3))})
			res.TalkingPoints++
		}
	}
	for i, c := range a.Curiosity {
		line := strings.TrimSpace(c.Line)
		switch {
		case quiet:
			refuse("curiosity", line, "the person switched talking points quiet")
		case line == "":
			refuse("curiosity", line, "empty")
		case curiousToday > 0 || i > 0:
			refuse("curiosity", line, "a curiosity question was kept today already")
		default:
			learned.TalkingPoints = append(learned.TalkingPoints, store.TalkingPoint{ID: ulid.Make().String(), Line: line,
				Source: store.TalkingPointCuriosity, From: now, Until: end(today.AddDate(0, 0, 3))})
			res.Curiosity++
		}
	}
	return learned, res
}

// key compares facts: without case, extra spaces and a final full stop.
func key(text string) string {
	return strings.TrimSuffix(strings.ToLower(strings.Join(strings.Fields(text), " ")), ".")
}

// instruction is what memory.learn reads: what Mira knows of the person, the
// rows, and what to answer.
func (l *Learner) instruction(person string, now time.Time, facts []store.Fact, profile string, rows []store.LearningRow,
	presumptionsLeft int, curiosityAllowed bool) string {
	t := i18n.Pick(catalog, l.Lang)
	name := person
	if l.Name != nil {
		if n := l.Name(person); n != "" {
			name = n
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, t.head, name, i18n.FormatDate(l.Lang, now))
	b.WriteString(t.knows)
	if len(facts) == 0 {
		b.WriteString(t.nothing)
	}
	for _, f := range facts {
		switch {
		case f.Presumed():
			fmt.Fprintf(&b, "- [%s] %s%s\n", f.ID, t.presumed, oneLine(f.Text))
		default:
			fmt.Fprintf(&b, "- [%s] %s\n", f.ID, oneLine(f.Text))
		}
	}
	if strings.TrimSpace(profile) != "" {
		b.WriteString(t.profile)
		b.WriteString(strings.TrimSpace(profile))
		b.WriteString("\n")
	}
	if len(rows) == 0 {
		b.WriteString(t.noRows)
	} else {
		b.WriteString(t.rows)
		for _, r := range rows {
			if r.Source == store.LearningSourceThread {
				fmt.Fprintf(&b, "[%d] %s %s%s\n", r.ID, r.At.In(l.Loc).Format("2006-01-02 15:04"), t.thread, oneLine(r.Said))
				continue
			}
			fmt.Fprintf(&b, "[%d] %s %s: %s → %s\n", r.ID, r.At.In(l.Loc).Format("2006-01-02 15:04"), r.Channel,
				quote(r.Said), quote(r.Answer))
			if strings.TrimSpace(r.Did) != "" {
				fmt.Fprintf(&b, "    %s%s\n", t.did, oneLine(r.Did))
			}
		}
	}
	curiosity := t.curiosityNo
	if curiosityAllowed {
		curiosity = t.curiosityYes
	}
	if len(rows) == 0 {
		fmt.Fprintf(&b, t.firstTask, name, curiosity)
	} else {
		fmt.Fprintf(&b, t.task, name, presumptionsLeft, curiosity)
	}
	return b.String()
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func quote(s string) string { return "„" + oneLine(s) + "“" }
