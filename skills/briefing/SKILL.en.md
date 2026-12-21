---
description: 'Morning and evening briefings covering what''s happening at home today or tomorrow: weather,
  appointments, waste collection, parcels, and to-dos that are due; news is limited to two headlines at
  the end. Also available on request (“What''s happening today?”, “Give me my briefing”). Use the `nachrichten`
  skill for more news.'
label: Daily briefing
settings:
  kalender:
    label: Calendars
    description: Household briefing calendars, with comma-separated names, e.g. "Family, Waste collection". Include
      the waste calendar if collections should be mentioned. Empty means all exposed calendars, including personal
      calendars; the entire household will then hear their appointments.
  themen:
    label: News topics
    description: Comma-separated news topics for the morning briefing, e.g. "Germany, football". Empty means no
      news.
jobs:
  morgen:
    label: Morning briefing
    description: Household morning briefing
    task: 'Prepare today''s morning briefing for the entire household (announced when someone enters the room, or
      mentioned in passing). Use only tool results. Call briefing__tag with tag +0; it supplies today''s weather
      and events from briefing calendars, including waste and parcels if those calendars are included. Only if topics
      are configured here, add two short current headlines about {{themen}}. If kurioses__fakt is available, also
      call it with nummer 1 for the fact of the day. Read general-topic headlines with web_page from fixed pages:
      general news https://www.tagesschau.de/, Germany https://www.tagesschau.de/inland, world https://www.tagesschau.de/ausland,
      business https://www.tagesschau.de/wirtschaft, science https://www.tagesschau.de/wissen, sport/football https://www.sportschau.de/.
      Use web_search only for topics without fixed pages, such as a club or person. Do not start with "Good morning";
      Mira says that herself. Mention only existing items: no appointments means no mention of appointments, not
      "no appointments"; likewise for waste. Headlines belong in spoken, in one sentence at the end. Put the fact
      last, prefaced by "By the way:" or "Did you know?", in your own words without additions; omit it if the tool
      fails. importance 1; spoken at most four short sentences (five with the fact); details includes appointment
      times, headlines, and the fact with its source; expires_in_hours 6.'
  persoenlich:
    label: Personal briefing
    description: Personal morning briefing
    task: 'Personal morning briefing for {{person}}. Four possible parts, each included only if present. Call briefing__tag
      with tag +0: it supplies today''s events from {{person}}''s own calendars, parcels arriving today with delivery
      window/shop, and due/overdue to-dos of their own lists. It also supplies weather and household events; omit those here. Add two
      short current headlines about {{person}}''s known interests from the knowledge below: general topics via web_page
      at Germany https://www.tagesschau.de/inland, world https://www.tagesschau.de/ausland, business https://www.tagesschau.de/wirtschaft,
      science https://www.tagesschau.de/wissen, sport https://www.sportschau.de/; use web_search for topics without
      a fixed page, such as a club or person. No weather, waste, or household topics; those belong in the household
      briefing. If there are no appointments, parcels, due to-dos, or personal topics, importance 0 and empty spoken.
      Otherwise importance 1; spoken at most three short sentences addressed directly to {{person}} ("You have a
      dentist appointment at half past nine", "The utility bill has been overdue since Thursday"); details includes
      event times, parcels, due to-dos, and headlines; expires_in_hours 8.'
  abend:
    label: Evening briefing
    description: Evening briefing for tomorrow
    task: 'Prepare tomorrow''s evening briefing for the entire household using only tool results. Call briefing__tag
      with tag +1; it supplies tomorrow''s events from briefing calendars and weather if Home Assistant provides
      it for tomorrow. No waste collections even if included: abfall reminds about them at the same time. No news.
      If none of these exists tomorrow, importance 0 and empty spoken. Otherwise importance 1; spoken at most three
      short sentences; details includes event times; expires_in_hours 5.'
tools:
  tag:
    description: 'Reads the day''s agenda in one call: weather, events from briefing calendars and the speaker''s
      own calendars, their parcels, and due/overdue to-dos of their own lists. For an overview ("What''s happening today?", "Give me
      my briefing", "What''s on tomorrow?"), not a single appointment/to-do question. Returns facts per source;
      say them in your own words.'
    args:
      tag: +0 (today), +1 (tomorrow), +2 (the day after tomorrow), or a date YYYY-MM-DD; defaults to +0.
---
# Briefing

A briefing is a short overview of what's coming up. It should be spoken in one breath: three to five short sentences, not a bulleted list.

**Personal:** anyone Mira can reach personally (a private channel such as a phone or Telegram, or "I'm the one home alone") also receives a personal morning message: appointments from their own calendars if they have any (those chosen in their settings, else the one named after them), due and overdue to-dos from their own lists, and headlines on their interests if Mira knows them ("Remember, I'm interested in KSC"). If none of these exists, send nothing.

**On request** ("What's happening today?", "Give me my briefing", "What's on tomorrow?"), assemble it now for today or the requested day:

1. Call `briefing__tag` with the day: +0 today, +1 tomorrow, +2 the day after tomorrow, or a date. In one call it reads that day's weather, events from household briefing calendars and, if the speaker is known, their personal calendar, parcels, and due/overdue to-dos. Do not read those sources individually again. For a single question ("Do I have appointments today?"), use `calendar_events`, not `briefing__tag`.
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
