// Package calc is the calculator calculate (docs/spec/calculating.md): the
// arithmetic and the dates of a person's question, worked out in code
// instead of in the model's head.
package calc

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/when"
)

// Tool is the calculator's name.
const Tool = "calculate"

type Options struct {
	Lang     i18n.Lang // the house's language, when the turn names none
	Clock    clock.Clock
	Location *time.Location
}

type Calc struct{ opts Options }

func New(opts Options) *Calc {
	if opts.Location == nil {
		opts.Location = time.Local
	}
	opts.Clock = clock.Or(opts.Clock)
	return &Calc{opts: opts}
}

// Tool is calculate. It only reads.
// Its texts follow the turn's language (docs/spec/i18n.md, step 5).
func (c *Calc) Tool() tools.InternalTool {
	describe := func(l i18n.Lang) string { return i18n.Pick(catalog, l).desc }
	schema := func(l i18n.Lang) string {
		t := i18n.Pick(catalog, l)
		return fmt.Sprintf(`{"type":"object","properties":{"kind":{"type":"string","enum":["expression","days"],"description":%q},"expression":{"type":"string","description":%q},"from":{"type":"string","description":%q},"to":{"type":"string","description":%q},"add":{"type":"integer","description":%q}},"required":["kind"]}`,
			t.pKind, t.pExpr, t.pFrom, t.pTo, t.pAdd)
	}
	return tools.InternalTool{
		Name: Tool, Description: describe(c.opts.Lang), ReadOnly: true,
		Schema: schema(c.opts.Lang), DescribeIn: describe, SchemaIn: schema,
		Run: c.run,
	}
}

type input struct {
	Kind       string `json:"kind"`
	Expression string `json:"expression"`
	From       string `json:"from"`
	To         string `json:"to"`
	Add        *int   `json:"add"`
}

func (c *Calc) run(ctx context.Context, inv tools.Invocation) (string, error) {
	l := i18n.In(ctx, c.opts.Lang)
	t := i18n.Pick(catalog, l)
	var in input
	if err := tools.ParseArgs(inv, &in); err != nil {
		return "", err
	}
	switch in.Kind {
	case "expression":
		return c.expression(t, l, strings.TrimSpace(in.Expression))
	case "days":
		return c.days(t, l, in)
	}
	return "", fmt.Errorf(t.badKind, in.Kind)
}

func (c *Calc) expression(t texts, l i18n.Lang, expr string) (string, error) {
	if expr == "" {
		return "", errors.New(t.noExpr)
	}
	v, err := Eval(expr)
	var e *EvalError
	if errors.As(err, &e) {
		return "", fmt.Errorf(t.badExpr, expr, e.reason(t))
	}
	if err != nil { // strconv's error of a number read
		return "", fmt.Errorf(t.badExpr, expr, err)
	}
	return fmt.Sprintf("%s = %s", expr, Format(v, l != i18n.EN)), nil
}

// isTime: the expression is a time expression, not a day expression.
func isTime(s string) bool {
	s = strings.ToLower(strings.ReplaceAll(s, " ", ""))
	return strings.Contains(s, ":") || (strings.HasPrefix(s, "+") && (strings.HasSuffix(s, "m") || strings.HasSuffix(s, "h")))
}

func (c *Calc) days(t texts, l i18n.Lang, in input) (string, error) {
	from, to := strings.TrimSpace(in.From), strings.TrimSpace(in.To)
	if to != "" && in.Add != nil {
		return "", errors.New(t.toAndAdd)
	}
	now := c.opts.Clock.Now().In(c.opts.Location)
	if isTime(from) || isTime(to) {
		if in.Add != nil {
			return "", errors.New(t.timeAndAdd)
		}
		if to == "" {
			return "", errors.New(t.timeNoTo)
		}
		return c.between(t, l, now, from, to)
	}
	start, err := c.day(l, from, now)
	if err != nil {
		return "", err
	}
	switch {
	case to != "":
		end, err := c.day(l, to, now)
		if err != nil {
			return "", err
		}
		n := daysBetween(start, end)
		if n < 0 {
			return fmt.Sprintf(t.before, t.day(end), t.span(-n), t.day(start)), nil
		}
		return fmt.Sprintf(t.until, t.day(start), t.day(end), t.span(n)), nil
	case in.Add != nil:
		return fmt.Sprintf(t.added, t.day(start), *in.Add, t.day(start.AddDate(0, 0, *in.Add))), nil
	}
	return fmt.Sprintf(t.weekday, start.Format(time.DateOnly), t.weekdays[start.Weekday()]), nil
}

// day reads a day expression; empty is today.
func (c *Calc) day(l i18n.Lang, expr string, now time.Time) (time.Time, error) {
	if expr == "" {
		expr = "heute"
	}
	d, err := when.Day(expr, now, c.opts.Location)
	return d, localized(l, err)
}

// between is the hours and minutes from one time to another (decision 13).
func (c *Calc) between(t texts, l i18n.Lang, now time.Time, fromS, toS string) (string, error) {
	from, fromName := now, fmt.Sprintf(t.now, now.Format("15:04"))
	if fromS != "" {
		f, err := when.Moment(fromS, now, c.opts.Location)
		if err != nil {
			return "", localized(l, err)
		}
		from, fromName = f, t.moment(f, now)
	}
	to, err := when.Moment(toS, now, c.opts.Location)
	if err != nil {
		return "", localized(l, err)
	}
	d := to.Sub(from)
	if d < 0 {
		if fromS == "" {
			return fmt.Sprintf(t.passed, t.moment(to, now), t.duration(-d)), nil
		}
		return fmt.Sprintf(t.before, t.moment(to, now), t.duration(-d), fromName), nil
	}
	return fmt.Sprintf(t.until, fromName, t.moment(to, now), t.duration(d)), nil
}

// localized is a day or time not understood in the turn's language.
func localized(l i18n.Lang, err error) error {
	var e *when.Error
	if errors.As(err, &e) {
		return errors.New(e.Message(l))
	}
	return err
}

// daysBetween counts calendar days, also across a change of summer time.
func daysBetween(a, b time.Time) int {
	da := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	db := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(math.Round(db.Sub(da).Hours() / 24))
}
