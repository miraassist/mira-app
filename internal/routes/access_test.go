package routes

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
)

// TestPM51_TheServicesInboxRouteTakesAnInboxToken sends an inbox token's
// call through the check built from the service's own routes, as the running
// service builds it (cmd/mira), not from the rights' table.
func TestPM51_TheServicesInboxRouteTakesAnInboxToken(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	k, err := access.New(ctx, st, "integration-token", slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	rr, err := access.NewRouteRights(All("test"))
	if err != nil {
		t.Fatal(err)
	}
	k.SetRoutes(rr)
	inbox, _, err := k.Make(ctx, "Paperless", access.RoleInbox)
	if err != nil {
		t.Fatal(err)
	}
	var passed bool
	h := k.Check(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { passed = true }))
	req := httptest.NewRequest(http.MethodPost, "/v1/inbox/paperless", nil)
	req.Header.Set("Authorization", "Bearer "+inbox)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !passed {
		t.Fatalf("the inbox token's call was not passed on: %d %s", rec.Code, rec.Body)
	}
}
