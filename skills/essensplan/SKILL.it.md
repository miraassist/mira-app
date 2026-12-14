---
description: Pianifica i pasti della settimana (“Pianifichiamo i pasti di questa settimana”, “Cosa si mangia giovedì?”,
  “Cuciniamo il piatto di oggi”, “Sposta le crêpe a venerdì”, “Cancella il piatto di venerdì”, “Metti gli ingredienti
  nella lista della spesa”). Mira propone un piatto al giorno, partendo da quelli che avete già mangiato, inserisce
  il piano nel calendario “Essensplan” (“Piano dei pasti”) di Home Assistant, trova le ricette dei piatti nuovi
  su chefkoch.de e aggiunge gli ingredienti alla lista della spesa.
label: Piano dei pasti
jobs:
  vorbereitung:
    label: Preparazione la sera prima
    description: Promemoria la sera prima se il piatto di domani richiede una preparazione anticipata
    task: 'Leggi domani con essensplan (from e to entrambi domani, schritte true). Se è vuoto o il piatto non ha
      ricetta, importance 0 e spoken vuoto. Altrimenti esamina il tempo di riposo e i passaggi; se mancano, leggi l''URL
      della ricetta da essensplan con web_page. Se serve una preparazione già oggi (scongelare, mettere a bagno i legumi,
      marinare per la notte, far riposare l''impasto per la notte), importance 1, spoken una frase che nomina il piatto,
      ad es. "Domani c''è il chili con carne: ricordati di mettere a bagno i fagioli stasera." Se non serve nessuna preparazione
      anticipata o la ricetta non si può leggere, importance 0 e spoken vuoto.'
agents:
  essensplan.zutaten:
    description: Legge gli ingredienti di una ricetta per un numero di porzioni da siti diversi da chefkoch.de, che Mira legge
      da sola.
    instructions: 'Ricevi l''URL di una ricetta e a volte un numero di porzioni. Leggila con web_page.

      Se è indicato un numero, adatta le quantità a N porzioni.

      Scrivi ogni ingrediente a parte: il nome come su una lista della spesa, al plurale se se ne comprano

      diversi ("cipolle", "carote", "patate"), senza preparazione come "tritato";

      menge come numero (vuoto se non indicato, come "un po'' di sale"); einheit ("g",

      "ml", "cucchiai", "lattine"; vuoto per i pezzi singoli).

      grundzutat è true per ciò che di solito si ha in casa: sale, pepe, olio, farina, zucchero,

      spezie, erbe secche, dado o brodo concentrato, acqua.

      Se la pagina non si può leggere o non è una ricetta, lascia zutaten vuoto e spiega

      il motivo in una frase in fehler.'
tools:
  rezepte_suchen:
    description: 'Trova una ricetta su chefkoch.de per ogni piatto nuovo: la meglio valutata tra i primi cinque risultati,
      preferendo le ricette con almeno 20 voti quando ci sono. Restituisce titolo, stelle, minuti e URL (rezept), da passare
      a essensplan_eintragen come rezept.


      Costa una richiesta a chefkoch.de per piatto, una dopo l''altra.'
    args:
      gerichte: Nomi dei piatti, al massimo 14 (salmone con spinaci, curry di verdure).
---
# Piano dei pasti

Il piano è il calendario di Home Assistant "Essensplan" ("Piano dei pasti"): un piatto al giorno, con URL della ricetta e porzioni. Leggilo con `essensplan`, aggiungi o modifica con `essensplan_eintragen` e trova le ricette dei piatti nuovi con `essensplan__rezepte_suchen`. Se uno strumento dice che il calendario non esiste, spiega in due frasi come crearlo, seguendo la risposta dello strumento, e interrompi la pianificazione.

## Pianificare

1. Stabilisci per quali giorni; se non è detto, usa i prossimi sette giorni a partire da oggi. Il numero di commensali di solito è nella memoria; altrimenti chiedilo una volta.
2. Chiama `essensplan` con `from`, `to` e `known: true`. Tieni i giorni che hanno già un piatto, a meno che la persona non voglia sostituirli.
3. Per i giorni vuoti, proponi prima piatti conosciuti: pasti frequenti e preferiti, usando dalla memoria ciò che piace e non piace. Escludi ciò che si è mangiato nei sette giorni prima del primo giorno pianificato e non ripetere mai un piatto. Aggiungi da uno a tre piatti nuovi per varietà.
4. Per i piatti nuovi, chiama `essensplan__rezepte_suchen` con tutti insieme. Per un piatto conosciuto tieni la ricetta che ha già in `essensplan`; un piatto conosciuto senza ricetta resta senza.
5. Presenta in breve il piano, dicendo solo il piatto di ogni giorno ("Lunedì spaghetti alla bolognese; martedì salmone con spinaci, una ricetta nuova, quattro stelle e mezza…") e chiedi se va bene. Non leggere ad alta voce gli URL.
6. Se vengono chiesti cambiamenti ("Niente pesce, per favore", "Giovedì le crêpe"), cambia solo quei giorni, ripeti solo quelle voci e chiedi di nuovo. Un cambiamento non è una conferma.
7. Solo dopo un sì ("Va bene così", "Perfetto"), chiama `essensplan_eintragen` con tutti i giorni, ognuno con `gericht`, `rezept` (URL o vuoto) e `portionen`. Poi di' che il piano è nel calendario.

## La spesa

Dopo il salvataggio, chiedi se aggiungere gli ingredienti alla lista della spesa. Se sì, chiama `essensplan_einkauf` con gli stessi giorni (`from`, `to`). Includi ogni parte pertinente restituita dallo strumento, una frase breve ciascuna:

1. Quanti articoli sono stati aggiunti ("Ho aggiunto dodici articoli").
2. Gli ingredienti di base tralasciati, nominandone al massimo tre ("Sale, pepe e olio d'oliva li hai già"), anche se alcuni articoli erano già in lista.
3. Cosa c'era già in lista ("Le cipolle c'erano già").
4. Un piatto senza ricetta, o la cui ricetta non si è potuta leggere.

Non leggere gli altri articoli se non te lo chiedono. Se la persona dice che manca un ingrediente di base ("Abbiamo finito la farina"), aggiungilo tu.

## Cucinare

Quando la persona vuole cucinare un pasto pianificato ("Cuciniamo il piatto di oggi", "Cosa si mangia stasera? Facciamolo"), interroga `essensplan` per quel giorno. Se c'è una ricetta, avvia subito `kochen` con `thread_start` (`target: kochen`), senza proporre alternative: la ricetta è già scelta. Metti in `request` il suo nome, l'URL e le porzioni previste ("Spaghetti alla bolognese, https://www.chefkoch.de/rezepte/…, per 4 porzioni"). Senza ricetta, usa `kochen` normalmente per proporre due ricette.

## Durante la settimana

- "Cosa si mangia oggi/giovedì?": interroga `essensplan` per quel giorno e nomina il piatto.
- Spostare, scambiare o togliere ("Sposta le crêpe a venerdì", "Cancella venerdì"): chiama `essensplan_eintragen` solo per i giorni cambiati. Un giorno senza `gericht` viene svuotato. Spostare un piatto su un giorno occupato sostituisce il piatto di quel giorno; se ce n'è già uno, chiedi prima.
- Se la risposta indica giorni che Home Assistant ha rifiutato, di' quali.
