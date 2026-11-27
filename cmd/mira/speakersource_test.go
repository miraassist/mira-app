package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/store"
)

// companionsOffering are pro and zeta with speaker recognition and plain without, by name as the store lists them.
var companionsOffering = []store.Companion{
	{Name: "plain", URL: "http://plain:1"},
	{Name: "pro", URL: "http://mira-pro:8792", SpeakerURL: "http://mira-pro:8792/speaker-id", SpeakerToken: "pro-secret"},
	{Name: "zeta", URL: "http://zeta:2", SpeakerURL: "http://zeta:2/speaker-id", SpeakerToken: "zeta-secret"},
}

func TestBS32_WithoutSpeakerIDInMiraYamlMiraAsksTheCompanions(t *testing.T) {
	var logs bytes.Buffer
	url, token := speakerSource(slog.New(slog.NewTextHandler(&logs, nil)), config.SpeakerID{Threshold: 0.6}, companionsOffering)
	if url != "http://mira-pro:8792/speaker-id" || token != "pro-secret" {
		t.Errorf("asks %q with %q", url, token)
	}
	log := logs.String()
	if !strings.Contains(log, `msg="speaker recognition from a companion" companion=pro`) ||
		!strings.Contains(log, `msg="a companion's speaker recognition not used" companion=zeta`) ||
		strings.Contains(log, "companion=plain") || strings.Contains(log, "secret") {
		t.Errorf("log %s", log)
	}
	if url, _ := speakerSource(slog.New(slog.DiscardHandler), config.SpeakerID{}, nil); url != "" {
		t.Errorf("without any: %q", url)
	}
}

func TestBS33_SpeakerIDInMiraYamlWins(t *testing.T) {
	var logs bytes.Buffer
	own := config.SpeakerID{URL: "http://speaker:10311", Token: "own"}
	url, token := speakerSource(slog.New(slog.NewTextHandler(&logs, nil)), own, companionsOffering)
	if url != own.URL || token != "own" {
		t.Errorf("asks %q with %q", url, token)
	}
	log := logs.String()
	if !strings.Contains(log, `msg="speaker recognition from mira.yaml"`) ||
		!strings.Contains(log, `msg="a companion's speaker recognition not used" companion=pro because="mira.yaml names one"`) ||
		strings.Contains(log, "speaker recognition from a companion") {
		t.Errorf("log %s", log)
	}
}
