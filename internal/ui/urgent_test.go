package ui

import (
	"strings"
	"testing"
)

// UC-09 The page shows each person's number for a call
func TestUC09_ThePageShowsEachPersonsNumberForACall(t *testing.T) {
	srv, _, _ := setup(t)
	// Given the line and the persons Stefan (a contact with a mobile) and Ben (no contact)
	code, body := asHA(t, srv, "GET", "/v1/ui/urgent_calls", "u-admin", true, "")
	if code != 200 || !strings.Contains(body, `"contact":"Stefan Rinke","mobile":true`) || !strings.Contains(body, `"problem":"no_contact"`) ||
		strings.Contains(body, "number\"") {
		t.Errorf("%d %s", code, body)
	}
	if code, _ := asHA(t, srv, "GET", "/v1/ui/urgent_calls", "u-anna", false, ""); code != 403 {
		t.Errorf("for a user who is no admin: %d", code)
	}
	// When an admin opens the persons, Then the card says Stefan's contact and Ben's problem
	_, page := call(t, srv, "GET", "/ui", "", "")
	for _, want := range []string{`Promise.resolve(personsView()).then(() => urgentCard(here))`, `api("GET", "/v1/ui/urgent_calls")`,
		`"urgent_no_contact": "kein Kontakt im Telefonbuch: wird nicht angerufen"`, `p.mobile ? T.urgent_mobile : T.urgent_other`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page has no %s", want)
		}
	}
}
