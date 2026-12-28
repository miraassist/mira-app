package haconv

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/store/storetest"
	"github.com/miraassist/mira-app/internal/testsupport/logcap"
)

// RO-35 The repair is in the answer of the status read that tells the
// setting, and gone from the answer of the one that tells 42 days; another
// caller's parameters are not heard.
func TestRO35_TheRepairGoesWhenTheSettingIsRaised(t *testing.T) {
	st, err := store.Open(context.Background(), store.Options{Path: storetest.Path(t), Clock: clock.Real().Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	log, _ := logcap.Logger()
	var told [3]string
	s := New(Options{Token: "secret", Store: st, Logger: log,
		Recorder: func(keepDays, autoPurge, oldest string) { told = [3]string{keepDays, autoPurge, oldest} },
		Problems: func() []Problem {
			if told[0] == "10" {
				return []Problem{{Source: "routines", Name: "recorder", Text: "only 10 days"}}
			}
			return nil
		}})
	call := func(role, query string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/v1/status"+query, nil)
		req = req.WithContext(access.WithCaller(req.Context(), access.Caller{Name: role, Roles: []string{role}}))
		rec := httptest.NewRecorder()
		s.status(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status: %d %s", rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	if got := call(access.RoleIntegration, "?recorder_keep_days=10&recorder_auto_purge=true&recorder_oldest=1797563520"); !strings.Contains(got, "only 10 days") {
		t.Errorf("no repair in the same answer: %s", got)
	}
	if told != [3]string{"10", "true", "1797563520"} {
		t.Errorf("told %v", told)
	}
	if got := call("partner", "?recorder_keep_days=42&recorder_auto_purge=true"); !strings.Contains(got, "only 10 days") {
		t.Errorf("another caller was heard: %s", got)
	}
	if got := call(access.RoleIntegration, "?recorder_keep_days=42&recorder_auto_purge=true"); strings.Contains(got, "only 10 days") {
		t.Errorf("the repair stays: %s", got)
	}
}
