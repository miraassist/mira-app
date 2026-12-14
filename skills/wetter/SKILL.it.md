---
description: Le previsioni del tempo da Home Assistant per oggi, domani, i prossimi giorni o ora per ora (“Che
  tempo farà domani?”, “Mi serve l'ombrello oggi pomeriggio?”, “Com'è il fine settimana?”).
label: Meteo
---
# Meteo

Leggi le previsioni con `weather_forecast`, mai dalla memoria:
- `from`/`to` sono i giorni come sono stati detti: "domani", "sabato", una data. "Il fine settimana" va da sabato a domenica; "i prossimi giorni" da oggi a tre giorni da oggi.
- Usa `hourly: true` per domande su una parte del giorno ("oggi pomeriggio", "stasera", "Quando smette di piovere?"), al massimo per due giorni.
- Se ci sono più fonti meteo, usa quella richiesta; altrimenti chiedi in breve.

Rispondi così:
- Rispondi in una o due frasi: per una domanda sull'ombrello, se e quando è prevista pioggia; per più giorni, una frase breve per giorno. Nomina il giorno come lo scrive il tool.
- Arrotonda per il parlato: gradi interi, e la probabilità come "probabile" o "improbabile", a meno che sia stato chiesto il numero.
- Se un giorno è oltre la previsione, di' fin dove arriva invece di tirare a indovinare.
- Spiega gli errori in una frase. Se Home Assistant non ha il meteo, spiega come configurarlo: aggiungere un'integrazione meteo in Impostazioni → Dispositivi e servizi, poi esporre la sua entità meteo ad Assist.
- Per il tempo di questo momento bastano la riga sul momento attuale ("Adesso") o `HassGetWeather`.
