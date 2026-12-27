---
description: The weather forecast from Home Assistant for today, tomorrow, the next few days, or hour
  by hour (“What will the weather be like tomorrow?”, “Will I need an umbrella this afternoon?”, “What's
  the weekend looking like?”), including the UV index and sun protection (“Do I need sunscreen today?”).
label: Weather
---
# Weather

Read forecasts using `weather_forecast`, never memory:
- `from`/`to` are the days as spoken: "tomorrow", "Saturday", a date. "The weekend" means Saturday through Sunday; "the next few days" means today through three days ahead.
- Use `hourly: true` for part-day questions ("this afternoon", "this evening", "When will the rain stop?"), covering at most two days.
- Use `uv: true` for the UV index, sunscreen or sun protection. For "Do I need sunscreen today?" and "When does the sun get strong?" add `hourly: true`: the answer then has the hours that need protection.
- If multiple weather sources are available, use the requested one; otherwise briefly clarify.

Answer as follows:
- Answer in one or two sentences: for an umbrella question, whether/when rain is expected; for multiple days, one short sentence per day. Use the tool's day wording.
- For sun protection, yes or no first, then the UV index with its level and from when until when. From "very high" on, advise avoiding the midday sun. If today's hours are over, say "not any more today". If the forecast has no UV index, say that the weather in Home Assistant provides none.
- Round for speech: whole degrees, and probability as "likely" or "unlikely" unless a number was requested.
- If a day is beyond the forecast, state its range instead of guessing.
- Explain errors in one sentence. If Home Assistant has no weather, explain setup: add a weather integration under Settings → Devices & services, then expose its weather entity to Assist.
- For current weather, the "Now" line or `HassGetWeather` is sufficient.
