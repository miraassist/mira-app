package haconv

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/removal"
)

func postCleanup(t *testing.T, h http.Handler) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/cleanup", nil)
	req.Header.Set("Authorization", "Bearer api-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// docs/spec/removal.md, step 1.
func TestUN06_WithoutHomeAssistantNothingIsDeleted(t *testing.T) {
	h := New(Options{Token: "api-token", Version: "test", Cleanup: func(context.Context) (removal.Result, error) {
		return removal.Result{}, errors.New("home assistant is not connected")
	}})
	rec := postCleanup(t, h)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "not connected") {
		t.Fatalf("answer = %d %s", rec.Code, rec.Body)
	}
}

// The answer carries the result; a service without a cleanup answers 404.
func TestCleanupAnswersTheResult(t *testing.T) {
	h := New(Options{Token: "api-token", Version: "test", Cleanup: func(context.Context) (removal.Result, error) {
		return removal.Result{Automations: 2, Scripts: 1, Blueprints: 3, Kept: []string{"mira/x.yaml"}, Failed: []string{}}, nil
	}})
	rec := postCleanup(t, h)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"automations":2`) || !strings.Contains(rec.Body.String(), `"kept":["mira/x.yaml"]`) {
		t.Fatalf("answer = %d %s", rec.Code, rec.Body)
	}
	if rec := postCleanup(t, New(Options{Token: "api-token", Version: "test"})); rec.Code != http.StatusNotFound {
		t.Fatalf("without cleanup: %d", rec.Code)
	}
}
