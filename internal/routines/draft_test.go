package routines

import (
	"strings"
	"testing"
)

// RO-15 (the rest of the check): a time must be one, the sun needs its
// offset in the dossier, the days one of the forms, the action itself is
// no event; whose a routine is follows its scenes; what it hangs on is the
// key's last part.
func TestRO15_TheDraftsOtherChecks(t *testing.T) {
	sp := Spread{Median: "60", Minutes: 5}
	d := Dossier{Entity: "cover.wohnzimmer", Action: "closed", Sunset: &sp,
		Before: []Event{{Event: "user cover.wohnzimmer → closed"}}}
	ok := Draft{Trigger: Trigger{Kind: "sun", Sun: "sunset", Offset: 60}, Days: "mon,tue", Wording: "w", Proposal: "p"}
	if err := d.Check(ok); err != nil {
		t.Errorf("the sun: %v", err)
	}
	for name, c := range map[string]struct {
		dr   Draft
		want string
	}{
		"a time that is none": {Draft{Trigger: Trigger{Kind: "time", Time: "25:00"}, Days: "daily", Wording: "w", Proposal: "p"}, "25:00"},
		"sunrise not in it":   {Draft{Trigger: Trigger{Kind: "sun", Sun: "sunrise"}, Days: "daily", Wording: "w", Proposal: "p"}, "no offset from sunrise"},
		"the action itself":   {Draft{Trigger: Trigger{Kind: "event", Event: "user cover.wohnzimmer → closed"}, Days: "daily", Wording: "w", Proposal: "p"}, "the action itself"},
		"days":                {Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}, Days: "mo", Wording: "w", Proposal: "p"}, `"mo"`},
		"no wording":          {Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}, Days: "daily", Proposal: "p"}, "wording"},
		"no proposal":         {Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}, Days: "daily", Wording: "w"}, "proposal"},
		"a kind that is none": {Draft{Trigger: Trigger{Kind: "motion"}, Days: "daily", Wording: "w", Proposal: "p"}, "motion"},
	} {
		if err := d.Check(c.dr); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	d.Persons = map[string]int{"anna": 2, "stefan": 2}
	d.Scenes = make([]Scene, 4)
	r := d.Routine(ok)
	if r.Key != "cover.wohnzimmer|closed|sunset" || r.Person != "anna" || HangsOn(r.Key) != "sunset" {
		t.Errorf("routine %+v", r)
	}
	d.Persons = map[string]int{"anna": 1, "-": 3}
	if r := d.Routine(ok); r.Person != "" {
		t.Errorf("a routine of nobody in most scenes is the house's: %+v", r)
	}
}
