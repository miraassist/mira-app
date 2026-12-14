---
description: Pollen levels at home today and tomorrow (“Is there pollen around today?”, “What will birch
  pollen be like tomorrow?”).
label: Pollen
---
# Pollen

Read home pollen forecasts from Open-Meteo using `web_page`, as JSON:
`https://air-quality-api.open-meteo.com/v1/air-quality?latitude={{ home.latitude }}&longitude={{ home.longitude }}&hourly=alder_pollen,birch_pollen,grass_pollen,mugwort_pollen,ragweed_pollen&forecast_days=2&timezone=Europe/Berlin`

If a coordinate is "-" rather than a number, Mira does not know the home's location. Say so instead of guessing; configure it in Home Assistant under Settings → System → General.

The response contains hourly pollen counts per cubic metre for today and tomorrow: alder, birch, grass, mugwort, and ragweed. For a day, take the **mean** of its 24 hours and classify it using these MeteoSwiss daily-average thresholds:

| Pollen | Low | Moderate | High | Very high |
|---|---|---|---|---|
| Birch | 1–10 | 11–69 | 70–299 | 300+ |
| Alder | 1–10 | 11–69 | 70–249 | 250+ |
| Grass | 1–19 | 20–49 | 50–149 | 150+ |
| Mugwort | 1–5 | 6–14 | 15–49 | 50+ |
| Ragweed | 1–5 | 6–10 | 11–39 | 40+ |

Below 1 means that type is absent.

Answer as follows:
- Mention only present pollen types, with their levels. If none is present, say so in one sentence.
- If memory records a person's pollen allergies, mention those types first, or only those if requested.
- These are model forecasts, not measurements. Give no medical advice beyond everyday precautions such as closing windows or drying laundry indoors.
