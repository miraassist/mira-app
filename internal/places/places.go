// Package places knows the parts of the house a message can go to
// (docs/spec/room-receiver.md): a room (an area with a satellite), a floor,
// or the areas carrying one label of Home Assistant, and which rooms each
// of them has. It is built from Mira's satellites and the registries as the
// house structure keeps them current; it reads nothing itself.
package places

import (
	"fmt"
	"slices"
	"strings"

	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/store"
)

// Places are the house's parts as receivers.
type Places struct {
	rooms map[string]bool
	snap  structure.Snapshot
}

// New builds the places from the rooms (the areas with a satellite) and
// the house structure.
func New(rooms []string, snap structure.Snapshot) Places {
	p := Places{rooms: map[string]bool{}, snap: snap}
	for _, r := range rooms {
		p.rooms[r] = true
	}
	return p
}

// Built reports whether the house structure was read: without it no floor
// and no label has a room, and their messages wait.
func (p Places) Built() bool { return p.snap.AreaNames != nil }

// Covers reports whether a message to r is heard in area: the house in
// every room, a room in itself, a floor in the rooms on it, a label in the
// rooms whose area carries it. A person and an unknown receiver are no
// place and cover nothing.
func (p Places) Covers(r store.Receiver, area string) bool {
	switch r.Kind() {
	case store.ToHouse:
		return true
	case store.ToArea:
		return r.ID() == area
	case store.ToFloor:
		return area != "" && p.snap.AreaFloor[area] == r.ID()
	case store.ToLabel:
		return slices.Contains(p.snap.AreaLabels[area], r.ID())
	}
	return false
}

// Rooms are a place's rooms, sorted; none for the house, a person or an
// unknown receiver.
func (p Places) Rooms(r store.Receiver) []string {
	if !r.IsPlace() {
		return nil
	}
	var out []string
	for room := range p.rooms {
		if p.Covers(r, room) {
			out = append(out, room)
		}
	}
	slices.Sort(out)
	return out
}

// Name is how Home Assistant names a place; its id when it has no name.
func (p Places) Name(r store.Receiver) string {
	var name string
	switch r.Kind() {
	case store.ToArea:
		name = p.snap.AreaNames[r.ID()]
	case store.ToFloor:
		name = p.snap.FloorNames[r.ID()]
	case store.ToLabel:
		name = p.snap.LabelNames[r.ID()]
	}
	if name == "" {
		return r.ID()
	}
	return name
}

// Known reports whether Home Assistant knows the place.
func (p Places) Known(r store.Receiver) bool {
	var ok bool
	switch r.Kind() {
	case store.ToArea:
		_, ok = p.snap.AreaNames[r.ID()]
		ok = ok || p.rooms[r.ID()]
	case store.ToFloor:
		_, ok = p.snap.FloorNames[r.ID()]
	case store.ToLabel:
		_, ok = p.snap.LabelNames[r.ID()]
	}
	return ok
}

// Error is why a place cannot be a receiver.
type Error struct {
	Receiver store.Receiver
	// Name is the place's name as Home Assistant has it.
	Name string
	// Unknown: Home Assistant does not know the place; else it has no
	// room, so nobody would hear the message.
	Unknown bool
}

func (e *Error) Error() string {
	what := map[store.ReceiverKind]string{store.ToArea: "area", store.ToFloor: "floor", store.ToLabel: "label"}[e.Receiver.Kind()]
	if e.Unknown {
		return fmt.Sprintf("%s %s is not known to Home Assistant", what, e.Receiver.ID())
	}
	if e.Receiver.Kind() == store.ToArea {
		return fmt.Sprintf("area %s (%s) has no satellite; nobody would hear the message", e.Receiver.ID(), e.Name)
	}
	return fmt.Sprintf("%s %s (%s) has no room with a satellite; nobody would hear the message", what, e.Receiver.ID(), e.Name)
}

// Check says whether a place can be a receiver (decision 6): Home Assistant
// knows it and it has a room. Nil for the house and a person.
func (p Places) Check(r store.Receiver) error {
	if !r.IsPlace() {
		return nil
	}
	if !p.Known(r) {
		return &Error{Receiver: r, Name: r.ID(), Unknown: true}
	}
	if len(p.Rooms(r)) == 0 {
		return &Error{Receiver: r, Name: p.Name(r)}
	}
	return nil
}

// Find is the place a name stands for, as the model gives it in
// message_send's "to": a room, else a floor, else a label (decision 4 of
// the conversation step: a person comes before all of them, which the
// caller checks first). Its id or its name, case and spaces ignored. A room
// is an area with a satellite; an area without one is not found.
func (p Places) Find(name string) (store.Receiver, bool) {
	key := normal(name)
	if key == "" {
		return "", false
	}
	for _, room := range sortedKeys(p.rooms) {
		if normal(room) == key || normal(p.snap.AreaNames[room]) == key {
			return store.AreaReceiver(room), true
		}
	}
	if id, ok := p.snap.AreaKeys[key]; ok && p.rooms[id] {
		return store.AreaReceiver(id), true
	}
	for _, id := range sortedKeys(p.snap.FloorNames) {
		if normal(id) == key || normal(p.snap.FloorNames[id]) == key {
			return store.FloorReceiver(id), true
		}
	}
	for _, id := range sortedKeys(p.snap.LabelNames) {
		if normal(id) == key || normal(p.snap.LabelNames[id]) == key {
			return store.LabelReceiver(id), true
		}
	}
	return "", false
}

// Listed renders the rooms, the floors with a room and the labels with a
// room as "Name (id)", each kind on its own line after its heading, for a
// model that writes a receiver's id (the task drafting); "" without any.
func (p Places) Listed(rooms, floors, labels string) string {
	var b strings.Builder
	line := func(head string, ids []string, kind func(string) store.Receiver) {
		var parts []string
		for _, id := range ids {
			r := kind(id)
			if r.Kind() != store.ToArea && len(p.Rooms(r)) == 0 {
				continue
			}
			parts = append(parts, fmt.Sprintf("%s (%s)", p.Name(r), id))
		}
		if len(parts) > 0 {
			fmt.Fprintf(&b, "%s: %s\n", head, strings.Join(parts, ", "))
		}
	}
	line(rooms, sortedKeys(p.rooms), store.AreaReceiver)
	line(floors, sortedKeys(p.snap.FloorNames), store.FloorReceiver)
	line(labels, sortedKeys(p.snap.LabelNames), store.LabelReceiver)
	return strings.TrimRight(b.String(), "\n")
}

func normal(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(s, "_", " ")), " "))
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Named is what a caller names as the receiver of a message: Receiver (the
// house or a person's key, as before) and at most one of Area, Floor and
// Label (docs/spec/room-receiver.md, decisions 5, 9, 10).
type Named struct {
	Receiver, Area, Floor, Label string
	// Confidentiality is the message's: a part of the house takes only a
	// normal one.
	Confidentiality string
}

// Choose is the receiver named: a part of the house when one of Area,
// Floor, Label is given, else Receiver as it is (the house when empty). It
// refuses two places, a place with a person, and a place with a
// confidential or private message, naming the conflict; and a place that
// cannot be a receiver (Check). A person's key is the caller's to check.
func (p Places) Choose(n Named) (store.Receiver, error) {
	var given []string
	var r store.Receiver
	for _, f := range []struct{ field, id string }{{"area", n.Area}, {"floor", n.Floor}, {"label", n.Label}} {
		id := strings.TrimSpace(f.id)
		if id == "" {
			continue
		}
		given = append(given, f.field+" "+id)
		switch f.field {
		case "area":
			r = store.AreaReceiver(id)
		case "floor":
			r = store.FloorReceiver(id)
		default:
			r = store.LabelReceiver(id)
		}
	}
	receiver := strings.TrimSpace(n.Receiver)
	if k := store.Receiver(receiver).Kind(); receiver != "" && k != store.ToHouse && k != store.ToPerson {
		return "", fmt.Errorf("receiver %s: the receiver is house or a person; a place goes in area, floor or label", receiver)
	}
	switch {
	case len(given) == 0:
		if receiver == "" {
			return store.ReceiverHouse, nil
		}
		return store.Receiver(receiver), nil
	case len(given) > 1:
		return "", fmt.Errorf("one place only: %s", strings.Join(given, " and "))
	case receiver != "" && store.Receiver(receiver) != store.ReceiverHouse:
		return "", fmt.Errorf("%s cannot go with the receiver %s: a message is for a person or a part of the house", given[0], receiver)
	case n.Confidentiality != "" && n.Confidentiality != store.ConfidentialityNormal:
		return "", fmt.Errorf("%s cannot go with confidentiality %s: a %s message is for one person", given[0], n.Confidentiality, n.Confidentiality)
	}
	if err := p.Check(r); err != nil {
		return "", err
	}
	return r, nil
}
