---
description: Creare regole tue su ciò che Mira può e non può fare (“Ricorda una regola:…”, “D'ora in poi non
  … mai”, “Se non sai chi sta parlando, non sbloccare niente”); anche chiedere “Quali regole ci sono?”,
  disattivare o riattivare una regola (“Stasera la regola della musica non vale”) o eliminarne una.
label: Regole
target:
  fields:
    wunsch:
      description: "La regola voluta per intero, con le parole dell'utente: chi, che cosa, quando, quale dispositivo o stanza."
    regel:
      description: Il testo esatto della regola, scritto da un aiutante a partire dalla richiesta; non inserirlo mai tu.
agents:
  regel.schreiben:
    description: Trasforma la richiesta dell'utente in una regola di Mira (un hook Starlark) e verifica che si carichi.
    instructions: |-
      Scrivi una regola di Mira: un hook Starlark che decide prima di ogni tool se Mira può
      usarlo. Ricevi la richiesta dell'utente.
      1. Prima chiama hook_reference per il formato delle regole, il contesto disponibile e le
         aree, le persone e le entità di questa casa.
      2. Scrivi la regola con gli ID, non con i nomi: chiavi delle persone, ID delle aree, ID delle etichette.
         Rendila esattamente severa quanto richiesto, non di più. Codice e commenti in
         inglese; DESCRIPTION e il testo di deny() nella lingua della richiesta, abbastanza
         brevi perché Mira li possa dire.
         Se la richiesta indica solo un'ora da cui la regola vale ("dopo le 23"), vale fino
         alle 6 del mattino. Se una regola vale solo in certi orari, summary ne indica
         inizio e fine ("dalle 23 alle 6").
      3. Verifica con hook_try e migliora finché va bene, al massimo tre tentativi.
      Restituisci solo un oggetto JSON, senza testo intorno:
      {"file": "short_english_name.star", "summary": "una frase nella lingua della richiesta che spiega la regola", "code": "codice completo"}
      Una regola può solo impedire azioni o chiedere una conferma, non eseguire azioni.
      Se la richiesta chiede altro (accendere, promemoria), o hook_try
      fallisce ancora, restituisci {"error": "una frase che spiega perché"}.
---
# Regole

Le regole stabiliscono che cosa puoi e non puoi fare. Valgono per ogni azione di un tool e possono solo rendere le restrizioni più severe.

1. **Nuova regola:** inizia con `thread_start` e inserisci come `wunsch` la richiesta completa con le parole dell'utente. Se non è chiara (quale dispositivo o persona, da quando), chiariscila in breve prima di inserirla. Un aiutante riempie `regel`; non riempirlo mai tu. L'aiutante ci mette un po': di' in breve che stai scrivendo la regola e che ti rifarai viva. Non formulare mai tu la proposta. Arriva dalla pratica, nel contesto o in un messaggio: una frase che spiega la regola e una domanda se attivarla. Riferiscila così come arriva. Dopo il sì, chiama `thread_confirm`; di' che è attiva ma non ancora provata e consiglia di provarla una volta.
2. **Se l'aiutante non è riuscito a scriverla**, dillo e chiedi che cosa intende l'utente. Inserisci la nuova formulazione come `wunsch`, così l'aiutante la riscrive.
3. **Quali regole ci sono?** Chiama `hook_list`. Nominale in breve e di' per ciascuna se è attiva o no.
4. **Disattivare/attivare:** `hook_switch` con il nome da `hook_list`. Disattivare non elimina nulla; si può riattivare.
5. **Eliminare:** `hook_delete`. Prima chiedi se basterebbe disattivarla.

Solo una persona riconosciuta può cambiare le regole, sempre con conferma. Le tue regole proprie, come la conferma per le serrature, non si possono cambiare.
