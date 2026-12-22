package main

import (
	"context"
	"log/slog"

	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/speakerid"
	"github.com/miraassist/mira-app/internal/store"
)

// identify says who is speaking in a turn: a person key, or "" for someone
// anonymous at a satellite, and how Mira knows (prompt.ByVoice,
// prompt.ByAlone, or "" when the channel told her).
//   - Telegram: the person with that Telegram id.
//   - A spoken turn, wherever (a satellite, Assist in the browser, the
//     companion app): the person the voice was recognized as, else nobody
//     (speaker-id, docs/spec/speaker-id.md, decision of 2026-12-15); a
//     signed-in user does not count.
//   - A typed turn in the HA app or its chat: the person whose HA person
//     entity belongs to the signed-in HA user.
//   - At a satellite, without a voice: the one person at home who switched
//     on the "alone at home" rule, else nobody.
func (a *app) identify(ctx context.Context, req conversation.Request) (person, by string) {
	persons := a.persons()
	switch req.Channel {
	case config.ChannelTelegram:
		// Home Assistant's Telegram integration names the person: the
		// integration matched the chat to a person's channels.
		if _, ok := persons[req.Person]; ok {
			return req.Person, ""
		}
	case config.ChannelVoice:
		// A speculative run's turn: speaker-id has not heard it yet; the
		// voice is the one its satellite's last turn named
		// (docs/spec/speculative-turns.md, decision 1).
		voice, spoken := req.Voice, false
		if !req.Speculative {
			voice, spoken = a.voiceOf(ctx, req.Text, persons)
		}
		if req.HAUser != "" {
			if !spoken {
				return a.personOfHAUser(ctx, req.HAUser), "" // typed
			}
			if _, ok := persons[voice]; ok && voice != "" {
				return voice, prompt.ByVoice
			}
			return "", "" // spoken, not recognized
		}
		return atSatellite(persons, voice, func() string {
			if !anyAloneIsMe(persons) {
				return ""
			}
			return aloneAtHome(persons, a.people.personStates())
		})
	}
	return "", ""
}

// atSatellite is who speaks at a satellite and how Mira knows: the person
// the voice was recognized as, if Home Assistant has that person, else what
// the "alone at home" rule says.
func atSatellite(persons map[string]config.Person, voice string, alone func() string) (person, by string) {
	if _, ok := persons[voice]; ok && voice != "" {
		return voice, prompt.ByVoice
	}
	if p := alone(); p != "" {
		return p, prompt.ByAlone
	}
	return "", ""
}

// voiceOf is the person the speaker-id service heard say text, by the
// thresholds of mira.yaml, or "" (no service, nobody for sure, no answer in
// time); spoken says the service heard the text, so the turn was spoken
// (docs/spec/speaker-id.md, step 7).
func (a *app) voiceOf(ctx context.Context, text string, persons map[string]config.Person) (person string, spoken bool) {
	if a.speaker == nil {
		return "", false
	}
	voice := conversation.VoiceFrom(ctx)
	previous := ""
	if voice != nil {
		previous = voice.Previous
	}
	found, err := a.speaker.Match(ctx, text, previous)
	if err != nil {
		a.log.Warn("speaker-id did not answer; the turn counts as typed", "error", err)
		return "", false
	}
	// The indicators of the speaker decision, from the latest utterance
	// (docs/spec/context-history.md, step 5).
	if voice != nil && len(found) > 0 {
		u := found[0]
		voice.Utterance, voice.Best, voice.Score = u.ID, u.Person, u.Score
		voice.Second, voice.SecondScore, voice.Similarity = u.Second, u.SecondScore, u.PreviousSimilarity
	}
	person = speakerid.Decide(found, func(p string) float64 { return a.voiceThreshold(persons, p) })
	a.log.Debug("speaker-id", "person", person, "heard", found)
	return person, len(found) > 0
}

// voiceThreshold is the score person's voice needs: their own, else the one
// of mira.yaml, else speakerid.Threshold.
func (a *app) voiceThreshold(persons map[string]config.Person, person string) float64 {
	cfg := a.liveConfig().SpeakerID
	if cfg.URL == "" {
		cfg = a.cfg.SpeakerID // the chat command has no live config
	}
	switch {
	case persons[person].VoiceThreshold > 0:
		return persons[person].VoiceThreshold
	case cfg.Threshold > 0:
		return cfg.Threshold
	}
	return speakerid.Threshold
}

func anyAloneIsMe(persons map[string]config.Person) bool {
	for _, p := range persons {
		if p.AloneIsMe && p.Entity != "" {
			return true
		}
	}
	return false
}

// personOfUser maps a HA user to the person Home Assistant linked it to.
func personOfUser(persons map[string]config.Person, user string) string {
	for key, p := range persons {
		if p.UserID != "" && p.UserID == user {
			return key
		}
	}
	return ""
}

// aloneAtHome is the person the satellites count as: the only configured
// person at home, if they switched the rule on. A person whose presence is
// unknown might be home, so then nobody is alone.
func aloneAtHome(persons map[string]config.Person, states []haws.State) string {
	byEntity := map[string]string{}
	for _, s := range states {
		byEntity[s.EntityID] = s.State
	}
	home := ""
	for key, p := range persons {
		if p.Entity == "" {
			continue
		}
		switch byEntity[p.Entity] {
		case "home":
			if home != "" {
				return ""
			}
			home = key
		case "", "unknown", "unavailable":
			return ""
		}
	}
	if home == "" || !persons[home].AloneIsMe {
		return ""
	}
	return home
}

// speakerSource is the speaker-id service Mira asks (docs/spec/companions.md,
// decisions 40 to 44): mira.yaml's speaker_id.url, else the first registered
// companion by name that offers one. It logs the source and each companion
// not used; empty when there is none.
func speakerSource(log *slog.Logger, cfg config.SpeakerID, list []store.Companion) (url, token string) {
	url, token = cfg.URL, cfg.Token
	if url != "" {
		log.Info("speaker recognition from mira.yaml", "url", url)
	}
	used := ""
	for _, c := range list {
		if c.SpeakerURL == "" {
			continue
		}
		switch {
		case cfg.URL != "":
			log.Info("a companion's speaker recognition not used", "companion", c.Name, "because", "mira.yaml names one")
		case used != "":
			log.Info("a companion's speaker recognition not used", "companion", c.Name, "because", "the companion "+used+" offers it too and comes first by name")
		default:
			used, url, token = c.Name, c.SpeakerURL, c.SpeakerToken
			log.Info("speaker recognition from a companion", "companion", c.Name, "url", url)
		}
	}
	return url, token
}
