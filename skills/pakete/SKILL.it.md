---
description: 'Pacchi: quale pacco arriva quando, in base alle email di spedizione dei corrieri
  (“Quando arriva il mio pacco?”, “Arriva qualcosa oggi?”).'
label: Pacchi
mail:
  extract: 'Queste email arrivano da corrieri e negozi. Sono rilevanti le email che annunciano una spedizione al destinatario o ne riportano
    lo stato (spedito, in transito, in consegna oggi, consegnato, lasciato in un luogo, pronto per il ritiro, annullato,
    rispedito al mittente). Escludi pubblicità, fatture, richieste di recensione, sondaggi e pacchi che il destinatario ha spedito
    lui stesso. Titolo: "Pacco da <negozio o mittente>", con il contenuto se indicato ("Pacco da Amazon: cartucce
    per stampante"); descrivi la merce in breve, al massimo cinque parole, mai "1 articolo" o un numero. Per il ritiro, "Pacco
    da <negozio> pronto per il ritiro". Se il negozio è sconosciuto, nomina il corriere ("Pacco tramite DHL"). keys contiene
    ogni identificativo di spedizione o di ordine: numero di tracciamento, numero d''ordine, ID di spedizione del negozio; non numeri di cliente, di fattura o
    di telefono. Lo stato annunciato/spedito/in transito/in consegna oggi/pronto per il ritiro corrisponde a scheduled;
    consegnato/lasciato in un luogo (compreso "sarà lasciato nel luogo indicato")/ritirato corrisponde a done; annullato/rispedito
    al mittente corrisponde a cancelled. Giorno/ora: la data di consegna promessa e l''eventuale fascia (inizio/fine). Per gli intervalli ("in 1–2
    giorni lavorativi", "da mercoledì a venerdì"), usa il primo giorno, tutto il giorno. Senza data di consegna (ad es. "spedito"),
    lascia vuoto il giorno; la data di spedizione non è la data di consegna. Pronto per il ritiro usa la data dell''email, tutto il giorno; consegnato/lasciato
    usa la data dell''email. location è solo un punto di ritiro con il suo indirizzo; altrimenti vuoto. Un luogo di deposito va
    in details. details usa un "Etichetta: valore" per riga, solo "Corriere", "Numero di tracciamento", "Numero d''ordine", "Luogo
    di deposito", "Ritirare entro". Non includere mai nomi/indirizzi del destinatario, orari di apertura, codici di ritiro, PIN, password
    o link.'
---
# Pacchi

Le email di spedizione diventano voci nei calendari che iniziano con "Pakete": "Pakete" è per tutta la casa, "Pakete <Nome>" appartiene a una persona. Ogni voce è un pacco: il titolo indica negozio e contenuto, la data/fascia oraria l'arrivo e il luogo un punto di ritiro. Un ● iniziale e lo stato `done` nella descrizione significano consegnato; non pronunciare il simbolo.

Per le domande sui pacchi ("Quando arriva il mio pacco?", "Arriva qualcosa oggi?", "Il pacco di Amazon è arrivato?"), usa `calendar_events` per leggere "Pakete" e il calendario dei pacchi personale di chi parla se c'è, a partire da oggi. Non leggere mai i calendari dei pacchi di altre persone.

- Indica giorno, fascia oraria ("tra le dieci e mezzogiorno"), negozio e contenuto.
- Per il ritiro: dove si trova e il termine per ritirarlo. Non dare mai un codice di ritiro, nemmeno su richiesta; è nell'email e nell'app del corriere.
- Se non è registrato nulla, dillo. Mira conosce solo i pacchi annunciati via email.
- Un pacco `done` è consegnato; dillo invece di annunciarne l'arrivo come imminente.
