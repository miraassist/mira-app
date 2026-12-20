package haconv

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/places"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// placesServer is the service with the house of
// docs/spec/room-receiver.feature: the Küche on the Erdgeschoss, the Garten
// without a satellite.
func placesServer(t *testing.T) (*httptest.Server, *store.Store) {
	t.Helper()
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	snap := structure.Build(structure.Registry{
		Areas:  []haws.Area{{AreaID: "kueche", Name: "Küche", FloorID: "erdgeschoss"}, {AreaID: "garten", Name: "Garten"}},
		Floors: []haws.Floor{{FloorID: "erdgeschoss", Name: "Erdgeschoss"}},
	})
	srv := httptest.NewServer(New(Options{
		Token: "secret", Conversation: &fakeConversation{}, Store: st, Version: "test",
		Persons: func() map[string]config.Person {
			return map[string]config.Person{"anna": {Channels: []string{"notify.anna"}}}
		},
		Places: func() places.Places { return places.New([]string{"kueche"}, snap) },
		Checks: map[string]HealthCheck{"ha": func(context.Context) error { return errors.New("not connected") }},
	}))
	t.Cleanup(srv.Close)
	return srv, st
}

func TestRE01_TheServicePutsAMessageForARoom(t *testing.T) {
	srv, st := placesServer(t)
	code, body := do(t, srv, "POST", "/v1/messages", "secret", `{"text":"Die Waschmaschine ist fertig.","area":"kueche"}`)
	if code != 201 {
		t.Fatalf("status %d %v", code, body)
	}
	m, _ := st.GetMessage(context.Background(), body["id"].(string))
	if m.Receiver != "area:kueche" || m.Kind != store.KindSimple {
		t.Errorf("message: %+v", m)
	}
	code, body = do(t, srv, "POST", "/v1/messages", "secret", `{"text":"Heizung","floor":"erdgeschoss","receiver":"house"}`)
	if m, _ := st.GetMessage(context.Background(), body["id"].(string)); code != 201 || m.Receiver != "floor:erdgeschoss" {
		t.Errorf("floor: %d %+v", code, m)
	}
}

func TestRE07_TheServiceRefusesWhatCannotBeAReceiver(t *testing.T) {
	srv, st := placesServer(t)
	for body, want := range map[string]string{
		`{"text":"x","area":"garten"}`:    "area garten (Garten) has no satellite",
		`{"text":"x","label":"nirgends"}`: "label nirgends is not known to Home Assistant",
	} {
		code, got := do(t, srv, "POST", "/v1/messages", "secret", body)
		if code != 400 || !strings.Contains(got["error"].(string), want) {
			t.Errorf("%s: %d %v, want %q", body, code, got, want)
		}
	}
	if list, _ := st.ListMessages(context.Background(), store.MessageFilter{}); len(list) != 0 {
		t.Errorf("stored: %+v", list)
	}
}

func TestRE08_TheServiceRefusesTwoPlacesAPersonOrConfidential(t *testing.T) {
	srv, _ := placesServer(t)
	for body, want := range map[string]string{
		`{"text":"x","area":"kueche","floor":"erdgeschoss"}`:            "one place only",
		`{"text":"x","area":"kueche","receiver":"anna"}`:                "cannot go with the receiver anna",
		`{"text":"x","area":"kueche","confidentiality":"confidential"}`: "cannot go with confidentiality confidential",
		`{"text":"x","area":"kueche","receiver":"persons"}`:             "cannot go with the receiver persons",
	} {
		code, got := do(t, srv, "POST", "/v1/messages", "secret", body)
		if code != 400 || !strings.Contains(got["error"].(string), want) {
			t.Errorf("%s: %d %v, want %q", body, code, got, want)
		}
	}
}
