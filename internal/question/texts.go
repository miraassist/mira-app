package question

import "github.com/miraassist/mira-app/internal/i18n"

type texts struct {
	toolDesc, pAnswer, pText string
	plan, free               string
	noQuestion, notAllowed   string
	passed                   string
}

func textsFor(l i18n.Lang) texts { return i18n.Pick(catalog, l) }

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		toolDesc:   "Gibt die Antwort auf die Frage einer Automation weiter (Vorgang des Skills frage). Nur für eine Antwort auf die Frage; sagt der Nutzer etwas anderes, nicht aufrufen.",
		pAnswer:    "Eine der erlaubten Antworten aus dem Plan, die zum Gesagten passt; none, wenn keine passt, es keine gibt oder der Nutzer nicht mehr gefragt werden will.",
		pText:      "Was der Nutzer gesagt hat, wörtlich.",
		plan:       "Frage einer Automation: %s\nErlaubte Antworten: %s\n- [ ] Antwort weitergeben (frage_beantworten)",
		free:       "keine vorgegeben (answer none, das Gesagte als text)",
		noQuestion: "Hier ist keine offene Frage einer Automation.",
		notAllowed: "%q ist keine erlaubte Antwort. Erlaubt: %s.",
		passed:     "Die Antwort ist weitergegeben; die Frage ist erledigt.",
	},
	i18n.EN: {
		toolDesc:   "Passes on the answer to an automation's question (a thread of the skill frage). Only for an answer to the question; when the user says something else, do not call it.",
		pAnswer:    "One of the allowed answers in the plan that fits what was said; none when none fits, there are none, or the user does not want to be asked any more.",
		pText:      "What the user said, word for word.",
		plan:       "An automation's question: %s\nAllowed answers: %s\n- [ ] Pass the answer on (frage_beantworten)",
		free:       "none given (answer none, what was said as text)",
		noQuestion: "There is no open question of an automation here.",
		notAllowed: "%q is not an allowed answer. Allowed: %s.",
		passed:     "The answer is passed on; the question is done.",
	},
	i18n.IT: {
		toolDesc:   "Passa la risposta alla domanda di un'automazione (pratica dello skill frage). Solo per una risposta alla domanda; se l'utente dice altro, non chiamarlo.",
		pAnswer:    "Una delle risposte ammesse nel piano che corrisponde a quanto detto; none se nessuna corrisponde, non ce ne sono o l'utente non vuole più che gli venga chiesto.",
		pText:      "Quello che ha detto l'utente, parola per parola.",
		plan:       "Domanda di un'automazione: %s\nRisposte ammesse: %s\n- [ ] Passare la risposta (frage_beantworten)",
		free:       "nessuna indicata (answer none, quanto detto come text)",
		noQuestion: "Qui non c'è nessuna domanda aperta di un'automazione.",
		notAllowed: "%q non è una risposta ammessa. Ammesse: %s.",
		passed:     "La risposta è passata; la domanda è conclusa.",
	},
}
