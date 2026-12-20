package store

import "strings"

// Receiver is whom a message is for (docs/spec/room-receiver.md, decision 7):
// the house, a person, or a part of the house: a room (an area), a floor, or
// the areas carrying one label of Home Assistant. Stored as the text of the
// column messages.receiver: "house", a person's key, "area:<id>",
// "floor:<id>", "label:<id>". A reader asks its Kind instead of comparing
// texts.
type Receiver string

// ReceiverKind is what a Receiver names.
type ReceiverKind int

const (
	// ToUnknown is a text the store does not know: a prefix of a newer
	// service, or a damaged row. Such a message is left out of every
	// delivery and list.
	ToUnknown ReceiverKind = iota
	ToHouse
	ToPerson
	ToArea
	ToFloor
	ToLabel
)

// ReceiverHouse is the house as receiver: anyone present may hear the message.
const ReceiverHouse Receiver = "house"

// The prefixes of a part of the house, as the threads' places use them.
const (
	prefixArea  = "area:"
	prefixFloor = "floor:"
	prefixLabel = "label:"
)

// PersonReceiver is a person's key as receiver.
func PersonReceiver(key string) Receiver { return Receiver(key) }

// AreaReceiver is a room as receiver.
func AreaReceiver(id string) Receiver { return Receiver(prefixArea + id) }

// FloorReceiver is a floor as receiver: the rooms on it.
func FloorReceiver(id string) Receiver { return Receiver(prefixFloor + id) }

// LabelReceiver is a label of areas as receiver: the rooms whose area
// carries it.
func LabelReceiver(id string) Receiver { return Receiver(prefixLabel + id) }

// Kind says what r names. The empty text is the house, as a message put
// without a receiver is.
func (r Receiver) Kind() ReceiverKind {
	s := string(r)
	switch {
	case s == "" || r == ReceiverHouse:
		return ToHouse
	case strings.HasPrefix(s, prefixArea) && len(s) > len(prefixArea):
		return ToArea
	case strings.HasPrefix(s, prefixFloor) && len(s) > len(prefixFloor):
		return ToFloor
	case strings.HasPrefix(s, prefixLabel) && len(s) > len(prefixLabel):
		return ToLabel
	case strings.Contains(s, ":"):
		return ToUnknown
	}
	return ToPerson
}

// ID is the person's key, or the area's, floor's or label's id; "" for the
// house and for an unknown text.
func (r Receiver) ID() string {
	s := string(r)
	switch r.Kind() {
	case ToPerson:
		return s
	case ToArea:
		return s[len(prefixArea):]
	case ToFloor:
		return s[len(prefixFloor):]
	case ToLabel:
		return s[len(prefixLabel):]
	}
	return ""
}

// Person is the person's key when r is a person, else "".
func (r Receiver) Person() string {
	if r.Kind() == ToPerson {
		return string(r)
	}
	return ""
}

// IsHouse reports whether r is the house.
func (r Receiver) IsHouse() bool { return r.Kind() == ToHouse }

// IsPlace reports whether r is a part of the house: a room, a floor or a
// label.
func (r Receiver) IsPlace() bool {
	k := r.Kind()
	return k == ToArea || k == ToFloor || k == ToLabel
}

// String is the stored text.
func (r Receiver) String() string { return string(r) }
