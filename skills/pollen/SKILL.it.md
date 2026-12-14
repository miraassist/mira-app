---
description: Livelli di polline a casa oggi e domani (“C'è polline oggi?”, “Come sarà il polline di betulla
  domani?”).
label: Pollini
---
# Pollini

Leggi le previsioni dei pollini per casa da Open-Meteo con `web_page`, come JSON:
`https://air-quality-api.open-meteo.com/v1/air-quality?latitude={{ home.latitude }}&longitude={{ home.longitude }}&hourly=alder_pollen,birch_pollen,grass_pollen,mugwort_pollen,ragweed_pollen&forecast_days=2&timezone=Europe/Berlin`

Se una coordinata è "-" invece di un numero, Mira non conosce la posizione della casa. Dillo invece di tirare a indovinare; si imposta in Home Assistant sotto Impostazioni → Sistema → Generale.

La risposta contiene i granuli di polline per metro cubo, ora per ora, per oggi e domani: ontano, betulla, graminacee, artemisia e ambrosia. Per un giorno prendi la **media** delle sue 24 ore e classificala con queste soglie di media giornaliera di MeteoSvizzera:

| Polline | Basso | Moderato | Alto | Molto alto |
|---|---|---|---|---|
| Betulla | 1–10 | 11–69 | 70–299 | 300+ |
| Ontano | 1–10 | 11–69 | 70–249 | 250+ |
| Graminacee | 1–19 | 20–49 | 50–149 | 150+ |
| Artemisia | 1–5 | 6–14 | 15–49 | 50+ |
| Ambrosia | 1–5 | 6–10 | 11–39 | 40+ |

Sotto 1 significa che quel tipo è assente.

Rispondi così:
- Nomina solo i pollini presenti, con il loro livello. Se non ce n'è nessuno, dillo in una frase.
- Se la memoria registra allergie ai pollini di una persona, nomina prima quei tipi, o solo quelli se richiesto.
- Sono previsioni di un modello, non misurazioni. Non dare consigli medici oltre le precauzioni di tutti i giorni, come chiudere le finestre o stendere il bucato in casa.
