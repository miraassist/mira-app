package routines

import (
	"strings"
	"testing"
)

// RO-15 (the rest of the check): a time must be one, the sun needs its
// offset in the dossier, the days one of the forms, the action itself is
// no event; whose a routine is and whether it was found by voice follow
// its scenes.
func TestRO15_TheDraftsOtherChecks(t *testing.T) {
	sp := Spread{Median: "60", Minutes: 5}
	d := Dossier{Entity: "cover.wohnzimmer", Action: "closed", Sunset: &sp,
		Before: []Event{{Event: "user cover.wohnzimmer → closed"}}}
	ok := Draft{Trigger: Trigger{Kind: "sun", Sun: "sunset", Offset: 60}, Days: "mon,tue", Wording: "w", Offer: "o", Question: "q"}
	if err := d.Check(ok); err != nil {
		t.Errorf("the sun: %v", err)
	}
	for name, c := range map[string]struct {
		dr   Draft
		want string
	}{
		"a time that is none": {Draft{Trigger: Trigger{Kind: "time", Time: "25:00"}, Days: "daily", Wording: "w", Offer: "o", Question: "q"}, "25:00"},
		"sunrise not in it":   {Draft{Trigger: Trigger{Kind: "sun", Sun: "sunrise"}, Days: "daily", Wording: "w", Offer: "o", Question: "q"}, "no offset from sunrise"},
		"the action itself":   {Draft{Trigger: Trigger{Kind: "event", Event: "user cover.wohnzimmer → closed"}, Days: "daily", Wording: "w", Offer: "o", Question: "q"}, "the action itself"},
		"days":                {Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}, Days: "mo", Wording: "w", Offer: "o", Question: "q"}, `"mo"`},
		"no question":         {Draft{Trigger: Trigger{Kind: "time", Time: "22:30"}, Days: "daily", Wording: "w", Offer: "o"}, "question"},
		"a kind that is none": {Draft{Trigger: Trigger{Kind: "motion"}, Days: "daily", Wording: "w", Offer: "o", Question: "q"}, "motion"},
	} {
		if err := d.Check(c.dr); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	d.Time = Spread{Median: "23:50", Minutes: 25}
	d.Persons = map[string]int{"anna": 2, "stefan": 2}
	d.Scenes = []Scene{{Voice: true}, {Voice: true}, {Voice: true}, {}}
	r := d.Routine(ok)
	if r.Key != "cover.wohnzimmer|closed|sunset" || r.Person != "anna" || !r.Voice || r.Moment != "23:50" || r.MomentMinutes != 50 {
		t.Errorf("routine %+v", r)
	}
	d.Persons = map[string]int{"anna": 1, "-": 3}
	if r := d.Routine(ok); r.Person != "" {
		t.Errorf("a routine of nobody in most scenes is the house's: %+v", r)
	}
}

// The moment of a routine lies on the clock, around midnight too.
func TestInMoment(t *testing.T) {
	for _, c := range []struct {
		at   string
		want bool
	}{{"23:50", true}, {"00:20", true}, {"00:21", false}, {"23:19", false}, {"x", false}} {
		if got := InMoment("23:50", 30, c.at); got != c.want {
			t.Errorf("%s: %v", c.at, got)
		}
	}
}
