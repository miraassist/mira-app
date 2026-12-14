package tools

import (
	"strings"
	"unicode"

	"github.com/miraassist/mira-app/internal/i18n"
)

// Affirmative decides, without the model, whether the user's reply approves a
// pending critical action. It is deliberately strict: anything that is not a
// plain yes — a question, a "no", a new request — does not count, and the
// action has to be asked for again. The words are those of the turn's
// language l (docs/spec/i18n.md, decision 18); a language without a list
// has none and never approves.
func Affirmative(l i18n.Lang, text string) bool {
	w, ok := yesWords[l]
	if !ok {
		return false
	}
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) == 0 || len(words) > 8 {
		return false
	}
	for _, x := range words {
		if w.negations[x] {
			return false
		}
	}
	if strings.HasSuffix(strings.TrimSpace(text), "?") {
		return false
	}
	joined := strings.Join(words, " ")
	for _, p := range w.phrases {
		if joined == p || strings.HasPrefix(joined, p+" ") {
			return true
		}
	}
	return false
}

// words of a plain yes in one language: what starts it (phrases, by whole
// words) and what takes it back (negations).
type words struct {
	phrases   []string
	negations map[string]bool
}

// yesWords are the words of a plain yes per language Mira speaks; a test
// names a language without them.
var yesWords = map[i18n.Lang]words{
	i18n.DE: {
		phrases: []string{"ja", "jawohl", "jap", "jep", "jo", "klar", "genau", "richtig", "korrekt", "gerne", "gern",
			"ok", "okay", "okey", "sicher", "bestätigt", "bestätige", "ich bestätige",
			"mach", "mach das", "mach es", "mach mal", "tu es", "tu das", "los", "passt"},
		negations: map[string]bool{"nein": true, "nicht": true, "nee": true, "nö": true, "stopp": true, "stop": true,
			"abbrechen": true, "lieber": true, "warte": true},
	},
	i18n.EN: {
		phrases: []string{"yes", "yep", "yeah", "sure", "ok", "okay", "confirm", "confirmed", "do it", "go ahead"},
		negations: map[string]bool{"no": true, "nope": true, "not": true, "don": true, "stop": true, "cancel": true,
			"wait": true},
	},
	i18n.IT: {
		phrases: []string{"sì", "si", "certo", "certamente", "esatto", "giusto", "corretto", "ok", "okay", "va bene",
			"d accordo", "perfetto", "volentieri", "conferma", "confermo", "confermato", "fallo", "fai pure", "procedi",
			"vai", "vai pure"},
		negations: map[string]bool{"no": true, "non": true, "aspetta": true, "annulla": true, "stop": true, "ferma": true,
			"fermati": true, "niente": true, "meglio": true, "anzi": true},
	},
}
