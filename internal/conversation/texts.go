package conversation

import (
	"context"

	"github.com/miraassist/mira-app/internal/i18n"
)

// texts are what the engine itself writes: into layer 7, back to the model,
// or to the user when the model fails. What the engine only reads
// (follow-up questions, stopwords) knows both languages at once, since the
// user may speak either.
type texts struct {
	voiceInArea string // %[1]s = area name
	voiceNoArea string
	telegram    string
	background  string
	// notFinished answers a turn the model did not finish: its tool rounds
	// were used up, or it answered nothing.
	notFinished string
	// presumed comes before a fact that is one of Mira's presumptions
	// (docs/spec/getting-to-know.md, decision 19).
	presumed string
	// alreadySaid follows the result of a tool whose round's text was
	// spoken already, so the model does not say it again.
	alreadySaid string
	// streamBroken ends a voice answer whose model failed after part of
	// it was said.
	streamBroken    string
	errorPrefix     string
	unknownTool     string // %s = tool name
	invalidJSONArgs string
	delegated       string
	// agentLater is the result of an agent called as a tool when it takes
	// longer than the conversation waits.
	agentLater   string
	waitingForHA string
	// structureUnreadable ends a turn when Home Assistant's devices and
	// areas could not be read since the start (docs/spec/context.md, 1.3).
	structureUnreadable string
	// noHousePrompt answers a turn without Home Assistant's prompt.
	noHousePrompt string
	// noDeviceLines answers a turn whose asking device's lines or tools
	// cannot be had; no repair is raised for it (docs/spec/context.md, 1.1,
	// decision 5).
	noDeviceLines string
	// keyRefused and unreachable end a turn whose model failed for its key
	// or its address; problemKey and problemUnreachable are the problem's
	// text with the server's answer (docs/spec/models.md, When a model fails).
	keyRefused, unreachable        string
	problemKey, problemUnreachable string
	// unreadable and problemUnreadable: an answer Mira cannot read
	// (docs/spec/models.md, decision 15).
	unreadable, problemUnreadable string
	// signIn ends a turn whose model's subscription is not signed in or
	// whose sign-in expired (docs/spec/subscription-sign-in.md); its problem
	// is the status's own, not a turn's.
	signIn string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		voiceInArea:         "Kanal: Sprache, Satellit im Bereich %[1]s. Ohne Raumangabe ist der Bereich %[1]s gemeint.",
		voiceNoArea:         "Kanal: Sprache. Der Raum des Satelliten ist unbekannt; bei Raumbezug nachfragen.",
		telegram:            "Kanal: Telegram, Nutzer ist evtl. nicht zu Hause. Bei Raumbezug nachfragen.",
		background:          "Kanal: Hintergrundjob, kein Mensch im Gespräch.",
		notFinished:         "Ich bin damit nicht ganz fertig geworden.",
		presumed:            "(Vermutung) ",
		alreadySaid:         "\n\n(Schon gesprochen: „%s“. Wiederhole das nicht; sag nur, was danach noch fehlt, oder nichts.)",
		streamBroken:        "Da ist etwas schiefgegangen.",
		errorPrefix:         "Fehler: ",
		unknownTool:         "Das Werkzeug %s gibt es nicht.",
		invalidJSONArgs:     "Die Argumente sind kein gültiges JSON.",
		delegated:           "Abgegebene Aufgabe: Mira hat dir diese Aufgabe gegeben und gibt deine Antwort an den Nutzer weiter. Antworte vollständig und sachlich; du darfst nachschlagen, aber nichts verändern.",
		agentLater:          "Ergebnis: braucht länger, läuft im Hintergrund weiter. Das Ergebnis kommt als Nachricht, sobald es da ist.",
		waitingForHA:        "Ich warte noch auf die Verbindung mit Home Assistant und weiß deshalb noch nicht, was ich sehen und schalten darf. Bitte versuch es gleich noch einmal.",
		structureUnreadable: "Ich kann gerade nicht lesen, welche Geräte und Räume es in Home Assistant gibt, deshalb kann ich nichts tun. In Miras Protokoll steht, woran es liegt.",
		noHousePrompt:       "Mir fehlt gerade die Beschreibung des Hauses von Home Assistant, deshalb kann ich gerade nichts tun. Unter Reparaturen in Home Assistant steht, woran es liegt.",
		noDeviceLines:       "Mir fehlt gerade, was Home Assistant über dieses Gerät sagt, deshalb kann ich gerade nichts tun. Versuch es gleich noch einmal.",
		keyRefused:          "Mein KI-Modell lehnt meinen Schlüssel ab. Das muss auf meiner Seite unter Modelle behoben werden.",
		unreachable:         "Ich erreiche mein KI-Modell gerade nicht.",
		signIn:              "Mein KI-Modell braucht eine neue Anmeldung mit dem Abo. Das geht auf meiner Seite unter Modelle.",
		problemKey:          "Der Server lehnt den Schlüssel ab (%s).",
		problemUnreachable:  "Der Server antwortet nicht: %s",
		unreadable:          "Mein KI-Modell antwortet in einer Form, die ich nicht lesen kann. In Home Assistant unter Reparaturen steht mehr.",
		problemUnreadable:   "Die Antwort des Servers lässt sich nicht lesen: %s",
	},
	i18n.EN: {
		voiceInArea:         "Channel: voice, satellite in area %[1]s. Without a room given, area %[1]s is meant.",
		voiceNoArea:         "Channel: voice. The satellite's room is unknown; ask when a room matters.",
		telegram:            "Channel: Telegram, the user may not be at home. Ask when a room matters.",
		background:          "Channel: background job, no person in the conversation.",
		notFinished:         "I did not quite finish that.",
		presumed:            "(presumption) ",
		alreadySaid:         "\n\n(Already said: \"%s\". Do not repeat it; say only what is still missing, or nothing.)",
		streamBroken:        "Something went wrong.",
		errorPrefix:         "Error: ",
		unknownTool:         "There is no tool %s.",
		invalidJSONArgs:     "The arguments are not valid JSON.",
		delegated:           "Delegated task: Mira gave you this task and passes your answer on to the user. Answer completely and factually; you may look things up but must not change anything.",
		agentLater:          "Result: takes longer, goes on in the background. The result comes as a message as soon as it is there.",
		waitingForHA:        "I am still waiting for the connection to Home Assistant, so I do not know yet what I may see and switch. Please try again in a moment.",
		structureUnreadable: "I can't read which devices and rooms Home Assistant has right now, so I can't do anything. Mira's log says why.",
		noHousePrompt:       "I don't have Home Assistant's description of the house right now, so I can't do anything. Repairs in Home Assistant say why.",
		noDeviceLines:       "I don't have what Home Assistant says about this device right now, so I can't do anything. Please try again in a moment.",
		keyRefused:          "My AI model refuses my key. It has to be fixed on my page under Models.",
		unreachable:         "I can't reach my AI model right now.",
		signIn:              "My AI model needs a new sign-in with the subscription. That is done on my page under Models.",
		problemKey:          "The server refuses the key (%s).",
		problemUnreachable:  "The server does not answer: %s",
		unreadable:          "My AI model answers in a form I cannot read. Repairs in Home Assistant say more.",
		problemUnreadable:   "The server's answer cannot be read: %s",
	},
	i18n.IT: {
		voiceInArea:         "Canale: voce, satellite nell'area %[1]s. Se non viene indicata una stanza, si intende l'area %[1]s.",
		voiceNoArea:         "Canale: voce. La stanza del satellite è sconosciuta; chiedi quando conta la stanza.",
		telegram:            "Canale: Telegram, l'utente potrebbe non essere a casa. Chiedi quando conta la stanza.",
		background:          "Canale: incarico in background, nessuna persona nella conversazione.",
		notFinished:         "Non sono riuscita a finire del tutto.",
		presumed:            "(supposizione) ",
		alreadySaid:         "\n\n(Già detto: \"%s\". Non ripeterlo; di' solo ciò che manca ancora, oppure niente.)",
		streamBroken:        "Qualcosa è andato storto.",
		errorPrefix:         "Errore: ",
		unknownTool:         "Lo strumento %s non esiste.",
		invalidJSONArgs:     "Gli argomenti non sono JSON valido.",
		delegated:           "Compito delegato: Mira ti ha dato questo compito e passa la tua risposta all'utente. Rispondi in modo completo e oggettivo; puoi consultare informazioni ma non devi cambiare nulla.",
		agentLater:          "Risultato: richiede più tempo, continua in background. Il risultato arriva come messaggio non appena è pronto.",
		waitingForHA:        "Sto ancora aspettando la connessione con Home Assistant, quindi non so ancora cosa posso vedere e comandare. Riprova tra un momento.",
		structureUnreadable: "Al momento non riesco a leggere quali dispositivi e stanze ci sono in Home Assistant, quindi non posso fare nulla. Il registro di Mira dice perché.",
		noHousePrompt:       "Al momento mi manca la descrizione della casa da Home Assistant, quindi non posso fare nulla. In Home Assistant, sotto Riparazioni, trovi il motivo.",
		noDeviceLines:       "Al momento mi manca ciò che Home Assistant dice di questo dispositivo, quindi non posso fare nulla. Riprova tra un momento.",
		keyRefused:          "Il mio modello di IA rifiuta la mia chiave. Va sistemato nella mia pagina, sotto Modelli.",
		unreachable:         "Al momento non riesco a raggiungere il mio modello di IA.",
		signIn:              "Il mio modello di IA ha bisogno di un nuovo accesso con l'abbonamento. Si fa nella mia pagina, sotto Modelli.",
		problemKey:          "Il server rifiuta la chiave (%s).",
		problemUnreachable:  "Il server non risponde: %s",
		unreadable:          "Il mio modello di IA risponde in una forma che non riesco a leggere. In Home Assistant, sotto Riparazioni, trovi di più.",
		problemUnreadable:   "La risposta del server non si può leggere: %s",
	},
}

func (e *Engine) texts(ctx context.Context) texts { return i18n.Pick(catalog, e.lang(ctx)) }

// lang is the language of what is being said now: the turn's, carried in
// ctx, otherwise the one last spoken (docs/spec/language.md).
func (e *Engine) lang(ctx context.Context) i18n.Lang {
	if l, ok := i18n.FromContext(ctx); ok {
		return l
	}
	if e.languages != nil {
		return e.languages.Last(ctx)
	}
	return i18n.Default
}
