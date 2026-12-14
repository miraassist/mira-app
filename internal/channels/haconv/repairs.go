package haconv

import (
	"strings"

	"github.com/miraassist/mira-app/internal/i18n"
)

// A repair of the service comes whole, in Home Assistant's server language
// (docs/spec/i18n.md, decision 14): the service gives each problem its title
// and its description, and the integration shows them as they come. Text
// stays the problem alone, for an integration of before that puts it into its
// own frame.

// repair is a repair's title and description; {name}, {text} and the words
// of Args ({names}, {contact}) are filled in.
type repair struct{ title, description string }

// repairKeys are the repairs by the problem's source, as the integration
// names them.
var repairKeys = map[string]string{
	"skill": "skill_problem", "agent": "agent_problem", "hook": "hook_problem", "ha": "ha_problem",
	"model": "model_problem", "registry": "registry_problem", "config": "config_problem",
	"model_file": "model_file_problem", "picture": "picture_problem", "routines": "routines_problem",
}

// urgentWords are the words each case of an urgent call needs besides the
// person's name; without them the repair is urgent_call_problem.
var urgentWords = map[string][]string{"no_contact": nil, "several": {"names"}, "no_number": {"contact"}}

var repairs = map[i18n.Lang]map[string]repair{
	i18n.DE: {
		"skill_problem":          {"Der Skill {name} läuft nicht", "Mira ist ohne ihn gestartet. {text}\n\nPrüf die Einstellungen des Skills auf Miras Seite (Fähigkeiten → Skills) oder seinen Eintrag unter skills in der mira.yaml. Die Meldung verschwindet hier, sobald Mira neu gestartet wurde und der Skill läuft."},
		"agent_problem":          {"Der Agent {name} läuft nicht", "Mira ist ohne ihn gestartet. {text}\n\nÄndere seine Beschreibung unter agents in der mira.yaml oder in seinem Skill. Die Meldung verschwindet hier, sobald Mira neu gestartet wurde und der Agent läuft."},
		"hook_problem":           {"Die Regel {name} ist nicht aktiv", "Mira ist ohne sie gestartet. {text}\n\nÄndere die Datei im Ordner hooks neben der mira.yaml. Die Meldung verschwindet hier, sobald die Datei lädt."},
		"ha_problem":             {"Mira bekommt die Beschreibung des Hauses nicht", "Bis dahin antwortet Mira nicht. {text}\n\nMira holt sie über die Integration „Model Context Protocol“ von Home Assistant. Schau unter Einstellungen → Geräte & Dienste, ob sie eingerichtet ist und läuft. Die Meldung verschwindet hier, sobald Mira die Beschreibung wieder bekommt."},
		"model_problem":          {"Miras KI-Modell {name} hat ein Problem", "{text}\n\nPrüfe das Modell auf Miras Seite unter Modelle. Die Meldung verschwindet hier, sobald das Modell wieder antwortet."},
		"registry_problem":       {"Mira kann einige Einträge von Home Assistant nicht lesen", "{text}\n\nEine Integration speichert dort etwas, womit Mira nicht rechnet. Mit allem anderen arbeitet Mira weiter. Sieh unter Einstellungen → Geräte & Dienste nach, zu welcher Integration die genannten Geräte oder Entitäten gehören, und aktualisiere sie. Die Meldung verschwindet hier, sobald Mira sie lesen kann."},
		"config_problem":         {"Mira kann ihre Einstellungen nicht lesen", "{text}\n\nKorrigiere die Datei mira.yaml an der genannten Stelle. Bis dahin beantwortet Mira keine Anfragen. Sobald sich die Datei lesen lässt, startet Mira von selbst neu, und die Meldung verschwindet."},
		"model_file_problem":     {"Mira kann ihr KI-Modell nicht in die mira.yaml übernehmen", "{text}\n\nMira arbeitet mit dem KI-Modell weiter wie bisher, auf Miras Seite lässt es sich aber noch nicht ändern. Mach die Datei mira.yaml beschreibbar und starte Mira dann neu. Die Meldung verschwindet, sobald das Modell in der Datei steht."},
		"picture_problem":        {"Mira kann keine Bilder malen", "{text}\n\nRichte in Home Assistant eine KI-Integration ein, die Bilder erzeugen kann, und wähle sie unter Einstellungen → System → KI → Aufgaben zur Bildgenerierung. Die Meldung verschwindet hier, sobald Mira ein Bild gemalt hat."},
		"routines_problem":       {"Zu wenig Verlauf für Routinen", "{text}\n\nMira erkennt Routinen aus dem Verlauf von Home Assistant. Nachdem du die Einstellung erhöht hast, braucht Home Assistant drei Wochen, um so viel Verlauf zu sammeln; danach verschwindet die Meldung von selbst."},
		"mira_problem":           {"Mira meldet ein Problem: {name}", "{text}\n\nMiras Protokoll sagt vielleicht mehr."},
		"urgent_call_no_contact": {"Mira kann {name} bei dringenden Nachrichten nicht anrufen", "Bei einer dringenden Nachricht ruft Mira {name} an, doch im Telefonbuch der FRITZ!Box steht kein Kontakt „{name}“.\n\nLege dort einen Kontakt mit diesem Namen an. Die Meldung verschwindet hier, sobald Mira ihn findet."},
		"urgent_call_several":    {"Mira kann {name} bei dringenden Nachrichten nicht anrufen", "Bei einer dringenden Nachricht ruft Mira {name} an, doch im Telefonbuch der FRITZ!Box passen mehrere Kontakte: {names}.\n\nBenenne sie so, dass nur einer passt. Die Meldung verschwindet hier, sobald Mira genau einen findet."},
		"urgent_call_no_number":  {"Mira kann {name} bei dringenden Nachrichten nicht anrufen", "Bei einer dringenden Nachricht ruft Mira {name} an, doch der Kontakt „{contact}“ im Telefonbuch der FRITZ!Box hat keine Nummer, die man anrufen kann.\n\nTrage beim Kontakt eine Telefonnummer ein. Die Meldung verschwindet hier, sobald Mira sie findet."},
		"urgent_call_problem":    {"Mira kann {name} bei dringenden Nachrichten nicht anrufen", "{text}"},
	},
	i18n.EN: {
		"skill_problem":          {"The skill {name} is not running", "Mira started without it. {text}\n\nCheck the skill's settings on Mira's page (Capabilities → Skills) or its entry under skills in mira.yaml. The problem disappears here once Mira has been restarted and the skill starts."},
		"agent_problem":          {"The agent {name} is not running", "Mira started without it. {text}\n\nChange its description under agents in mira.yaml or in its skill. The problem disappears here once Mira has been restarted and the agent starts."},
		"hook_problem":           {"The rule {name} is not active", "Mira started without it. {text}\n\nChange the file in the folder hooks next to mira.yaml. The problem disappears here once the file loads."},
		"ha_problem":             {"Mira does not get the description of the house", "Until then Mira does not answer. {text}\n\nMira gets it from Home Assistant's integration Model Context Protocol. Check under Settings → Devices & services that it is set up and running. The message disappears here once Mira gets the description again."},
		"model_problem":          {"Mira's AI model {name} has a problem", "{text}\n\nCheck the model on Mira's page under Models. The message disappears here once the model answers again."},
		"registry_problem":       {"Mira cannot read some entries of Home Assistant", "{text}\n\nAn integration stores something there Mira does not expect. Mira works with everything else. Check under Settings → Devices & services which integration the named devices or entities belong to, and update it. The message disappears here once Mira can read them."},
		"config_problem":         {"Mira cannot read her settings", "{text}\n\nCorrect the file mira.yaml at the place named. Until then Mira does not answer requests. As soon as the file can be read, Mira starts again by herself and this message disappears."},
		"model_file_problem":     {"Mira cannot move her AI model into mira.yaml", "{text}\n\nMira keeps working with the AI model as before, but it cannot be changed on Mira's page yet. Make the file mira.yaml writable, then restart Mira. The message disappears once the model is in the file."},
		"picture_problem":        {"Mira cannot draw pictures", "{text}\n\nSet up an AI integration in Home Assistant that can generate images, then choose it under Settings → System → AI → Image generation tasks. The problem disappears here once Mira has drawn a picture."},
		"routines_problem":       {"Too little history for routines", "{text}\n\nMira notices routines from Home Assistant's history. After you raise the setting, Home Assistant needs three weeks to collect that much history; the problem then disappears by itself."},
		"mira_problem":           {"Mira reports a problem: {name}", "{text}\n\nMira's log may say more."},
		"urgent_call_no_contact": {"Mira cannot phone {name} for urgent messages", "For an urgent message Mira phones {name}, but there is no contact named “{name}” in the FRITZ!Box's phone book.\n\nAdd a contact with that name there. The message disappears here once Mira finds it."},
		"urgent_call_several":    {"Mira cannot phone {name} for urgent messages", "For an urgent message Mira phones {name}, but several contacts in the FRITZ!Box's phone book fit: {names}.\n\nName them so that only one fits. The message disappears here once Mira finds exactly one."},
		"urgent_call_no_number":  {"Mira cannot phone {name} for urgent messages", "For an urgent message Mira phones {name}, but the contact “{contact}” in the FRITZ!Box's phone book has no number that can be called.\n\nAdd a phone number to the contact. The message disappears here once Mira finds it."},
		"urgent_call_problem":    {"Mira cannot phone {name} for urgent messages", "{text}"},
	},
}

// repairKey is the repair a problem is shown as, as the integration picks
// it: by its source, an urgent call by its case when its words are there,
// any other source as mira_problem.
func repairKey(p Problem) string {
	if p.Source == "urgent_call" {
		if words, ok := urgentWords[p.Kind]; ok {
			for _, w := range words {
				if p.Args[w] == "" {
					return "urgent_call_problem"
				}
			}
			return "urgent_call_" + p.Kind
		}
		return "urgent_call_problem"
	}
	if k, ok := repairKeys[p.Source]; ok {
		return k
	}
	return "mira_problem"
}

// Whole gives a problem its repair's title and description in l
// (docs/spec/i18n.md, decision 14); Text stays the problem alone.
func (p Problem) Whole(l i18n.Lang) Problem {
	r := i18n.Pick(repairs, l)[repairKey(p)]
	pairs := []string{"{name}", p.Name, "{text}", strings.TrimSpace(p.Text)}
	for k, v := range p.Args {
		pairs = append(pairs, "{"+k+"}", v)
	}
	fill := strings.NewReplacer(pairs...)
	p.Title, p.Description = fill.Replace(r.title), strings.TrimSpace(fill.Replace(r.description))
	return p
}
