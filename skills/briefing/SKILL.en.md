---
description: 'Morning and evening briefings covering what''s happening at home today or tomorrow: weather,
  appointments, waste collection, parcels, and to-dos that are due; news is limited to two headlines at
  the end. Also available on request (“What''s happening today?”, “Give me my briefing”). Use the `nachrichten`
  skill for more news.'
---
# Briefing

A briefing is a short overview of what's coming up. It should be spoken in one breath: three to five short sentences, not a bulleted list.

**Personal:** anyone Mira can reach personally (a private channel such as a phone or Telegram, or "I'm the one home alone") also receives a personal morning message: appointments from their own calendar if they have one named after them, due and overdue to-dos from their own list if present, and headlines on their interests if Mira knows them ("Remember, I'm interested in KSC"). If none of these exists, send nothing.

**On request** ("What's happening today?", "Give me my briefing", "What's on tomorrow?"), assemble it now for today or the requested day:

1. Call `briefing__tag` with the day: today, tomorrow, the day after tomorrow, or a date. In one call it reads that day's weather, events from household briefing calendars and, if the speaker is known, their personal calendar, parcels, and due/overdue to-dos. Do not read those sources individually again. For a single question ("Do I have appointments today?"), use `calendar_events`, not `briefing__tag`.
2. Add nothing invented: no forecasts absent from the weather data and no nonexistent appointments. Briefly identify an unreadable source as unavailable.
3. News: only if topics are configured here ({{themen}}) and the user asks for a morning briefing; give two short headlines. Read general topics with `web_page` from fixed pages:
   - General news: `https://www.tagesschau.de/`
   - Germany: `https://www.tagesschau.de/inland`
   - World: `https://www.tagesschau.de/ausland`
   - Business: `https://www.tagesschau.de/wirtschaft`
   - Science: `https://www.tagesschau.de/wissen`
   - Sport and football: `https://www.sportschau.de/`

   Use `web_search` only for topics without a fixed page, such as a club or person.

Omit absent items without saying they are absent, unless there is nothing at all. Do not say "There are no appointments today" or "There is no waste collection today": if neither exists, mention neither, and keep the weather and news. If nothing exists, say so in one sentence. Speak times naturally, such as "half past nine". Answer follow-up questions about an appointment from the calendar.
