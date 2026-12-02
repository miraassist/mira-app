package when

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
)

func berlin(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// tuesday is Tuesday 2026-12-01 21:10 in Berlin, the scenarios' "now".
func tuesday(t *testing.T) (time.Time, *time.Location) {
	loc := berlin(t)
	return time.Date(2026, 12, 1, 21, 10, 0, 0, loc), loc
}

func wantDays(t *testing.T, now time.Time, loc *time.Location, cases map[string]string) {
	t.Helper()
	for expr, want := range cases {
		got, err := Day(expr, now, loc)
		if err != nil {
			t.Errorf("Day(%q): %v", expr, err)
			continue
		}
		if s := got.Format("2006-01-02 15:04"); s != want+" 00:00" || got.Location() != loc {
			t.Errorf("Day(%q) = %s %s, want %s 00:00 in %s", expr, s, got.Location(), want, loc)
		}
	}
}

func TestRC01_WordsForDaysAreReadInBothLanguages(t *testing.T) {
	now, loc := tuesday(t)
	wantDays(t, now, loc, map[string]string{
		"heute": "2026-12-01", "Morgen": "2026-12-02", "übermorgen": "2026-12-03", "gestern": "2026-11-30",
		"vorgestern": "2026-11-29", "tomorrow": "2026-12-02", "day after tomorrow": "2026-12-03",
		"  Day  Before yesterday ": "2026-11-29", "TODAY": "2026-12-01", "yesterday": "2026-11-30",
	})
}

func TestRC02_ADayRelativeToToday(t *testing.T) {
	now, loc := tuesday(t)
	wantDays(t, now, loc, map[string]string{"+3": "2026-12-04", "-2": "2026-11-29", "+ 31": "2027-01-01", "+0": "2026-12-01"})
	newYear := time.Date(2027, 1, 1, 8, 0, 0, 0, loc)
	wantDays(t, newYear, loc, map[string]string{"-1": "2026-12-31", "+59": "2027-03-01"})
}

func TestRC03_AWeekdayIsTheNextOneFromTomorrowOn(t *testing.T) {
	now, loc := tuesday(t)
	wantDays(t, now, loc, map[string]string{
		"Freitag": "2026-12-04", "fr": "2026-12-04", "nächsten Freitag": "2026-12-04", "Friday": "2026-12-04",
		"kommenden Freitag": "2026-12-04", "next fri": "2026-12-04",
		"Dienstag": "2026-12-08", "Mittwoch": "2026-12-02", "Montag": "2026-12-07", "So": "2026-12-06",
	})
}

func TestRC04_ADayWithoutAYearIsTheNextSuchDay(t *testing.T) {
	now, loc := tuesday(t)
	wantDays(t, now, loc, map[string]string{
		"12-24": "2026-12-24", "12-01": "2026-12-01", "03-03": "2027-03-03", "11-30": "2027-11-30",
		"02-29": "2028-02-29", "2026-12-24": "2026-12-24",
	})
}

func TestRC05_ADayNotUnderstoodNamesTheInputAndTheForms(t *testing.T) {
	now, loc := tuesday(t)
	for _, expr := range []string{"nächste Woche", "02-30", "2026-13-01", "", "Freitag 07:30", "+3d"} {
		_, err := Day(expr, now, loc)
		var e *Error
		if !errors.As(err, &e) || e.Input != expr {
			t.Errorf("Day(%q): %v, want an Error naming the input", expr, err)
			continue
		}
		de, en := e.Message(i18n.DE), e.Message(i18n.EN)
		if !strings.Contains(de, `"`+expr+`"`) || !strings.Contains(de, "JJJJ-MM-TT") || !strings.Contains(de, "übermorgen") {
			t.Errorf("German error %q does not name the input and the forms", de)
		}
		if !strings.Contains(en, `"`+expr+`"`) || !strings.Contains(en, "YYYY-MM-DD") || err.Error() != en {
			t.Errorf("English error %q does not name the input and the forms", en)
		}
	}
	for _, expr := range []string{"morgen", "25:00", "morgen 07:60", "nächste Woche 07:30", "+20s"} {
		_, err := Moment(expr, now, loc)
		var e *Error
		if !errors.As(err, &e) || e.Input != expr || !e.Time || !strings.Contains(e.Message(i18n.DE), "+Nm") {
			t.Errorf("Moment(%q): %v, want an Error naming the input and the time forms", expr, err)
		}
	}
}

func TestRC06_ATimeExpression(t *testing.T) {
	now, loc := tuesday(t)
	for expr, want := range map[string]string{
		"morgen 07:30": "2026-12-02 07:30", "07:30": "2026-12-02 07:30", "22:00": "2026-12-01 22:00",
		"21:10": "2026-12-02 21:10", "heute 07:30": "2026-12-01 07:30", "+20m": "2026-12-01 21:30",
		"+2h": "2026-12-01 23:10", "Freitag 18:00": "2026-12-04 18:00", "tomorrow 7:05": "2026-12-02 07:05",
		"2026-12-24 18:00": "2026-12-24 18:00", "+ 90m": "2026-12-01 22:40", "+3h": "2026-12-02 00:10",
	} {
		got, err := Moment(expr, now, loc)
		if err != nil {
			t.Errorf("Moment(%q): %v", expr, err)
			continue
		}
		if s := got.In(loc).Format("2006-01-02 15:04"); s != want {
			t.Errorf("Moment(%q) = %s, want %s", expr, s, want)
		}
	}
	// "now" in another zone is read in the house's.
	got, err := Moment("morgen 07:30", now.UTC(), loc)
	if err != nil || got.In(loc).Format("2006-01-02 15:04") != "2026-12-02 07:30" {
		t.Errorf("Moment from a UTC now = %v, %v", got, err)
	}
}

func TestRC07_ADayAcrossTheChangeToSummerTimeStaysACalendarDay(t *testing.T) {
	loc := berlin(t)
	now := time.Date(2027, 3, 27, 12, 0, 0, 0, loc)
	got, err := Moment("morgen 12:00", now, loc)
	if err != nil {
		t.Fatal(err)
	}
	if s := got.In(loc).Format("2006-01-02 15:04 MST"); s != "2027-03-28 12:00 CEST" {
		t.Errorf("Moment = %s, want 2027-03-28 12:00 CEST", s)
	}
	if d := got.Sub(now); d != 23*time.Hour {
		t.Errorf("a calendar day across the change is %s, want 23h", d)
	}
	wantDays(t, now, loc, map[string]string{"+1": "2027-03-28", "+2": "2027-03-29"})
}
