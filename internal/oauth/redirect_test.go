package oauth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/miraassist/mira-app/internal/skills"
)

// apiSkill is a skill "dienst" without a login whose api section is the
// given YAML list (docs/spec/api-tools.md, decision 8).
func apiSkill(t *testing.T, api string) skills.Skill {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "dienst")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	md := "---\nname: dienst\ndescription: Dienst\nmetadata:\n  mira:\n    api:\n" + api + "---\nDienst.\n"
	star := "def holen():\n    \"\"\"Holt.\"\"\"\n    return None\n"
	for name, body := range map[string]string{"SKILL.md": md, "tools.star": star} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	loaded, problems := skills.Load([]string{filepath.Dir(dir)}, map[string]map[string]any{"dienst": {}})
	if len(problems) > 0 || len(loaded) != 1 {
		t.Fatalf("the skill did not load: %v", problems)
	}
	return loaded[0]
}

// seen records the paths a server was asked, with their method.
type seen struct {
	mu    sync.Mutex
	calls []string
}

func (s *seen) add(r *http.Request) {
	s.mu.Lock()
	s.calls = append(s.calls, r.Method+" "+r.URL.Path)
	s.mu.Unlock()
}

func (s *seen) list() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.calls...)
}

// SL-26 A redirect inside the api section is followed
func TestSL26_ARedirectInsideTheAPISectionIsFollowed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/alt" {
			http.Redirect(w, r, "/api/neu", http.StatusMovedPermanently)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	// Given a skill whose api prefix allows GET
	m := plainManager(t, apiSkill(t, "      - url: "+srv.URL+"/api/\n"), srv.Client())
	// When its service answers a call with a redirect to another address below the prefix
	status, body, err := m.Request(context.Background(), "dienst", "GET", srv.URL+"/api/alt", nil)
	// Then the call gets the answer of that address
	if err != nil || status != http.StatusOK || string(body) != `{"ok":true}` {
		t.Fatalf("%d %s %v", status, body, err)
	}
}

// SL-27 A redirect outside the api section ends the call
func TestSL27_ARedirectOutsideTheAPISectionEndsTheCall(t *testing.T) {
	var other seen
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { other.add(r) }))
	defer elsewhere.Close()
	var own seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		own.add(r)
		switch r.URL.Path {
		case "/api/fremd":
			http.Redirect(w, r, elsewhere.URL+"/router/admin", http.StatusFound)
		case "/api/daneben":
			http.Redirect(w, r, "/intern/geheim", http.StatusFound)
		}
	}))
	defer srv.Close()
	// Given a skill without a login whose api prefix names a token
	m := plainManager(t, apiSkill(t, "      - url: "+srv.URL+"/api/\n        token: abc\n"), srv.Client())
	// When its service redirects a call to another host, or to a path outside the prefixes
	for path, target := range map[string]string{"/api/fremd": elsewhere.URL + "/router/admin", "/api/daneben": srv.URL + "/intern/geheim"} {
		_, _, err := m.Request(context.Background(), "dienst", "GET", srv.URL+path, nil)
		// Then the call fails naming the status, the address and the skill
		if err == nil || !strings.Contains(err.Error(), "302 to "+target+" is not allowed for dienst") {
			t.Errorf("%s: %v", path, err)
		}
	}
	// And nothing is sent to that address
	if got := other.list(); len(got) != 0 {
		t.Errorf("the other host was asked: %v", got)
	}
	if got := own.list(); len(got) != 2 {
		t.Errorf("own calls %v", got)
	}
	for _, c := range own.list() {
		if strings.Contains(c, "/intern/") {
			t.Errorf("the path outside the prefix was asked: %v", own.list())
		}
	}
}

// SL-28 A redirect keeps to the methods allowed
func TestSL28_ARedirectKeepsToTheMethodsAllowed(t *testing.T) {
	var calls seen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.add(r)
		switch {
		case r.URL.Path == "/schreiben/ding":
			http.Redirect(w, r, "/lesen/ding", http.StatusTemporaryRedirect)
		case strings.HasPrefix(r.URL.Path, "/lesen/kreis"):
			// a redirect to itself, ever on
			http.Redirect(w, r, r.URL.Path+"x", http.StatusFound)
		}
	}))
	defer srv.Close()
	// Given a skill whose api allows POST below one prefix and only GET below another
	m := plainManager(t, apiSkill(t, "      - url: "+srv.URL+"/schreiben/\n        methods: [POST]\n      - url: "+srv.URL+"/lesen/\n"), srv.Client())
	// When a POST is redirected with 307 to the prefix that allows only GET
	_, _, err := m.Request(context.Background(), "dienst", "POST", srv.URL+"/schreiben/ding", []byte(`{"a":1}`))
	// Then the call fails and nothing is sent there
	if err == nil || !strings.Contains(err.Error(), "307 to "+srv.URL+"/lesen/ding is not allowed for dienst") {
		t.Errorf("307: %v", err)
	}
	for _, c := range calls.list() {
		if strings.HasPrefix(c, "POST /lesen/") {
			t.Errorf("the POST reached the prefix that allows only GET: %v", calls.list())
		}
	}
	// And after more than 5 redirects inside the prefix the call fails too
	before := len(calls.list())
	_, _, err = m.Request(context.Background(), "dienst", "GET", srv.URL+"/lesen/kreis", nil)
	if err == nil || !strings.Contains(err.Error(), "more than 5 redirects for dienst") {
		t.Errorf("a loop: %v", err)
	}
	if n := len(calls.list()) - before; n != 6 {
		t.Errorf("%d requests in the loop, want the first and 5 redirects", n)
	}
}

// SL-29 A redirect from http to https at the same address is followed
func TestSL29_ARedirectFromHTTPToHTTPSAtTheSameAddressIsFollowed(t *testing.T) {
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"sicher":"` + r.URL.Path + "?" + r.URL.RawQuery + `"}`))
	}))
	defer secure.Close()
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/anderswo" {
			http.Redirect(w, r, secure.URL+"/intern", http.StatusMovedPermanently)
			return
		}
		// the same path and query over https (the test's servers differ only in the port)
		http.Redirect(w, r, secure.URL+r.URL.RequestURI(), http.StatusMovedPermanently)
	}))
	defer plain.Close()
	// Given a skill whose api prefix is an http address
	m := plainManager(t, apiSkill(t, "      - url: "+plain.URL+"/api/\n"), secure.Client())
	// When its service redirects to the same host, path and query over https
	status, body, err := m.Request(context.Background(), "dienst", "GET", plain.URL+"/api/liste?seite=2", nil)
	// Then the call gets the answer over https
	if err != nil || status != http.StatusOK || string(body) != `{"sicher":"/api/liste?seite=2"}` {
		t.Fatalf("%d %s %v", status, body, err)
	}
	// And a redirect to https at another path outside the prefixes ends the call
	if _, _, err := m.Request(context.Background(), "dienst", "GET", plain.URL+"/api/anderswo", nil); err == nil ||
		!strings.Contains(err.Error(), "301 to "+secure.URL+"/intern is not allowed for dienst") {
		t.Errorf("another path: %v", err)
	}
}
