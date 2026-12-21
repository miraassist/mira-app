package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/miraassist/mira-app/internal/bulletins"
)

// fakeBoard is the service's side of the bulletins: one security bulletin
// and one that can be dismissed.
type fakeBoard struct {
	mu        sync.Mutex
	asked     []string // user/lang
	dismissed []string // user/id
}

func (f *fakeBoard) List(_ context.Context, user, lang string) ([]bulletins.Shown, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, user+"/"+lang)
	return []bulletins.Shown{{ID: "sec", Kind: "security", Tone: "warning", Title: "S", Text: "s"}}, nil
}

func (f *fakeBoard) Versions() (map[string]string, bool) {
	return map[string]string{"service": "0.56.0", "integration": "0.56.0"}, true
}

func (f *fakeBoard) Dismiss(_ context.Context, user, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if id == "sec" {
		return bulletins.ErrSecurity
	}
	if id != "model" {
		return bulletins.ErrUnknown
	}
	f.dismissed = append(f.dismissed, user+"/"+id)
	return nil
}

// BU-08 Only admins see them
func TestBU08_OnlyAdminsSeeThem(t *testing.T) {
	f := &fakeBoard{}
	srv := httptest.NewServer(New(Options{Token: "secret", Bulletins: f}))
	t.Cleanup(srv.Close)
	admin := map[string]string{HeaderHAUser: "u1", HeaderHAAdmin: "1"}
	if code, body := callAs(t, srv, "GET", "/v1/ui/bulletins?lang=de", "", admin); code != http.StatusOK || !strings.Contains(body, `"id":"sec"`) ||
		!strings.Contains(body, `"versions":{"integration":"0.56.0","service":"0.56.0"}`) || !strings.Contains(body, `"runs_as_app":true`) {
		t.Errorf("admin: %d %s", code, body)
	}
	code, body := callAs(t, srv, "GET", "/v1/ui/bulletins?lang=de", "", map[string]string{HeaderHAUser: "u2", HeaderHAAdmin: "0"})
	if code != http.StatusOK || strings.TrimSpace(body) != `{"bulletins":[]}` {
		t.Errorf("no admin: %d %s", code, body)
	}
	if len(f.asked) != 1 || f.asked[0] != "u1/de" {
		t.Errorf("asked %v", f.asked)
	}
}

// BU-09 (the page's API) Dismissing, never a security bulletin
func TestBU09_DismissingOnThePageAPI(t *testing.T) {
	f := &fakeBoard{}
	srv := httptest.NewServer(New(Options{Token: "secret", Bulletins: f}))
	t.Cleanup(srv.Close)
	admin := map[string]string{HeaderHAUser: "u1", HeaderHAAdmin: "1"}
	if code, body := callAs(t, srv, "POST", "/v1/ui/bulletins/dismiss", `{"id":"model"}`, admin); code != http.StatusOK || len(f.dismissed) != 1 || f.dismissed[0] != "u1/model" {
		t.Errorf("model: %d %s %v", code, body, f.dismissed)
	}
	if code, body := callAs(t, srv, "POST", "/v1/ui/bulletins/dismiss", `{"id":"sec"}`, admin); code != http.StatusBadRequest || !strings.Contains(body, "cannot be dismissed") {
		t.Errorf("security: %d %s", code, body)
	}
	if code, _ := callAs(t, srv, "POST", "/v1/ui/bulletins/dismiss", `{"id":"x"}`, admin); code != http.StatusNotFound {
		t.Errorf("unknown: %d", code)
	}
	if code, _ := callAs(t, srv, "POST", "/v1/ui/bulletins/dismiss", `{"id":"model"}`, map[string]string{HeaderHAUser: "u2", HeaderHAAdmin: "0"}); code != http.StatusForbidden {
		t.Errorf("no admin: %d", code)
	}
}
