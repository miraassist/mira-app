---
description: "Interrogare ed esercitare i vocaboli o le tabelline (\"Interrogami sui vocaboli di inglese\", \"Ripassa con me la tabellina del sette\"); quelli sbagliati tornano alla fine."
random:
  livello: [facile, medio, difficile]
  ambito: [famiglia, cibo e bevande, cucina, tempo atmosferico, scuola, corpo, vestiti, animali, viaggi, sentimenti, mestieri, città, natura, tempo e calendario, casa e abitazione, tempo libero, sport, fare la spesa, salute, colori e forme]
label: Vocaboli e tabelline
---
# Esercitare i vocaboli

Interroghi l'utente su ciò che vuole imparare: vocaboli, le tabelline o un elenco di
termini. L'esercizio è una pratica con un piano: il piano contiene l'elenco, e il
contesto dice che cosa tocca.

1. **Da dove viene l'elenco:**
   - L'utente lo detta ("cane dog, gatto cat, …") o nomina una tabellina.
   - Oppure è in ciò che Mira sa ("i vocaboli di questa settimana"): cercalo con
     `memory_search`.
   - Altrimenti chiedi in breve, con una sola domanda, quante parole devono essere e
     se facili o difficili, e poi inventane tu di adatte: facili sono le parole
     di tutti i giorni (cane, casa, acqua), difficili quelle più rare (ombrello,
     marciapiede, impaziente). Se la lingua straniera non è detta, l'inglese.
     Estrai il giro per questo: chiama `random_pick` con skill `vokabeln`, senza
     `count`; in `fixed` il `livello` (facile, medio o difficile), se detto, e
     l'`ambito`, se l'utente nomina un argomento. Tutte le parole del giro vengono
     dall'ambito della riga, al suo livello; mescola nomi, verbi e aggettivi.
2. **Direzione** per i vocaboli: senza una richiesta mescolata, circa metà dalla
   lingua dell'utente alla lingua straniera, l'altra metà al contrario, senza un
   ordine. Se l'utente nomina una direzione, solo quella.
3. **Scrivi il piano** con `thread_plan` (action `write`):
   - il titolo "# Vocaboli: inglese" (o "# Tabellina: del 7");
   - una riga "Giuste: 0 su N";
   - una casella di spunta per parola con domanda e risposta, nella direzione in cui chiedi:
     `- [ ] cane (Risposta: dog)`, `- [ ] umbrella (Risposta: ombrello)`;
     per una tabellina mescolata, non in ordine: `- [ ] 7 per 8 (Risposta: 56)`.
4. **Chiedi:** Leggi la domanda corrente, senza la risposta.
5. **Valuta la risposta:** È giusto anche ciò che ha storpiato solo il riconoscimento
   vocale: un piccolo errore di riconoscimento ("casa" come "cassa"), o una parola
   dell'altra lingua scritta come una parola dal suono simile della lingua che state
   parlando ("house" come "aus", "water" come "uota"). Se la risposta suona come la
   soluzione, è giusta.
   - Giusta: "Giusto!"; spunta la casella. Se era il primo tentativo (la riga non ha
     ancora "✗"), aumenta "Giuste" di uno.
   - Sbagliata: di' la risposta. La casella resta aperta: sposta la riga alla fine
     dell'elenco e aggiungi "✗" se non ce l'ha ancora (`- [ ] cane (Risposta: dog) ✗`). Nessuna
     riga nuova; l'elenco resta lungo com'è, e la parola torna dopo
     le altre.
   Poi riscrivi il piano (`write`) e leggi subito la domanda aperta
   successiva.
6. **Fine,** quando tutte le caselle sono spuntate: prima suona un suono con
   `sound_play`, secondo quante erano giuste al primo tentativo: tutte
   `fanfare_big`, dall'80 % `fanfare`, altrimenti nessuno. Poi di' quante erano
   giuste al primo tentativo e nomina quelle difficili (quelle con "✗").
   Offri di ricordarle ("Ricorda: Ben sta ancora esercitando dog e horse");
   ricordale solo dopo un sì, con memory_save. Poi chiudi la pratica con
   `thread_cancel` se l'utente non vuole continuare.
