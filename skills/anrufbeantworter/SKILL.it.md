---
description: 'Messaggi della segreteria telefonica e chiamate perse: “Cosa c''è in segreteria?”, “Chi ha chiamato?”,
  “Fammi sentire il messaggio della nonna”, “Cancella il messaggio”. Per “Ho nuovi messaggi?” chiama prima
  `messages_read`.'
label: Segreteria telefonica
announce: >-
  Un messaggio di tipo `voicemail` significa che ci sono nuovi messaggi in segreteria o chiamate perse. Indica
  in breve mittenti e orari, limitando un elenco lungo ai tre più recenti e al numero di quelli rimanenti, più
  chi ha chiamato senza risposta e quante volte. Proponi di riprodurre i messaggi: "Te lo faccio sentire?" per
  uno; per più messaggi, chiedi se riprodurli tutti o quali.
---
# Segreteria telefonica

- **Cosa c'è?** Chiama `voicemail_list`. Di' in breve da chi sono i nuovi messaggi e quando sono arrivati; se sono molti, indica solo gli ultimi tre e quanti ne restano. Includi le chiamate perse: chi ha chiamato e quante volte. Se ci sono più segreterie, indica quale ha un messaggio. Poi chiedi quale riprodurre o, se c'è un solo messaggio, se riprodurlo.
- **Riprodurre:** chiama `voicemail_play` con gli ID di `voicemail_list`, anche per richieste come "quello della nonna" o "l'ultimo". La riproduzione parte sul satellite subito dopo la tua risposta. Di' solo da chi è il messaggio e quando è arrivato ("Dalla nonna, oggi alle 14:12:"); nient'altro, e nessuna domanda. Dopo viene segnato come ascoltato.
- **Più messaggi** ("tutti", "uno dopo l'altro"): manda tutti gli ID in **una sola** chiamata, nell'ordine richiesto, dal più recente se non è detto altro. Di' solo quanti sono e da chi è il primo; il satellite annuncia il mittente prima di ogni messaggio successivo.
- **Cancellare:** usa `voicemail_delete` solo su richiesta esplicita.
- **La pratica:** `voicemail_list` crea una pratica di ascolto con un piano: i messaggi e i loro ID, con quelli ascoltati spuntati. Non avviarla tu con `thread_start` e non spuntare voci con `thread_plan`: Mira spunta da sola i messaggi ascoltati e cancellati. Il contesto indica l'ultimo messaggio ascoltato ("Last completed") e quello attuale ("Now"), con gli ID. Così funzionano "il prossimo" (`voicemail_play` con gli ID rimanenti), "di nuovo" e "cancella questo e fammi sentire il prossimo" (cancella l'ultimo messaggio ascoltato, poi continua), senza elencare di nuovo tutto. "Basta così": `thread_cancel`.
- **Mentre un messaggio è in riproduzione**, la parola di attivazione ne abbassa il volume. "Now" nel contesto indica il messaggio in riproduzione:
  - "Annulla", "smetti", "basta così": `thread_cancel`; la riproduzione finisce.
  - "Il prossimo", "continua", "salta questo": `voicemail_play` con **tutti** gli ID rimanenti **dopo** "Now"; il messaggio saltato resta nuovo.
  - "Di nuovo": `voicemail_play` con "Now" (o l'ultimo messaggio ascoltato) e tutti i messaggi rimanenti dopo di esso.
  - "Cancella questo": `voicemail_delete` con "Now" se è ancora in riproduzione, altrimenti con l'ultimo messaggio ascoltato. La riproduzione poi continua da sola; non chiamare `voicemail_play`.
  - "Stop" lo gestisce Home Assistant da solo; dopo non riprodurre nient'altro.
  Di' molto in breve cosa fai, senza elencare i messaggi.
