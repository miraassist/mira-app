package oauth_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// FB-30: a 401 the transport cannot renew, or cannot repeat, stays a 401,
// and the log says why (docs/spec/fallbacks.md, row 37).
func TestFB30_A401ThatStaysBecauseTheRenewalFailedIsInTheLog(t *testing.T) {
	// Given a connection whose access token the service refuses
	e := newEnv(t)
	e.connect(t, 2*time.Hour)
	e.svc.Expire()
	client := &http.Client{Transport: e.m.Transport("dienst", e.svc.Client().Transport)}

	// When renewing the token fails because the service is down
	e.svc.Down(true)
	resp, err := client.Get(e.svc.APIURL() + "v2/users/me")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	// Then the 401 is returned, and a line names the skill and the reason
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status %d", resp.StatusCode)
	}
	if !logLine(e.logs.String(), "level=WARN", "a 401 could not be renewed", "skill=dienst", "503") {
		t.Errorf("no line for the failed renewal:\n%s", e.logs)
	}

	// But when the request's body cannot be read again for the repeat
	e.svc.Down(false)
	req, err := http.NewRequest(http.MethodPost, e.svc.APIURL()+"v2/posts", strings.NewReader(`{"text":"hallo"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.GetBody = func() (io.ReadCloser, error) { return nil, errors.New("the body is gone") }
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status %d", resp.StatusCode)
	}
	if !logLine(e.logs.String(), "level=WARN", "cannot be repeated", "skill=dienst", "the body is gone") {
		t.Errorf("no line for the body that cannot be read again:\n%s", e.logs)
	}
}

// logLine reports whether one line of logs holds every part.
func logLine(logs string, parts ...string) bool {
	for _, line := range strings.Split(logs, "\n") {
		ok := true
		for _, p := range parts {
			if !strings.Contains(line, p) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}
