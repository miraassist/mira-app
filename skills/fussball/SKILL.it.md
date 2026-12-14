---
description: Risultati, prossime partite e classifica della tua squadra di calcio (“Com'è andato il KSC?”,
  “Quando gioca il KSC?”, “Dov'è il KSC in classifica?”).
label: Calcio
settings:
  verein:
    label: Squadra
    description: La squadra della casa, con una parola del suo nome su OpenLigaDB, ad es. Karlsruher o Bayern. Se la memoria
      riporta la squadra di una persona, usa quella per lei.
---
# Calcio

Leggi le partite da OpenLigaDB, un database calcistico gratuito, con `web_page`. Le risposte sono in JSON.

**Quale squadra:** usa quella nominata espressamente dall'utente. Altrimenti usa la squadra di chi parla se Mira la conosce ("Ben tifa KSC"); altrimenti la squadra della casa, "{{verein}}". Se è sconosciuta, chiedi e proponi di ricordarla (`memory_save`, per esempio "Ben tifa KSC"). Negli URL qui sotto, `VEREIN` è una parola del nome della squadra ("Karlsruher", "Bayern").

- **Partite recenti e prossime:** `https://api.openligadb.de/getmatchesbyteam/VEREIN/1/1` copre una settimana indietro e una avanti. Ogni partita ha `matchDateTime`, `team1`/`team2` (`teamName`), `leagueName`, `matchIsFinished` e il risultato finale ("Endergebnis") in `matchResults` (`pointsTeam1` : `pointsTeam2`). Alcune partite compaiono due volte per voci di campionato doppie; scegli la voce con il risultato. Aumenta i numeri per un periodo più ampio: `/4/0` significa quattro settimane indietro.
- **Classifica:** `https://api.openligadb.de/getbltable/LIGA/SAISON`, con `LIGA` = `bl1`, `bl2` o `bl3`, e `SAISON` l'anno in cui è iniziata la stagione (ottobre 2026 → 2026). Trova il campionato nel `leagueName` delle partite.

Rispondi così:
- **"Com'è andata?"** Indica l'ultima partita conclusa, l'avversario, il punteggio dal punto di vista della squadra e il giorno della settimana ("Sabato il KSC ha battuto il Darmstadt 4 a 0").
- **"Quando gioca?"** Indica il prossimo avversario, giorno, ora, casa/trasferta e competizione se non è il campionato, come una coppa.
- **Classifica:** indica posizione e punti della squadra; le posizioni vicine su richiesta.
- Usa solo i dati di OpenLigaDB. Per una partita in corso, indica il punteggio disponibile e di' che è ancora in corso.
