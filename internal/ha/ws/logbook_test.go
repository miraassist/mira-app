package ws_test

import (
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/testsupport/fakeha"
)

// The logbook as the test HA answered it (2026-12-12): a user's call, a
// change of the device itself, an automation; an entry without an entity
// is left out.
func TestLogbookReadsWhoCausedAChange(t *testing.T) {
	srv := fakeha.New()
	defer srv.Close()
	srv.SetRawList("logbook/get_events", `[
 {"state": "on", "entity_id": "light.kueche", "when": 1797076517.778, "context_user_id": "u1", "context_domain": "light", "context_service": "turn_on", "context_event_type": "call_service"},
 {"state": "off", "entity_id": "light.kueche", "when": 1797076525.790},
 {"state": "on", "entity_id": "light.kueche", "when": 1797076536.831, "context_event_type": "automation_triggered", "context_entity_id": "automation.probe", "context_user_id": "u1"},
 {"state": "on", "when": 1797076540.0, "message": "started"}]`)
	c, ctx := startClient(t, srv, "test-token")
	start := time.Date(2026, 12, 12, 11, 0, 0, 0, time.UTC)
	got, err := c.Logbook(ctx, []string{"light.kueche"}, start, start.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].UserID != "u1" || got[0].EventType != "call_service" || got[1].UserID != "" ||
		got[1].EventType != "" || got[2].EventType != "automation_triggered" || got[0].At.Unix() != 1797076517 {
		t.Errorf("entries %+v", got)
	}
}

// Histories reads several entities in one call.
func TestHistoriesReadsSeveralEntities(t *testing.T) {
	srv := fakeha.New()
	defer srv.Close()
	srv.SetRawList("history/history_during_period", `{"binary_sensor.haustuer": [{"s": "off", "lu": 1797076000}, {"s": "on", "lu": 1797076300}], "person.anna": [{"s": "home", "lu": 1797070000}]}`)
	c, ctx := startClient(t, srv, "test-token")
	start := time.Date(2026, 12, 12, 11, 0, 0, 0, time.UTC)
	got, err := c.Histories(ctx, []string{"binary_sensor.haustuer", "person.anna"}, start, start.Add(15*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(got["binary_sensor.haustuer"]) != 2 || got["binary_sensor.haustuer"][1].State != "on" || len(got["person.anna"]) != 1 {
		t.Errorf("histories %+v", got)
	}
}

// ActionCalls keeps a domain's calls with who called, as the test HA
// (2026.12) and a real house answered them on 2026-12-27; a row that does
// not parse is left out, and neither the log nor an error shows any data.
func TestActionCallsReadsWhoCalled(t *testing.T) {
	srv := fakeha.New()
	defer srv.Close()
	srv.SetRawList("logbook/get_action_calls", `[
 {"domain": "cover", "service": "set_cover_position", "service_data": {"entity_id": "cover.a", "position": 20}, "when": 1798390992.27, "context_user_id": "u1"},
 {"domain": "alarm_control_panel", "service": "alarm_disarm", "service_data": {"code": "4711"}, "when": 1798390993.0, "context_user_id": "u1"},
 {"domain": "cover", "service": "open_cover", "service_data": {"entity_id": ["cover.a"]}, "when": 1798390994.0, "context_event_type": "scheduler_triggered"},
 {"domain": 4711, "service": "x", "when": 1798390995.0}]`)
	c, ctx := startClient(t, srv, "test-token")
	start := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	got, err := c.ActionCalls(ctx, "cover", start, start.Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Service != "set_cover_position" || got[0].UserID != "u1" || got[0].EventType != "" ||
		got[1].EventType != "scheduler_triggered" || got[0].At.Unix() != 1798390992 {
		t.Errorf("calls %+v", got)
	}
	srv.SetRawList("logbook/get_action_calls", `{"code": "4711"}`)
	if _, err := c.ActionCalls(ctx, "cover", start, start.Add(24*time.Hour)); err == nil || strings.Contains(err.Error(), "4711") {
		t.Errorf("an answer that is no list: %v", err)
	}
}
