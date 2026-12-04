package announce

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/retry"
)

// SupervisorService is the discovery service the app sends to the
// Supervisor; app/config.yaml lists it under discovery, and the integration's
// domain is the same (docs/spec/app.md, Found by Home Assistant).
const SupervisorService = "mira"

// supervisorPolicy: the Supervisor may be restarting at the app's start
// (docs/spec/app.md, What happens): 5 attempts, 2 s doubling to 30 s.
var supervisorPolicy = retry.Policy{Attempts: 5, First: 2 * time.Second, Max: 30 * time.Second, Growth: retry.Exponential}

// Supervisor announces the service to the Supervisor of Home Assistant OS,
// which passes it on to Home Assistant: Mira is then under Discovered. The
// app's mDNS announcement does not leave the app's network.
type Supervisor struct {
	Base   string
	Token  string
	Client *http.Client
	// Host is the app's host name on the Supervisor's network: the
	// container's own, which the Supervisor sets and registers in its DNS.
	Host   string
	Policy retry.Policy
	Logger *slog.Logger
}

// SupervisorFromEnv is the Supervisor of the app the service runs in; nil
// outside an app (no SUPERVISOR_TOKEN) and when announcing is off
// (server.announce, the switch of mDNS too).
func SupervisorFromEnv(on bool) *Supervisor {
	token := os.Getenv("SUPERVISOR_TOKEN")
	if !on || token == "" {
		return nil
	}
	host, _ := os.Hostname() // an empty one is refused by Announce, with its reason
	// real time: the bound of one call to the Supervisor on this machine.
	return &Supervisor{Base: "http://supervisor", Token: token, Client: &http.Client{Timeout: 10 * time.Second},
		Host: host, Policy: supervisorPolicy}
}

// Announce sends the discovery message once, tried again while the
// Supervisor is not reached or answers 5xx; a 4xx ends it at once. The
// Supervisor ignores the same message sent again, so every start sends it.
func (s *Supervisor) Announce(ctx context.Context, opts Options) error {
	log := s.Logger
	if log == nil {
		log = slog.Default()
	}
	port, err := listenPort(opts.Listen)
	if err != nil {
		return err
	}
	if s.Host == "" {
		return errors.New("the app's host name is unknown")
	}
	if opts.ID == "" {
		return errors.New("no instance id")
	}
	body, _ := json.Marshal(map[string]any{
		"service": SupervisorService,
		"config":  map[string]any{"host": s.Host, "port": port, "id": opts.ID},
	})
	err = retry.Do(ctx, s.Policy, func(ctx context.Context) error { return s.post(ctx, body) },
		retry.Warn(log, "announcing to the Supervisor", s.Policy, "component", "announce"))
	if err != nil {
		return err
	}
	log.Info("announced to the Supervisor", "component", "announce", "service", SupervisorService,
		"host", s.Host, "port", port, "id", opts.ID)
	return nil
}

func (s *Supervisor) post(ctx context.Context, body []byte) error {
	u := s.Base + "/discovery"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return retry.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+s.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.Client.Do(req)
	if err != nil {
		return retry.Transient(fmt.Errorf("POST %s: %w", u, err))
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode >= 300 {
		err := fmt.Errorf("POST %s: the Supervisor answered %s %q", u, resp.Status, excerpt.Bytes(raw))
		if resp.StatusCode >= 500 {
			return retry.Transient(err)
		}
		return retry.Fatal(err)
	}
	return nil
}
