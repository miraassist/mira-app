package phone

// The number Mira calls a person on for an urgent message
// (docs/spec/urgent-calls.md, decision 3): found by the person's name as
// "Ruf Stefan an" finds a contact.

// Why a person has no number for a call.
const (
	NoContact = "no_contact"
	Several   = "several"
	NoNumber  = "no_number"
)

// PersonNumber is a person's contact and number for a call, or why there is
// none (Problem, with Names the contacts that fit when there are several).
type PersonNumber struct {
	Contact string
	Number  Number
	// Mobile: the number is a mobile, else the main one or the only one.
	Mobile  bool
	Problem string
	Names   []string
}

// ForPerson finds the contact whose whole name is the person's name, else
// the one that has every word of it; of its numbers the mobile, else the
// main one, else the only one. No contact, several or no number that can be
// called: the problem says which.
func ForPerson(contacts []Contact, name string) PersonNumber {
	found := match(contacts, name)
	switch {
	case len(found) == 0:
		return PersonNumber{Problem: NoContact}
	case len(found) > 1:
		names := make([]string, len(found))
		for i, c := range found {
			names[i] = c.Name
		}
		return PersonNumber{Problem: Several, Names: names}
	}
	c := found[0]
	ns := callable(c.Numbers)
	if n, none := pick(ns, kindMobile); !none {
		return PersonNumber{Contact: c.Name, Number: n, Mobile: true}
	}
	if n, ask := pick(ns, kindNone); !ask {
		return PersonNumber{Contact: c.Name, Number: n}
	}
	if len(ns) > 0 {
		return PersonNumber{Contact: c.Name, Number: ns[0]}
	}
	return PersonNumber{Contact: c.Name, Problem: NoNumber}
}

// Dialable is a number as the line dials it.
func Dialable(n Number) string { return dialable(n.Number) }
