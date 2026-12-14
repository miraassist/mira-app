---
description: 'Tieni d''occhio un volo: quando atterra, se è in ritardo, e un messaggio quando è
  atterrato (“Quando atterra LH 123?”, “Tieni d''occhio il volo della nonna, LH 123”, “Il volo da Bruxelles è
  già atterrato?”). Richiede l''integrazione Flightradar24 in Home Assistant, installata tramite HACS.'
label: Voli
automations:
  gelandet:
    alias: 'Mira: volo seguito atterrato'
    inputs:
      message: Il volo {nummer} da {von} è atterrato a {nach}.
scripts:
  abfrage:
    alias: Mira Volo
    description: Segue un volo tramite Flightradar24, ne riporta lo stato o smette di seguirlo. I campi sono aktion
      (verfolgen, stand, vergessen) e flugnummer.
---
# Voli

Segui i voli con `flug__abfrage` (lo script "Mira Flug" in Home Assistant, creato da Mira in automatico). Accetta `aktion` e `flugnummer` e restituisce i voli seguiti con `von`, `nach`, `stand` (`no_data`: ancora nessun dato, `scheduled`: non ancora partito, `airborne`: in volo, `landed`: atterrato), `abflug_geplant`, `abflug`, `ankunft_geplant`, `ankunft_erwartet`, `verspaetung_minuten`, `ankunft` e `terminal`. Un orario arriva come giorni da oggi e ora: "+0 20:15" è oggi alle 20:15, "+1 06:40" domani alle 06:40, "-1 23:10" ieri; dillo a parole ("oggi alle 20:15", "domani mattina alle 6:40"). Restituisce anche `verfolgt` (se il numero indicato ora è seguito) e `schon_gelandet` (se era già atterrato quando è stato chiesto di seguirlo).

Usa i numeri di volo in maiuscolo e senza spazi: "LH 123" → `LH123`.

- **Seguire** ("Tieni d'occhio il volo della nonna, LH 123", oppure "Quando atterra LH 123?" se non è già seguito): `aktion: verfolgen`. Se `schon_gelandet` è true, il volo è già atterrato e non viene seguito. Indica sempre l'arrivo effettivo (`ankunft`), il terminal e il ritardo o l'anticipo (`verspaetung_minuten`), e di' che non arriverà nessun altro messaggio di arrivo ("LH 1962 è già atterrato alle 19:49, con cinque minuti di anticipo, Terminal 1."). Altrimenti, se `verfolgt` è false, Flightradar24 al momento non riconosce il numero: dillo e chiedi se è giusto. Se è true, di' che avviserai quando atterra e indica il suo stato.
- **Stato** ("Quando atterra?", "È in ritardo?", "Quali voli stai seguendo?"): `aktion: stand`, con il numero di volo o vuoto per tutti. Indica la tratta restituita, lo stato e l'arrivo previsto (`ankunft_erwartet`). Nomina sempre un ritardo superiore a cinque minuti, anche senza che te lo chiedano ("16 minuti di ritardo"); sotto -5, di' che è in anticipo. Dopo l'atterraggio, indica l'arrivo effettivo (`ankunft`) e il terminal.
- **Dimenticare** ("Puoi dimenticare quel volo", anche "E anche LH 456" dopo averne dimenticato un altro): `aktion: vergessen`. Di' chiaramente che hai smesso di seguirlo ("Non sto più seguendo LH 123"), mai che lo stai seguendo.

Flightradar24 individua per un numero il volo in corso o il prossimo previsto; non si può indicare una data. "Ancora nessun dato" significa che gli orari non sono ancora disponibili; di' che compariranno più vicino alla partenza. Fornisce i terminal, non i gate.

Usa solo gli orari restituiti dallo script; non calcolarne né indovinarne altri. Se lo strumento manca o dà errore, spiega che serve l'integrazione Flightradar24 di Home Assistant, come descritto nella guida di Mira. Mira crea lo script all'avvio.

Quando un volo seguito atterra, la casa riceve automaticamente un messaggio e il volo non viene più seguito. Rispondi alle domande successive con le informazioni sull'atterraggio di quel messaggio.
