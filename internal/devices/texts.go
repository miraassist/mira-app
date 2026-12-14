package devices

import "github.com/miraassist/mira-app/internal/i18n"

// coreTexts are the descriptions and results of device_assign and
// device_finish: facts for the model, which words them itself.
type coreTexts struct {
	assignDesc, finishDesc, argRoom, argName string
	noDevice, unknownRoom, assignFailed      string
	assigned, finishFailed, renameFailed     string
	finished                                 string
}

var coreCatalog = map[i18n.Lang]coreTexts{
	i18n.DE: {
		assignDesc:   "Setzt das neu eingebundene Gerät in einen Raum.",
		finishDesc:   "Schließt das Einbinden ab: gibt die Werte des Geräts für Sprache frei und benennt es um. Erst, wenn der Name feststeht.",
		argRoom:      "Der Raum, wie der Nutzer ihn nennt, z. B. Wohnzimmer.",
		argName:      "Der Name des Geräts, z. B. Temperatursensor Wohnzimmer.",
		noDevice:     "Ergebnis: nichts getan. Grund: Es ist noch kein neues Gerät da.",
		unknownRoom:  "Ergebnis: nichts getan. Grund: Einen Raum „%s“ gibt es nicht. Räume: %s. Frag nach.",
		assignFailed: "Ergebnis: nichts getan. Grund: Home Assistant hat abgelehnt: %s. Sag das dem Nutzer.",
		assigned:     "Ergebnis: Das Gerät ist jetzt im Raum %s; der Schritt Raum ist abgehakt. Schlag jetzt einen Namen vor (was es ist und der Raum) und frag, ob er passt.",
		finishFailed: "Ergebnis: nicht freigegeben, nicht umbenannt. Grund: Home Assistant hat abgelehnt: %s. Sag das dem Nutzer.",
		renameFailed: "Ergebnis: %d Werte für Sprache freigegeben, aber nicht umbenannt. Grund: %s. Der Raum bleibt. Sag das dem Nutzer.",
		finished:     "Ergebnis: fertig. Das Gerät heißt jetzt %s, ist im Raum %s, und %d Werte sind für Sprache freigegeben. Der Vorgang ist damit abgeschlossen und abgehakt: kein thread_plan mehr. Sag das kurz.",
	},
	i18n.EN: {
		assignDesc:   "Puts the newly added device into a room.",
		finishDesc:   "Finishes adding the device: exposes its values to voice and renames it. Only once the name is settled.",
		argRoom:      "The room as the user names it, e.g. Living Room.",
		argName:      "The device's name, e.g. Temperature sensor living room.",
		noDevice:     "Result: nothing done. Reason: no new device is there yet.",
		unknownRoom:  "Result: nothing done. Reason: there is no room \"%s\". Rooms: %s. Ask.",
		assignFailed: "Result: nothing done. Reason: Home Assistant refused: %s. Tell the user.",
		assigned:     "Result: the device is now in %s; the step Room is ticked. Now propose a name (what it is and the room) and ask whether it fits.",
		finishFailed: "Result: not exposed, not renamed. Reason: Home Assistant refused: %s. Tell the user.",
		renameFailed: "Result: %d values exposed to voice, but not renamed. Reason: %s. The room stays. Tell the user.",
		finished:     "Result: done. The device is now called %s, is in %s, and %d values are exposed to voice. The thread is finished and ticked: no thread_plan any more. Say so briefly.",
	},
	i18n.IT: {
		assignDesc:   "Mette il dispositivo appena aggiunto in una stanza.",
		finishDesc:   "Conclude l'aggiunta del dispositivo: rende i suoi valori disponibili alla voce e lo rinomina. Solo quando il nome è deciso.",
		argRoom:      "La stanza come la chiama l'utente, ad es. Soggiorno.",
		argName:      "Il nome del dispositivo, ad es. Sensore di temperatura soggiorno.",
		noDevice:     "Risultato: non è stato fatto nulla. Motivo: non c'è ancora nessun nuovo dispositivo.",
		unknownRoom:  "Risultato: non è stato fatto nulla. Motivo: non esiste una stanza \"%s\". Stanze: %s. Chiedi.",
		assignFailed: "Risultato: non è stato fatto nulla. Motivo: Home Assistant ha rifiutato: %s. Dillo all'utente.",
		assigned:     "Risultato: il dispositivo ora è in %s; il passo Stanza è spuntato. Ora proponi un nome (che cos'è e la stanza) e chiedi se va bene.",
		finishFailed: "Risultato: non reso disponibile, non rinominato. Motivo: Home Assistant ha rifiutato: %s. Dillo all'utente.",
		renameFailed: "Risultato: %d valori resi disponibili alla voce, ma non rinominato. Motivo: %s. La stanza resta. Dillo all'utente.",
		finished:     "Risultato: fatto. Il dispositivo ora si chiama %s, è in %s e %d valori sono disponibili alla voce. La pratica è conclusa e spuntata: niente più thread_plan. Dillo in breve.",
	},
}

// foundTexts are what the found devices say and their tools return.
type foundTexts struct {
	// An entry of the house's device message, one per device.
	entryLine, details string
	// The tools.
	argItem, foundDesc, adoptDesc, confirmDesc, ignoreDesc     string
	waitsForYes, noRoom, listFailed, nothingOpen, openList     string
	notOpen, plan, facts, askRoom, flowFacts, confirmFailed    string
	onlyInHA, stepNoFields, wifiMissing, stepWifi, stepError   string
	noFlow, setUpNoDevice, setUpSeveral, ignored, ignoreFailed string
}

var foundCatalog = map[i18n.Lang]foundTexts{
	i18n.DE: {
		entryLine: "Neues Gerät gefunden: %s",
		details:   "Skill geraet-einbinden. Gefunden (für device_adopt oder device_ignore):",

		argItem:     "Was gefunden wurde, wie es in der Nachricht oder in devices_found steht: flow:<id> oder device:<id>.",
		foundDesc:   "Listet die Geräte, die Home Assistant gefunden hat und die noch nicht eingebunden sind: entdeckte, die auf ein Ja warten, und neue ohne Raum. Für „Gibt's neue Geräte?“.",
		adoptDesc:   "Beginnt, ein gefundenes Gerät einzubinden, auf das Ja des Nutzers hin. Danach geht es mit dem Raum weiter, oder bei einem entdeckten Gerät erst mit dessen Schritt in Home Assistant.",
		confirmDesc: "Bestätigt den Schritt eines entdeckten Geräts in Home Assistant, nachdem der Nutzer Ja gesagt oder getan hat, was der Schritt verlangt.",
		ignoreDesc:  "Ignoriert ein gefundenes Gerät auf Wunsch des Nutzers („nein“, „ignorieren“, „das ist vom Nachbarn“); Mira nennt es dann nie wieder.",
		waitsForYes: "entdeckt, wartet auf ein Ja",
		noRoom:      "ohne Raum",
		listFailed:  "Ergebnis: nichts gelesen. Grund: Home Assistant hat abgelehnt: %s. Sag das dem Nutzer.",
		nothingOpen: "Ergebnis: Es gibt keine neuen Geräte, die auf das Einbinden warten.",
		openList:    "Ergebnis: Diese Geräte warten aufs Einbinden. Nenn sie mit Namen und frag, welches; die Kennung nicht vorlesen.",
		notOpen:     "Ergebnis: nichts getan. Grund: Das Gerät wartet nicht mehr, es wurde inzwischen in Home Assistant eingerichtet oder ignoriert. Sag das kurz.",
		plan:        "# Neues Gerät\n- [ ] Einbinden\n- [ ] Raum\n- [ ] Name",
		facts:       "Neues Gerät: %s, Hersteller %s, Modell %s.",
		askRoom:     "Ergebnis: %s Frag jetzt, in welchen Raum es kommt.",
		flowFacts:   "Gefunden: %s (Home Assistant, Integration %s).",

		confirmFailed: "Ergebnis: nicht eingerichtet. Grund: Home Assistant hat abgelehnt: %s. Das Gerät wartet weiter in Home Assistant unter Einstellungen → Geräte & Dienste → Entdeckt. Sag das dem Nutzer.",
		onlyInHA:      "Ergebnis: Dieses Gerät braucht Angaben, die nur in Home Assistant eingetragen werden können: Einstellungen → Geräte & Dienste → Entdeckt. Sag das dem Nutzer.",
		stepNoFields:  "Ergebnis: Home Assistant fragt: „%s“. Ist es nur eine Bestätigung, ruf device_confirm gleich auf. Verlangt es, dass der Nutzer etwas tut (einen Knopf drücken), sag ihm das kurz und ruf device_confirm nach seinem „erledigt“ auf.",
		wifiMissing:   "Ergebnis: nicht eingerichtet. Grund: Das Gerät braucht das WLAN, und Mira kennt es noch nicht. Es wird auf Miras Seite beim Skill geraet-einbinden eingetragen. Sag das dem Nutzer.",
		stepWifi:      "Ergebnis: Das Gerät braucht das WLAN; Mira trägt „%s“ ein. Ruf device_confirm auf.",
		stepError:     "Fehler: ",
		noFlow:        "Ergebnis: nichts getan. Grund: In diesem Vorgang wartet kein entdecktes Gerät auf eine Bestätigung.",
		setUpNoDevice: "Ergebnis: in Home Assistant eingerichtet; ein Gerät dazu ist noch nicht da. Kommt es später, meldet sich Mira. Sag das kurz.",
		setUpSeveral:  "Ergebnis: in Home Assistant eingerichtet, mit %d Geräten. Sie stehen in der Liste der neuen Geräte und werden einzeln eingebunden; frag, ob der Nutzer sie jetzt durchgehen will (devices_found).",
		ignored:       "Ergebnis: %s wird ignoriert; Mira nennt es nicht wieder. In Home Assistant lässt sich das rückgängig machen. Sag das kurz.",
		ignoreFailed:  "Ergebnis: nicht ignoriert. Grund: Home Assistant hat abgelehnt: %s. Sag das dem Nutzer.",
	},
	i18n.EN: {
		entryLine: "New device found: %s",
		details:   "Skill geraet-einbinden. Found (for device_adopt or device_ignore):",

		argItem:     "What was found, as the message or devices_found names it: flow:<id> or device:<id>.",
		foundDesc:   "Lists the devices Home Assistant found that are not added yet: discovered ones waiting for a yes, and new ones without a room. For \"Any new devices?\".",
		adoptDesc:   "Starts adding a found device, on the user's yes. Then the room is next, or for a discovered device first its step in Home Assistant.",
		confirmDesc: "Confirms a discovered device's step in Home Assistant, after the user said yes or did what the step asks.",
		ignoreDesc:  "Ignores a found device at the user's wish (\"no\", \"ignore it\", \"that's the neighbour's\"); Mira never names it again.",
		waitsForYes: "discovered, waits for a yes",
		noRoom:      "without a room",
		listFailed:  "Result: nothing read. Reason: Home Assistant refused: %s. Tell the user.",
		nothingOpen: "Result: no new devices are waiting to be added.",
		openList:    "Result: these devices wait to be added. Name them and ask which; do not read out the ids.",
		notOpen:     "Result: nothing done. Reason: the device is no longer waiting; it was set up or ignored in Home Assistant meanwhile. Say so briefly.",
		plan:        "# New device\n- [ ] Add\n- [ ] Room\n- [ ] Name",
		facts:       "New device: %s, maker %s, model %s.",
		askRoom:     "Result: %s Now ask which room it goes in.",
		flowFacts:   "Found: %s (Home Assistant, integration %s).",

		confirmFailed: "Result: not set up. Reason: Home Assistant refused: %s. The device still waits in Home Assistant under Settings → Devices & services → Discovered. Tell the user.",
		onlyInHA:      "Result: this device needs details that can only be entered in Home Assistant: Settings → Devices & services → Discovered. Tell the user.",
		stepNoFields:  "Result: Home Assistant asks: \"%s\". If it is only a confirmation, call device_confirm right away. If it asks the user to do something (press a button), tell them briefly and call device_confirm after their \"done\".",
		wifiMissing:   "Result: not set up. Reason: the device needs the Wi-Fi, and Mira does not know it yet. It is set on Mira's page with the skill geraet-einbinden. Tell the user.",
		stepWifi:      "Result: the device needs the Wi-Fi; Mira fills in \"%s\". Call device_confirm.",
		stepError:     "Error: ",
		noFlow:        "Result: nothing done. Reason: no discovered device waits for a confirmation in this thread.",
		setUpNoDevice: "Result: set up in Home Assistant; no device of it is there yet. When one comes, Mira speaks up. Say so briefly.",
		setUpSeveral:  "Result: set up in Home Assistant, with %d devices. They are in the list of new devices and are added one by one; ask whether the user wants to go through them now (devices_found).",
		ignored:       "Result: %s is ignored; Mira does not name it again. It can be undone in Home Assistant. Say so briefly.",
		ignoreFailed:  "Result: not ignored. Reason: Home Assistant refused: %s. Tell the user.",
	},
	i18n.IT: {
		entryLine: "Nuovo dispositivo trovato: %s",
		details:   "Skill geraet-einbinden. Trovati (per device_adopt o device_ignore):",

		argItem:     "Ciò che è stato trovato, come lo nomina il messaggio o devices_found: flow:<id> o device:<id>.",
		foundDesc:   "Elenca i dispositivi trovati da Home Assistant che non sono ancora stati aggiunti: quelli rilevati che aspettano un sì e quelli nuovi senza stanza. Per \"Ci sono nuovi dispositivi?\".",
		adoptDesc:   "Inizia ad aggiungere un dispositivo trovato, dopo il sì dell'utente. Poi si passa alla stanza, oppure, per un dispositivo rilevato, prima al suo passo in Home Assistant.",
		confirmDesc: "Conferma il passo di un dispositivo rilevato in Home Assistant, dopo che l'utente ha detto sì o ha fatto ciò che il passo chiede.",
		ignoreDesc:  "Ignora un dispositivo trovato su richiesta dell'utente (\"no\", \"ignoralo\", \"è del vicino\"); Mira non lo nomina mai più.",
		waitsForYes: "rilevato, aspetta un sì",
		noRoom:      "senza stanza",
		listFailed:  "Risultato: non è stato letto nulla. Motivo: Home Assistant ha rifiutato: %s. Dillo all'utente.",
		nothingOpen: "Risultato: nessun nuovo dispositivo aspetta di essere aggiunto.",
		openList:    "Risultato: questi dispositivi aspettano di essere aggiunti. Nominali e chiedi quale; non leggere gli id.",
		notOpen:     "Risultato: non è stato fatto nulla. Motivo: il dispositivo non aspetta più; nel frattempo è stato configurato o ignorato in Home Assistant. Dillo in breve.",
		plan:        "# Nuovo dispositivo\n- [ ] Aggiungi\n- [ ] Stanza\n- [ ] Nome",
		facts:       "Nuovo dispositivo: %s, produttore %s, modello %s.",
		askRoom:     "Risultato: %s Ora chiedi in quale stanza va.",
		flowFacts:   "Trovato: %s (Home Assistant, integrazione %s).",

		confirmFailed: "Risultato: non configurato. Motivo: Home Assistant ha rifiutato: %s. Il dispositivo aspetta ancora in Home Assistant in Impostazioni → Dispositivi e servizi → Rilevati. Dillo all'utente.",
		onlyInHA:      "Risultato: questo dispositivo ha bisogno di dati che si possono inserire solo in Home Assistant: Impostazioni → Dispositivi e servizi → Rilevati. Dillo all'utente.",
		stepNoFields:  "Risultato: Home Assistant chiede: \"%s\". Se è solo una conferma, chiama subito device_confirm. Se chiede all'utente di fare qualcosa (premere un pulsante), diglielo in breve e chiama device_confirm dopo il suo \"fatto\".",
		wifiMissing:   "Risultato: non configurato. Motivo: il dispositivo ha bisogno del Wi-Fi e Mira non lo conosce ancora. Si imposta nella pagina di Mira, presso la skill geraet-einbinden. Dillo all'utente.",
		stepWifi:      "Risultato: il dispositivo ha bisogno del Wi-Fi; Mira inserisce \"%s\". Chiama device_confirm.",
		stepError:     "Errore: ",
		noFlow:        "Risultato: non è stato fatto nulla. Motivo: in questa pratica nessun dispositivo rilevato aspetta una conferma.",
		setUpNoDevice: "Risultato: configurato in Home Assistant; nessun suo dispositivo c'è ancora. Quando ne arriva uno, Mira si fa sentire. Dillo in breve.",
		setUpSeveral:  "Risultato: configurato in Home Assistant, con %d dispositivi. Sono nell'elenco dei nuovi dispositivi e vengono aggiunti uno alla volta; chiedi se l'utente vuole esaminarli ora (devices_found).",
		ignored:       "Risultato: %s viene ignorato; Mira non lo nomina più. In Home Assistant si può annullare. Dillo in breve.",
		ignoreFailed:  "Risultato: non ignorato. Motivo: Home Assistant ha rifiutato: %s. Dillo all'utente.",
	},
}
