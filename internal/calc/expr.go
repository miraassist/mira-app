package calc

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
)

// maxExpr bounds an expression's length; with it the work of reading one
// is bounded too.
const maxExpr = 500

// EvalError is why an expression cannot be worked out; the tool says it
// in the turn's language.
type EvalError struct {
	Kind string // tooLong, notAllowed, notNumber, missing, unclosed, divZero, tooLarge
	At   int    // the position (from 1) for notAllowed and notNumber
	Rest string // what stands there, cut
}

func (e *EvalError) Error() string { return e.reason(i18n.Pick(catalog, i18n.EN)) }

func (e *EvalError) reason(t texts) string {
	switch e.Kind {
	case "tooLong":
		return fmt.Sprintf(t.eTooLong, maxExpr)
	case "notAllowed":
		return fmt.Sprintf(t.eNotAllowed, e.Rest, e.At)
	case "notNumber":
		return fmt.Sprintf(t.eNotNumber, e.Rest, e.At)
	case "missing":
		return t.eMissing
	case "unclosed":
		return t.eUnclosed
	case "divZero":
		return t.eDivZero
	}
	return t.eTooLarge
}

// Eval works out an arithmetic expression (docs/spec/calculating.md,
// decision 10): numbers with a point or a comma as the decimal mark,
// + - * / % (the remainder) ** and parentheses, a sign before a number or a
// parenthesis. Nothing else is read: a name or a function is an error.
func Eval(expr string) (float64, error) {
	if len(expr) > maxExpr {
		return 0, &EvalError{Kind: "tooLong"}
	}
	p := &parser{s: expr}
	v, err := p.sum()
	if err != nil {
		return 0, err
	}
	p.space()
	if p.i < len(p.s) {
		return 0, &EvalError{Kind: "notAllowed", At: p.i + 1, Rest: p.rest()}
	}
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, &EvalError{Kind: "tooLarge"}
	}
	return v, nil
}

type parser struct {
	s string
	i int
}

func (p *parser) space() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t') {
		p.i++
	}
}

// rest is what is left, cut for an error.
func (p *parser) rest() string {
	r := []rune(p.s[p.i:])
	if len(r) > 10 {
		r = r[:10]
	}
	return string(r)
}

// sum: product (("+" | "-") product)*
func (p *parser) sum() (float64, error) {
	v, err := p.product()
	for err == nil {
		p.space()
		if p.i >= len(p.s) || (p.s[p.i] != '+' && p.s[p.i] != '-') {
			return v, nil
		}
		op := p.s[p.i]
		p.i++
		var w float64
		if w, err = p.product(); err == nil {
			if op == '+' {
				v += w
			} else {
				v -= w
			}
		}
	}
	return 0, err
}

// product: unary (("*" | "/" | "%") unary)*; "**" belongs to power.
func (p *parser) product() (float64, error) {
	v, err := p.unary()
	for err == nil {
		p.space()
		if p.i >= len(p.s) || strings.HasPrefix(p.s[p.i:], "**") || !strings.ContainsRune("*/%", rune(p.s[p.i])) {
			return v, nil
		}
		op := p.s[p.i]
		p.i++
		var w float64
		if w, err = p.unary(); err != nil {
			break
		}
		switch {
		case op == '*':
			v *= w
		case w == 0:
			return 0, &EvalError{Kind: "divZero"}
		case op == '/':
			v /= w
		default:
			v = math.Mod(v, w)
		}
	}
	return 0, err
}

// unary: ("-" | "+") unary | power; -2 ** 2 is -4, as in Python.
func (p *parser) unary() (float64, error) {
	p.space()
	if p.i < len(p.s) && (p.s[p.i] == '-' || p.s[p.i] == '+') {
		neg := p.s[p.i] == '-'
		p.i++
		v, err := p.unary()
		if neg {
			v = -v
		}
		return v, err
	}
	return p.power()
}

// power: primary ("**" unary)?, from the right: 2 ** 3 ** 2 is 2 ** 9.
func (p *parser) power() (float64, error) {
	v, err := p.primary()
	if err != nil {
		return 0, err
	}
	p.space()
	if !strings.HasPrefix(p.s[p.i:], "**") {
		return v, nil
	}
	p.i += 2
	w, err := p.unary()
	if err != nil {
		return 0, err
	}
	return math.Pow(v, w), nil
}

// primary: a number | "(" sum ")"
func (p *parser) primary() (float64, error) {
	p.space()
	if p.i >= len(p.s) {
		return 0, &EvalError{Kind: "missing"}
	}
	if p.s[p.i] == '(' {
		p.i++
		v, err := p.sum()
		if err != nil {
			return 0, err
		}
		p.space()
		if p.i >= len(p.s) || p.s[p.i] != ')' {
			return 0, &EvalError{Kind: "unclosed"}
		}
		p.i++
		return v, nil
	}
	start, mark := p.i, false
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c >= '0' && c <= '9' {
			p.i++
			continue
		}
		if (c == '.' || c == ',') && !mark {
			mark = true
			p.i++
			continue
		}
		break
	}
	num := strings.Replace(p.s[start:p.i], ",", ".", 1)
	if num == "" || num == "." {
		p.i = start
		return 0, &EvalError{Kind: "notNumber", At: start + 1, Rest: p.rest()}
	}
	return strconv.ParseFloat(num, 64)
}

// Format is a result rounded to 10 significant digits, without an
// exponent, with a comma in German.
func Format(v float64, comma bool) string {
	r, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'g', 10, 64), 64)
	if r == 0 {
		r = 0 // no "-0"
	}
	s := strconv.FormatFloat(r, 'f', -1, 64)
	if comma {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}
