package skills

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/tools"
)

// Tests for docs/spec/scheduled-jobs.md, decision 16: a job's owner.

// ownerTasker keeps on whose behalf each run ran.
type ownerTasker struct {
	persons      []string
	everyone     []bool
	instructions []string
}

func (f *ownerTasker) RunTask(ctx context.Context, _, person, _ string, _ []string, instruction string) (string, bool, error) {
	f.persons = append(f.persons, person)
	f.everyone = append(f.everyone, tools.EveryoneFrom(ctx))
	f.instructions = append(f.instructions, instruction)
	return `{"importance":0}`, false, nil
}

// ownerSkill is jobSkill with an owner on its template.
func ownerSkill(owner string) string {
	return strings.Replace(jobSkill, `        to: "{{empfaenger}}"`, `        to: "{{empfaenger}}"
        owner: "`+owner+`"`, 1)
}

func ownerRunner(t *testing.T, owner string) (*Runner, Skill, *ownerTasker, *bytes.Buffer) {
	t.Helper()
	sk, problems := loadJobs(t, ownerSkill(owner), nil)
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	tasker := &ownerTasker{}
	r, _ := receiverRunner(t, sk, tasker)
	var log bytes.Buffer
	r.Logger = slog.New(slog.NewTextHandler(&log, nil))
	r.PersonNamed = func(_ context.Context, name string) string {
		if strings.EqualFold(name, "anna") {
			return "anna"
		}
		return ""
	}
	return r, sk, tasker, &log
}

func TestSJ26_AJobWithAnOwnerReadsAsThatPerson(t *testing.T) {
	r, sk, tasker, _ := ownerRunner(t, "anna")
	if _, _, err := r.task(context.Background(), sk, 0, Person{}); err != nil {
		t.Fatal(err)
	}
	if tasker.persons[0] != "anna" || tasker.everyone[0] || !strings.Contains(tasker.instructions[0], "Du läufst für anna") {
		t.Errorf("ran as %q (everyone %v):\n%s", tasker.persons[0], tasker.everyone[0], tasker.instructions[0])
	}
	if sk.Schedules[0].To != "" {
		t.Errorf("the owner set a receiver: %q", sk.Schedules[0].To)
	}
}

func TestSJ27_OwnerAlleReadsEveryPersonsNoOwnerOnlyTheHouses(t *testing.T) {
	r, sk, tasker, _ := ownerRunner(t, "alle")
	if _, _, err := r.task(context.Background(), sk, 0, Person{}); err != nil {
		t.Fatal(err)
	}
	if tasker.persons[0] != "" || !tasker.everyone[0] || !strings.Contains(tasker.instructions[0], "für alle Personen") {
		t.Errorf("alle: ran as %q (everyone %v)", tasker.persons[0], tasker.everyone[0])
	}
	plain, _ := loadJobs(t, jobSkill, nil)
	tasker2 := &ownerTasker{}
	r2, _ := receiverRunner(t, plain, tasker2)
	if _, _, err := r2.task(context.Background(), plain, 0, Person{}); err != nil {
		t.Fatal(err)
	}
	if tasker2.persons[0] != "" || tasker2.everyone[0] || !strings.Contains(tasker2.instructions[0], "Du läufst für das Haus") {
		t.Errorf("no owner: ran as %q (everyone %v)", tasker2.persons[0], tasker2.everyone[0])
	}
}

func TestSJ28_AnOwnerThatNamesNobodyRunsForTheHouseWithALogLine(t *testing.T) {
	r, sk, tasker, log := ownerRunner(t, "niemand")
	if _, _, err := r.task(context.Background(), sk, 0, Person{}); err != nil {
		t.Fatal(err)
	}
	if tasker.persons[0] != "" || tasker.everyone[0] {
		t.Errorf("ran as %q (everyone %v)", tasker.persons[0], tasker.everyone[0])
	}
	if !strings.Contains(log.String(), "a job's owner names no person") || !strings.Contains(log.String(), "owner=niemand") ||
		!strings.Contains(log.String(), "job=morgens") {
		t.Errorf("log: %s", log.String())
	}
}

// OK-16 (the job's part): a job's owner reaches the run, so its tools read
// as that person or as every person (the calendar's part:
// internal/calendar, TestOK16_ARunForEveryoneReadsEveryCalendar).
func TestOK16_AJobsOwnerReachesItsRun(t *testing.T) {
	r, sk, tasker, _ := ownerRunner(t, "anna")
	r.task(context.Background(), sk, 0, Person{})
	ra, ska, ta, _ := ownerRunner(t, "alle")
	ra.task(context.Background(), ska, 0, Person{})
	if tasker.persons[0] != "anna" || !ta.everyone[0] {
		t.Errorf("anna %q, alle %v", tasker.persons[0], ta.everyone[0])
	}
}

// Decision 16: owner and per_person are a problem of the skill.
func TestJobTemplateWithOwnerAndPerPersonIsAProblem(t *testing.T) {
	skill := strings.Replace(jobSkill, `        to: "{{empfaenger}}"`, `        per_person: true
        owner: alle`, 1)
	if _, problems := loadJobs(t, skill, nil); len(problems) == 0 || !strings.Contains(problems[0].Text("de"), "owner und per_person") {
		t.Errorf("problems %v", problems)
	}
}
