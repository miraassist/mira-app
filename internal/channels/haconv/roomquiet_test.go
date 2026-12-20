package haconv

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// Quiet mode per room (docs/spec/room-quiet.md, step 1): the route and the
// status.

func roomServer(t *testing.T, path string) *httptest.Server {
	t.Helper()
	st, err := store.Open(context.Background(), store.Options{Path: path, Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	srv := httptest.NewServer(New(Options{Token: "secret", Store: st, Version: "test",
		Rooms: func() []string { return []string{"kueche", "schlafzimmer"} }}))
	t.Cleanup(srv.Close)
	return srv
}

// RQ-01 Switching a room's quiet mode
func TestRQ01_SwitchingARoomsQuietMode(t *testing.T) {
	path := storetest.Path(t)
	srv := roomServer(t, path)
	code, body := do(t, srv, "PUT", "/v1/rooms/schlafzimmer/quiet_mode", "secret", `{"enabled":true}`)
	if code != 200 || body["area"] != "schlafzimmer" || body["quiet_mode"] != true {
		t.Fatalf("PUT = %d %v", code, body)
	}
	code, body = do(t, srv, "GET", "/v1/status", "secret", "")
	if code != 200 || fmt.Sprint(body["quiet_rooms"]) != "[schlafzimmer]" || body["quiet_mode"] != false {
		t.Fatalf("status = %d %v", code, body)
	}
	// After a restart of the service it is still on.
	srv.Close()
	again := roomServer(t, path)
	if _, body := do(t, again, "GET", "/v1/status", "secret", ""); fmt.Sprint(body["quiet_rooms"]) != "[schlafzimmer]" {
		t.Fatalf("after a restart: %v", body)
	}
	// Off again: the status names no room, as an empty list.
	if code, _ := do(t, again, "PUT", "/v1/rooms/schlafzimmer/quiet_mode", "secret", `{"enabled":false}`); code != 200 {
		t.Fatalf("off = %d", code)
	}
	if _, body := do(t, again, "GET", "/v1/status", "secret", ""); fmt.Sprint(body["quiet_rooms"]) != "[]" {
		t.Fatalf("off: %v", body)
	}
	if code, _ := do(t, again, "PUT", "/v1/rooms/schlafzimmer/quiet_mode", "secret", `{}`); code != 400 {
		t.Errorf("missing enabled = %d", code)
	}
}

// RQ-08 What fails (the route's part): a PUT for an area that is no room
// answers 404 naming it.
func TestRQ08_APutForAnAreaThatIsNoRoom(t *testing.T) {
	srv := roomServer(t, storetest.Path(t))
	code, body := do(t, srv, "PUT", "/v1/rooms/garage/quiet_mode", "secret", `{"enabled":true}`)
	if msg, _ := body["error"].(string); code != 404 || !strings.Contains(msg, `"garage"`) {
		t.Fatalf("%d %v", code, body)
	}
}
