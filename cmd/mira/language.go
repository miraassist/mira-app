package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/language"
	"github.com/miraassist/mira-app/internal/store"
)

// newLanguages builds the resolver of docs/spec/language.md. Before anyone
// spoke it takes Home Assistant's server language, read over REST so it is
// there before the WebSocket connects.
func newLanguages(cfg config.Config, st *store.Store, log *slog.Logger) *language.Resolver {
	return language.New(language.Options{
		Store: st, Logger: log,
		Server: func(ctx context.Context) (string, error) { return haServerLanguage(ctx, cfg.HA) },
	})
}

// haServerLanguage reads Home Assistant's own language (Settings → System →
// General); any user may.
func haServerLanguage(ctx context.Context, ha config.HA) (string, error) {
	c, err := haConfig(ctx, ha)
	return c.Language, err
}

// haServerConfig is what Mira reads of Home Assistant's general settings:
// its language and its country (docs/spec/i18n.md, decision 15).
type haServerConfig struct {
	Language string `json:"language"`
	Country  string `json:"country"`
	Version  string `json:"version"`
}

// haConfig reads Home Assistant's general settings; any user may.
func haConfig(ctx context.Context, ha config.HA) (haServerConfig, error) {
	// real time: a bound of a call or of the service's start or stop; no test waits for it
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(ha.URL, "/")+"/api/config", nil)
	if err != nil {
		return haServerConfig{}, err
	}
	req.Header.Set("Authorization", "Bearer "+ha.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return haServerConfig{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return haServerConfig{}, fmt.Errorf("GET /api/config: HTTP %d", resp.StatusCode)
	}
	var body haServerConfig
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return haServerConfig{}, fmt.Errorf("GET /api/config: the answer does not read: %w", err)
	}
	return body, nil
}

// haCountry is Home Assistant's country (Settings → System → General), read
// once at the start (docs/spec/i18n.md, decision 15): two capital letters,
// or "" when it cannot be read or is no code, with a log line; then no skill
// is marked as for another country. version is Home Assistant's version from
// the same answer, for the usage report (docs/spec/usage-reports.md); "" when
// it cannot be read.
func haCountry(ctx context.Context, ha config.HA, log *slog.Logger) (country, version string) {
	c, err := haConfig(ctx, ha)
	if err != nil {
		log.Warn("could not read Home Assistant's country; no skill is marked as for another country", "error", err)
		return "", ""
	}
	code := strings.ToUpper(strings.TrimSpace(c.Country))
	if !countryCode.MatchString(code) {
		log.Warn("Home Assistant's country is no code of two letters; no skill is marked as for another country", "country", c.Country)
		return "", c.Version
	}
	return code, c.Version
}

var countryCode = regexp.MustCompile(`^[A-Z]{2}$`)
