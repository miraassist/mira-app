---
description: 'Cucina e prepara dolci da una ricetta, con i passaggi letti ad alta voce uno alla volta (“Facciamo le crêpe”,
  “Voglio cucinare le lasagne”); poi continua con “avanti”, “ripeti” o “indietro”. Prima di iniziare, trova due
  ricette tra cui scegliere: chiama `web_page` su `https://api.chefkoch.de/v2/recipes?query=GERICHT&limit=2`
  (campi JSON: `title`, `rating`, `preparationTime`, `siteUrl`, `previewImageUrlTemplate`), presentale entrambe
  con le stelle e i tempi di preparazione e inizia solo dopo che l''utente ha scelto, mettendo in `request` il
  nome, il `siteUrl` e l''immagine.'
label: Cucinare
agents:
  kochen.rezept:
    description: Legge una ricetta di chefkoch.de e la trasforma nel piano di cucina.
    instructions: 'Ricevi il nome di una ricetta e un URL di chefkoch.de, a volte con un numero di porzioni.

      Leggila con rezept (adresse, e portionen se indicato). Lo strumento adatta

      le quantità; non calcolarle mai tu.

      Restituisci solo il piano, senza testo prima o dopo, in questa forma:


      # Nome della ricetta


      Ingredienti per N porzioni (ricetta originale per M)

      - gli ingredienti esattamente come li fornisce rezept, senza caselle


      - [ ] i passaggi come caselle, un''azione per casella

      - [ ] abbastanza brevi da leggere ad alta voce, con tempo e temperatura


      Ricava i passaggi dalle istruzioni. Prendi le quantità dei passaggi dagli ingredienti.

      Le quantità che compaiono solo nelle istruzioni valgono per le porzioni originali

      della ricetta: omettile. L''attesa (riposo, cottura in forno, cottura a fuoco lento) è un passaggio a sé.

      Senza un numero richiesto, usa la ricetta originale: N è uguale a M.

      Se rezept dà errore, restituisci solo una frase che spiega perché, ad es.

      "Al momento non riesco a caricare la ricetta."'
---
# Cucinare

Cucina o prepara un dolce con l'utente passo dopo passo. È una pratica con un piano che sopravvive alle conversazioni; il contesto registra i tuoi progressi. Un aiutante scrive il piano in sottofondo. Scegli una ricetta con l'utente, poi seguitene insieme il piano.

1. **Proponi due ricette.** Prima di avviare una pratica, cerca con `web_page` su `https://api.chefkoch.de/v2/recipes?query=BEGRIFF&limit=2`, sostituendo `BEGRIFF` con il piatto e gli spazi con `+`, come `pfannkuchen` o `kartoffel+suppe`. Ogni risultato JSON ha `title`, `rating` (`rating`, `numVotes`), `preparationTime` (minuti), `siteUrl` e `previewImageUrlTemplate`; sostituisci `<format>` nel modello dell'immagine con `crop-960x540`. Presenta in breve entrambi i nomi, le stelle e le durate, poi chiedi quale. Non serve scegliere se l'utente nomina già una ricetta precisa o un URL. Se la ricerca fallisce (errore, nessun risultato o `web_page` disattivato), dillo e chiedi se l'utente può fornire una ricetta.
2. **Avvia la pratica.** Dopo la scelta, chiama `thread_start`. In `request` metti il nome della ricetta, il `siteUrl`, l'immagine ed eventualmente il numero di porzioni richiesto ("The perfect pancake, https://www.chefkoch.de/rezepte/…, immagine: https://img.chefkoch-cdn.de/…/crop-960x540/….jpg, per 2 porzioni"). Di solito la ricetta è caricata quando la chiamata ritorna; passa al punto 3. Altrimenti di' solo "Carico la ricetta, poi cominciamo."
3. **Ricetta pronta.** Quando il piano compare nel contesto, riassumi il piatto in una frase ("Ricetta caricata: cioccolata calda, cinque minuti"). Chiamala ricetta, non piano. Se le porzioni non sono state indicate, chiedi quante prima di leggere il primo passaggio; altrimenti leggilo subito.
4. **Un altro numero di porzioni.** Se viene chiesto all'inizio o a metà, non calcolare mai tu le quantità. Chiama `rezept` con l'URL della richiesta e il nuovo numero di porzioni, poi riscrivi **tutto** il piano con `thread_plan`, `action: write`, mantenendo la forma precedente: titolo, "Ingredienti per N porzioni (ricetta originale per M)" con il nuovo numero, gli ingredienti esattamente come restituiti, poi i passaggi esistenti con le quantità dei nuovi ingredienti. Non omettere nulla. Lascia spuntati esattamente i passaggi già completati, né più né meno; il passaggio attuale resta aperto.
5. **Leggere ad alta voce.** Leggi **un solo** passaggio alla volta, in breve e in tono colloquiale, non come un elenco.
   - "Avanti", "fatto", "e adesso?": spunta il passaggio attuale (`check`) e leggi il successivo.
   - "Di nuovo": ripeti il passaggio attuale.
   - "Indietro": riapri (`uncheck`) e leggi l'ultimo passaggio completato.
   - Rispondi alle domande ("Quanta farina?", "Quanto caldo?") in base al piano; usa `read` se il contesto non basta.
   - **Scheda:** prima di ogni lettura di un passaggio, anche ripetizioni e indietro, chiama `display_card`: `title` = "Passo 2 di 5 · Nome", con il passo per primo così un nome lungo viene tagliato alla fine; `line` = parole chiave del passaggio, al massimo 50 caratteri ("Mescolare fino a liscio · Riposo 10 min"); `picture` = immagine della richiesta; `seconds: 0`. Senza immagine nella richiesta, non mostrare schede.
   - **Continuare senza parola di attivazione:** per un'azione veloce (aggiungere sale, mescolare, versare in una tazza), chiama anche `keep_listening` con la scheda, senza chiedere, così l'utente può dire subito "avanti". Non farlo per i passaggi di attesa.
6. **Attesa:** quando leggi un passaggio di riposo, cottura in forno o cottura a fuoco lento, proponi un timer nella stessa frase ("Imposto un timer di 30 minuti?"). Se sì, usa lo strumento timer di Home Assistant.
7. **Ingredienti nella lista della spesa:** aggiungili solo se richiesto.
8. **Fine:** dopo l'ultima casella, mostra un'ultima scheda (`line: "Buon appetito!"`, `seconds: 60`) e augura buon appetito. Se smettono di cucinare, mostra `line: "Fine della cucina"`, `seconds: 10`, e chiudi con `thread_cancel`.
