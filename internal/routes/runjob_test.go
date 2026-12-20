package routes

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/api"
)

// Starting a scheduled job from Home Assistant (docs/spec/run-job.md, step 1).

// RJ-04 The right
func TestRJ04_TheRight(t *testing.T) {
	// Then the roles admin, user and automation hold jobs.run
	if roles, _ := access.RolesWith(api.JobsRun); fmt.Sprint(roles) != "[admin automation user]" {
		t.Errorf("roles %v", roles)
	}
	// And the route belongs to it, so a token of the role voice or integration is refused with 403
	rr, err := access.NewRouteRights(All("test"))
	if err != nil {
		t.Fatal(err)
	}
	right, open, known := rr.Of(httpRequest(http.MethodPost, "/v1/jobs/briefing/morgens/run"))
	if right != api.JobsRun || open || !known {
		t.Fatalf("right %q open %v known %v", right, open, known)
	}
	for _, role := range []string{access.RoleVoice, access.RoleIntegration} {
		if access.Allows([]string{role}, right) {
			t.Errorf("%s may start a job", role)
		}
	}
}

// RJ-05 The route is in the interface's description
func TestRJ05_TheRouteIsInTheInterfacesDescription(t *testing.T) {
	doc := described(t, All("test"))
	op := operation(doc, http.MethodPost, "/v1/jobs/{skill}/{job}/run")
	if op["x-mira-right"] != "jobs.run" || fmt.Sprint(op["x-mira-roles"]) != "[admin automation user]" {
		t.Fatalf("right %v roles %v", op["x-mira-right"], op["x-mira-roles"])
	}
}
