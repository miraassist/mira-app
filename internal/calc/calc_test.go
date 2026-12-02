package calc

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/tools"
)

func berlin(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// calcAt is the calculator at a fixed time in Berlin.
func calcAt(t *testing.T, now time.Time) tools.InternalTool {
	return New(Options{Lang: i18n.DE, Clock: clock.NewFake(now), Location: now.Location()}).Tool()
}

func call(t *testing.T, tl tools.InternalTool, ctx context.Context, args map[string]any) (string, error) {
	t.Helper()
	raw, _ := json.Marshal(args)
	return tl.Run(ctx, tools.Invocation{Name: Tool, Args: raw})
}

func want(t *testing.T, tl tools.InternalTool, args map[string]any, sub ...string) {
	t.Helper()
	out, err := call(t, tl, context.Background(), args)
	if err != nil {
		t.Errorf("%v: %v", args, err)
		return
	}
	for _, s := range sub {
		if !strings.Contains(out, s) {
			t.Errorf("%v answered %q, want %q in it", args, out, s)
		}
	}
}

func wantErr(t *testing.T, tl tools.InternalTool, args map[string]any, sub ...string) {
	t.Helper()
	out, err := call(t, tl, context.Background(), args)
	if err == nil {
		t.Errorf("%v answered %q, want an error", args, out)
		return
	}
	for _, s := range sub {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("%v: error %q, want %q in it", args, err, s)
		}
	}
}

func tuesday(t *testing.T) time.Time { return time.Date(2026, 12, 1, 15, 25, 0, 0, berlin(t)) }

func TestRC10_AnExpressionIsWorkedOut(t *testing.T) {
	tl := calcAt(t, tuesday(t))
	want(t, tl, map[string]any{"kind": "expression", "expression": "230 * 17 / 100"}, "230 * 17 / 100 = 39,1")
	want(t, tl, map[string]any{"kind": "expression", "expression": " 1,5 + 2,25 "}, "1,5 + 2,25 = 3,75")
	for expr, res := range map[string]float64{
		"2 ** 10": 1024, "2 ** 3 ** 2": 512, "-2 ** 2": -4, "(1 + 2) * 3": 9, "7 % 3": 1, "10 - 2 - 3": 5,
		"2 ** 0.5 * 2 ** 0.5": 2.0000000000000004, "-(3)": -3, "1/4": 0.25, "100 / 3": 33.333333333333336,
	} {
		got, err := Eval(expr)
		if err != nil || got != res {
			t.Errorf("Eval(%q) = %v, %v; want %v", expr, got, err, res)
		}
	}
	for v, s := range map[float64]string{100.0 / 3: "33,33333333", 2.0000000000000004: "2", 1e20: "100000000000000000000", math.Copysign(0, -1): "0", 0.1 + 0.2: "0,3"} {
		if got := Format(v, true); got != s {
			t.Errorf("Format(%v) = %q, want %q", v, got, s)
		}
	}
	if got := Format(39.1, false); got != "39.1" {
		t.Errorf("English Format = %q", got)
	}
	en, _ := call(t, tl, i18n.WithLang(context.Background(), i18n.EN), map[string]any{"kind": "expression", "expression": "1,5 * 2"})
	if en != "1,5 * 2 = 3" {
		t.Errorf("English answer %q", en)
	}
}

func TestRC11_AnExpressionWithANameDoesNotRun(t *testing.T) {
	tl := calcAt(t, tuesday(t))
	for _, expr := range []string{"print(1)", "x + 1", "2 ^ 3", "1 + ", "(1 + 2", "1.2.3", "1 2", strings.Repeat("1+", 300) + "1"} {
		wantErr(t, tl, map[string]any{"kind": "expression", "expression": expr}, "Erlaubt sind Zahlen")
	}
	wantErr(t, tl, map[string]any{"kind": "expression", "expression": "print(1)"}, `"print(1)"`, "keine Zahl")
	wantErr(t, tl, map[string]any{"kind": "expression", "expression": "1 + x"}, `"x" an Stelle 5 ist keine Zahl`)
	wantErr(t, tl, map[string]any{"kind": "expression", "expression": "1 2"}, `"2" an Stelle 3 ist nicht erlaubt`)
	wantErr(t, tl, map[string]any{"kind": "expression"}, "expression ist leer")
	wantErr(t, tl, map[string]any{"kind": "wurzel"}, `kind "wurzel"`)
}

func TestRC12_DivisionByZeroIsAnErrorNamingTheExpression(t *testing.T) {
	tl := calcAt(t, tuesday(t))
	wantErr(t, tl, map[string]any{"kind": "expression", "expression": "1 / 0"}, `"1 / 0"`, "Division durch null")
	wantErr(t, tl, map[string]any{"kind": "expression", "expression": "5 % 0"}, "Division durch null")
	wantErr(t, tl, map[string]any{"kind": "expression", "expression": "10 ** 400"}, `"10 ** 400"`, "zu groß")
	wantErr(t, tl, map[string]any{"kind": "expression", "expression": "(-8) ** 0,5"}, "keine Zahl")
}

func TestRC13_DaysBetweenTwoDays(t *testing.T) {
	tl := calcAt(t, tuesday(t))
	want(t, tl, map[string]any{"kind": "days", "from": "heute", "to": "12-24"},
		"2026-12-01 (Dienstag) bis 2026-12-24 (Donnerstag): 23 Tage, 3 Wochen und 2 Tage")
	want(t, tl, map[string]any{"kind": "days", "to": "morgen"}, "2026-12-01 (Dienstag) bis 2026-12-02 (Mittwoch): 1 Tag")
	want(t, tl, map[string]any{"kind": "days", "to": "+14"}, ": 14 Tage, 2 Wochen")
	// Across the change to summer time a day stays a day.
	want(t, tl, map[string]any{"kind": "days", "from": "2027-03-27", "to": "2027-03-29"}, ": 2 Tage")
	want(t, tl, map[string]any{"kind": "days", "from": "12-24", "to": "heute"}, "2026-12-01 (Dienstag) liegt 23 Tage, 3 Wochen und 2 Tage vor 2026-12-24 (Donnerstag)")
	wantErr(t, tl, map[string]any{"kind": "days", "to": "nächste Woche"}, `Tag "nächste Woche" nicht verstanden`)
	wantErr(t, tl, map[string]any{"kind": "days", "to": "morgen", "add": 3}, "entweder to oder add")
}

func TestRC14_ADaySomeDaysOnAndAWeekday(t *testing.T) {
	tl := calcAt(t, tuesday(t))
	want(t, tl, map[string]any{"kind": "days", "from": "03-03", "add": 100}, "2027-03-03 (Mittwoch) plus 100 Tage: 2027-06-11 (Freitag)")
	want(t, tl, map[string]any{"kind": "days", "add": -1}, ": 2026-11-30 (Montag)")
	want(t, tl, map[string]any{"kind": "days", "from": "2027-03-03"}, "2027-03-03 ist ein Mittwoch.")
}

func TestRC15_HoursAndMinutesUntilATimeAndATimePassed(t *testing.T) {
	tl := calcAt(t, tuesday(t))
	want(t, tl, map[string]any{"kind": "days", "to": "18:00"}, "jetzt (15:25) bis heute 18:00: 2 Stunden und 35 Minuten")
	want(t, tl, map[string]any{"kind": "days", "to": "morgen 07:30"}, "bis morgen 07:30: 16 Stunden und 5 Minuten")
	want(t, tl, map[string]any{"kind": "days", "to": "heute 14:15"}, "heute 14:15 ist seit 1 Stunde und 10 Minuten vorbei.")
	want(t, tl, map[string]any{"kind": "days", "to": "14:15"}, "bis morgen 14:15: 22 Stunden und 50 Minuten")
	want(t, tl, map[string]any{"kind": "days", "to": "+20m"}, ": 20 Minuten")
	want(t, tl, map[string]any{"kind": "days", "from": "morgen 07:00", "to": "morgen 08:00"}, "morgen 07:00 bis morgen 08:00: 1 Stunde")
	want(t, tl, map[string]any{"kind": "days", "to": "Freitag 18:00"}, "2026-12-04 (Freitag) 18:00: 74 Stunden und 35 Minuten")
	wantErr(t, tl, map[string]any{"kind": "days", "to": "18:00", "add": 1}, "entweder to oder add")
	wantErr(t, tl, map[string]any{"kind": "days", "from": "18:00", "add": 1}, "add geht nur mit Tagen")
	wantErr(t, tl, map[string]any{"kind": "days", "from": "18:00"}, "fehlt to")
	wantErr(t, tl, map[string]any{"kind": "days", "to": "25:00"}, `Zeitangabe "25:00" nicht verstanden`)
}

func TestTextsAreComplete(t *testing.T) {
	if m := i18n.Missing(catalog); len(m) > 0 {
		t.Fatal(m)
	}
}
