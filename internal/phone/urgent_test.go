package phone

import "testing"

func TestForPerson(t *testing.T) {
	contacts := []Contact{
		{Name: "Stefan Rinke", Numbers: []Number{{Number: "030 1", Type: "home", Main: true}, {Number: "+49 151 2", Type: "mobile"}}},
		{Name: "Anna", Numbers: []Number{{Number: "030 3", Type: "home"}, {Number: "030 4", Type: "work", Main: true}}},
		{Name: "Ben Fake", Numbers: []Number{{Number: "030 5", Type: "work"}, {Number: "030 6", Type: "home"}}},
		{Name: "Ben Groß", Numbers: []Number{{Number: "030 7", Type: "home"}}},
		{Name: "Fax", Numbers: []Number{{Number: "030 8", Type: "fax_work"}}},
	}
	for name, want := range map[string]PersonNumber{
		"Stefan":   {Contact: "Stefan Rinke", Number: Number{Number: "+49 151 2", Type: "mobile"}, Mobile: true},
		"anna":     {Contact: "Anna", Number: Number{Number: "030 4", Type: "work", Main: true}},
		"Ben":      {Problem: Several},
		"Ben Fake": {Contact: "Ben Fake", Number: Number{Number: "030 5", Type: "work"}},
		"Carl":     {Problem: NoContact},
		"Fax":      {Contact: "Fax", Problem: NoNumber},
	} {
		got := ForPerson(contacts, name)
		if got.Contact != want.Contact || got.Number != want.Number || got.Mobile != want.Mobile || got.Problem != want.Problem {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	if got := ForPerson(contacts, "Ben"); len(got.Names) != 2 {
		t.Errorf("Ben: names %v", got.Names)
	}
}
