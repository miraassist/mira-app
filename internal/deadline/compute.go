// Package deadline is the skill fristen's part in the core
// (docs/spec/deadlines.md): it works out the last day to cancel and the
// reminder days from what the model filled, sets a deadline up (a to-do,
// a resting deadline thread, its deadline reminders) and keeps the to-do in
// step when the thread ends.
package deadline

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The bounds of a deadline (docs/spec/deadlines.md, decision 16).
const (
	maxWhat      = 80
	maxAheadDays = 5 * 366
	maxLeadDays  = 366
	maxNotice    = 5 * 12 // months
	// defaultLead is the lead time when none is said (decision 10).
	defaultLead = 14
	// remindAt is the hour of every reminder (decision 11).
	remindAt = 9
)

// Input is what the model filled: the parameters of frist_anlegen.
type Input struct {
	What     string `json:"what"`
	End      string `json:"end"`
	Notice   string `json:"notice"`
	MonthEnd bool   `json:"month_end"`
	LastDay  string `json:"last_day"`
	Lead     string `json:"lead"`
	List     string `json:"list"`
}

// unit of a period.
type unit int

const (
	days unit = iota
	weeks
	months
	years
)

// Period is a notice period or a lead time: a number of days, weeks,
// months or years.
type Period struct {
	N    int
	Unit unit
}

func (p Period) zero() bool { return p.N == 0 }

// monthsOf is the period in months; 0 for days and weeks.
func (p Period) monthsOf() int {
	switch p.Unit {
	case months:
		return p.N
	case years:
		return 12 * p.N
	}
	return 0
}

// back is d minus the period: months and years by the calendar, a day the
// month does not have is its last day (decision 3); weeks are 7 days.
func (p Period) back(d time.Time) time.Time {
	switch p.Unit {
	case days:
		return d.AddDate(0, 0, -p.N)
	case weeks:
		return d.AddDate(0, 0, -7*p.N)
	}
	return minusMonths(d, p.monthsOf())
}

// minusMonths is d n months earlier; a day the month does not have is the
// month's last day.
func minusMonths(d time.Time, n int) time.Time {
	first := time.Date(d.Year(), d.Month()-time.Month(n), 1, 0, 0, 0, 0, d.Location())
	day := min(d.Day(), daysIn(first))
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, d.Location())
}

func daysIn(firstOfMonth time.Time) int {
	return firstOfMonth.AddDate(0, 1, -1).Day()
}

func lastOfMonth(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month()+1, 0, 0, 0, 0, 0, d.Location())
}

var rePeriod = regexp.MustCompile(`^(\d+)\s*([a-zäöü]+)$`)

var units = map[string]unit{
	"tag": days, "tage": days, "tagen": days, "day": days, "days": days,
	"woche": weeks, "wochen": weeks, "week": weeks, "weeks": weeks,
	"monat": months, "monate": months, "monaten": months, "month": months, "months": months,
	"jahr": years, "jahre": years, "jahren": years, "year": years, "years": years,
}

// ParsePeriod reads "3 Monate", "2 Wochen", "30 Tage", "1 Jahr" (also in
// English); ok false for anything else. Empty is the zero period.
func ParsePeriod(s string) (Period, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || s == "-" {
		return Period{}, true
	}
	m := rePeriod.FindStringSubmatch(s)
	if m == nil {
		return Period{}, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return Period{}, false
	}
	u, ok := units[m[2]]
	if !ok {
		return Period{}, false
	}
	return Period{N: n, Unit: u}, true
}

// Deadline is a deadline worked out: what, the last day, where it came
// from, and the reminders still to come.
type Deadline struct {
	What string
	// End is the end it was worked out from; zero when the last day was
	// given.
	End      time.Time
	Notice   Period
	MonthEnd bool
	// LastDay is the last day to do it (a day, midnight in loc).
	LastDay time.Time
	// Reminders are the times Mira reminds, at most three, all after now;
	// none when the last day is today and its reminder time has passed
	// (decision 12).
	Reminders []time.Time
}

// Refusal is a deadline that cannot be set up: Text says why, in words the
// model passes on; the field and the value it failed on are in it.
type Refusal struct{ Text string }

func (r *Refusal) Error() string { return r.Text }

// Compute works out the deadline (docs/spec/deadlines.md, Working out the
// deadline): the last day from the end and the notice period, or as given,
// and the reminder days by the lead time. now and loc are Mira's clock and
// time zone; tx the words of a refusal.
func Compute(in Input, now time.Time, loc *time.Location, tx texts) (Deadline, error) {
	refuse := func(format string, args ...any) (Deadline, error) {
		return Deadline{}, &Refusal{fmt.Sprintf(format, args...)}
	}
	refuseWith := func(text string) (Deadline, error) { return Deadline{}, &Refusal{text} }
	d := Deadline{What: strings.TrimSpace(in.What), MonthEnd: in.MonthEnd}
	switch {
	case d.What == "":
		return refuseWith(tx.noWhat)
	case utf8.RuneCountInString(d.What) > maxWhat:
		return refuse(tx.whatTooLong, maxWhat, d.What)
	}
	end, lastDay := strings.TrimSpace(in.End), strings.TrimSpace(in.LastDay)
	switch {
	case end != "" && lastDay != "":
		return refuse(tx.bothGiven, end, lastDay)
	case end == "" && lastDay == "":
		return refuseWith(tx.noneGiven)
	}
	today := time.Date(now.In(loc).Year(), now.In(loc).Month(), now.In(loc).Day(), 0, 0, 0, 0, loc)
	if lastDay != "" {
		day, err := parseDay(lastDay, today, false)
		if err != nil {
			return refuse(tx.badDay, "last_day", lastDay)
		}
		if strings.TrimSpace(in.Notice) != "" || in.MonthEnd {
			return refuseWith(tx.noticeWithLastDay)
		}
		d.LastDay = day
	} else {
		e, err := parseDay(end, today, true)
		if err != nil {
			return refuse(tx.badEnd, end)
		}
		notice, ok := ParsePeriod(in.Notice)
		if !ok {
			return refuse(tx.badPeriod, "notice", in.Notice)
		}
		if notice.Unit == days && notice.N > maxNotice*31 || notice.Unit == weeks && notice.N > maxNotice*5 ||
			notice.monthsOf() > maxNotice {
			return refuse(tx.noticeTooLong, in.Notice)
		}
		d.End, d.Notice = e, notice
		from := e
		if in.MonthEnd && !from.Equal(lastOfMonth(from)) {
			// Counted back from the last month's end on or before the
			// end (decision 4).
			from = time.Date(from.Year(), from.Month(), 0, 0, 0, 0, 0, loc)
		}
		d.LastDay = from
		if !notice.zero() {
			d.LastDay = notice.back(from.AddDate(0, 0, 1)).AddDate(0, 0, -1)
		}
	}
	if d.LastDay.Before(today) {
		ago := int(today.Sub(d.LastDay).Hours()/24 + 0.5)
		if !d.End.IsZero() && !d.End.Before(today) {
			return refuse(tx.passedEndAhead, formatDay(tx, d.LastDay), ago, formatDay(tx, d.End))
		}
		text := fmt.Sprintf(tx.passed, formatDay(tx, d.LastDay), ago)
		if yearSaid(end + lastDay) {
			// The model may have put a year nobody said (decision 23).
			text += " " + tx.withoutYear
		}
		return refuseWith(text)
	}
	if d.LastDay.After(today.AddDate(0, 0, maxAheadDays)) {
		return refuse(tx.tooFar, formatDay(tx, d.LastDay))
	}
	lead := Period{N: defaultLead, Unit: days}
	if s := strings.TrimSpace(in.Lead); s != "" && s != "-" {
		p, ok := ParsePeriod(s)
		if !ok {
			return refuse(tx.badPeriod, "lead", in.Lead)
		}
		lead = p
	}
	if first := lead.back(d.LastDay); d.LastDay.Sub(first) > maxLeadDays*24*time.Hour+time.Hour {
		return refuse(tx.leadTooLong, in.Lead)
	}
	d.Reminders = reminders(lead.back(d.LastDay), d.LastDay, now, loc)
	return d, nil
}

// yearSaid: the date was given with a year (YYYY-…).
func yearSaid(s string) bool { return len(s) >= 5 && s[4] == '-' }

// parseDay reads a day: YYYY-MM-DD; MM-DD without a year, the next such
// day on or after today (decision 23); with month, also YYYY-MM and MM,
// the month's last day (decision 6).
func parseDay(s string, today time.Time, month bool) (time.Time, error) {
	loc := today.Location()
	if d, err := time.ParseInLocation(time.DateOnly, s, loc); err == nil {
		return d, nil
	}
	if month {
		if m, err := time.ParseInLocation("2006-01", s, loc); err == nil {
			return lastOfMonth(m), nil
		}
	}
	// Without a year: read in a leap year, so the 29th of February reads.
	var d time.Time
	var err error
	if d, err = time.Parse("2006-01-02", "2000-"+s); err != nil {
		if !month {
			return time.Time{}, err
		}
		if d, err = time.Parse("2006-01", "2000-"+s); err != nil {
			return time.Time{}, err
		}
		d = lastOfMonth(d)
	}
	for y := today.Year(); y <= today.Year()+4; y++ {
		first := time.Date(y, d.Month(), 1, 0, 0, 0, 0, loc)
		c := time.Date(y, d.Month(), min(d.Day(), daysIn(first)), 0, 0, 0, 0, loc)
		if !c.Before(today) {
			return c, nil
		}
	}
	return time.Time{}, fmt.Errorf("no day %s to come", s)
}

// reminders are the reminder times (decisions 8 and 12): the first day, the
// day halfway, the last day, each at 9:00; those at or before now dropped,
// the first replaced by the next 9:00 when it is gone.
func reminders(first, last, now time.Time, loc *time.Location) []time.Time {
	at := func(d time.Time) time.Time {
		return time.Date(d.Year(), d.Month(), d.Day(), remindAt, 0, 0, 0, loc)
	}
	daysBetween := int(last.Sub(first).Hours()/24 + 0.5)
	days := []time.Time{first}
	if mid := first.AddDate(0, 0, daysBetween/2); daysBetween >= 2 {
		days = append(days, mid)
	}
	if daysBetween > 0 {
		days = append(days, last)
	}
	end := at(last)
	var out []time.Time
	firstGone := false
	for i, d := range days {
		t := at(d)
		if !t.After(now) {
			firstGone = firstGone || i == 0
			continue
		}
		out = append(out, t)
	}
	if firstGone {
		next := at(now.In(loc))
		if !next.After(now) {
			next = at(now.In(loc).AddDate(0, 0, 1))
		}
		if !next.After(end) && (len(out) == 0 || next.Before(out[0])) {
			out = append([]time.Time{next}, out...)
		}
	}
	return out
}
