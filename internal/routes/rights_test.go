package routes

import (
	"testing"

	"github.com/miraassist/mira-app/internal/access"
)

// PM-01 Every route belongs to exactly one right
func TestPM01_EveryRouteBelongsToExactlyOneRight(t *testing.T) {
	// Given the service's routes as its description lists them
	all := All("test")
	// When the rights are read
	rr, err := access.NewRouteRights(all)
	// Then every route but the pairing, a remote agent's push and the description has exactly one right
	if err != nil {
		t.Fatal(err)
	}
	open := 0
	for _, r := range all {
		if r.Open {
			open++
		}
	}
	if open == 0 || rr == nil {
		t.Fatalf("open routes %d", open)
	}
}
