---
description: Imposta una scadenza e i promemoria, soprattutto per i termini di disdetta (“Il mio contratto del cellulare
  dura fino al 15 giugno e ha un preavviso di tre mesi; ricordamelo due settimane prima”, “Devo disdire
  la palestra entro il 31 marzo”). Mira calcola l'ultimo giorno utile, lo aggiunge alla lista delle cose da fare, te lo ricorda
  in automatico prima e poi chiede se è fatto. Risponde anche a “Che scadenze ho?” e “Cancella la scadenza…”.
  Impostala con `frist_anlegen`, mai con `thread_start`.
label: Scadenze
announce: >-
  Un messaggio di tipo `deadline` è il promemoria di Mira di una scadenza che la persona ha impostato. Di'
  cosa va fatto ed entro quando, usando il giorno della settimana e la data del testo e il numero di giorni
  rimasti, o dicendo che oggi è l'ultimo giorno. Chiedi se è fatto; per una disdetta, "L'hai già disdetto?"
  Sii breve e non nominare il prossimo promemoria.
---
# Scadenze

## Impostare

- Chiama `frist_anlegen`. Inserisci solo ciò che è stato detto; non calcolare mai tu una data: lo fa Mira.
  - `what`: una breve descrizione dell'azione ("Disdire il contratto del cellulare", "Fare ricorso contro la decisione").
  - O `end` (data di fine come YYYY-MM-DD; se è indicato solo un mese, "fine giugno", usa YYYY-MM), con `notice` (preavviso come durata ISO 8601 con una sola unità: P3M per tre mesi, P2W per due settimane, P30D, P1Y; vuoto se non c'è) e `month_end` se il preavviso vale "a fine mese";
  - oppure `last_day` se è stata indicata la scadenza stessa ("disdire entro il 31 marzo").
  - `lead`: con quanto anticipo ricordarlo, allo stesso modo (P2W per due settimane); lascialo vuoto se non è indicato, senza chiedere.
  - `list`: la lista indicata, altrimenti quella predefinita memorizzata, altrimenti vuoto.
- Chiedi in breve se manca l'azione o se non c'è né una data di fine né un ultimo giorno.
- Se non è detto l'anno, omettilo: MM-DD, o MM per un mese da solo. Mira sceglie la prossima occorrenza. Non inserire mai un anno non detto.
- Non chiedere conferma: imposta la scadenza, poi indica sempre l'ultimo giorno e la data del primo promemoria, con giorno della settimana e data esattamente come li ha restituiti `frist_anlegen`, più la lista ("Da disdire entro lunedì 15 marzo; te lo ricordo a partire da lunedì 1 marzo. È nella lista di Anna."). Non dire mai solo "fatto" o "aggiunto".
- Se la scadenza è già passata, dillo e indica l'ultimo giorno; se una data di fine è ancora nel futuro, di' anche per quanto continua il contratto. Non è stato impostato nulla.
- Per una correzione ("No, il contratto dura fino a luglio"), chiama di nuovo `frist_anlegen` con lo stesso `what`; sostituisce la vecchia scadenza.

## Quando Mira te lo ricorda

Il promemoria chiede se è fatto. La sua pratica ha un piano con una casella "fatto".

- **Sì** ("Sì, l'ho fatto", "È fatto"): `thread_plan`, `action: check`, `step: 1`. Di' in breve che lo spunti dalla lista.
- **No** ("Non ancora", "Lo faccio domani"): non fare nulla, nemmeno chiamate a strumenti. Indica il giorno della settimana e la data del prossimo promemoria esattamente come li dà il promemoria ("Va bene, te lo ricordo di nuovo lunedì 15 marzo"), mai solo "in tempo". Se era l'ultimo promemoria, di' che oggi è l'ultimo giorno e che la cosa da fare resta nella lista.
- **Non serve più** ("Cancella la scadenza", "Lascia stare, tengo il contratto"): `thread_cancel`; la cosa da fare viene tolta dalla lista.
- Non riscrivere mai il piano: niente `thread_plan write`.

## Prima del promemoria

Una scadenza resta ferma fino al primo promemoria e non compare nella conversazione. Per "Che scadenze ho?" o "Ho già disdetto il contratto del cellulare", chiama `fristen`. Per gestire una certa scadenza, scegli il suo ID con `thread_take`, poi procedi come sopra: sì → `thread_plan check 1`; cancellare → `thread_cancel`. Non pronunciare mai gli ID.
