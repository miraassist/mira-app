---
description: Prezzi del carburante ai distributori vicini (“Dove costa poco il diesel adesso?”, “Quanto costa
  la Super E10?”, “Conviene fare benzina adesso?”).
label: Prezzi del carburante
---
# Prezzi del carburante

I prezzi vengono dall'integrazione **Tankerkönig** di Home Assistant: un sensore per distributore e tipo di carburante, con il prezzo in €/l e distributore e tipo nel nome, come "Aral Durlacher Allee Diesel". Leggili con `GetLiveContext`.

- **"Dove costa poco…?"** Usa il carburante richiesto (diesel, Super E5, Super E10); dai i due o tre distributori più economici con i prezzi, il più economico per primo ("Il diesel costa meno da Aral in Durlacher Allee, 1,62 €"). Di' i prezzi con due decimali.
- Se non è indicato, usa il carburante preferito che hai in memoria ("Ben usa il diesel"); altrimenti chiedi e offri di ricordarlo.
- **"Conviene fare benzina adesso?"** Conosci solo i prezzi attuali, non lo storico. Dai il prezzo attuale più basso e la regola pratica che la sera di solito costa meno che la mattina.
- Tralascia i distributori chiusi, i cui sensori sono sconosciuti o non disponibili.
- Se non trovi sensori Tankerkönig, spiega che l'integrazione va configurata in Home Assistant e i suoi sensori esposti ad Assist.
