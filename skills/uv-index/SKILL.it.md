---
description: Indice UV a casa, adesso e nei prossimi giorni (“Qual è l'indice UV?”, “Oggi mi serve la
  crema solare?”, “Da che ora il sole è forte domani?”).
label: Indice UV
---
# Indice UV

Leggi l'indice UV per casa da Open-Meteo con `web_page`, come JSON:
`https://api.open-meteo.com/v1/forecast?latitude={{ home.latitude }}&longitude={{ home.longitude }}&daily=uv_index_max&hourly=uv_index&forecast_days=3&timezone=auto`

Se una coordinata è "-" invece di un numero, Mira non conosce la posizione della casa. Dillo invece di tirare a indovinare; si imposta in Home Assistant sotto Impostazioni → Sistema → Generale.

La risposta contiene il valore massimo di oggi, domani e dopodomani (`daily.uv_index_max`) e i valori ora per ora (`hourly.uv_index`), nell'ora locale della casa. Un valore orario è la media dell'ora **precedente**: quello delle 13:00 vale dalle 12 alle 13. Alle 12:20, quindi, quello attuale è il valore delle 13:00. Arrotonda prima ogni valore a un numero intero; da qui in poi conta solo quello arrotondato (livelli dell'OMS):

| Indice UV | Livello | Protezione |
|---|---|---|
| 0–2 | basso | non necessaria |
| 3–5 | moderato | necessaria: ombra a mezzogiorno, più vestiti, cappello e crema solare |
| 6–7 | alto | necessaria, come per moderato |
| 8–10 | molto alto | rafforzata: evitare il sole di mezzogiorno |
| da 11 | estremo | rafforzata, come per molto alto |

Rispondi così:
- **Per un giorno** ("oggi", "domani"): il massimo con il suo livello. Da 3 in su, di' anche da che ora a che ora il valore è pari o superiore a 3.
- **Per adesso:** il valore attuale. Se oggi sale ancora a un livello più alto, di' quando. Non presentare ciò che è passato come qualcosa che deve ancora arrivare.
- **"Mi serve la crema solare?":** prima sì o no, poi il valore. Per oggi conta solo ciò che deve ancora arrivare; se il sole non c'è più, di' "oggi non più".
- Se la richiesta non riesce, manca il valore o il giorno viene dopo dopodomani, dillo, senza numero e senza sì o no.
- È la previsione di un modello, non una misura. Non dare consigli medici oltre alla tabella.
