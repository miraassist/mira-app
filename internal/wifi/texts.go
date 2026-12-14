package wifi

import "github.com/miraassist/mira-app/internal/i18n"

// texts are the tools' descriptions and results (facts for the model) and
// what Mira says herself at the thread's satellite. The home Wi-Fi's
// password is in none of them.
type texts struct {
	devicesDesc, handoverDesc, argDevice                   string
	noHome, noMQTT, scanFailed, noneFound, found           string
	homeNotSeen, home5GHz, unknownDevice, sameSubnet, busy string
	plan, facts, handingOver                               string
	joinFailed, handoverFailed, notDiscovered              string
	inWifiConfirm, inWifiRoom                              string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		devicesDesc:  "Sucht mit dem WLAN von Miras Rechner nach neuen WLAN-Geräten im Einrichtungsmodus (Shelly, Tasmota, ESPHome, WLED). Für „Ich hab einen neuen Shelly“ und ähnliche.",
		handoverDesc: "Holt ein WLAN-Gerät aus wifi_devices ins Heim-WLAN, auf das Ja des Nutzers. Mira meldet sich danach am Satelliten von selbst.",
		argDevice:    "Der WLAN-Name des Geräts, wie wifi_devices ihn nennt.",

		noHome:        "Ergebnis: nichts getan. Grund: Mira kennt das Heim-WLAN noch nicht. Es wird auf Miras Seite beim Skill geraet-einbinden eingetragen (WLAN-Name und Passwort). Sag das dem Nutzer.",
		noMQTT:        "Ergebnis: nichts getan. Grund: Ein Tasmota-Gerät braucht auch den MQTT-Broker, und den kennt Mira noch nicht. Er wird auf Miras Seite beim Skill geraet-einbinden eingetragen. Sag das dem Nutzer.",
		scanFailed:    "Ergebnis: nicht gesucht. Grund: %s. Sag das dem Nutzer.",
		noneFound:     "Ergebnis: Kein Gerät im Einrichtungsmodus zu sehen. Sag, wie man die üblichen hineinbringt: Ein neuer Shelly ist es schon, sonst den Knopf 10 Sekunden halten. Ein frisches Tasmota ist es 3 Minuten nach dem Einstecken, sonst den Knopf 6-mal drücken. ESPHome nach einer Minute ohne sein WLAN. WLED, wenn es neu ist oder sein WLAN nicht findet. Frag, ob du nochmal suchen sollst.",
		found:         "Ergebnis: Diese Geräte sind im Einrichtungsmodus zu sehen. Nenn sie kurz und frag, ob du das gewünschte ins WLAN holen sollst (wifi_handover).",
		homeNotSeen:   "Das Heim-WLAN „%s“ ist hier nicht zu sehen; ohne das geht die Übergabe nicht. Sag das dem Nutzer.",
		home5GHz:      "Das Heim-WLAN „%s“ ist hier nur mit 5 GHz zu sehen; solche Geräte können nur 2,4 GHz. Sag das dem Nutzer.",
		unknownDevice: "Ergebnis: nichts getan. Grund: „%s“ ist kein Gerät, das Mira ins WLAN holen kann. Ruf erst wifi_devices auf.",
		sameSubnet:    "Ergebnis: nichts getan. Grund: Das Gerät nutzt im Einrichtungsmodus die Adressen %s, und das Heimnetz nutzt dieselben. Es muss mit seiner App oder einem Handy eingerichtet werden. Sag das dem Nutzer.",
		busy:          "Ergebnis: nichts getan. Grund: Mira holt gerade schon ein Gerät ins WLAN. Sag, dass es gleich weitergeht.",

		plan:        "# Neues WLAN-Gerät\n- [ ] Ins WLAN\n- [ ] Einbinden\n- [ ] Raum\n- [ ] Name",
		facts:       "Neues WLAN-Gerät: %s, im Einrichtungsmodus mit dem WLAN „%s“.",
		handingOver: "Ergebnis: Mira holt das Gerät jetzt ins WLAN; das dauert ein bis zwei Minuten, sie meldet sich danach am Satelliten von selbst. Sag das kurz und frag nichts weiter.",

		joinFailed:     "Ich komme nicht an das Gerät heran. Leg es näher an meinen Rechner oder versuch es nochmal.",
		handoverFailed: "Das Gerät hat das WLAN nicht angenommen. Soll ich es nochmal versuchen?",
		notDiscovered:  "Das Gerät ist nicht in deinem WLAN aufgetaucht, meistens stimmt dann das Passwort nicht. Soll ich es nochmal versuchen?",
		inWifiConfirm:  "%s ist jetzt im WLAN. Soll ich es einbinden?",
		inWifiRoom:     "%s ist jetzt im WLAN. In welchen Raum kommt es?",
	},
	i18n.EN: {
		devicesDesc:  "Searches with the Wi-Fi of Mira's machine for new Wi-Fi devices in their setup mode (Shelly, Tasmota, ESPHome, WLED). For \"I have a new Shelly\" and the like.",
		handoverDesc: "Brings a Wi-Fi device from wifi_devices into the home Wi-Fi, on the user's yes. Mira speaks up at the satellite by herself afterwards.",
		argDevice:    "The device's Wi-Fi name, as wifi_devices names it.",

		noHome:        "Result: nothing done. Reason: Mira does not know the home Wi-Fi yet. It is set on Mira's page with the skill geraet-einbinden (Wi-Fi name and password). Tell the user.",
		noMQTT:        "Result: nothing done. Reason: a Tasmota device needs the MQTT broker too, and Mira does not know it yet. It is set on Mira's page with the skill geraet-einbinden. Tell the user.",
		scanFailed:    "Result: not searched. Reason: %s. Tell the user.",
		noneFound:     "Result: no device in setup mode is seen. Say how the common ones get there: a new Shelly is in it, else hold its button 10 seconds. A fresh Tasmota is for 3 minutes after plugging it in, else press its button 6 times. ESPHome after a minute without its Wi-Fi. WLED when it is new or does not find its Wi-Fi. Ask whether to search again.",
		found:         "Result: these devices are seen in setup mode. Name them briefly and ask whether to bring the wanted one into the Wi-Fi (wifi_handover).",
		homeNotSeen:   "The home Wi-Fi \"%s\" is not seen here; without it the hand-over does not work. Tell the user.",
		home5GHz:      "The home Wi-Fi \"%s\" is seen here only on 5 GHz; such devices only do 2.4 GHz. Tell the user.",
		unknownDevice: "Result: nothing done. Reason: \"%s\" is no device Mira can bring into the Wi-Fi. Call wifi_devices first.",
		sameSubnet:    "Result: nothing done. Reason: in setup mode the device uses the addresses %s, and the home network uses the same. It has to be set up with its app or a phone. Tell the user.",
		busy:          "Result: nothing done. Reason: Mira is bringing a device into the Wi-Fi already. Say it goes on in a moment.",

		plan:        "# New Wi-Fi device\n- [ ] Into the Wi-Fi\n- [ ] Add\n- [ ] Room\n- [ ] Name",
		facts:       "New Wi-Fi device: %s, in setup mode with the Wi-Fi \"%s\".",
		handingOver: "Result: Mira brings the device into the Wi-Fi now; it takes a minute or two, and she speaks up at the satellite by herself afterwards. Say so briefly and ask nothing else.",

		joinFailed:     "I can't reach the device. Put it closer to my machine or try again.",
		handoverFailed: "The device did not take the Wi-Fi. Shall I try again?",
		notDiscovered:  "The device did not turn up in your Wi-Fi; most often the password is wrong. Shall I try again?",
		inWifiConfirm:  "%s is in the Wi-Fi now. Shall I add it?",
		inWifiRoom:     "%s is in the Wi-Fi now. Which room does it go in?",
	},
	i18n.IT: {
		devicesDesc:  "Cerca con il Wi-Fi del computer di Mira nuovi dispositivi Wi-Fi in modalità di configurazione (Shelly, Tasmota, ESPHome, WLED). Per \"Ho un nuovo Shelly\" e simili.",
		handoverDesc: "Porta un dispositivo Wi-Fi di wifi_devices nel Wi-Fi di casa, dopo il sì dell'utente. Poi Mira si fa sentire da sola al satellite.",
		argDevice:    "Il nome Wi-Fi del dispositivo, come lo nomina wifi_devices.",

		noHome:        "Risultato: non è stato fatto nulla. Motivo: Mira non conosce ancora il Wi-Fi di casa. Si imposta nella pagina di Mira, presso la skill geraet-einbinden (nome del Wi-Fi e password). Dillo all'utente.",
		noMQTT:        "Risultato: non è stato fatto nulla. Motivo: un dispositivo Tasmota ha bisogno anche del broker MQTT, e Mira non lo conosce ancora. Si imposta nella pagina di Mira, presso la skill geraet-einbinden. Dillo all'utente.",
		scanFailed:    "Risultato: nessuna ricerca. Motivo: %s. Dillo all'utente.",
		noneFound:     "Risultato: non si vede nessun dispositivo in modalità di configurazione. Di' come ci si portano quelli più comuni: uno Shelly nuovo lo è già, altrimenti tieni premuto il pulsante per 10 secondi. Un Tasmota nuovo lo è per 3 minuti dopo averlo collegato alla corrente, altrimenti premi il pulsante 6 volte. ESPHome dopo un minuto senza il suo Wi-Fi. WLED quando è nuovo o non trova il suo Wi-Fi. Chiedi se devi cercare di nuovo.",
		found:         "Risultato: questi dispositivi si vedono in modalità di configurazione. Nominali in breve e chiedi se devi portare quello desiderato nel Wi-Fi (wifi_handover).",
		homeNotSeen:   "Il Wi-Fi di casa \"%s\" qui non si vede; senza di esso il passaggio non funziona. Dillo all'utente.",
		home5GHz:      "Il Wi-Fi di casa \"%s\" qui si vede solo a 5 GHz; questi dispositivi supportano solo 2,4 GHz. Dillo all'utente.",
		unknownDevice: "Risultato: non è stato fatto nulla. Motivo: \"%s\" non è un dispositivo che Mira può portare nel Wi-Fi. Chiama prima wifi_devices.",
		sameSubnet:    "Risultato: non è stato fatto nulla. Motivo: in modalità di configurazione il dispositivo usa gli indirizzi %s, e la rete di casa usa gli stessi. Va configurato con la sua app o con un telefono. Dillo all'utente.",
		busy:          "Risultato: non è stato fatto nulla. Motivo: Mira sta già portando un dispositivo nel Wi-Fi. Di' che si continua tra un attimo.",

		plan:        "# Nuovo dispositivo Wi-Fi\n- [ ] Nel Wi-Fi\n- [ ] Aggiungi\n- [ ] Stanza\n- [ ] Nome",
		facts:       "Nuovo dispositivo Wi-Fi: %s, in modalità di configurazione con il Wi-Fi \"%s\".",
		handingOver: "Risultato: Mira ora porta il dispositivo nel Wi-Fi; ci vogliono uno o due minuti, poi si fa sentire da sola al satellite. Dillo in breve e non chiedere altro.",

		joinFailed:     "Non riesco a raggiungere il dispositivo. Avvicinalo al mio computer o riprova.",
		handoverFailed: "Il dispositivo non ha accettato il Wi-Fi. Riprovo?",
		notDiscovered:  "Il dispositivo non è comparso nel tuo Wi-Fi; di solito vuol dire che la password è sbagliata. Riprovo?",
		inWifiConfirm:  "%s ora è nel Wi-Fi. Lo aggiungo?",
		inWifiRoom:     "%s ora è nel Wi-Fi. In quale stanza va?",
	},
}
