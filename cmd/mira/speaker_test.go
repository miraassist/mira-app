package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/speakerid"
)

// Scenarios of docs/spec/speaker-id.md.

// speakerApp is an app whose speaker-id service answers body, or holds
// until the request is given up, with anna and ben as persons; ben is
// signed in to the HA app as u-ben.
func speakerApp(t *testing.T, body string, holds bool) *app {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if holds {
			<-r.Context().Done()
			return
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return &app{
		cfg: config.Config{Persons: map[string]config.Person{
			"anna": {Name: "Anna"},
			"ben":  {Name: "Ben", UserID: "u-ben"},
		}},
		log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		speaker: speakerid.New(srv.URL, ""),
	}
}

const (
	annaSaidIt = `[{"person": "anna", "score": 0.81, "second": "ben", "second_score": 0.3}]`
	nobody     = ""
)

// voiceTurn is who the satellite turn is, with alone as the "alone at home"
// rule's answer.
func voiceTurn(a *app, alone string) string {
	voice, _ := a.voiceOf(context.Background(), "Erinner mich an den Müll", a.persons())
	person, _ := atSatellite(a.persons(), voice, func() string { return alone })
	return person
}

func TestSP01_RecognizedVoiceIsThePerson(t *testing.T) {
	a := speakerApp(t, annaSaidIt, false)
	if got := voiceTurn(a, nobody); got != "anna" {
		t.Errorf("got %q, want anna", got)
	}
}

func TestSP02_UncertainVoiceStaysAnonymous(t *testing.T) {
	a := speakerApp(t, `[{"person": "anna", "score": 0.8, "second": "ben", "second_score": 0.78}]`, false)
	if got := voiceTurn(a, nobody); got != "" {
		t.Errorf("got %q, want nobody", got)
	}
	if got := voiceTurn(a, "ben"); got != "ben" {
		t.Errorf("with ben alone at home: got %q, want ben", got)
	}
}

func TestSP03_VoiceComesBeforeAloneAtHome(t *testing.T) {
	a := speakerApp(t, annaSaidIt, false)
	if got := voiceTurn(a, "ben"); got != "anna" {
		t.Errorf("got %q, want anna", got)
	}
}

func TestSP05_SlowServiceHoldsNothingUp(t *testing.T) {
	a := speakerApp(t, annaSaidIt, true)
	began := time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC)
	clk := clock.NewFake(began)
	a.speaker.WithClock(clk)
	var got string
	clk.Drive(func() { got = voiceTurn(a, "ben") })
	if got != "ben" {
		t.Errorf("got %q, want the alone-at-home answer ben", got)
	}
	if waited := clk.Since(began); waited != speakerid.Timeout {
		t.Errorf("the turn waited %v", waited)
	}
}

func TestSP06_VoiceOfNobodyHomeAssistantKnows(t *testing.T) {
	a := speakerApp(t, `[{"person": "zoe", "score": 0.9}]`, false)
	if got := voiceTurn(a, nobody); got != "" {
		t.Errorf("got %q, want nobody", got)
	}
}

func TestSP07_TwoSatellitesHeardTheSamePerson(t *testing.T) {
	a := speakerApp(t, `[{"person": "anna", "score": 0.81}, {"person": "anna", "score": 0.74}]`, false)
	if got := voiceTurn(a, nobody); got != "anna" {
		t.Errorf("got %q, want anna", got)
	}
}

func TestSP08_TwoSatellitesDisagree(t *testing.T) {
	a := speakerApp(t, `[{"person": "anna", "score": 0.81}, {"person": "ben", "score": 0.9}]`, false)
	if got := voiceTurn(a, "ben"); got != "ben" {
		t.Errorf("got %q, want the alone-at-home answer ben", got)
	}
}

// The score a voice needs is Mira's to set: speaker_id.threshold for
// everyone, voice_threshold for a person whose voice scores lower.
func TestSP09_ThresholdIsMirasPerPersonToo(t *testing.T) {
	a := speakerApp(t, `[{"person": "ben", "score": 0.62}]`, false)
	if got := voiceTurn(a, nobody); got != "" {
		t.Errorf("at the default threshold: got %q, want nobody", got)
	}
	a.cfg.SpeakerID.Threshold = 0.6
	if got := voiceTurn(a, nobody); got != "ben" {
		t.Errorf("at speaker_id.threshold 0.6: got %q, want ben", got)
	}
	a.cfg.SpeakerID.Threshold = 0.8
	ben := a.cfg.Persons["ben"]
	ben.VoiceThreshold = 0.6
	a.cfg.Persons["ben"] = ben
	if got := voiceTurn(a, nobody); got != "ben" {
		t.Errorf("with ben's own 0.6 under a general 0.8: got %q, want ben", got)
	}
}

// A person Mira recognized (by the voice, or alone at home) is named when
// she does something personal for them; one who signed in is not.
func TestSP10_RecognizedPersonIsNamedWhenPersonal(t *testing.T) {
	a := speakerApp(t, annaSaidIt, false)
	persons := a.persons()
	voice, _ := a.voiceOf(context.Background(), "Merk dir, dass ich gern Tee trinke", persons)
	for _, c := range []struct {
		name, voice, alone, wantBy, wantLine string
	}{
		{"by the voice", voice, "", prompt.ByVoice, "Es spricht: anna (an der Stimme erkannt)."},
		{"alone at home", "", "ben", prompt.ByAlone, "Es spricht: ben (allein zu Hause)."},
	} {
		person, by := atSatellite(persons, c.voice, func() string { return c.alone })
		if by != c.wantBy {
			t.Errorf("%s: by %q, want %q", c.name, by, c.wantBy)
		}
		line := prompt.Turn{Lang: i18n.DE, Person: person, PersonBy: by}.Render()
		if !strings.Contains(line, c.wantLine) || !strings.Contains(line, "nenn sie kurz beim Namen") ||
			!strings.Contains(line, "nicht in jeder Antwort") {
			t.Errorf("%s: %s", c.name, line)
		}
	}
	signedIn := prompt.Turn{Lang: i18n.DE, Person: "ben"}.Render()
	if !strings.Contains(signedIn, "Es spricht: ben. ") || strings.Contains(signedIn, "beim Namen") {
		t.Errorf("signed in: %s", signedIn)
	}
	en := prompt.Turn{Lang: i18n.EN, Person: "anna", PersonBy: prompt.ByVoice}.Render()
	if !strings.Contains(en, "Speaking: anna (recognized by their voice).") || !strings.Contains(en, "say their name briefly") {
		t.Errorf("english: %s", en)
	}
}

// appTurn is who a turn from the HA app or the browser is, signed in as ben
// (u-ben).
func appTurn(a *app) (person, by string) {
	req := conversation.Request{Channel: config.ChannelVoice, HAUser: "u-ben", Text: "Erinner mich an den Müll"}
	return a.identify(context.Background(), req)
}

func TestSP14_ASpokenTurnWithASignedInUserIsTheVoices(t *testing.T) {
	// Given a turn signed in as ben, and the service has an accepted utterance of anna with its text
	a := speakerApp(t, annaSaidIt, false)
	// Then it is anna, recognized by her voice
	if got, by := appTurn(a); got != "anna" || by != prompt.ByVoice {
		t.Errorf("got %q by %q, want anna by the voice", got, by)
	}
}

func TestSP15_ASpokenTurnTheVoiceDoesNotRecognizeStaysAnonymous(t *testing.T) {
	// Given a turn signed in as ben, and the service has an uncertain utterance with its text
	a := speakerApp(t, `[{"person": "anna", "score": 0.8, "second": "ben", "second_score": 0.78, "voiceprint": true}]`, false)
	// Then it is nobody: the signed-in user does not count for a spoken turn
	if got, by := appTurn(a); got != "" || by != "" {
		t.Errorf("got %q by %q, want nobody", got, by)
	}
}

func TestSP16_ATypedTurnIsTheSignedInUsers(t *testing.T) {
	// Given a turn signed in as ben, and the service has no utterance with its text
	a := speakerApp(t, `[]`, false)
	// Then it is ben
	if got, by := appTurn(a); got != "ben" || by != "" {
		t.Errorf("got %q by %q, want ben, signed in", got, by)
	}
	// A service that does not answer leaves it typed as well.
	down := speakerApp(t, annaSaidIt, true)
	clk := clock.NewFake(time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC))
	down.speaker.WithClock(clk)
	var got string
	clk.Drive(func() { got, _ = appTurn(down) })
	if got != "ben" {
		t.Errorf("service down: got %q, want ben", got)
	}
}

func TestSP17_ASpokenTurnTooShortForAVoicePrintIsNobody(t *testing.T) {
	// Given a turn signed in as ben, and the service heard its text without a voice print
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		w.Write([]byte(`[{"person": null, "score": 0, "second": null, "second_score": 0, "seconds": 0.6, "voiceprint": false}]`))
	}))
	t.Cleanup(srv.Close)
	a := speakerApp(t, nobody, false)
	a.speaker = speakerid.New(srv.URL, "")
	// Then it is nobody, and Mira asked for every utterance the service heard
	if got, by := appTurn(a); got != "" || by != "" {
		t.Errorf("got %q by %q, want nobody", got, by)
	}
	if !strings.Contains(query, "all=1") {
		t.Errorf("asked %q, want all=1", query)
	}
}

// CX-10 Mira passes the previous utterance and reads the similarity: identify
// passes the conversation's previous utterance on and fills the indicators.
func TestCX10_IdentifyPassesThePreviousUtteranceAndFillsTheIndicators(t *testing.T) {
	var previous string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		previous = r.URL.Query().Get("previous")
		w.Write([]byte(`[{"id": "u9", "person": "anna", "score": 0.5, "second": "ben", "second_score": 0.3, "previous_similarity": 0.77}]`))
	}))
	t.Cleanup(srv.Close)
	a := speakerApp(t, nobody, false)
	a.speaker = speakerid.New(srv.URL, "")
	v := &conversation.Voice{Previous: "u7"}
	a.voiceOf(conversation.WithVoice(context.Background(), v), "Weiter", a.persons())
	if previous != "u7" || v.Utterance != "u9" || v.Best != "anna" || v.Second != "ben" ||
		v.Similarity == nil || *v.Similarity != 0.77 {
		t.Errorf("previous %q, voice %+v", previous, v)
	}
}
