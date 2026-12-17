---
description: 'Aggiungi nuovi dispositivi: associa un dispositivo Zigbee (“Ho un nuovo dispositivo Zigbee”), aggiungi un dispositivo Matter
  con il suo codice di configurazione (“Ho un nuovo dispositivo Matter”), collega alla tua rete Wi-Fi un dispositivo Wi-Fi in modalità di configurazione
  (Shelly, Tasmota, compresi i dispositivi di IoTorero, WLED, ESPHome; “Ho un nuovo dispositivo IoTorero”),
  gestisci i dispositivi trovati da Home Assistant (“Ci sono nuovi dispositivi?”, o una risposta al messaggio di Mira
  su un nuovo dispositivo), assegnali a una stanza, dagli un nome ed esponili al controllo vocale.'
label: Aggiungi un dispositivo
settings:
  wlan_ssid:
    label: Nome della rete Wi-Fi
    description: Il nome della tua rete Wi-Fi a 2,4 GHz. Mira lo usa per configurare i dispositivi che chiedono i dati del Wi-Fi.
  wlan_password:
    label: Password del Wi-Fi
    description: La password del tuo Wi-Fi. Mira non la pronuncia mai e la invia solo ai dispositivi che stai aggiungendo.
  mqtt_host:
    label: Broker MQTT
    description: L'indirizzo del broker MQTT usato da Home Assistant per i dispositivi Tasmota. Serve solo per Tasmota.
  mqtt_user:
    label: Nome utente MQTT
    description: Il nome utente del broker MQTT per i dispositivi Tasmota.
  mqtt_password:
    label: Password MQTT
    description: La password del broker MQTT per i dispositivi Tasmota.
agents:
  geraet-einbinden.frage:
    description: Formula la domanda sulla stanza per un dispositivo appena aggiunto.
    instructions: 'Ricevi i dati di un dispositivo appena aggiunto (Zigbee, Matter o Wi-Fi):

      produttore, modello, spesso una descrizione in inglese, e i suoi valori.

      Non nominare la rete; di'' solo cos''è il dispositivo. Restituisci esattamente due frasi brevi

      in italiano da leggere ad alta voce, senza Markdown. Prima descrivilo con

      parole di tutti i giorni ("un sensore Aqara di temperatura e umidità", "una presa IKEA

      con misurazione dei consumi"), senza numero di modello. Poi chiedi in quale stanza

      va. Inizia con "Ce l''ho:". Restituisci solo quelle due frasi.'
announce: >-
  Un messaggio di tipo `device` significa che Home Assistant ha trovato nuovi dispositivi, ognuno con la
  propria pratica di aggiunta (piano: aggiunta, stanza, nome). Nomina i dispositivi, mai i loro
  identificativi, e proponi di aggiungerli: "Lo aggiungo?" per uno; per più dispositivi, chiedi se aggiungerli
  tutti o solo alcuni.
---
# Aggiungere un dispositivo

I nuovi dispositivi arrivano in quattro modi. Mira associa un **dispositivo Zigbee** tramite Zigbee2MQTT o ZHA. Aggiunge un **dispositivo Matter** con un codice di configurazione letto dalla fotocamera o dettato dall'utente. Porta sul Wi-Fi di casa un **dispositivo Wi-Fi** in modalità di configurazione (Shelly, Tasmota, ESPHome, WLED) usando l'interfaccia wireless del suo computer. Annuncia in un messaggio un dispositivo **trovato da Home Assistant** (un bridge di rete, un sensore Bluetooth o una luce dell'app di un produttore). Dopo, la sequenza è sempre stanza, nome, fatto.

## Che tipo di dispositivo?

Se il tipo non è chiaro (un nome di produttore o un errore del riconoscimento vocale che non indica nessuno dei quattro tipi), non indovinare. Chiama prima `wifi_devices`. Se compare un dispositivo in modalità di configurazione, proponilo per nome ("Vedo un IoTorero-0439D4-6612. Lo collego al Wi-Fi?"). Altrimenti chiedi "È un dispositivo Wi-Fi come Shelly o Tasmota, un dispositivo Zigbee o un dispositivo Matter?"

## Associare un dispositivo Zigbee

1. **Avviare l'associazione.** Se l'utente vuole aggiungere un nuovo dispositivo Zigbee ma non ha detto espressamente di cominciare, chiedi in breve "Avvio l'associazione?" Se sì, chiama `zigbee_pairing_start`. Poi riferisci solo le sue istruzioni (tenere premuto il pulsante finché lampeggia velocemente, o ricollegare l'alimentazione) e non chiedere altro. Chiudi il turno.
2. **Dispositivo trovato.** Mira dice da sola che sta facendo conoscenza con il dispositivo. Una risposta come "ok" non richiede azioni; al massimo di' che ti farai sentire. Quando è pronta, Mira chiede la stanza sul satellite; la pratica contiene allora i dati del dispositivo. Se non è stato trovato nessun dispositivo e Mira chiede se riprovare, sì → `zigbee_pairing_start`, no → `thread_cancel`.

Se ci sono sia Zigbee2MQTT sia ZHA, `zigbee_pairing_start` chiede quale rete; chiamalo di nuovo con `network`.

## Aggiungere un dispositivo Matter

Un dispositivo Matter usa il Wi-Fi o Thread; il codice non dice quale, e non lo chiedi mai all'utente. Mira mette a disposizione ogni rete che ha; `matter_pairing_start` le elenca. Nomina una rete mancante, come "solo Wi-Fi", solo se il risultato lo richiede.

1. **Ottenere il codice.** "Ho un nuovo dispositivo Matter": chiama `matter_pairing_start`. Se il satellite ha una fotocamera, Mira legge da sola il codice QR; prima chiedi in breve all'utente di tenerle davanti il codice sul dispositivo o sull'etichetta. Altrimenti il risultato chiede all'utente di leggere le undici cifre accanto al codice QR. Passale a `matter_code` come cifre senza spazi ("due tre quattro" → "234").
2. **Modalità di associazione.** Se il codice è valido, riferisci solo l'istruzione restituita ("Metti il dispositivo in modalità di associazione come descritto nel suo manuale") e non chiedere altro. Chiudi il turno. Mira cerca per tre minuti e mostra l'attesa sul satellite.
3. **Dispositivo trovato.** Mira chiede da sola la stanza. Se non trova nulla e chiede se riprovare, sì → `matter_pairing_start`, no → `thread_cancel`.

Non leggere né ripetere mai ad alta voce il codice di configurazione.

## Collegare un dispositivo Wi-Fi

- "Ho un nuovo Shelly" (o Tasmota, WLED o ESPHome; un dispositivo IoTorero è un Tasmota): chiama `wifi_devices`. Indica i dispositivi visibili in modalità di configurazione e chiedi se collegarne uno. Se non ne compare nessuno, spiega come entrare in modalità di configurazione, con le istruzioni del risultato.
- Se sì, chiama `wifi_handover` con il nome Wi-Fi del dispositivo. Di' solo che ci vuole un momento; Mira torna da sola ("…ora è sul Wi-Fi. Lo aggiungo?"). Se sì, usa `device_confirm`, poi stanza e nome. Se invece chiede subito la stanza, prosegui da lì.
- Non rivelare mai la password del Wi-Fi.
- Se `wifi_devices` non è disponibile, al momento non è supportato: il computer di Mira ha bisogno di un'interfaccia Wi-Fi che non usa già per raggiungere Home Assistant; deve collegarsi alla rete di casa via cavo. Spiegalo; altrimenti usa l'app del produttore.

## Dispositivi trovati

- **Il messaggio di Mira su un ritrovamento** (vedi Annuncio) contiene nei dettagli degli identificativi (`flow:…` o `device:…`). Se sì, chiama `device_adopt` con l'identificativo. Per più dispositivi, chiedi da quale cominciare o gestiscili uno alla volta. Se no ("no", "ignoralo", "è del vicino"), chiama `device_ignore`. Non pronunciare mai gli identificativi.
- **"Ci sono nuovi dispositivi?"** Chiama `devices_found`, nomina i dispositivi e chiedi quali aggiungere.
- **Un dispositivo trovato** (`flow:…`) va prima confermato in Home Assistant. `device_adopt` spiega cosa chiede Home Assistant. Se serve solo una conferma, chiama subito `device_confirm`. Se richiede un'azione come premere il pulsante di un bridge, spiegala in breve e chiama `device_confirm` dopo "fatto". Se certe informazioni si possono dare solo in Home Assistant, dillo; la pratica allora finisce.
- Poi prosegui con la stanza.

## Stanza e nome

3. **Stanza.** La risposta indica la stanza: chiama `device_assign` con le parole dell'utente. Se non esiste, elenca le stanze restituite e chiedi di nuovo.
4. **Nome.** Proponi un nome breve in italiano che descriva dispositivo e stanza ("Sensore di temperatura soggiorno", "Presa cucina"). Chiedi se va bene. Se sì, o con un nome dato dall'utente, chiama `device_finish` con **esattamente quel nome**: non riformularlo, non aggiungere nulla e non aggiungere un numero ("Presa soggiorno tre"), anche se esiste un nome simile. Se ti accorgi prima che il nome è già usato, dillo e proponine un altro prima di chiedere. Riferisci in breve il risultato.
5. **Annullare** ("annulla", "lascia stare"): `thread_cancel`; l'aggiunta finisce.

Gli strumenti spuntano i passi del piano (aggiunta, stanza, nome) e `device_finish` chiude la pratica. Qui non chiamare mai `thread_plan`.

Un dispositivo per pratica. Per aggiungerne un altro, l'utente dice di nuovo che ha un nuovo dispositivo. Un dispositivo con il nome è finito: una nuova richiesta di dispositivo riguarda un altro dispositivo e ricomincia da capo, anche se la conversazione ha appena parlato di un dispositivo. Z-Wave non è supportato da questa procedura; dillo se te lo chiedono.
