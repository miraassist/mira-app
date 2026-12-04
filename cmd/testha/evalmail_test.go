package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
)

func TestFillDaysNamesTheGermanDate(t *testing.T) {
	d := time.Now().AddDate(0, 0, 7)
	got := fillDays("am {{+7}} um 19:30")
	want := "am " + weekdaysDE[d.Weekday()] + ", "
	if !strings.HasPrefix(got, want) || !strings.Contains(got, monthsDE[d.Month()-1]) || strings.Contains(got, "{{") {
		t.Fatalf("got %q", got)
	}
}

func TestWaitLogReadsOnlyWhatCameAfter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.log")
	if err := os.WriteFile(path, []byte("msg=done key=A\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	from, _ := logSize(path)
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	defer f.Close()
	f.WriteString("msg=other key=A\nmsg=do") // a line half written
	clk := clock.NewFake(time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC))
	var seen []string
	found := make(chan error, 1)
	go func() {
		found <- waitLog(context.Background(), clk, path, from, 5*time.Second, func(line string) (bool, error) {
			seen = append(seen, strings.TrimSpace(line))
			return strings.Contains(line, "msg=done"), nil
		})
	}()
	<-clk.AwaitWaiters(1) // it read what is there and waits for more
	f.WriteString("ne key=A\n")
	clk.Advance(200 * time.Millisecond)
	err := <-found
	if err != nil || len(seen) != 2 || seen[1] != "msg=done key=A" {
		t.Fatalf("err %v, seen %q", err, seen)
	}
	var none error
	clk.Drive(func() {
		none = waitLog(context.Background(), clk, path, from, 300*time.Millisecond, func(string) (bool, error) { return false, nil })
	})
	if none == nil {
		t.Fatal("no end without the line")
	}
}

// A plan check looks into the plan's text: what it must have (one of
// "a|b"), what it must not, letter case aside.
func TestPlanCheckLooksIntoThePlan(t *testing.T) {
	plan := "# Spaghetti Bolognese\n\nZutaten für 2 Portionen (Rezept für 4)\n- 250 g Rinderhackfleisch\n- [ ] Zwiebel schälen"
	if got := planText(PlanCheck{Target: "kochen", Contains: []string{"250 g Rinderhackfleisch", "2 portionen|zwei portionen"},
		NotContains: []string{"500 g Rinderhackfleisch"}}, plan); got != "" {
		t.Errorf("a fitting plan: %s", got)
	}
	got := planText(PlanCheck{Target: "kochen", Contains: []string{"125 g"}, NotContains: []string{"rinderhack"}}, plan)
	for _, w := range []string{`without "125 g"`, `with "rinderhack"`, "Spaghetti Bolognese"} {
		if !strings.Contains(got, w) {
			t.Errorf("%q does not say %q", got, w)
		}
	}
}
