package massapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	iclock "github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/massapi"
	"github.com/miraassist/mira-app/internal/retry"
)

var testNow = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

// fakeMA is Music Assistant's interface as rows A0 to A8 and C1 saw it: the
// server's info first, auth, then commands answered from answers.
type fakeMA struct {
	token   string
	answers map[string]any // command -> result
	errors  map[string]int // command -> error_code
	// drop closes the first drop connections at once, as a lost connection.
	drop int

	mu       sync.Mutex
	conns    int
	commands []string // "command args" in order, auth without its token
}

func (f *fakeMA) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.conns++
	n := f.conns
	f.mu.Unlock()
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	if n <= f.drop {
		return
	}
	ctx := r.Context()
	_ = c.Write(ctx, websocket.MessageText, []byte(`{"server_id":"x","server_version":"2.11.0b10","schema_version":124}`))
	for {
		_, data, err := c.Read(ctx)
		if err != nil {
			return
		}
		var m struct {
			ID      string         `json:"message_id"`
			Command string         `json:"command"`
			Args    map[string]any `json:"args"`
		}
		_ = json.Unmarshal(data, &m)
		answer := map[string]any{"message_id": m.ID}
		if m.Command == "auth" {
			f.record("auth")
			if m.Args["token"] == f.token {
				answer["result"] = map[string]any{"authenticated": true, "user": map[string]any{"username": "mira", "role": "user"}}
			} else {
				answer["error_code"], answer["details"] = 20, "Authentication failed"
			}
		} else {
			args, _ := json.Marshal(m.Args)
			f.record(m.Command + " " + string(args))
			// An event between, as the server may send.
			_ = c.Write(ctx, websocket.MessageText, []byte(`{"event":"queue_updated","data":{}}`))
			if code, ok := f.errors[m.Command]; ok {
				answer["error_code"], answer["details"] = code, "The data provided is invalid or could not be processed."
			} else {
				answer["result"] = f.answers[m.Command]
			}
		}
		b, _ := json.Marshal(answer)
		if err := c.Write(ctx, websocket.MessageText, b); err != nil {
			return
		}
	}
}

func (f *fakeMA) record(s string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.commands = append(f.commands, s)
}

func serve(t *testing.T, f *fakeMA) (string, *massapi.Client, *bytes.Buffer) {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	var logs bytes.Buffer
	return "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws",
		&massapi.Client{Token: "secret", Log: slog.New(slog.NewTextHandler(&logs, nil)), Clock: iclock.NewFake(testNow)}, &logs
}

var garden = map[string]any{
	"music/search": map[string]any{"podcasts": []any{map[string]any{"item_id": "2", "provider": "library", "name": "Gartenfunk", "uri": "library://podcast/2"}}},
	"music/podcasts/podcast_episodes": []any{map[string]any{"name": "2026-03-04 - #12 (Kompost im Winter)",
		"uri": "deezer--x://podcast_episode/1012"}},
	"music/audiobooks/get": map[string]any{"chapters": []any{}, "metadata": map[string]any{"chapters": []any{
		map[string]any{"position": 0, "name": "Chapter 1", "start": 0.0, "end": 20.178},
		map[string]any{"position": 1, "name": "Chapter 2", "start": 20.178, "end": 227.277}}}},
}

// MU-91 The client of Music Assistant's interface
func TestMU91_TheClientOfMusicAssistantsInterface(t *testing.T) {
	f := &fakeMA{token: "secret", answers: garden}
	server, c, _ := serve(t, f)
	pod, eps, err := c.Episodes(context.Background(), server, "Gartenfunk", "12", 5)
	if err != nil || pod.Name != "Gartenfunk" || len(eps) != 1 || eps[0].URI != "deezer--x://podcast_episode/1012" {
		t.Fatalf("%+v %+v %v", pod, eps, err)
	}
	want := []string{"auth",
		`music/search {"limit":5,"media_types":["podcast"],"search_query":"Gartenfunk"}`,
		`music/podcasts/podcast_episodes {"item_id":"2","limit":5,"provider_instance_id_or_domain":"library","search":"12"}`}
	if strings.Join(f.commands, "\n") != strings.Join(want, "\n") || f.conns != 1 {
		t.Errorf("one connection, auth first:\n%s\n%d", strings.Join(f.commands, "\n"), f.conns)
	}
	// newest: no search, one.
	f.commands = nil
	if _, _, err := c.Episodes(context.Background(), server, "Gartenfunk", "newest", 5); err != nil ||
		f.commands[2] != `music/podcasts/podcast_episodes {"item_id":"2","limit":1,"provider_instance_id_or_domain":"library"}` {
		t.Errorf("newest: %v %v", err, f.commands)
	}
	// The chapters of an audiobook, from metadata.
	ch, err := c.Chapters(context.Background(), server, "library://audiobook/12")
	if err != nil || len(ch) != 2 || ch[1].Start != 20.178 || ch[1].Name != "Chapter 2" ||
		f.commands[len(f.commands)-1] != `music/audiobooks/get {"item_id":"12","provider_instance_id_or_domain":"library"}` {
		t.Errorf("chapters: %+v %v %v", ch, err, f.commands)
	}
	// An error_code is the call's error with its details, fatal, not tried again.
	f.errors = map[string]int{"music/audiobooks/get": 3}
	conns := f.conns
	_, err = c.Chapters(context.Background(), server, "library://audiobook/12")
	var e *massapi.Error
	if !errors.As(err, &e) || e.Code != 3 || !strings.Contains(err.Error(), "invalid") || retry.Retryable(err) || f.conns != conns+1 {
		t.Errorf("error_code: %v, connections %d", err, f.conns-conns)
	}
	// Check: auth alone.
	if err := c.Check(context.Background(), server); err != nil || f.commands[len(f.commands)-1] != "auth" {
		t.Errorf("check: %v %v", err, f.commands)
	}
	// A refused token is fatal at once.
	c.Token = "wrong"
	conns = f.conns
	_, _, err = c.Episodes(context.Background(), server, "x", "1", 5)
	var ae *massapi.AuthError
	if !errors.As(err, &ae) || retry.Retryable(err) || f.conns != conns+1 || !strings.Contains(err.Error(), "refused the token") {
		t.Errorf("auth: %v, connections %d", err, f.conns-conns)
	}
	if err := c.Check(context.Background(), server); !errors.As(err, &ae) {
		t.Errorf("check with a refused token: %v", err)
	}
	// A lost connection is tried again twice, then given up with a trace.
	f2 := &fakeMA{token: "secret", answers: garden, drop: 2}
	server2, c2, logs := serve(t, f2)
	clk := iclock.NewFake(testNow)
	c2.Clock = clk
	clk.Drive(func() { _, err = c2.Chapters(context.Background(), server2, "library://audiobook/12") })
	if err != nil || f2.conns != 3 || strings.Count(logs.String(), "Music Assistant's interface failed, trying again") != 2 {
		t.Errorf("lost twice: %v, connections %d\n%s", err, f2.conns, logs.String())
	}
	f3 := &fakeMA{token: "secret", answers: garden, drop: 5}
	server3, c3, _ := serve(t, f3)
	clk = iclock.NewFake(testNow)
	c3.Clock = clk
	clk.Drive(func() { _, err = c3.Chapters(context.Background(), server3, "library://audiobook/12") })
	var gave *retry.GaveUp
	if !errors.As(err, &gave) || f3.conns != 3 {
		t.Errorf("gave up: %v, connections %d", err, f3.conns)
	}
	// Not an audiobook's URI: fatal, nothing is called.
	if _, err := c.Chapters(context.Background(), server, "library://track/1"); err == nil || !strings.Contains(err.Error(), "no audiobook") {
		t.Errorf("track: %v", err)
	}
}

// MU-92 The address is the player's server
func TestMU92_TheAddressIsThePlayersServer(t *testing.T) {
	for in, want := range map[string]string{
		"http://ma.local:8095/#/settings/editplayer/x":      "ws://ma.local:8095/ws",
		"https://ma.example.org/#/settings/editplayer/up12": "wss://ma.example.org/ws",
		"http://10.0.0.5:8095/":                             "ws://10.0.0.5:8095/ws",
	} {
		if got, ok := massapi.ServerURL(in); !ok || got != want {
			t.Errorf("%q: %q %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "homeassistant://config", "not a url"} {
		if got, ok := massapi.ServerURL(in); ok {
			t.Errorf("%q: %q", in, got)
		}
	}
	if got, ok := massapi.ServerOf(map[string]string{"router": "http://router.test/", "b": "http://ma.b:8095/#/settings/editplayer/y",
		"a": "http://ma.a:8095/#/settings/editplayer/x"}); !ok || got != "ws://ma.a:8095/ws" {
		t.Errorf("server of the devices: %q %v", got, ok)
	}
	if _, ok := massapi.ServerOf(map[string]string{"router": "http://router.test/"}); ok {
		t.Error("a server without a Music Assistant device")
	}
	if p, id, ok := massapi.Item("deezer--abc123://audiobook/4711", "audiobook"); !ok || p != "deezer--abc123" || id != "4711" {
		t.Errorf("item: %q %q %v", p, id, ok)
	}
}
