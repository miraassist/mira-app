package skills_test

import (
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/skills"
)

// docs/spec/list-walk.md, step 2: the skill liste-durchgehen as it is in the repository.
func TestLD09_TheSkillIsAPlanBoundToThePerson(t *testing.T) {
	loaded, problems := skills.Load([]string{"../../skills"}, map[string]map[string]any{"liste-durchgehen": {}})
	if len(problems) > 0 || len(loaded) != 1 {
		t.Fatalf("liste-durchgehen did not load: %v", problems)
	}
	s := loaded[0]
	if s.Target == nil || !s.Target.Plan {
		t.Fatalf("target = %+v, want a plan", s.Target)
	}
	if s.Target.Bound != "" && s.Target.Bound != "person" {
		t.Errorf("bound = %q, want the person", s.Target.Bound)
	}
	if d := s.Target.TimeoutDuration(); d != 2*time.Hour {
		t.Errorf("timeout = %v, want 2h", d)
	}
	if s.Category != "Kalender und Alltag" {
		t.Errorf("category = %q", s.Category)
	}
}
