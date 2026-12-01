package wifi

import (
	"errors"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

// FB-31: a joined Wi-Fi whose state cannot be read counts as not up yet;
// when the wait runs out, its error names why the state could not be read
// (docs/spec/fallbacks.md, row 38).
func TestFB31_AWifiStateThatCannotBeReadIsNamedWhenTheJoinRunsOut(t *testing.T) {
	var answer dbus.Variant
	var readErr error
	s := &joinState{read: func() (dbus.Variant, error) { return answer, readErr }}
	timeout := errors.New("the device's Wi-Fi was not up within 20s")

	// Given the state cannot be read
	readErr = errors.New("org.freedesktop.DBus.Error.UnknownObject")
	if up, err := s.up(); up || err != nil {
		t.Fatalf("unreadable: up %v, err %v", up, err)
	}
	// Then the wait's error names why
	got := s.explain(timeout)
	if !errors.Is(got, timeout) || !strings.Contains(got.Error(), "its state could not be read: org.freedesktop.DBus.Error.UnknownObject") {
		t.Errorf("explained: %v", got)
	}

	// But after a read that worked, the error is the wait's own
	readErr, answer = nil, dbus.MakeVariant(uint32(1)) // activating
	if up, err := s.up(); up || err != nil {
		t.Fatalf("activating: up %v, err %v", up, err)
	}
	if got := s.explain(timeout); !errors.Is(got, timeout) {
		t.Errorf("after a good read: %v", got)
	}
	answer = dbus.MakeVariant(uint32(activeUp))
	if up, err := s.up(); !up || err != nil {
		t.Errorf("up: %v, %v", up, err)
	}
	answer = dbus.MakeVariant(uint32(activeDown))
	if up, err := s.up(); up || err == nil {
		t.Errorf("down: %v, %v", up, err)
	}
}
