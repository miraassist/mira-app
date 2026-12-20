package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// RQ-07 A room that goes away (docs/spec/room-quiet.md, decision 8)
func TestRQ07_ARoomThatGoesAway(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	log, lines := logcap.Logger()
	cfg := &fakeConfig{sections: map[string]json.RawMessage{"notifier": json.RawMessage(`{}`)}, written: map[string]bool{}, fromHA: map[string]bool{}}
	srv := httptest.NewServer(New(Options{Token: "secret", Sections: []string{"notifier", "persons", "satellites"}, Config: cfg, Store: st, Logger: log}))
	t.Cleanup(srv.Close)
	// Given the Küche is in quiet mode, the Schlafzimmer too
	for _, area := range []string{"kueche", "schlafzimmer"} {
		if err := st.SetBool(ctx, store.QuietRoomKey(area), true); err != nil {
			t.Fatal(err)
		}
	}
	// When the rooms the integration sends no longer have the Küche
	if code, body := call(t, srv, "PUT", "/v1/ui/ha", "secret",
		`{"persons":{},"rooms":[{"area":"schlafzimmer","satellite":"assist_satellite.schlafzimmer"}]}`); code != 200 {
		t.Fatalf("%d %s", code, body)
	}
	// Then the key quiet_mode:kueche is dropped, with a log line naming the room
	if rooms, err := st.QuietRooms(ctx); err != nil || fmt.Sprint(rooms) != "[schlafzimmer]" {
		t.Fatalf("quiet rooms %v %v", rooms, err)
	}
	if lines.Line("room gone, its quiet mode dropped", "area=kueche") == "" {
		t.Errorf("no log line: %s", lines)
	}
}
