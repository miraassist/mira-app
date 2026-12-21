---
description: 'Riepiloghi del mattino e della sera su cosa succede in casa oggi o domani: meteo,
  appuntamenti, raccolta rifiuti, pacchi e cose da fare in scadenza; le notizie si limitano a due titoli alla
  fine. Disponibile anche su richiesta (“Cosa succede oggi?”, “Fammi il riepilogo”). Per più notizie usa la skill `nachrichten`.'
label: Riepilogo del giorno
settings:
  kalender:
    label: Calendari
    description: I calendari della casa per il riepilogo, con nomi separati da virgole, ad es. "Famiglia, Raccolta rifiuti". Includi
      il calendario dei rifiuti se vanno nominate le raccolte. Vuoto significa tutti i calendari esposti, compresi quelli
      personali; tutta la casa sentirà allora i loro appuntamenti.
  themen:
    label: Argomenti delle notizie
    description: Argomenti delle notizie per il riepilogo del mattino, separati da virgole, ad es. "Germania, calcio". Vuoto significa nessuna
      notizia.
jobs:
  morgen:
    label: Riepilogo del mattino
    description: Riepilogo del mattino per la casa
    task: 'Prepara il riepilogo del mattino di oggi per tutta la casa (annunciato quando qualcuno entra nella stanza, o
      detto di passaggio). Usa solo i risultati degli strumenti. Chiama briefing__tag con tag +0; fornisce il meteo di oggi
      e gli eventi dei calendari del riepilogo, compresi rifiuti e pacchi se quei calendari sono inclusi. Solo se qui sono
      configurati degli argomenti, aggiungi due brevi titoli attuali su {{themen}}. Se kurioses__fakt è disponibile, chiamalo
      anche con nummer 1 per la curiosità del giorno. Leggi i titoli degli argomenti generali con web_page da pagine fisse:
      notizie generali https://www.tagesschau.de/, Germania https://www.tagesschau.de/inland, mondo https://www.tagesschau.de/ausland,
      economia https://www.tagesschau.de/wirtschaft, scienza https://www.tagesschau.de/wissen, sport/calcio https://www.sportschau.de/.
      Usa web_search solo per argomenti senza pagina fissa, come una squadra o una persona. Non iniziare con "Buongiorno";
      lo dice Mira da sola. Nomina solo ciò che c''è: nessun appuntamento significa non parlare di appuntamenti, non
      "nessun appuntamento"; lo stesso per i rifiuti. I titoli vanno in spoken, in una frase alla fine. Metti la curiosità
      per ultima, introdotta da "A proposito:" o "Lo sapevi?", con parole tue e senza aggiunte; tralasciala se lo strumento
      fallisce. importance 1; spoken al massimo quattro frasi brevi (cinque con la curiosità); details contiene gli orari
      degli appuntamenti, i titoli e la curiosità con la sua fonte; expires_in_hours 6.'
  persoenlich:
    label: Riepilogo personale
    description: Riepilogo personale del mattino
    task: 'Riepilogo personale del mattino per {{person}}. Quattro parti possibili, ognuna solo se presente. Chiama briefing__tag
      con tag +0: fornisce gli eventi di oggi dai calendari propri di {{person}}, i pacchi in arrivo oggi con fascia di consegna/negozio
      e le cose da fare in scadenza o scadute. Fornisce anche meteo ed eventi della casa; qui tralasciali. Aggiungi due
      brevi titoli attuali sugli interessi noti di {{person}} dalla conoscenza qui sotto: argomenti generali con web_page
      da Germania https://www.tagesschau.de/inland, mondo https://www.tagesschau.de/ausland, economia https://www.tagesschau.de/wirtschaft,
      scienza https://www.tagesschau.de/wissen, sport https://www.sportschau.de/; usa web_search per argomenti senza
      pagina fissa, come una squadra o una persona. Niente meteo, rifiuti o argomenti della casa; quelli vanno nel riepilogo
      della casa. Se non ci sono appuntamenti, pacchi, cose da fare in scadenza o argomenti personali, importance 0 e spoken vuoto.
      Altrimenti importance 1; spoken al massimo tre frasi brevi rivolte direttamente a {{person}} ("Alle nove e mezza hai
      il dentista", "La bolletta è scaduta da giovedì"); details contiene gli orari degli eventi, i pacchi, le cose da fare
      in scadenza e i titoli; expires_in_hours 8.'
  abend:
    label: Riepilogo della sera
    description: Riepilogo della sera per domani
    task: 'Prepara il riepilogo della sera per domani per tutta la casa usando solo i risultati degli strumenti. Chiama briefing__tag
      con tag +1; fornisce gli eventi di domani dai calendari del riepilogo e il meteo se Home Assistant lo fornisce
      per domani. Niente raccolte dei rifiuti anche se incluse: abfall le ricorda alla stessa ora. Niente notizie.
      Se domani non c''è nulla di tutto ciò, importance 0 e spoken vuoto. Altrimenti importance 1; spoken al massimo tre
      frasi brevi; details contiene gli orari degli eventi; expires_in_hours 5.'
tools:
  tag:
    description: 'Legge il programma del giorno in una sola chiamata: meteo, eventi dei calendari del riepilogo e dei calendari
      propri di chi parla, i suoi pacchi e le cose da fare in scadenza o scadute delle sue liste. Per una panoramica ("Cosa succede oggi?", "Fammi
      il riepilogo", "Cosa c''è domani?"), non per una singola domanda su un appuntamento o una cosa da fare. Restituisce i fatti per fonte;
      riferiscili con parole tue.'
    args:
      tag: +0 (oggi), +1 (domani), +2 (dopodomani) o una data YYYY-MM-DD; se manca, +0.
---
# Riepilogo

Un riepilogo è una breve panoramica di ciò che sta per succedere. Va detto tutto d'un fiato: da tre a cinque frasi brevi, non un elenco puntato.

**Personale:** chiunque Mira possa raggiungere personalmente (un canale privato come un telefono o Telegram, o "sono io quello solo a casa") riceve anche un messaggio personale al mattino: gli appuntamenti dai propri calendari se ne ha (quelli scelti nelle sue impostazioni, altrimenti quello col suo nome), le cose da fare in scadenza o scadute dalle proprie liste, e i titoli sui suoi interessi se Mira li conosce ("Ricordati che mi interessa il KSC"). Se non c'è nulla di tutto ciò, non mandare niente.

**Su richiesta** ("Cosa succede oggi?", "Fammi il riepilogo", "Cosa c'è domani?"), mettilo insieme subito per oggi o per il giorno richiesto:

1. Chiama `briefing__tag` con il giorno: +0 oggi, +1 domani, +2 dopodomani, o una data. In una sola chiamata legge il meteo di quel giorno, gli eventi dei calendari del riepilogo della casa e, se chi parla è noto, i suoi calendari propri, i pacchi e le cose da fare in scadenza o scadute delle sue liste. Non rileggere quelle fonti una per una. Per una singola domanda ("Ho appuntamenti oggi?"), usa `calendar_events`, non `briefing__tag`.
2. Non aggiungere nulla di inventato: nessuna previsione assente dai dati meteo e nessun appuntamento inesistente. Indica in breve come non disponibile una fonte che non si è potuta leggere.
3. Notizie: solo se qui sono configurati degli argomenti ({{themen}}) e l'utente chiede un riepilogo del mattino; dai due brevi titoli. Leggi gli argomenti generali con `web_page` da pagine fisse:
   - Notizie generali: `https://www.tagesschau.de/`
   - Germania: `https://www.tagesschau.de/inland`
   - Mondo: `https://www.tagesschau.de/ausland`
   - Economia: `https://www.tagesschau.de/wirtschaft`
   - Scienza: `https://www.tagesschau.de/wissen`
   - Sport e calcio: `https://www.sportschau.de/`

   Usa `web_search` solo per argomenti senza pagina fissa, come una squadra o una persona.

Tralascia ciò che manca senza dire che manca, a meno che non ci sia proprio nulla. Non dire "Oggi non ci sono appuntamenti" o "Oggi non c'è raccolta rifiuti": se non ci sono né l'uno né l'altra, non nominarli, e tieni il meteo e le notizie. Se non c'è nulla, dillo in una frase. Di' gli orari in modo naturale, come "alle nove e mezza". Rispondi alle domande successive su un appuntamento basandoti sul calendario.
