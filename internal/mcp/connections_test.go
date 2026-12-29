package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/mcp/transport"
	"github.com/miraassist/mira-app/internal/testsupport/fakemcp"
)

// gatedServer is a fake server with a tool "slow" that holds each call
// until the test lets it go; entered tells when a call reached it, runs
// counts its runs.
type gatedServer struct {
	*fakemcp.Server
	entered chan struct{}
	gate    chan struct{}
	runs    atomic.Int32
}

func newGated(t *testing.T) *gatedServer {
	t.Helper()
	g := &gatedServer{Server: fakemcp.HA("Küche: Licht an"), entered: make(chan struct{}, 4), gate: make(chan struct{})}
	g.AddTool("slow", "Setzt etwas auf die Liste", `{"type":"object","properties":{}}`, false, func(map[string]any) (string, bool) {
		g.runs.Add(1)
		g.entered <- struct{}{}
		<-g.gate
		return "erledigt", false
	})
	t.Cleanup(g.Close)
	// Let held calls go before the server closes.
	t.Cleanup(func() {
		select {
		case <-g.gate:
		default:
			close(g.gate)
		}
	})
	return g
}

func gatedHost(t *testing.T, g *gatedServer) (*Host, *server) {
	t.Helper()
	h := New(Options{Logger: slog.New(slog.DiscardHandler), Servers: []config.MCPServer{
		{Name: "ha", Transport: config.TransportHTTP, URL: g.Endpoint()},
	}})
	if err := h.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.Close)
	return h, h.byName["ha"]
}

func current(s *server) *transport.Conn {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conn
}

type callResult struct {
	res Result
	err error
}

// slowCall starts a call of "slow" and returns once it reached the server.
func slowCall(h *Host, g *gatedServer) chan callResult {
	done := make(chan callResult, 1)
	go func() {
		res, err := h.Call(context.Background(), "ha__slow", json.RawMessage(`{}`))
		done <- callResult{res, err}
	}()
	<-g.entered
	return done
}

// MX-02 A reconnect does not cut a call on the old connection: another call
// finds the session lost and replaces the connection; the call on the old
// one finishes there, its tool ran once, and the old one is closed after.
func TestMX02_AReconnectDoesNotCutACallOnTheOldConnection(t *testing.T) {
	g := newGated(t)
	h, s := gatedHost(t, g)
	old := current(s)
	running := slowCall(h, g)
	// When the server's connection is replaced: another call found the
	// session lost and asks the server's loop for a new one.
	if fresh := s.replaced(context.Background(), old, errors.New("the session is gone")); fresh == nil || fresh == old {
		t.Fatalf("replaced by %v", fresh)
	}
	if res, err := h.Call(context.Background(), "ha__homeassistant__GetLiveContext", nil); err != nil || res.Text != "Küche: Licht an" {
		t.Fatalf("the other call: %+v %v", res, err)
	}
	if current(s) == old {
		t.Fatal("the connection was not replaced")
	}
	if old.Closed() {
		t.Fatal("the old connection was closed under its call")
	}
	// Then the call finishes on the old connection, its tool ran once
	close(g.gate)
	if r := <-running; r.err != nil || r.res.Text != "erledigt" {
		t.Fatalf("the call: %+v %v", r.res, r.err)
	}
	if n := g.runs.Load(); n != 1 {
		t.Errorf("the tool ran %d times", n)
	}
	// And the old connection is closed once the call ended
	if !old.Closed() {
		t.Error("the old connection is still open")
	}
}

// MX-03 Two calls that fail on a lost session connect once.
func TestMX03_TwoCallsThatFailOnALostSessionConnectOnce(t *testing.T) {
	g := newGated(t)
	h, _ := gatedHost(t, g)
	before := g.Inits()
	g.ForgetSessions()
	done := make(chan callResult, 2)
	for range 2 {
		go func() {
			res, err := h.Call(context.Background(), "ha__homeassistant__GetLiveContext", nil)
			done <- callResult{res, err}
		}()
	}
	for range 2 {
		if r := <-done; r.err != nil || r.res.Text != "Küche: Licht an" {
			t.Fatalf("a call: %+v %v", r.res, r.err)
		}
	}
	if n := g.Inits() - before; n != 1 {
		t.Errorf("connected %d times", n)
	}
}

// MX-04 A call on a connection Mira closed is not repeated: the service
// stops while the call runs; whatever its answer, Mira does not connect
// again for it, and its tool ran once.
func TestMX04_ACallOnAConnectionMiraClosedIsNotRepeated(t *testing.T) {
	g := newGated(t)
	h, s := gatedHost(t, g)
	before := g.Inits()
	running := slowCall(h, g)
	// When the Mira service stops and closes it: the SDK's close waits for
	// the call already sent.
	closed := make(chan struct{})
	go func() { h.Close(); close(closed) }()
	<-s.stopping
	close(g.gate)
	<-running
	<-closed
	if c := current(s); c != nil {
		t.Errorf("a connection after the stop: %v", c)
	}
	if n := g.Inits() - before; n != 0 {
		t.Errorf("connected %d times after the stop", n)
	}
	if n := g.runs.Load(); n != 1 {
		t.Errorf("the tool ran %d times", n)
	}
}

// MX-05 A change of the server's connection lets running calls finish, and
// the next call goes to the new connection.
func TestMX05_AChangeOfTheServersConnectionLetsRunningCallsFinish(t *testing.T) {
	g := newGated(t)
	h, s := gatedHost(t, g)
	old := current(s)
	running := slowCall(h, g)
	// When the server's connection changes
	h.Reconnect(context.Background(), "ha")
	fresh := current(s)
	if fresh == nil || fresh == old {
		t.Fatalf("not connected anew: %v", fresh)
	}
	close(g.gate)
	if r := <-running; r.err != nil || r.res.Text != "erledigt" {
		t.Fatalf("the call: %+v %v", r.res, r.err)
	}
	if n := g.runs.Load(); n != 1 {
		t.Errorf("the tool ran %d times", n)
	}
	if !old.Closed() {
		t.Error("the old connection is still open")
	}
	before := fresh.Uses()
	if _, err := h.Call(context.Background(), "ha__homeassistant__GetLiveContext", nil); err != nil || fresh.Uses() != before {
		t.Errorf("the next call: %v", err)
	}
}

// MX-06 A call that starts while a lost session is replaced waits for it
// (decision 6): the order MX-03 met by chance in CI, forced here.
func TestMX06_ACallThatStartsWhileALostSessionIsReplacedWaitsForIt(t *testing.T) {
	g := newGated(t)
	connecting, hold := make(chan struct{}, 4), make(chan struct{})
	var dials atomic.Int32
	h := New(Options{Logger: slog.New(slog.DiscardHandler), Servers: []config.MCPServer{
		{Name: "ha", Transport: config.TransportHTTP, URL: g.Endpoint()},
	}, Connector: func(ctx context.Context, client *sdk.Client, cfg config.MCPServer) (*sdk.ClientSession, error) {
		if dials.Add(1) > 1 {
			connecting <- struct{}{}
			<-hold
		}
		return DialTransport(ctx, client, cfg)
	}})
	if err := h.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.Close)
	s := h.byName["ha"]
	waiting := make(chan struct{})
	s.onWait = func() { close(waiting) }
	// Given a call failed on a lost session and the loop is connecting anew
	g.ForgetSessions()
	done := make(chan callResult, 2)
	call := func() {
		res, err := h.Call(context.Background(), "ha__homeassistant__GetLiveContext", nil)
		done <- callResult{res, err}
	}
	go call()
	<-connecting
	// When a second call starts before the new connection is there
	go call()
	select {
	case <-waiting:
	case r := <-done:
		close(hold)
		t.Fatalf("the second call did not wait for the new connection: %+v %v", r.res, r.err)
	}
	close(hold)
	// Then it waits for the new connection and runs on it
	for range 2 {
		if r := <-done; r.err != nil || r.res.Text != "Küche: Licht an" {
			t.Fatalf("a call: %+v %v", r.res, r.err)
		}
	}
	// And Mira connected once
	if n := dials.Load(); n != 2 {
		t.Errorf("dialled %d times, want the start and one replacement", n)
	}
}

// PC-11 A thread's finish tool says the thread, a model's call does not
// (docs/spec/private-choices.md, decision 15).
func TestPC11_AThreadsFinishToolSaysTheThreadAModelsCallDoesNot(t *testing.T) {
	g := newGated(t)
	h, _ := gatedHost(t, g)
	// When a thread finishes with its skill's tool
	if _, err := h.Call(WithThread(WithThirdParty(context.Background(), true), "th1"), "ha__homeassistant__GetLiveContext", nil); err != nil {
		t.Fatal(err)
	}
	// And a call of a turn (third-party mark only)
	if _, err := h.Call(WithThirdParty(context.Background(), false), "ha__homeassistant__GetLiveContext", nil); err != nil {
		t.Fatal(err)
	}
	calls := g.Calls()
	if len(calls) != 2 {
		t.Fatalf("calls %+v", calls)
	}
	// Then the call's _meta has io.mira-assist/thread with the thread's id
	if calls[0].Meta["io.mira-assist/thread"] != "th1" || calls[0].Meta["io.mira-assist/third_party_text"] != true {
		t.Errorf("the finish's meta %v", calls[0].Meta)
	}
	// And a call of a turn has no such field
	if _, ok := calls[1].Meta["io.mira-assist/thread"]; ok {
		t.Errorf("a turn's call has the thread: %v", calls[1].Meta)
	}
}

// downHost is a host whose one server was connected at the start and whose
// session then ended; refuse decides what its next connects get.
func downHost(t *testing.T, refuse func() error) (*Host, *server, *atomic.Int32) {
	t.Helper()
	srv := fakemcp.HA("Küche: Licht an")
	t.Cleanup(srv.Close)
	var dials atomic.Int32
	h := New(Options{Logger: slog.New(slog.DiscardHandler), Servers: []config.MCPServer{
		{Name: "ha", Transport: config.TransportHTTP, URL: srv.Endpoint()},
	}, Connector: func(ctx context.Context, client *sdk.Client, cfg config.MCPServer) (*sdk.ClientSession, error) {
		if dials.Add(1) > 1 {
			if err := refuse(); err != nil {
				return nil, err
			}
		}
		return DialTransport(ctx, client, cfg)
	}})
	if err := h.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(h.Close)
	s := h.byName["ha"]
	end(s)
	return h, s, &dials
}

// end lets the server's session end as the server dropping it does, and
// returns when the loop has handled it.
func end(s *server) {
	s.in.put(endedIn{conn: current(s)})
	ask(s, func(r chan *transport.Conn) any { return currentIn{reply: r} })
}

// MX-07 A call on a server known as down connects it once
func TestMX07_ACallOnAServerKnownAsDownConnectsItOnce(t *testing.T) {
	var refuse atomic.Bool
	h, s, dials := downHost(t, func() error {
		if refuse.Load() {
			return errors.New("connection refused")
		}
		return nil
	})
	// Given a server whose session ended and that Run has not connected again yet
	if s.connected() {
		t.Fatal("still connected")
	}
	// When a tool of it is called
	res, err := h.Call(context.Background(), "ha__homeassistant__GetLiveContext", nil)
	// Then Mira connects the server at once and the call runs on that connection
	if err != nil || res.Text != "Küche: Licht an" || dials.Load() != 2 || !s.connected() {
		t.Fatalf("call: %+v %v, dialled %d", res, err, dials.Load())
	}
	// And when the connect fails, the call's error names it and Run's waits go on growing
	end(s)
	refuse.Store(true)
	for want := 1; want <= 2; want++ {
		_, err := h.Call(context.Background(), "ha__homeassistant__GetLiveContext", nil)
		if !errors.Is(err, ErrServerDown) || !strings.Contains(err.Error(), "connection refused") {
			t.Fatalf("call %d: %v", want, err)
		}
		s.mu.Lock()
		failed := s.failed
		s.mu.Unlock()
		if failed != want {
			t.Errorf("after call %d: %d failed connects", want, failed)
		}
	}
}

// MX-08 A call on a server with a fatal error does not try it
func TestMX08_ACallOnAServerWithAFatalErrorDoesNotTryIt(t *testing.T) {
	h, s, dials := downHost(t, func() error { return &TokenRefused{Status: 401, URL: "http://ha/mcp"} })
	// Given a server whose token was refused (the first call's connect)
	if _, err := h.Call(context.Background(), "ha__homeassistant__GetLiveContext", nil); !errors.Is(err, ErrServerDown) {
		t.Fatalf("first call: %v", err)
	}
	if n := dials.Load(); n != 2 {
		t.Fatalf("dialled %d", n)
	}
	// When a tool of it is called again
	_, err := h.Call(context.Background(), "ha__homeassistant__GetLiveContext", nil)
	// Then Mira does not connect it, and the call fails at once as "mcp server not connected"
	if !errors.Is(err, ErrServerDown) || dials.Load() != 2 || s.connected() {
		t.Errorf("call: %v, dialled %d", err, dials.Load())
	}
}
