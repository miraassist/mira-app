package learning

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tools"
)

// The tools of a person's two switches (docs/spec/getting-to-know.md,
// decision 23), offered while getting to know is on.
const (
	ToolTalkingPointsQuiet = "talking_points_quiet"
	ToolLearningOff        = "learning_off"
)

type toolTexts struct {
	quietDesc, offDesc, onArg, unknown, quietOn, quietOff, learnOff, learnOn string
}

var toolCatalog = map[i18n.Lang]toolTexts{
	i18n.DE: {
		quietDesc: "Schaltet für die sprechende Person die Gesprächspunkte ab oder wieder an: „Frag mich nichts mehr“, „Hör auf, mich so Sachen zu fragen“ (on: true), „Du darfst mich wieder was fragen“ (on: false). " +
			"Abgeschaltet bringt Mira bei ihr nichts mehr von sich aus zur Sprache, ihre offenen Gesprächspunkte sind gelöscht. Mira lernt weiter, was sie sagt.",
		offDesc: "Schaltet für die sprechende Person das Lernen ab oder wieder an: „Merk dir nichts über mich, was ich nicht selbst sage“ (on: true), „Du darfst wieder von mir lernen“ (on: false). " +
			"Abgeschaltet hebt Mira ihre Gespräche nicht mehr zum Lernen auf und löscht ihre Vermutungen über die Person; was die Person sich ausdrücklich merken lässt, bleibt.",
		onArg:    "true: abschalten; false: wieder anschalten",
		unknown:  "Ich weiß gerade nicht, wer spricht; das geht nur für eine erkannte Person.",
		quietOn:  "Gesprächspunkte für %s abgeschaltet; die offenen sind gelöscht.",
		quietOff: "Gesprächspunkte für %s wieder an.",
		learnOff: "Lernen für %s abgeschaltet; ihre aufgehobenen Gespräche und Miras Vermutungen über sie sind gelöscht.",
		learnOn:  "Lernen für %s wieder an.",
	},
	i18n.EN: {
		quietDesc: "Switches the talking points off or back on for the person speaking: \"Stop asking me things like that\" (on: true), \"You may ask me things again\" (on: false). " +
			"Off, Mira brings up nothing of her own with them and their open talking points are deleted. Mira still learns from what they say.",
		offDesc: "Switches learning off or back on for the person speaking: \"Don't remember anything about me I don't tell you myself\" (on: true), \"You may learn from me again\" (on: false). " +
			"Off, Mira no longer keeps their conversations to learn from and deletes her presumptions about them; what the person asks her to remember stays.",
		onArg:    "true: switch off; false: switch back on",
		unknown:  "I do not know who is speaking right now; this works only for a recognised person.",
		quietOn:  "Talking points switched off for %s; the open ones are deleted.",
		quietOff: "Talking points back on for %s.",
		learnOff: "Learning switched off for %s; their kept conversations and Mira's presumptions about them are deleted.",
		learnOn:  "Learning back on for %s.",
	},
	i18n.IT: {
		quietDesc: "Disattiva o riattiva gli argomenti di conversazione per la persona che parla: \"Smettila di farmi domande del genere\" (on: true), \"Puoi di nuovo farmi domande\" (on: false). " +
			"Se disattivati, Mira non solleva più nulla di sua iniziativa con quella persona e i suoi argomenti aperti vengono cancellati. Mira continua a imparare da ciò che dice.",
		offDesc: "Disattiva o riattiva l'apprendimento per la persona che parla: \"Non ricordarti niente di me che non ti dica io\" (on: true), \"Puoi di nuovo imparare da me\" (on: false). " +
			"Se disattivato, Mira non conserva più le sue conversazioni per imparare e cancella le sue presunzioni su di lei; ciò che la persona le chiede di ricordare resta.",
		onArg:    "true: disattiva; false: riattiva",
		unknown:  "Al momento non so chi sta parlando; funziona solo per una persona riconosciuta.",
		quietOn:  "Argomenti di conversazione disattivati per %s; quelli aperti sono cancellati.",
		quietOff: "Argomenti di conversazione di nuovo attivi per %s.",
		learnOff: "Apprendimento disattivato per %s; le sue conversazioni conservate e le presunzioni di Mira su di lei sono cancellate.",
		learnOn:  "Apprendimento di nuovo attivo per %s.",
	},
}

// Tools are the two switches as tools of the conversation.
// Their texts follow the turn's language (docs/spec/i18n.md, step 5).
func Tools(lang i18n.Lang, st *store.Store) []tools.InternalTool {
	schema := func(l i18n.Lang) string {
		return fmt.Sprintf(`{"type":"object","properties":{"on":{"type":"boolean","description":%q}},"required":["on"]}`, i18n.Pick(toolCatalog, l).onArg)
	}
	run := func(set func(ctx context.Context, person string, on bool) error, said func(t toolTexts, on bool) string) func(context.Context, tools.Invocation) (string, error) {
		return func(ctx context.Context, inv tools.Invocation) (string, error) {
			t := i18n.PickIn(ctx, toolCatalog, lang)
			var a struct {
				On *bool `json:"on"`
			}
			if err := json.Unmarshal(inv.Args, &a); err != nil || a.On == nil {
				return "", errors.New(`the argument "on" (true or false) is missing`)
			}
			if inv.Person == "" {
				return "", errors.New(t.unknown)
			}
			if err := set(ctx, inv.Person, *a.On); err != nil {
				return "", err
			}
			return fmt.Sprintf(said(t, *a.On), inv.Person), nil
		}
	}
	return []tools.InternalTool{
		{Name: ToolTalkingPointsQuiet, Personal: true, Description: i18n.Pick(toolCatalog, lang).quietDesc, Schema: schema(lang),
			DescribeIn: func(l i18n.Lang) string { return i18n.Pick(toolCatalog, l).quietDesc }, SchemaIn: schema,
			Run: run(st.SetQuiet, func(t toolTexts, on bool) string {
				if on {
					return t.quietOn
				}
				return t.quietOff
			})},
		{Name: ToolLearningOff, Personal: true, Description: i18n.Pick(toolCatalog, lang).offDesc, Schema: schema(lang),
			DescribeIn: func(l i18n.Lang) string { return i18n.Pick(toolCatalog, l).offDesc }, SchemaIn: schema,
			Run: run(st.SetLearningOff, func(t toolTexts, on bool) string {
				if on {
					return t.learnOff
				}
				return t.learnOn
			})},
	}
}
