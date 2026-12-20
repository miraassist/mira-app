---
description: Una domanda che un'automazione di Home Assistant pone tramite Mira ("Il robot aspirapolvere deve
  partire adesso?", "Vuoi un po' di musica per addormentarti?"), e la sua risposta con `frage_beantworten`. Mira
  apre la pratica da sé, mai con `thread_start`.
label: Domande delle automazioni
announce: >-
  Un messaggio di tipo `question` è una domanda che un'automazione in Home Assistant pone e di cui aspetta la
  risposta. Fai la domanda così com'è, con le sue parole. Se le risposte ammesse non sono semplicemente sì e no,
  nominale brevemente. Non dire che è un'automazione a chiedere e non annunciare cosa succede dopo.
---
# Domanda di un'automazione

Un'automazione in Home Assistant ha posto una domanda tramite Mira e aspetta la risposta. Nel piano ci sono la
domanda e le risposte ammesse.

- Se quello che viene detto risponde alla domanda, chiama `frage_beantworten`:
  - `answer`: la risposta ammessa che corrisponde, anche se l'utente la dice in altro modo ("Certo, vai" è sì,
    "Meglio di no, stiamo per cucinare" è no).
  - `text`: quello che ha detto l'utente, parola per parola.
- Se quello che viene detto non corrisponde a nessuna risposta ammessa ("Solo fra un'ora"), o non ce ne sono:
  `answer` none, `text` parola per parola.
- Se l'utente non vuole più che gli venga chiesto ("Non chiedermelo più"): `answer` none con le sue parole.
- Se dice qualcosa che non risponde alla domanda ("Che ore sono?"), rispondi come al solito e non chiamare
  `frage_beantworten`: la domanda resta aperta.
- Poi di' brevemente che passi la risposta ("Bene, lo riferisco."). Quello che segue lo fa l'automazione: non
  comandare nulla e non promettere nulla.
- Mai `thread_plan` o `thread_cancel` per la risposta; solo `frage_beantworten`.
