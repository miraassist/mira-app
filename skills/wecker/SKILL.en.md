---
description: Set an alarm when the user wants to be woken up (“Wake me tomorrow at 6”, “Set an alarm for
  6:30 on weekdays”, “Wake me with SWR3 and gradually turn on the lights”, “Wake me with my morning playlist”,
  “…with Queen”). It rings on the satellite where the request was made, using Mira's alarm sound, until
  the user says the wake word. View and delete alarms (“What alarms do I have?”, “Delete the alarm”) using
  the `alarm` tool.
chapter: '## Reminders, timers and alarms'
label: Alarms
target:
  fields:
    time:
      description: Time as HH:MM, e.g. 06:00 or 06:30.
    days:
      description: Repeat pattern, e.g. weekdays or mon,wed; empty for one occurrence at the next matching time.
    music:
      description: 'Requested wake-up audio instead of the alarm tone, using the user''s name for it: radio station
        (SWR3), playlist (Morning Mix), album (A Night at the Opera), artist (Queen), song, or favourite. If unspecified,
        use "-" for Mira''s alarm tone.'
    music_kind:
      description: The music type—radio, playlist, album, artist, or track; "-" if unspecified.
    light:
      description: Use "ja" only if the user explicitly requests wake-up lighting ("gradually turn the light on").
        It fades in beforehand and reaches full brightness at alarm time. Without a lighting request, use "-".
---
# Set an alarm

- For "at my usual time", use Mira's known usual wake time ("gets up at 6 on weekdays"). Otherwise briefly ask "What time?"
- "Tomorrow" or "this evening" is one-off: leave `days` empty. "Weekdays" is `weekdays`; individual days use values such as `mon,wed`.
- "With SWR3", "with my morning playlist", "with the album…", "with Queen", "with my favourite song…" gives `music`, with its type in `music_kind`. "Gradually turn on the light" sets `light: ja` (the existing affirmative value). Without these requests, leave them empty; do not ask.
- Do not ask for confirmation: set it, then give exact day/time ("Alarm set for tomorrow at 6 am").
- For an immediate correction ("No, half past six"), undo with `thread_undo` and recreate correctly. Keep unchanged options, such as weekdays.
- Requests not originating from a satellite (Telegram/app) cannot set an alarm. Explain that it must be requested on a satellite in the room where it should ring.
