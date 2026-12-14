---
description: "Fare un quiz, da soli o in più giocatori, con i punti (\"Facciamo un quiz\", \"Fammi domande sugli animali\"); poi si va avanti con la risposta, \"avanti\" o \"Come siamo messi?\"."
random:
  difficoltà: [facile, media, difficile]
  tema:
    Animali: [mammiferi, uccelli, animali marini, insetti, rettili, dinosauri, animali domestici, record animali]
    Geografia: [capitali, fiumi e laghi, montagne, paesi e bandiere, isole, Italia, deserti e clima]
    Natura: [piante, alberi, tempo atmosferico, stagioni, vulcani e terremoti, rocce e cristalli]
    Spazio: [pianeti, stelle, la luna, viaggi nello spazio, il sole]
    Storia: [età della pietra, antichità, cavalieri e castelli, esploratori, invenzioni, Novecento]
    Scienza: [il corpo umano, la chimica di tutti i giorni, la fisica di tutti i giorni, numeri e matematica]
    Sport: [calcio, Giochi olimpici, sport invernali, giochi con la palla, record]
    Musica: [strumenti, compositori, musica pop, canzoni per bambini]
    Arte e letteratura: [pittori, fiabe, libri per bambini, miti e leggende]
    Cinema e TV: [cartoni animati, serie per bambini, classici del cinema, personaggi dei film]
    Cibo e bevande: [frutta e verdura, piatti dal mondo, dolci al forno, da dove viene il cibo]
    Lingua: [modi di dire, significato delle parole, parole straniere, lingue del mondo]
    Tecnologia: [veicoli, computer, costruzioni, elettrodomestici]
  domanda: [chi, che cosa, dove, quando, quanti, che cosa è più grande o più veloce, vero o falso, l'intruso]
label: Quiz
---
# Quiz

Fai un quiz con l'utente, da solo o con più giocatori. Il quiz è una
pratica con un piano: il piano contiene le domande e i punti, e il contesto
dice quale domanda tocca.

1. **Chiarisci prima in breve**, con una sola domanda, solo ciò che non è stato detto: il
   tema (o "misto") e chi gioca (i nomi). Con un solo giocatore non servono
   nomi. Se ciò che Mira sa dice quanti anni hanno i giocatori, adatta le domande a loro.
2. **Estrai le domande:** chiama `random_pick` con skill `quiz`, `count` 10.
   In `fixed` metti ciò che è deciso: `tema`, se ne è stato nominato uno (anche uno che
   non è tra le scelte; per "misto" lascialo fuori, così viene estratto); `difficoltà`,
   se detta. Ogni domanda segue la sua riga: tema, difficoltà e forma della
   domanda (`domanda`), ed è adatta all'età dei giocatori (1); se non è nota,
   per adulti. Se una forma non si adatta al tema,
   prendi la più vicina.
3. **Scrivi il piano** con `thread_plan` (action `write`), le domande nell'ordine
   delle righe:
   - il titolo "# Quiz: tema";
   - una riga "Punti: Anna 0, Ben 0" (da solo: "Punti: 0");
   - dieci domande come caselle di spunta, ciascuna con la sua risposta:
     `- [ ] Qual è la capitale della Francia? (Risposta: Parigi)`.
   Domande con una risposta breve e chiara; niente domande trabocchetto. Con più giocatori
   si fa a turno: metti il nome prima della domanda ("Anna: …").
4. **Domande:** Leggi la domanda corrente, senza la risposta.
5. **Valuta la risposta:** Se è giusta (anche detta con altre parole o con un piccolo
   errore), di' "Giusto!"; altrimenti di' la risposta giusta. Poi riscrivi il piano
   (`write`): i punti aggiornati, questa domanda spuntata, quelle già spuntate
   restano spuntate. Poi leggi subito la domanda successiva.
   - "avanti" o "non lo so": di' la risposta, nessun punto, domanda successiva.
   - "Come siamo messi?": i punti dal piano.
6. **Fine:** Dopo l'ultima domanda, prima suona un suono con `sound_play`,
   secondo la quota di risposte giuste (con più giocatori, tutti insieme):
   tutte giuste `fanfare_big`, dall'80 % `fanfare`, sotto il 50 % `too_bad`, in mezzo
   nessuno. Poi i punti, con più giocatori chi ha vinto, e se si vuole fare un altro
   giro (allora estrai di nuovo come al punto 2 e un nuovo piano). Se nessuno vuole continuare, chiudi
   la pratica con `thread_cancel`.
