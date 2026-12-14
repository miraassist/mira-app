package deadline

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
)

// berlin is Mira's time zone in these tests, with its change to summer
// time inside some of them.
var berlin = func() *time.Location {
	l, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		panic(err)
	}
	return l
}()

// now is the fixed time of these tests: Saturday 28 November 2026, 14:00.
var now = time.Date(2026, 11, 28, 14, 0, 0, 0, berlin)

var de = textsFor(i18n.DE)

func day(s string) time.Time {
	d, err := time.ParseInLocation(time.DateOnly, s, berlin)
	if err != nil {
		panic(err)
	}
	return d
}

func at9(s string) time.Time { return day(s).Add(9 * time.Hour) }

func lastDay(t *testing.T, in Input) string {
	t.Helper()
	if in.What == "" {
		in.What = "Handyvertrag kündigen"
	}
	d, err := Compute(in, now, berlin, de)
	if err != nil {
		t.Fatalf("%+v: %v", in, err)
	}
	return d.LastDay.Format(time.DateOnly)
}

func TestDL01_ThreeMonthsBackFromTheFifteenth(t *testing.T) {
	if got := lastDay(t, Input{End: "2027-06-15", Notice: "P3M"}); got != "2027-03-15" {
		t.Fatalf("last day %s, want 2027-03-15", got)
	}
}

func TestDL02_AMonthsEndStaysAMonthsEnd(t *testing.T) {
	for _, c := range []struct{ end, notice, want string }{
		{"2027-06-30", "P3M", "2027-03-31"},
		{"2027-05-31", "P3M", "2027-02-28"},
		{"2028-05-31", "P3M", "2028-02-29"}, // a leap year
		{"2027-12-31", "P1Y", "2026-12-31"},
	} {
		if got := lastDay(t, Input{End: c.end, Notice: c.notice}); got != c.want {
			t.Errorf("end %s, %s: last day %s, want %s", c.end, c.notice, got, c.want)
		}
	}
}

func TestDL03_ADayTheMonthDoesNotHaveCountsEarlier(t *testing.T) {
	// 31 May minus three months has no day: the 28th of February is the
	// day the period begins, so the last day is the 27th (decision 3).
	if got := lastDay(t, Input{End: "2027-05-30", Notice: "P3M"}); got != "2027-02-27" {
		t.Fatalf("last day %s, want 2027-02-27", got)
	}
}

func TestDL04_ZumMonatsendeCountsFromTheLastMonthsEnd(t *testing.T) {
	if got := lastDay(t, Input{End: "2027-06-15", Notice: "P3M", MonthEnd: true}); got != "2027-02-28" {
		t.Fatalf("end mid-June, zum Monatsende: last day %s, want 2027-02-28", got)
	}
	// An end that is a month's end stays.
	if got := lastDay(t, Input{End: "2027-06-30", Notice: "P3M", MonthEnd: true}); got != "2027-03-31" {
		t.Fatalf("end of June, zum Monatsende: last day %s, want 2027-03-31", got)
	}
}

func TestDL05_AMonthAloneIsItsLastDay(t *testing.T) {
	if got := lastDay(t, Input{End: "2027-06", Notice: "P1M"}); got != "2027-05-31" {
		t.Fatalf("end June, one month: last day %s, want 2027-05-31", got)
	}
	if got := lastDay(t, Input{End: "2027-02"}); got != "2027-02-28" {
		t.Fatalf("end February without notice: last day %s, want 2027-02-28", got)
	}
}

func TestDL06_WeeksDaysNoNoticeAndTheLastDayItself(t *testing.T) {
	for _, c := range []struct {
		in   Input
		want string
	}{
		{Input{End: "2027-06-15", Notice: "P2W"}, "2027-06-01"},
		{Input{End: "2027-06-15", Notice: "P30D"}, "2027-05-16"},
		{Input{End: "2027-06-15", Notice: "p3m"}, "2027-03-15"},
		{Input{End: "2027-06-15"}, "2027-06-15"},
		{Input{End: "2027-06-15", Notice: "-"}, "2027-06-15"},
		{Input{LastDay: "2027-03-31"}, "2027-03-31"},
	} {
		if got := lastDay(t, c.in); got != c.want {
			t.Errorf("%+v: last day %s, want %s", c.in, got, c.want)
		}
	}
}

func TestDL07_ThreeRemindersAtNineAtMost(t *testing.T) {
	for _, c := range []struct {
		lead string
		want []time.Time
	}{
		{"", []time.Time{at9("2027-03-01"), at9("2027-03-08"), at9("2027-03-15")}}, // 14 days (decision 10)
		{"P2W", []time.Time{at9("2027-03-01"), at9("2027-03-08"), at9("2027-03-15")}},
		{"P3D", []time.Time{at9("2027-03-12"), at9("2027-03-13"), at9("2027-03-15")}},
		{"P1D", []time.Time{at9("2027-03-14"), at9("2027-03-15")}},
		{"P0D", []time.Time{at9("2027-03-15")}},
		{"P1M", []time.Time{at9("2027-02-15"), at9("2027-03-01"), at9("2027-03-15")}},
	} {
		d, err := Compute(Input{What: "x", End: "2027-06-15", Notice: "P3M", Lead: c.lead}, now, berlin, de)
		if err != nil {
			t.Fatalf("lead %q: %v", c.lead, err)
		}
		if !sameTimes(d.Reminders, c.want) {
			t.Errorf("lead %q: reminders %v, want %v", c.lead, d.Reminders, c.want)
		}
	}
	// 9:00 is Mira's time zone's, in summer time too.
	d, _ := Compute(Input{What: "x", LastDay: "2027-07-10", Lead: "P0D"}, now, berlin, de)
	if h := d.Reminders[0].In(berlin).Hour(); h != 9 {
		t.Errorf("a reminder in summer time at %d o'clock", h)
	}
}

func sameTimes(a, b []time.Time) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

func TestDL08_AReminderDayAlreadyPast(t *testing.T) {
	// Lead time longer than the time left: the first one moves to the next
	// 9:00 (tomorrow, as it is 14:00 now), the last day stays.
	d, err := Compute(Input{What: "x", LastDay: "2026-12-05", Lead: "P2W"}, now, berlin, de)
	if err != nil {
		t.Fatal(err)
	}
	if want := []time.Time{at9("2026-11-29"), at9("2026-12-05")}; !sameTimes(d.Reminders, want) {
		t.Errorf("reminders %v, want %v", d.Reminders, want)
	}
	// Before 9:00 the next one is today.
	early := time.Date(2026, 11, 28, 7, 0, 0, 0, berlin)
	d, _ = Compute(Input{What: "x", LastDay: "2026-11-30", Lead: "P1W"}, early, berlin, de)
	if want := []time.Time{at9("2026-11-28"), at9("2026-11-30")}; !sameTimes(d.Reminders, want) {
		t.Errorf("before 9: reminders %v, want %v", d.Reminders, want)
	}
	// The last day is today and 9:00 has passed: none left (decision 12).
	d, err = Compute(Input{What: "x", LastDay: "2026-11-28"}, now, berlin, de)
	if err != nil || len(d.Reminders) != 0 {
		t.Errorf("today after 9: reminders %v, error %v", d.Reminders, err)
	}
}

func TestDL09_WhatDoesNotFitIsRefusedWithItsValue(t *testing.T) {
	for _, c := range []struct {
		in   Input
		says string
	}{
		{Input{What: "x", End: "2027-02-15", Notice: "P3M"}, "Sonntag, 15. November 2026, vor 13 Tagen. Das Ende liegt noch vor uns: Montag, 15. Februar 2027"},
		{Input{What: "x", LastDay: "2026-11-20"}, "Freitag, 20. November 2026, vor 8 Tagen"},
		{Input{What: "x", End: "2027-06-15", LastDay: "2027-03-15"}, "nicht beides"},
		{Input{What: "x"}, "Frag danach"},
		{Input{What: "", End: "2027-06-15"}, "what"},
		{Input{What: strings.Repeat("a", 81), End: "2027-06-15"}, "80 Zeichen"},
		{Input{What: "x", End: "15.06.2027"}, `"15.06.2027"`},
		{Input{What: "x", End: "2027-06-15", Notice: "drei Monate"}, `notice "drei Monate"`},
		{Input{What: "x", End: "2027-06-15", Lead: "bald"}, `lead "bald"`},
		{Input{What: "x", End: "2027-06-15", Notice: "3 Monate"}, `notice "3 Monate"`}, // words are not read (i18n decision 18)
		{Input{What: "x", End: "2027-06-15", Notice: "P1Y3M"}, `notice "P1Y3M"`},       // one unit only
		{Input{What: "x", End: "2027-06-15", Lead: "PT20M"}, `lead "PT20M"`},           // minutes are no lead time
		{Input{What: "x", LastDay: "2027-06-15", Notice: "P3M"}, "notice und month_end leer"},
		{Input{What: "x", LastDay: "2032-06-15"}, "fünf Jahre"},
		{Input{What: "x", End: "2027-06-15", Notice: "P7Y"}, "fünf Jahre"},
		{Input{What: "x", LastDay: "2027-06-15", Lead: "P2Y"}, "ein Jahr"},
	} {
		_, err := Compute(c.in, now, berlin, de)
		var r *Refusal
		if !errors.As(err, &r) || !strings.Contains(r.Text, c.says) {
			t.Errorf("%+v: %v, want a refusal saying %q", c.in, err, c.says)
		}
	}
}

func TestDL26_ADateWithoutAYearIsTheNextToCome(t *testing.T) {
	for _, c := range []struct {
		in   Input
		want string
	}{
		// End of September: the one to come, 2027.
		{Input{End: "09", Notice: "P1M", MonthEnd: true}, "2027-08-31"},
		{Input{End: "12-31"}, "2026-12-31"},
		{Input{LastDay: "01-31"}, "2027-01-31"},
		{Input{LastDay: "11-28"}, "2026-11-28"}, // today
		{Input{LastDay: "02-29"}, "2027-02-28"}, // no 29th in 2027
	} {
		if got := lastDay(t, c.in); got != c.want {
			t.Errorf("%+v: last day %s, want %s", c.in, got, c.want)
		}
	}
	// The end to come decides, not the last day: a contract ending on 15
	// January has its last day behind it, and Mira says so.
	_, err := Compute(Input{What: "x", End: "01-15", Notice: "P3M"}, now, berlin, de)
	var r *Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Text, "Das Ende liegt noch vor uns: Freitag, 15. Januar 2027") {
		t.Fatalf("end in January, three months: %v", err)
	}
}

func TestDL27_APassedDateWithAYearAsksForOneWithout(t *testing.T) {
	_, err := Compute(Input{What: "x", End: "2026-09", Notice: "P1M", MonthEnd: true}, now, berlin, de)
	var r *Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Text, "31. August 2026") || !strings.Contains(r.Text, "ohne Jahr auf (MM-DD oder MM)") {
		t.Fatalf("a year in the past: %v", err)
	}
	// Without a year the hint is not given: the next end is meant.
	_, err = Compute(Input{What: "x", End: "01-15", Notice: "P3M"}, now, berlin, de)
	if !errors.As(err, &r) || strings.Contains(r.Text, "ohne Jahr") {
		t.Fatalf("no year: %v", err)
	}
}
