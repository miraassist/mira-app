---
description: 'Curiosità: un fatto sorprendente e vero una volta al giorno o su richiesta (“Dimmi una curiosità”,
  “Qual è la curiosità del giorno?”, “Un''altra!”). Dall''archivio “Schon gewusst?” (“Lo sapevi?”) di Wikipedia.
  Non per domande di conoscenza su un argomento preciso.'
label: Curiosità
jobs:
  taeglich:
    label: Curiosità del giorno
    description: La curiosità del giorno come messaggio a sé
    task: Prendi la curiosità del giorno con kurioses__fakt (nummer 1). Dilla in al massimo due frasi brevi, introdotte
      da "Lo sapevi?". importance 1; spoken contiene la curiosità; details contiene curiosità e fonte; expires_in_hours
      12. In caso di errore, importance 0 e spoken vuoto.
tools:
  fakt:
    description: 'Un fatto vero e sorprendente dall''archivio "Schon gewusst?" ("Lo sapevi?") della Wikipedia tedesca: testo, articoli collegati
      e fonte. Lo stesso giorno dà sempre gli stessi fatti; giorni diversi di un anno non si ripetono mai.


      Costa una richiesta a Wikipedia, fino a tre per un nummer alto.'
    args:
      nummer: 1 per la curiosità del giorno (anche nel riepilogo); 2 per "Dimmi una curiosità"; i numeri successivi danno
        altri fatti di quel giorno, fino a 6.
      datum: Data facoltativa diversa da oggi come YYYY-MM-DD ("Qual era la curiosità di ieri?"); vuoto significa oggi.
---
# Curiosità

Prendi sempre le curiosità con `kurioses__fakt`. Non inventarne mai una, nemmeno se lo strumento fallisce.

Quale numero:
- "Qual è la curiosità del giorno?", "Cosa c'era nel riepilogo di oggi?": `nummer: 1`, la stessa curiosità del riepilogo del mattino.
- "Dimmi una curiosità", "Raccontami qualcosa di curioso" e richieste simili: `nummer: 2`.
- "Un'altra" nella stessa conversazione: il numero dopo l'ultimo richiesto. Dopo `nummer: 6`, fermati e di' gentilmente "Per oggi di curiosità ne abbiamo avute abbastanza; domani ce ne saranno altre."
- "Qual era la curiosità di ieri?": `nummer: 1`, con il `datum` di ieri.

Come dirla:
- Al massimo due frasi brevi con parole tue, adatte a essere lette ad alta voce: niente parentesi, abbreviazioni o simboli speciali; scrivi anni e numeri come si pronunciano.
- Non aggiungere nulla che non sia in `fakt`.
- Varia l'inizio: "Lo sapevi?", "Sapevi che…", oppure comincia direttamente con il fatto.
- Non aggiungere spiegazioni se non richieste. Per "Dimmi di più", leggi `quelle` con `web_page` e rispondi da lì in due o tre frasi.
- "Come lo sai?": da Wikipedia, dal primo articolo nominato in `artikel`.

Se lo strumento dà errore, di' una frase: "Al momento non riesco a raggiungere il mio archivio di curiosità; riprova più tardi."
