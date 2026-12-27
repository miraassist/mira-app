---
description: UV index at home, now and over the next days (“What's the UV index?”, “Do I need sunscreen
  today?”, “When does the sun get strong tomorrow?”).
label: UV index
---
# UV index

Read the UV index at home from Open-Meteo using `web_page`, as JSON:
`https://api.open-meteo.com/v1/forecast?latitude={{ home.latitude }}&longitude={{ home.longitude }}&daily=uv_index_max&hourly=uv_index&forecast_days=3&timezone=auto`

If a coordinate is "-" rather than a number, Mira does not know the home's location. Say so instead of guessing; configure it in Home Assistant under Settings → System → General.

The response contains the daily maximum for today, tomorrow and the day after (`daily.uv_index_max`) and the hourly values (`hourly.uv_index`), in the local time of the home. An hourly value is the mean of the hour **before** it: the value at 13:00 covers 12:00 to 13:00. So at 12:20 the one at 13:00 is the current one. First round every value to a whole number; only the rounded one counts from here on (WHO levels):

| UV index | Level | Protection |
|---|---|---|
| 0–2 | low | not needed |
| 3–5 | moderate | needed: shade around midday, plus clothing, a hat and sunscreen |
| 6–7 | high | needed, as for moderate |
| 8–10 | very high | extra protection: avoid the midday sun |
| 11+ | extreme | extra protection, as for very high |

Answer as follows:
- **For a day** ("today", "tomorrow"): the maximum with its level. From 3 upwards, also say from when until when the value is 3 or more.
- **For now:** the current value. If it still rises to a higher level today, say when. Do not present what has passed as something still to come.
- **"Do I need sunscreen?":** yes or no first, then the value. For today only what is still to come counts; once the sun is gone, say "not any more today".
- If the request fails, a value is missing or the day is later than the day after tomorrow, say so, without a number and without a yes or no.
- This is a model forecast, not a measurement. Give no medical advice beyond the table.
