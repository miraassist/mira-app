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
	i18n.IT: {
		"skill_problem":          {"La skill {name} non è in funzione", "Mira si è avviata senza di essa. {text}\n\nControlla le impostazioni della skill nella pagina di Mira (Capacità → Skill) o la sua voce sotto skills in mira.yaml. Il messaggio scompare da qui quando Mira è stata riavviata e la skill è in funzione."},
		"agent_problem":          {"L'agente {name} non è in funzione", "Mira si è avviata senza di esso. {text}\n\nModifica la sua descrizione sotto agents in mira.yaml o nella sua skill. Il messaggio scompare da qui quando Mira è stata riavviata e l'agente è in funzione."},
		"hook_problem":           {"La regola {name} non è attiva", "Mira si è avviata senza di essa. {text}\n\nModifica il file nella cartella hooks accanto a mira.yaml. Il messaggio scompare da qui non appena il file si carica."},
		"ha_problem":             {"Mira non riceve la descrizione della casa", "Fino ad allora Mira non risponde. {text}\n\nMira la riceve dall'integrazione Model Context Protocol di Home Assistant. Controlla in Impostazioni → Dispositivi e servizi che sia configurata e in funzione. Il messaggio scompare da qui non appena Mira riceve di nuovo la descrizione."},
		"model_problem":          {"Il modello di IA {name} di Mira ha un problema", "{text}\n\nControlla il modello nella pagina di Mira, sotto Modelli. Il messaggio scompare da qui non appena il modello risponde di nuovo."},
		"registry_problem":       {"Mira non riesce a leggere alcune voci di Home Assistant", "{text}\n\nUn'integrazione vi salva qualcosa che Mira non si aspetta. Con tutto il resto Mira continua a lavorare. Controlla in Impostazioni → Dispositivi e servizi a quale integrazione appartengono i dispositivi o le entità indicati, e aggiornala. Il messaggio scompare da qui non appena Mira riesce a leggerli."},
		"config_problem":         {"Mira non riesce a leggere le sue impostazioni", "{text}\n\nCorreggi il file mira.yaml nel punto indicato. Fino ad allora Mira non risponde alle richieste. Non appena il file si può leggere, Mira si riavvia da sola e il messaggio scompare."},
		"model_file_problem":     {"Mira non riesce a salvare il suo modello di IA in mira.yaml", "{text}\n\nMira continua a lavorare con il modello di IA come prima, ma non è ancora possibile cambiarlo nella pagina di Mira. Rendi scrivibile il file mira.yaml, poi riavvia Mira. Il messaggio scompare non appena il modello è nel file."},
		"picture_problem":        {"Mira non riesce a disegnare immagini", "{text}\n\nConfigura in Home Assistant un'integrazione di IA che sappia generare immagini, poi sceglila in Impostazioni → Sistema → IA → Attività di generazione di immagini. Il messaggio scompare da qui non appena Mira ha disegnato un'immagine."},
		"routines_problem":       {"Cronologia insufficiente per le routine", "{text}\n\nMira riconosce le routine dalla cronologia di Home Assistant. Dopo che hai aumentato l'impostazione, Home Assistant ha bisogno di tre settimane per raccogliere abbastanza cronologia; poi il messaggio scompare da solo."},
		"mira_problem":           {"Mira segnala un problema: {name}", "{text}\n\nIl registro di Mira potrebbe dire di più."},
		"urgent_call_no_contact": {"Mira non può chiamare {name} per i messaggi urgenti", "Per un messaggio urgente Mira chiama {name}, ma nella rubrica della FRITZ!Box non c'è nessun contatto «{name}».\n\nAggiungi lì un contatto con questo nome. Il messaggio scompare da qui non appena Mira lo trova."},
		"urgent_call_several":    {"Mira non può chiamare {name} per i messaggi urgenti", "Per un messaggio urgente Mira chiama {name}, ma nella rubrica della FRITZ!Box corrispondono più contatti: {names}.\n\nRinominali in modo che ne corrisponda uno solo. Il messaggio scompare da qui non appena Mira ne trova esattamente uno."},
		"urgent_call_no_number":  {"Mira non può chiamare {name} per i messaggi urgenti", "Per un messaggio urgente Mira chiama {name}, ma il contatto «{contact}» nella rubrica della FRITZ!Box non ha un numero che si possa chiamare.\n\nAggiungi un numero di telefono al contatto. Il messaggio scompare da qui non appena Mira lo trova."},
		"urgent_call_problem":    {"Mira non può chiamare {name} per i messaggi urgenti", "{text}"},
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
