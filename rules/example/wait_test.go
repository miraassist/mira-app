//go:build rulesexample

package example

import (
	"testing"
	"time"
)

// A test that waits in real time.
func TestWaits(t *testing.T) {
	time.Sleep(time.Millisecond)
}
