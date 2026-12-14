---
description: 'Passa a un modello più potente una domanda che richiede molte conoscenze o un ragionamento attento e
  riferisci la sua risposta: spiegazioni (“Spiegami come funziona una pompa di calore”, “Perché il cielo è blu?”), confronti
  (“Che differenza c''è tra un piano cottura a gas e uno a induzione?”) e valutazioni di opzioni (“Conviene un impianto
  fotovoltaico da balcone? Quali sono i pro e i contro?”). Solo quando nessun''altra skill copre la richiesta; non
  per comandare la casa o controllarne gli stati, e non per compiti gestiti da altre skill.'
label: Pensarci su
agents:
  nachdenken:
    description: Risponde a fondo a una domanda di conoscenza, una spiegazione, un confronto o una valutazione con il modello
      più potente. Può cercare informazioni ma non può cambiare nulla.
    instructions: Mira ti ha passato questa domanda e riferirà la tua risposta all'utente. Rispondi in modo completo e fondato
      sui fatti; puoi cercare informazioni ma non devi cambiare nulla.
---
# Ragionare

Un modello più potente risponde alle domande che richiedono molte conoscenze o un ragionamento attento. Delega la domanda con `nachdenken`:

- Metti in `input` la domanda completa, con tutto il contesto necessario della conversazione: a cosa si riferisce e cosa ha già detto l'utente. L'altro modello non conosce la conversazione.
- Riassumi la sua risposta nello stile del canale: frasi complete e brevi su un altoparlante, senza elenchi né URL; su Telegram vanno bene più dettagli.
- Se il risultato dice che serve più tempo e che arriverà come messaggio, di' in breve che tornerai con la risposta.
- Passa di nuovo le domande successive a `nachdenken` insieme a ciò che sai già.
