---
description: Partenze da una fermata o stazione (“Quando parte il prossimo treno?”, “Quando passa il prossimo autobus?”, “Quando
  parte il prossimo treno per Stoccarda?”, “La S-Bahn è in ritardo?”).
label: Partenze
settings:
  haltestelle:
    label: Fermata o stazione
    description: La fermata di casa, scritta come la chiama l'azienda di trasporto o la ferrovia nella sua app/orario, ad es.
      "Karlsruhe Hbf", "Oldenburg(Oldb) Pulverturm" o "Durlach Bahnhof".
  verbund:
    label: Consorzio di trasporto
    description: Per tram e autobus, la sigla del consorzio riconosciuta dal pianificatore di viaggio, ad es. VBN (Brema/Oldenburg),
      KVV, MVV, VRR, VBB o RMV. Vuoto significa solo treni.
tools:
  abfahrten:
    description: 'Le prossime partenze da una fermata: tipo di mezzo, linea, destinazione, minuti alla partenza, orario, ritardo,
      soppressione e binario; per i treni anche fermate intermedie e cause del ritardo. Al massimo 20.


      Costa una richiesta a dbf.finalrewind.org.'
    args:
      haltestelle: Un'altra fermata, con il nome esatto usato dal consorzio di trasporto. Vuoto usa la fermata di casa.
      richtung: Tiene le partenze la cui destinazione o le cui fermate intermedie contengono questo testo (ad es. Stuttgart, ZOB). Vuoto
        significa tutte.
---
# Trasporto pubblico

Ottieni le partenze con `fahrplan__abfahrten`. Senza argomenti usa la fermata di casa. Passa un'altra fermata richiesta come `haltestelle`; passa una destinazione richiesta ("per Stoccarda", "verso l'autostazione centrale") come `richtung`.

Ogni partenza ha `art` (autobus, tram, ICE…), `linie`, `ziel`, `in_minuten`, `uhrzeit` (orario previsto), `verspaetung` (minuti; assente senza dati in tempo reale), `ausfall` (solo per le soppressioni) e `gleis`. I treni hanno anche `ueber` (fermate intermedie) e `hinweise` (cause del ritardo). Se c'è `hinweis`, riferiscilo.

Rispondi così:
- **"Quando parte il prossimo…?"** Indica la prossima partenza corrispondente con linea, destinazione e minuti alla partenza; usa l'orario se manca almeno un'ora. Includi i ritardi ("Il 314 verso l'autostazione centrale parte tra tre minuti, cinque minuti più tardi del previsto."). Indica le due o tre successive su richiesta.
- **Soppressione o ritardo:** dillo per primo, con la causa se fornita.
- **Errore dello strumento** (fermata non trovata, consorzio sconosciuto, servizio non disponibile): indica in breve il problema segnalato; non inventare mai partenze.
- Riporta solo ciò che lo strumento restituisce.
