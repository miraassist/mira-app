package main

import (
	"encoding/json"
	"testing"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/phone"
	"github.com/miraassist/mira-app/internal/urgentcall"
)

// UC-10: each problem carries the case and its words, so the integration
// writes it in the user's language; the text in Mira's language stays for
// an older integration.
func TestUC10_TheRepairCarriesItsCaseAndItsWords(t *testing.T) {
	for _, c := range []struct {
		p    urgentcall.PersonProblem
		want string
	}{
		{urgentcall.PersonProblem{Person: urgentcall.Person{Name: "Elke"}, Number: phone.PersonNumber{Problem: phone.NoContact}},
			`{"source":"urgent_call","name":"Elke","text":"Bei einer dringenden Nachricht ruft Mira an, doch für „Elke“ steht kein Kontakt im Telefonbuch der FRITZ!Box. Lege dort einen Kontakt mit diesem Namen an.","kind":"no_contact"}`},
		{urgentcall.PersonProblem{Person: urgentcall.Person{Name: "Anna"}, Number: phone.PersonNumber{Problem: phone.Several, Names: []string{"Anna Alt", "Anna Neu"}}},
			`{"source":"urgent_call","name":"Anna","text":"Bei einer dringenden Nachricht ruft Mira an, doch für „Anna“ passen mehrere Kontakte im Telefonbuch der FRITZ!Box (Anna Alt, Anna Neu). Benenne sie so, dass nur einer passt.","kind":"several","args":{"names":"Anna Alt, Anna Neu"}}`},
		{urgentcall.PersonProblem{Person: urgentcall.Person{Name: "Ben"}, Number: phone.PersonNumber{Problem: phone.NoNumber, Contact: "Ben Berg"}},
			`{"source":"urgent_call","name":"Ben","text":"Bei einer dringenden Nachricht ruft Mira an, doch der Kontakt von „Ben“ im Telefonbuch der FRITZ!Box („Ben Berg“) hat keine Nummer, die man anrufen kann.","kind":"no_number","args":{"contact":"Ben Berg"}}`},
	} {
		got, err := json.Marshal(urgentProblem(c.p, i18n.DE))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("got  %s\nwant %s", got, c.want)
		}
	}
}
