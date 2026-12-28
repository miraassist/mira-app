package main

import (
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/channels/haconv"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/routines"
)

// recorderKeeps is how long Home Assistant's recorder keeps, as the
// integration told it with its last status call (docs/spec/routines.md,
// decisions 29 to 31). Never guessed from an entity's history: a house may
// leave any entity out of its recorder.
type recorderKeeps struct {
	mu sync.Mutex
	// told are the values as they came, so one that does not parse is logged
	// once and not every minute.
	told [3]string
	// known is false until the setting was told and read.
	known    bool
	keepDays int
	purges   bool
	// oldest is the time of the oldest state; zero when not told.
	oldest time.Time
}

// recorderTold takes the values of a status call.
func (a *app) recorderTold(keepDays, autoPurge, oldest string) {
	a.recorder.set(a.log, keepDays, autoPurge, oldest)
}

// set takes the values of a status call; the last call decides, one without
// them (an older integration) leaves nothing known.
func (k *recorderKeeps) set(log *slog.Logger, keepDays, autoPurge, oldest string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	told := [3]string{keepDays, autoPurge, oldest}
	if told == k.told {
		return
	}
	k.told, k.known, k.keepDays, k.purges, k.oldest = told, false, 0, false, time.Time{}
	wrong := func(name, value string) {
		log.Warn("the integration's value about Home Assistant's recorder was not understood; it counts as not told",
			"parameter", name, "value", excerpt.Bytes([]byte(value)))
	}
	if oldest != "" {
		if s, err := strconv.ParseInt(oldest, 10, 64); err != nil || s <= 0 {
			wrong("recorder_oldest", oldest)
		} else {
			k.oldest = time.Unix(s, 0)
		}
	}
	if keepDays == "" && autoPurge == "" {
		return
	}
	days, err := strconv.Atoi(keepDays)
	if err != nil || days < 0 {
		wrong("recorder_keep_days", keepDays)
		return
	}
	if autoPurge != "true" && autoPurge != "false" {
		wrong("recorder_auto_purge", autoPurge)
		return
	}
	k.known, k.keepDays, k.purges = true, days, autoPurge == "true"
}

// problem is the repair of a recorder set to keep too little, by the
// setting alone (decision 30): a young history is none.
func (k *recorderKeeps) problem(lang i18n.Lang) (haconv.Problem, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.known || !k.purges || k.keepDays >= routines.MinKeepDays {
		return haconv.Problem{}, false
	}
	return haconv.Problem{Source: "routines", Name: "recorder", Text: fmt.Sprintf(i18n.Pick(recorderTexts, lang), k.keepDays)}, true
}

// days is how many days the history goes back, at most the routines'
// window; nil when it is not known.
func (k *recorderKeeps) days(now time.Time) *int {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.oldest.IsZero() {
		return nil
	}
	d := int(min(max(now.Sub(k.oldest), 0), routines.Window).Hours() / 24)
	return &d
}

// describe is for the search's log line.
func (k *recorderKeeps) describe(now time.Time) string {
	reach := "unknown"
	if d := k.days(now); d != nil {
		reach = strconv.Itoa(*d)
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.known {
		return "unknown"
	}
	return fmt.Sprintf("keep_days=%d auto_purge=%v reach_days=%s", k.keepDays, k.purges, reach)
}

var recorderTexts = map[i18n.Lang]string{
	i18n.DE: "Home Assistant hebt seinen Verlauf nur %d Tage auf. Damit Mira wiederkehrende Abläufe gut erkennt, braucht sie mindestens 3 Wochen: Setze in der configuration.yaml unter recorder den Wert purge_keep_days auf 42 und starte Home Assistant neu.",
	i18n.EN: "Home Assistant keeps its history for only %d days. To notice routines well, Mira needs at least 3 weeks: set purge_keep_days under recorder to 42 in configuration.yaml and restart Home Assistant.",
	i18n.IT: "Home Assistant conserva la sua cronologia solo per %d giorni. Per riconoscere bene le routine, Mira ha bisogno di almeno 3 settimane: in configuration.yaml, sotto recorder, imposta purge_keep_days a 42 e riavvia Home Assistant.",
}
