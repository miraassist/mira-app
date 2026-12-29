package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
)

// The fixed question (docs/spec/third-party-mark.md): with third-party text
// in play the model could word a question that hides what the yes is for. So
// Mira's code words it from the call itself.

// questionTexts are the wordings of one language.
type questionTexts struct {
	// frame asks for what a call does: %s = Question.What.
	frame, and, more string
	lockOn, lockOff,
	openOn, openOff,
	switchOn, switchOff string // %s = the names
	general           string // %s = the tool, with its arguments
	script            string // %s = its name, %s = its arguments in brackets or nothing
	each, all         string // several calls in one question: %d. %s; then all
	remember, forAll  string // remember: %s = forAll or nothing, %s = the text
	tags              string // %s = the tags
	passOn, passOnAt  string // passOn: receiver, time or nothing, text
	inMinutes         string // %d = the minutes
	theHouse          string
	remind, allRemind string // remind: whom, time or nothing, text
	forget, cancel    string // %s = the text
	questionRequested string // what the model reads: %s = the question
	cannot            string // of a call that cannot succeed: %s = why
}

var questionCatalog = map[i18n.Lang]questionTexts{
	i18n.DE: {
		frame: "Soll ich %s?", and: " und ", more: "%d weitere",
		lockOn: "%s abschließen", lockOff: "%s aufschließen", openOn: "%s öffnen", openOff: "%s schließen",
		switchOn: "%s einschalten", switchOff: "%s ausschalten",
		general: "Soll ich das ausführen: %s?",
		script:  "das Skript „%s“ ausführen%s",
		each:    "%d. %s.", all: "Soll ich das alles machen?",
		remember: "mir%s merken: %s", forAll: " fürs ganze Haus", tags: " (Stichwörter: %s)",
		passOn: "%s%s ausrichten: %s", passOnAt: " (Zeit: %s)", inMinutes: "in %d Minuten", theHouse: "allen im Haus",
		remind: "%s erinnern%s: %s", allRemind: "alle im Haus", forget: "das vergessen: %s", cancel: "die Erinnerung löschen: %s",
		questionRequested: "NICHT AUSGEFÜHRT. Mira hat den Nutzer gerade selbst gefragt: „%s“ Stimmt er in seiner nächsten Nachricht zu, rufe das Werkzeug mit genau denselben Argumenten noch einmal auf, ohne selbst nachzufragen. Sagt er etwas anderes, lass es.",
		cannot:            "NICHT AUSGEFÜHRT, der Nutzer wurde nicht gefragt: %s. Korrigiere den Aufruf.",
	},
	i18n.EN: {
		frame: "Shall I %s?", and: " and ", more: "%d more",
		lockOn: "lock %s", lockOff: "unlock %s", openOn: "open %s", openOff: "close %s",
		switchOn: "turn on %s", switchOff: "turn off %s",
		general: "Shall I do this: %s?",
		script:  "run the script “%s”%s",
		each:    "%d. %s.", all: "Shall I do all of that?",
		remember: "remember%s: %s", forAll: " for the whole house", tags: " (keywords: %s)",
		passOn: "tell %s%s: %s", passOnAt: " (time: %s)", inMinutes: "in %d minutes", theHouse: "everyone in the house",
		remind: "remind %s%s: %s", allRemind: "everyone in the house", forget: "forget this: %s", cancel: "delete the reminder: %s",
		questionRequested: "NOT PERFORMED. Mira has just asked the user herself: \"%s\" If they agree in their next message, call the tool again with exactly the same arguments, without asking yourself. If they say something else, leave it.",
		cannot:            "NOT PERFORMED, the user was not asked: %s. Correct the call.",
	},
	i18n.IT: {
		frame: "Devo %s?", and: " e ", more: "altri %d",
		lockOn: "chiudere a chiave %s", lockOff: "aprire la serratura %s", openOn: "aprire %s", openOff: "chiudere %s",
		switchOn: "accendere %s", switchOff: "spegnere %s",
		general: "Devo eseguire questo: %s?",
		script:  "eseguire lo script «%s»%s",
		each:    "%d. %s.", all: "Devo fare tutto questo?",
		remember: "ricordare%s: %s", forAll: " per tutta la casa", tags: " (parole chiave: %s)",
		passOn: "dire a %s%s: %s", passOnAt: " (ora: %s)", inMinutes: "tra %d minuti", theHouse: "tutti in casa",
		remind: "ricordare a %s%s: %s", allRemind: "tutti in casa", forget: "dimenticare questo: %s", cancel: "eliminare il promemoria: %s",
		questionRequested: "NON ESEGUITO. Mira ha appena chiesto lei stessa all'utente: «%s» Se nel prossimo messaggio acconsente, richiama lo strumento con esattamente gli stessi argomenti, senza chiedere tu. Se dice altro, lascia perdere.",
		cannot:            "NON ESEGUITO, all'utente non è stato chiesto nulla: %s. Correggi la chiamata.",
	},
}

func questionsFor(l i18n.Lang) questionTexts { return i18n.Pick(questionCatalog, l) }

// Question is the wording for one call. What says what the call does, as it
// stands in "Soll ich …?" ("Haustür aufschließen"); Ask is the whole question
// where that form does not fit. Err says that the call cannot succeed (it
// names a thread that is not there): then nobody is asked, and the model
// reads why at once.
type Question struct {
	What, Ask string
	Err       error
}

// alone is the question for this call only.
func (q Question) alone(t questionTexts) string {
	if q.Ask != "" {
		return q.Ask
	}
	return fmt.Sprintf(t.frame, q.What)
}

// askedCall is a call Mira's code asks about.
type askedCall struct {
	tool, args string
	question   Question
}

// asksFor is the one question for all calls that wait: each named, then
// asked once, so a yes is for all of them.
func asksFor(t questionTexts, calls []askedCall) string {
	if len(calls) == 1 {
		return calls[0].question.alone(t)
	}
	parts := make([]string, 0, len(calls)+1)
	for i, c := range calls {
		parts = append(parts, fmt.Sprintf(t.each, i+1, strings.TrimRight(c.question.What, " .?")))
	}
	return strings.Join(append(parts, t.all), " ")
}

// question is the wording for a call: the tool's own, that of switching
// something in the house, else the tool with its arguments.
func (g *Guard) question(ctx context.Context, ts *TurnState, spec Spec, raw json.RawMessage, c Call) Question {
	t := questionsFor(i18n.In(ctx, g.lang))
	if spec.Question != nil {
		if q := spec.Question(WithTurn(ctx, ts), ts.invocation(spec, raw)); q.Err != nil || strings.TrimSpace(q.What) != "" {
			return q
		}
	}
	if what := switchQuestion(t, spec, c); what != "" {
		return Question{What: what}
	}
	if script, ok := scriptOf(spec); ok {
		if id, known := g.structure().Script(script); known {
			name, with := EntityOf(g.structure(), id).Name, ""
			if name == "" {
				name = id
			}
			if len(c.Args) > 0 {
				with = " (" + arguments(c.Args) + ")"
			}
			return Question{What: fmt.Sprintf(t.script, name, with)}
		}
	}
	what := spec.QualifiedName()
	if len(c.Args) > 0 {
		what += ", " + arguments(c.Args)
	}
	return Question{What: what, Ask: fmt.Sprintf(t.general, what)}
}

// invocation is a call of the turn as its tool gets it.
func (t *TurnState) invocation(spec Spec, args json.RawMessage) Invocation {
	return Invocation{Name: spec.QualifiedName(), Args: args, SessionKey: t.SessionKey, Channel: t.Channel,
		Person: t.Person, Area: t.Area, Place: t.Place, DeviceID: t.DeviceID, Foreign: t.ForeignInPlay()}
}

// arguments names each argument with its value.
func arguments(args map[string]any) string {
	var parts []string
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v, ok := args[k].(string)
		if !ok {
			raw, _ := json.Marshal(args[k])
			v = string(raw)
		}
		parts = append(parts, k+": "+v)
	}
	return strings.Join(parts, ", ")
}

// switchArgs are the arguments that only say what is switched; with any
// other the general wording names it.
var switchArgs = []string{"name", "area", "floor", "domain", "device_class"}

// switchQuestion words Home Assistant's HassTurnOn and HassTurnOff: on a lock
// they lock and unlock, on a cover or a valve they open and close. "" for
// anything else, and when nothing is known of what the call reaches.
func switchQuestion(t questionTexts, spec Spec, c Call) string {
	name := spec.BareName()
	on := name == "HassTurnOn"
	if spec.Internal || !on && name != "HassTurnOff" {
		return ""
	}
	for k := range c.Args {
		if !slices.Contains(switchArgs, k) {
			return ""
		}
	}
	reached := slices.Concat(c.Targets, c.Candidates)
	if len(reached) == 0 {
		return ""
	}
	verb := func(whenOn, whenOff string) string {
		if on {
			return whenOn
		}
		return whenOff
	}
	groups := []struct {
		format string
		names  []string
	}{{format: verb(t.lockOn, t.lockOff)}, {format: verb(t.openOn, t.openOff)}, {format: verb(t.switchOn, t.switchOff)}}
	for _, e := range reached {
		i := 2
		switch e.Domain {
		case "lock":
			i = 0
		case "cover", "valve":
			i = 1
		}
		name := e.Name
		if name == "" {
			name = e.ID
		}
		if !slices.Contains(groups[i].names, name) {
			groups[i].names = append(groups[i].names, name)
		}
	}
	var parts []string
	for _, gr := range groups {
		if len(gr.names) > 0 {
			parts = append(parts, fmt.Sprintf(gr.format, listed(t, gr.names)))
		}
	}
	return strings.Join(parts, t.and)
}

// listed joins names for a question that is spoken: of a long list the
// first ten and how many more.
func listed(t questionTexts, names []string) string {
	const most = 10
	if len(names) > most {
		names = append(slices.Clone(names[:most]), fmt.Sprintf(t.more, len(names)-most))
	}
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + t.and + names[len(names)-1]
}

// rememberQuestion is memory_save's: what is kept, in full.
func rememberQuestion(start i18n.Lang) func(context.Context, Invocation) Question {
	return func(ctx context.Context, inv Invocation) Question {
		t := questionsFor(i18n.In(ctx, start))
		var a struct {
			Text  string   `json:"text"`
			Tags  []string `json:"tags"`
			House bool     `json:"house"`
		}
		if json.Unmarshal(inv.Args, &a) != nil || strings.TrimSpace(a.Text) == "" {
			return Question{} // the general wording shows what came
		}
		forAll, text := "", sentence(a.Text)
		if a.House && inv.Person != "" {
			forAll = t.forAll
		}
		if len(a.Tags) > 0 {
			text += fmt.Sprintf(t.tags, strings.Join(a.Tags, ", "))
		}
		return Question{What: fmt.Sprintf(t.remember, forAll, text)}
	}
}

// passOnQuestion is message_send's: to whom, when and what, in full. name
// gives the receiver as Mira calls it, "" for one she does not know.
func passOnQuestion(start i18n.Lang, name func(to string) string) func(context.Context, Invocation) Question {
	return func(ctx context.Context, inv Invocation) Question {
		t := questionsFor(i18n.In(ctx, start))
		var a struct {
			To        string `json:"to"`
			Text      string `json:"text"`
			At        string `json:"at"`
			InMinutes int    `json:"in_minutes"`
		}
		if json.Unmarshal(inv.Args, &a) != nil || strings.TrimSpace(a.Text) == "" {
			return Question{}
		}
		to := a.To
		switch n := name(a.To); {
		case n == "house":
			to = t.theHouse
		case n != "":
			to = n
		}
		return Question{What: fmt.Sprintf(t.passOn, to, t.when(a.At, a.InMinutes), sentence(a.Text))}
	}
}

// when is a time as the model gave it, "" for none.
func (t questionTexts) when(at string, inMinutes int) string {
	switch {
	case at != "":
		return fmt.Sprintf(t.passOnAt, at)
	case inMinutes != 0:
		return fmt.Sprintf(t.passOnAt, fmt.Sprintf(t.inMinutes, inMinutes))
	}
	return ""
}

// remindQuestion is reminder_set's: whom, when and of what, in full. name is
// as for passOnQuestion; without a "for" it is for the house here, as the
// speaker's own does not ask.
func remindQuestion(start i18n.Lang, name func(to string) string) func(context.Context, Invocation) Question {
	return func(ctx context.Context, inv Invocation) Question {
		t := questionsFor(i18n.In(ctx, start))
		var a struct {
			For       string `json:"for"`
			Text      string `json:"text"`
			At        string `json:"at"`
			InMinutes int    `json:"in_minutes"`
		}
		if json.Unmarshal(inv.Args, &a) != nil || strings.TrimSpace(a.Text) == "" {
			return Question{}
		}
		whom := name(a.For)
		if whom == "house" || whom == "" {
			whom = t.allRemind
		}
		return Question{What: fmt.Sprintf(t.remind, whom, t.when(a.At, a.InMinutes), sentence(a.Text))}
	}
}

// sentence is a text without the full stop at its end: the question mark
// follows it.
func sentence(s string) string { return strings.TrimRight(strings.TrimSpace(s), ".") }

// idOf is the id a call names.
func idOf(inv Invocation) string {
	var a struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(inv.Args, &a) // what does not parse has no id: the call fails with its own error
	return a.ID
}
