package routes

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/api"
)

// PM-01 Every route belongs to exactly one right
func TestPM01_EveryRouteBelongsToExactlyOneRight(t *testing.T) {
	// Given the service's routes as its description lists them
	all := All("test")
	// When the rights are read
	rr, err := access.NewRouteRights(all)
	// Then every route but the pairing, a remote agent's push and the description has exactly one right
	if err != nil {
		t.Fatal(err)
	}
	open := map[string]bool{}
	for _, r := range all {
		if r.Open {
			open[r.Pattern()] = true
		}
	}
	for _, p := range []string{"POST /v1/pair", "POST /v1/prove", "GET /v1/openapi.yaml", "POST /v1/a2a/push/{call}",
		"POST /v1/companions/requests"} {
		if !open[p] {
			t.Errorf("%s is not open", p)
		}
	}
	if len(open) != 7 || rr == nil {
		t.Errorf("open routes %v", open)
	}
}

// PM-07 A route's right is set at its registration
func TestPM07_ARoutesRightIsSetAtItsRegistration(t *testing.T) {
	// Given a route registered with neither Open nor a Right, and one with both
	_, err := access.NewRouteRights([]api.Route{
		{Method: http.MethodGet, Path: "/v1/none"},
		{Method: http.MethodPost, Path: "/v1/both", Open: true, Right: api.StatusRead},
		{Method: http.MethodPost, Path: "/v1/evaluate", Right: api.ModelsEvaluate},
	})
	// When the service starts
	// Then it stops with an error naming both routes
	if err == nil || !strings.Contains(err.Error(), "GET /v1/none") || !strings.Contains(err.Error(), "POST /v1/both") ||
		strings.Contains(err.Error(), "/v1/evaluate") {
		t.Fatalf("error %v", err)
	}
	// And a route registered with a Right is checked against that right, as before
	rr, err := access.NewRouteRights([]api.Route{{Method: http.MethodPost, Path: "/v1/evaluate", Right: api.ModelsEvaluate}})
	if err != nil {
		t.Fatal(err)
	}
	right, open, known := rr.Of(httpRequest(http.MethodPost, "/v1/evaluate"))
	if right != api.ModelsEvaluate || open || !known {
		t.Fatalf("right %q open %v known %v", right, open, known)
	}
}

// PM-08 The description names each operation's right and roles
func TestPM08_TheDescriptionNamesEachOperationsRightAndRoles(t *testing.T) {
	// Given the route POST /v1/evaluate with the right models.evaluate
	// When docs/openapi.yaml is generated
	doc := described(t, All("test"))
	op := operation(doc, http.MethodPost, "/v1/evaluate")
	// Then its operation has x-mira-right models.evaluate and x-mira-roles admin, automation, user
	if op["x-mira-right"] != "models.evaluate" || fmt.Sprint(op["x-mira-roles"]) != "[admin automation user]" {
		t.Fatalf("right %v roles %v", op["x-mira-right"], op["x-mira-roles"])
	}
	// And its description ends with "Right: models.evaluate (roles: admin, automation, user)."
	if d, _ := op["description"].(string); !strings.HasSuffix(d, "Right: models.evaluate (roles: admin, automation, user).") {
		t.Fatalf("description %q", d)
	}
	// And an open route such as the pairing has neither, and no security
	pair := operation(doc, http.MethodPost, "/v1/pair")
	if pair["x-mira-right"] != nil || pair["x-mira-roles"] != nil || fmt.Sprint(pair["security"]) != "[map[]]" {
		t.Fatalf("pairing %v %v %v", pair["x-mira-right"], pair["x-mira-roles"], pair["security"])
	}
	// Every operation that is not open names a right and roles
	for _, r := range All("test") {
		o := operation(doc, r.Method, strings.ReplaceAll(r.Path, "...}", "}"))
		if !r.Open && (o["x-mira-right"] != string(r.Right) || o["x-mira-roles"] == nil) {
			t.Errorf("%s: right %v roles %v", r.Pattern(), o["x-mira-right"], o["x-mira-roles"])
		}
	}
}

// PM-09 The signed call is a security scheme of its own
func TestPM09_TheSignedCallIsASecuritySchemeOfItsOwn(t *testing.T) {
	// When docs/openapi.yaml is generated
	doc := described(t, All("test"))
	// Then components.securitySchemes has bearer and signedCall, signedCall an apiKey in the header X-Mira-Call
	schemes, _ := doc["components"].(map[string]any)["securitySchemes"].(map[string]any)
	sc, _ := schemes["signedCall"].(map[string]any)
	if schemes["bearer"] == nil || sc["type"] != "apiKey" || sc["in"] != "header" || sc["name"] != "X-Mira-Call" {
		t.Fatalf("schemes %v", schemes)
	}
	// And every operation that is not open asks bearer and signedCall together
	for _, r := range All("test") {
		if r.Open {
			continue
		}
		o := operation(doc, r.Method, strings.ReplaceAll(r.Path, "...}", "}"))
		if !strings.HasPrefix(fmt.Sprint(o["security"]), "[map[bearer:[] signedCall:[]]") {
			t.Errorf("%s: security %v", r.Pattern(), o["security"])
		}
	}
	// And GET /v1/status also lets bearer alone, for a partner token
	// And POST /v1/inbox/paperless too, for the inbox token
	const both = "[map[bearer:[] signedCall:[]] map[bearer:[]]]"
	for _, p := range [][2]string{{http.MethodGet, "/v1/status"}, {http.MethodPost, "/v1/inbox/paperless"}} {
		if got := fmt.Sprint(operation(doc, p[0], p[1])["security"]); got != both {
			t.Errorf("%s %s: security %s", p[0], p[1], got)
		}
	}
	if got := fmt.Sprint(operation(doc, http.MethodPost, "/v1/evaluate")["security"]); got != "[map[bearer:[] signedCall:[]]]" {
		t.Errorf("evaluate: security %s", got)
	}
}

func httpRequest(method, path string) *http.Request {
	r, _ := http.NewRequest(method, path, nil)
	return r
}
