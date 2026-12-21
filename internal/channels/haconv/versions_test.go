package haconv

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// UR-13 (the service's part) and BU-14 (the parameter fritz) The
// integration's status call names its version (its header), Music
// Assistant's and Mira FRITZ!Box's (the parameters); another
// caller's are not heard, and an older integration's call names none.
func TestUR13_TheStatusCallNamesTheIntegrationsVersions(t *testing.T) {
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	log, _ := logcap.Logger()
	type named struct{ integration, ma, fritz string }
	var got []named
	s := New(Options{Token: "secret", Store: st, Logger: log,
		IntegrationVersions: func(i, m, f string) { got = append(got, named{i, m, f}) }})
	call := func(c access.Caller, version, query string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/v1/status"+query, nil)
		if version != "" {
			req.Header.Set("X-Mira-Integration", version)
		}
		req = req.WithContext(access.WithCaller(req.Context(), c))
		rec := httptest.NewRecorder()
		s.status(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status: %d %s", rec.Code, rec.Body)
		}
	}
	integration := access.Caller{Name: access.RoleIntegration, Roles: []string{access.RoleIntegration}}
	call(integration, "0.42.0", "?music_assistant=2.7.3&fritz=0.8.0")
	call(access.Caller{Name: "pro", TokenID: "t1", Roles: []string{"partner"}}, "6.6.6", "?music_assistant=6.6.6&fritz=6.6.6")
	call(integration, "", "")
	if len(got) != 2 || got[0] != (named{"0.42.0", "2.7.3", "0.8.0"}) || got[1] != (named{}) {
		t.Errorf("heard %+v", got)
	}
}
