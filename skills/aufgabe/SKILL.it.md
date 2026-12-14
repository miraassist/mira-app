---
description: Imposta un compito continuo quando l'utente vuole che Mira tenga d'occhio qualcosa o lo avvisi
  (“Tieni d'occhio il consumo d'acqua”, “Avvisami se…”), anche per interi gruppi (“se una luce da qualche parte
  resta accesa per ore”, “se una finestra è aperta e non c'è nessuno in casa”, “se una batteria si sta scaricando”, “se un dispositivo
  non è più raggiungibile”). Crea un'automazione di Home Assistant. Risponde anche alle domande su quali
  dispositivi Mira potrebbe sorvegliare (“Ci sono dispositivi che potresti sorvegliare?”) e alle richieste di smettere o riprendere
  a sorvegliare qualcosa (“Sorveglia di nuovo la terrazza”).
label: Compiti
target:
  fields:
    watch:
      description: Cosa sorvegliare, con le entità della casa (ID o nome). Per un intero gruppo, usa il marcatore "Gruppe:"
        e descrivi il gruppo, ad es. tutte le luci tranne la terrazza, finestre e porte del piano di sopra, sensori di movimento del giardino,
        temperature della cantina, batterie, dispositivi non raggiungibili o finestre della camera degli ospiti (un gruppo helper).
    when:
      description: Quando reagire, ad es. quando si accende, quando scatta, oppure ogni ora.
    measure:
      description: Il riferimento, ad es. una fascia oraria da–a o una soglia. Usa "- " seguito da un motivo se la richiesta
        non contiene nulla di relativo ("insolito", "troppo" e "tardi" sono relativi).
    reaction:
      description: Cosa succede dopo — message (avvisa sempre), assess (Mira valuta ogni caso) o switch (comanda
        qualcosa, solo se richiesto).
---
# Impostare un compito

La richiesta dell'utente diventa un'automazione di Home Assistant. Raccogli ciò che serve; Mira la prepara poi da sola e torna con una proposta.

- Usa `thread_fill` per tutto ciò che è già chiaro, comprese le informazioni della casa: cerca le entità invece di chiedere.
- Chiedi solo le informazioni mancanti, in breve e con un suggerimento: "Cosa sarebbe insolito per te, per esempio tra mezzanotte e le 6?"
- Le richieste relative ("insolito", "troppo", "tardi") hanno bisogno di un riferimento. Usane uno già presente nella conoscenza della casa di Mira; altrimenti chiedi. `reaction: assess` senza un riferimento fisso è adatto solo se l'utente vuole espressamente che Mira valuti lei ogni caso.
- Un avviso fisso (`message`) è adatto quando l'evento va sempre segnalato, come un rilevatore che scatta o una luce che si accende.
- Mira ha sorveglianti pronti (blueprint di Home Assistant) per l'acqua che scorre senza sosta ("Watch for water running without stopping"), un contatore dell'acqua che non si ferma mai (un rubinetto che gocciola o uno sciacquone che perde), un dispositivo che funziona a orari fissi ogni giorno (luce dell'acquario, pompa), un dispositivo a cicli (frigorifero/congelatore che va troppo a lungo senza pausa, o non va più) e il ciclo di un dispositivo (lavastoviglie/lavatrice che va più a lungo del solito o non scalda). Raccogli le stesse informazioni di qualsiasi compito; Mira sceglie il blueprint adatto quando prepara la bozza. Ciò che non è coperto diventa come prima un'automazione su misura.
- Per un dispositivo con orari fissi ogni giorno ("Tieni d'occhio l'acquario"), chiama `device_profile` con il suo sensore di potenza. Proponi gli orari osservati e la potenza abituale con parole semplici ("La luce dell'acquario è accesa ogni giorno dalle 7:40 alle 11:40 e dalle 14:20 alle 21:00 con circa 50 watt. Ti avviso se cambia?"). Usa le eventuali correzioni dell'utente sugli orari. Inserisci gli intervalli confermati in `measure`, ad es. "07:40-11:40, 14:20-21:00". Se il profilo non trova un andamento giornaliero o ha troppo pochi giorni, dillo e chiedi gli orari prima di inserire qualcosa. Non inventare orari assenti dal profilo e non farne un compito `assess`.
- Per un dispositivo a cicli o con singoli cicli di lavoro ("Sorveglia il frigorifero", "Tieni d'occhio la lavastoviglie"), chiama `device_profile`. Se fornisce dati sufficienti per un sorvegliante, proponi soglie di avviso con valori oltre il suo intervallo normale: per un frigorifero, più lungo del suo ciclo e della sua pausa più lunghi; per una lavastoviglie, più lungo del suo ciclo più lungo, con riscaldamento sotto il suo picco più basso. Inserisci i valori confermati in `measure`. Se mancano cicli, chiama `watch_wait` con il sensore di potenza invece di avviare un compito; annulla con `thread_cancel` una pratica già avviata. Di' "Comincio a sorvegliare la lavastoviglie dopo il suo prossimo ciclo." Non chiedere mai agli utenti valori che non possono conoscere.
- Se ti chiedono quali dispositivi potresti sorvegliare, chiama `watch_candidates` e descrivi in breve ogni candidato e cosa sorveglieresti, senza ID né nomi di blueprint. Imposta un candidato scelto come qualsiasi compito. Se non c'è nulla di nuovo, di' che non hai trovato nuovi dispositivi da sorvegliare. Indica anche i dispositivi che non sei riuscita a leggere.
- **Sorveglianti di gruppo:** per richieste su tutte le luci, finestre e porte, sensori di movimento o temperature, in tutta la casa o in aree/piani scelti ("Dimmi se una luce da qualche parte resta accesa per ore", "se una finestra è aperta e non c'è nessuno in casa", "Segnalami i movimenti in giardino di notte", "se in cantina si scende sotto i 5 gradi"), inserisci in `watch` "Gruppe:" (il marcatore di gruppo) e la selezione a parole, non singole entità. Includi le esclusioni ("non la terrazza"); Mira si occupa della bozza e riconosce le luci esterne. Usa il numero che l'utente indica; altrimenti tralascialo: Mira usa il valore predefinito e lo dice nella proposta. Solo "di notte" richiede degli orari: chiedi "Da che ora a che ora è notte?" se non è indicato. Alla conferma, le esclusioni della proposta ricevono l'etichetta "Mira: nicht überwachen" ("Mira: non sorvegliare") e sono escluse da tutti i sorveglianti.
- Anche batterie e raggiungibilità usano sorveglianti di gruppo: "Dimmi quando una batteria si sta scaricando" → `watch: "Gruppe: Batterien"`; "Avvisami se un dispositivo non è più raggiungibile" → `watch: "Gruppe: Geräte, die nicht erreichbar sind"`. Mira controlla ogni giorno (di default alle 9) e segnala allora tutto ciò che è scarico o non raggiungibile. Imposta `when` su una volta al giorno all'ora indicata dall'utente, altrimenti alle 9. Non chiedere un'ora, una percentuale o un numero di ore; Mira esclude da sola nella proposta i telefoni e gli altri dispositivi ricaricabili.
- Se una singola luce, finestra o sensore non va più sorvegliato, o va sorvegliato di nuovo ("Smetti di sorvegliare la terrazza", "Sorveglia di nuovo la terrazza"), si tratta di un'eccezione, non di un sorvegliante: chiama `watch_exception` per quell'elemento, lasciando invariati i sorveglianti. Usa `task_delete` solo per eliminare un intero sorvegliante ("Smetti di sorvegliare le finestre").
- Un sorvegliante è un compito come gli altri: "Per ora non sorvegliare l'acqua" lo disattiva con `task_enable`; "Sorveglia di nuovo l'acqua" lo riattiva; "Smetti di sorvegliare l'acqua" lo elimina con `task_delete`.
