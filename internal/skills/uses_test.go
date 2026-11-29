package skills

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// A job template's uses (docs/spec/kurioses.md, decision 10).

const usesSkill = `---
name: liste
description: Eine Liste.
metadata:
  mira:
    settings:
      quelle: { description: Woher }
    jobs:
      liste:
        description: Eine Liste
        uses: [kurioses, wetter]
        task: Mach die Liste.
        first:
          - { name: morgens, cron: "0 7 * * *" }
---
Anleitung.
`

// KU-12 A skill that is switched off is not used
func TestKU12_ASkillThatIsSwitchedOffIsNotUsed(t *testing.T) {
	sk, problems := loadJobs(t, usesSkill, nil)
	if len(problems) != 0 || len(sk.Schedules) != 1 || !slices.Equal(sk.Schedules[0].Uses, []string{"kurioses", "wetter"}) {
		t.Fatalf("schedules %+v, problems %v", sk.Schedules, problems)
	}
	tasker := &countingTasker{answer: `{"importance":0}`}
	r, _ := receiverRunner(t, sk, tasker)
	// Given a job template that uses kurioses, and kurioses is switched off
	if _, err := r.RunJob(context.Background(), sk, 0); err != nil {
		t.Fatal(err)
	}
	// Then its run is offered no tool of kurioses and runs as before
	if len(tasker.uses) != 1 || len(tasker.uses[0]) != 0 {
		t.Errorf("uses %v", tasker.uses)
	}
	// Switched on, it is passed on; wetter, still off, is not.
	r.Set.Skills = append(r.Set.Skills, Skill{Name: "kurioses"})
	if _, err := r.RunJob(context.Background(), sk, 0); err != nil {
		t.Fatal(err)
	}
	if len(tasker.uses) != 2 || !slices.Equal(tasker.uses[1], []string{"kurioses"}) {
		t.Errorf("uses %v", tasker.uses)
	}
}

// A name under uses that cannot be a skill's is a problem of the skill.
func TestUsesNamesASkill(t *testing.T) {
	_, problems := loadJobs(t, strings.Replace(usesSkill, "[kurioses, wetter]", "[\"Kurioses Wissen\"]", 1), nil)
	if len(problems) != 1 || !strings.Contains(problems[0].Error(), "Kurioses Wissen") {
		t.Errorf("problems %v", problems)
	}
}
