// Package when reads a day or a time as the model writes it down from what
// was said ("morgen", "Freitag", "+3", "morgen 07:30", "+20m") and works out
// the date in the house's time zone (docs/spec/calculating.md, the building
// block). Every tool with a day takes it through here, so the model never
// converts words into dates itself.
package when

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/i18n"
)

// Error is a day or time expression that fits no form; it names the input
// and the allowed forms, in the language the caller passes to Message.
type Error struct {
	Input string
	Time  bool // a time expression was asked for
}

func (e *Error) Error() string { return e.Message(i18n.EN) }

// Message is the error in the turn's language, for the tool's answer.
func (e *Error) Message(l i18n.Lang) string {
	tx := i18n.Pick(catalog, l)
	if e.Time {
		return fmt.Sprintf(tx.time, e.Input, tx.timeForms, tx.dayForms)
	}
	return fmt.Sprintf(tx.day, e.Input, tx.dayForms)
}

type texts struct{ day, time, dayForms, timeForms string }

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		day:  "Tag %q nicht verstanden; erlaubt: %s",
		time: "Zeitangabe %q nicht verstanden; erlaubt: %s, wobei der Tag eine dieser Formen ist: %s",
		dayForms: "JJJJ-MM-TT, MM-TT (der nächste solche Tag), heute, morgen, übermorgen, gestern, vorgestern, " +
			"+N oder -N (Tage ab heute), ein Wochentag (Montag oder Mo, auch \"nächsten Montag\": der nächste ab morgen)",
		timeForms: "ein Tag mit Uhrzeit HH:MM (\"morgen 07:30\"), eine Uhrzeit allein (das nächste Mal, heute oder morgen), +Nm oder +Nh (ab jetzt)",
	},
	i18n.EN: {
		day:  "day %q not understood; allowed: %s",
		time: "time %q not understood; allowed: %s, where the day is one of: %s",
		dayForms: "YYYY-MM-DD, MM-DD (the next such day), today, tomorrow, day after tomorrow, yesterday, " +
			"day before yesterday, +N or -N (days from today), a weekday (Monday or Mon, also \"next Monday\": the next one from tomorrow on)",
		timeForms: "a day with a time HH:MM (\"tomorrow 07:30\"), a time alone (the next time, today or tomorrow), +Nm or +Nh (from now)",
	},
}

// words are the days named by a word, as days from today; both languages
// always (decision 2).
var words = map[string]int{
	"heute": 0, "morgen": 1, "übermorgen": 2, "gestern": -1, "vorgestern": -2,
	"today": 0, "tomorrow": 1, "day after tomorrow": 2, "yesterday": -1, "day before yesterday": -2,
}

var weekdays = map[string]time.Weekday{
	"montag": time.Monday, "mo": time.Monday, "monday": time.Monday, "mon": time.Monday,
	"dienstag": time.Tuesday, "di": time.Tuesday, "tuesday": time.Tuesday, "tue": time.Tuesday,
	"mittwoch": time.Wednesday, "mi": time.Wednesday, "wednesday": time.Wednesday, "wed": time.Wednesday,
	"donnerstag": time.Thursday, "do": time.Thursday, "thursday": time.Thursday, "thu": time.Thursday,
	"freitag": time.Friday, "fr": time.Friday, "friday": time.Friday, "fri": time.Friday,
	"samstag": time.Saturday, "sa": time.Saturday, "saturday": time.Saturday, "sat": time.Saturday,
	"sonntag": time.Sunday, "so": time.Sunday, "sunday": time.Sunday, "sun": time.Sunday,
}

var (
	reFull     = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)
	reMonthDay = regexp.MustCompile(`^(\d{2})-(\d{2})$`)
	reOffset   = regexp.MustCompile(`^([+-])(\d{1,5})$`)
	reFromNow  = regexp.MustCompile(`^\+(\d{1,5})([mh])$`)
	reClock    = regexp.MustCompile(`^(?:(.*) )?(\d{1,2}):(\d{2})$`)
)

// Day is the day of a day expression, at midnight in loc; now is the
// caller's clock.
func Day(expr string, now time.Time, loc *time.Location) (time.Time, error) {
	if d, ok := day(normal(expr), now.In(loc), loc); ok {
		return d, nil
	}
	return time.Time{}, &Error{Input: expr}
}

// Moment is the time of a time expression in loc: a day expression with
// HH:MM, a time alone, or +Nm / +Nh from now. A time alone is the next time
// the clock shows it, today or tomorrow, as the alarm reads a time; a time
// with a day stays on that day, also when it has passed (decision 5).
func Moment(expr string, now time.Time, loc *time.Location) (time.Time, error) {
	s := normal(expr)
	now = now.In(loc)
	if m := reFromNow.FindStringSubmatch(strings.ReplaceAll(s, " ", "")); m != nil {
		n, _ := strconv.Atoi(m[1])
		unit := time.Minute
		if m[2] == "h" {
			unit = time.Hour
		}
		return now.Add(time.Duration(n) * unit), nil
	}
	if m := reClock.FindStringSubmatch(s); m != nil {
		h, _ := strconv.Atoi(m[2])
		mi, _ := strconv.Atoi(m[3])
		if h < 24 && mi < 60 {
			if m[1] == "" {
				t := time.Date(now.Year(), now.Month(), now.Day(), h, mi, 0, 0, loc)
				if !t.After(now) {
					t = t.AddDate(0, 0, 1)
				}
				return t, nil
			}
			if d, ok := day(m[1], now, loc); ok {
				return time.Date(d.Year(), d.Month(), d.Day(), h, mi, 0, 0, loc), nil
			}
		}
	}
	return time.Time{}, &Error{Input: expr, Time: true}
}

// normal is the expression lowercased, its spaces collapsed.
func normal(expr string) string { return strings.Join(strings.Fields(strings.ToLower(expr)), " ") }

func day(s string, now time.Time, loc *time.Location) (time.Time, bool) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	if n, ok := words[s]; ok {
		return today.AddDate(0, 0, n), true
	}
	compact := strings.ReplaceAll(s, " ", "")
	if m := reOffset.FindStringSubmatch(compact); m != nil {
		n, _ := strconv.Atoi(m[2])
		if m[1] == "-" {
			n = -n
		}
		return today.AddDate(0, 0, n), true
	}
	if m := reFull.FindStringSubmatch(compact); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		return date(y, mo, d, loc)
	}
	if m := reMonthDay.FindStringSubmatch(compact); m != nil {
		mo, _ := strconv.Atoi(m[1])
		d, _ := strconv.Atoi(m[2])
		// The next such day, today included; 02-29 waits for a leap year.
		for y := today.Year(); y <= today.Year()+8; y++ {
			if t, ok := date(y, mo, d, loc); ok && !t.Before(today) {
				return t, true
			}
		}
		return time.Time{}, false
	}
	for _, p := range []string{"nächsten ", "kommenden ", "next "} {
		s = strings.TrimPrefix(s, p)
	}
	if wd, ok := weekdays[s]; ok {
		ahead := (int(wd)-int(today.Weekday())+6)%7 + 1 // 1 to 7: from tomorrow on
		return today.AddDate(0, 0, ahead), true
	}
	return time.Time{}, false
}

// date is the day if it exists ("02-30" does not).
func date(y, mo, d int, loc *time.Location) (time.Time, bool) {
	t := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, loc)
	return t, t.Year() == y && int(t.Month()) == mo && t.Day() == d
}
