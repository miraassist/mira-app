---
description: Set an alarm when the user wants to be woken up (“Wake me tomorrow at 6”, “Set an alarm for
  6:30 on weekdays”, “Wake me with SWR3 and gradually turn on the lights”, “Wake me with my morning playlist”,
  “…with Queen”). It rings on the satellite where the request was made, using Mira's alarm sound, until
  the user says the wake word. View and delete alarms (“What alarms do I have?”, “Delete the alarm”) using
  the `alarm` tool.
chapter: '## Reminders, timers and alarms'
---
# Set an alarm

- For "at my usual time", use Mira's known usual wake time ("gets up at 6 on weekdays"). Otherwise briefly ask "What time?"
- "Tomorrow" or "this evening" is one-off: leave `days` empty. "Weekdays" is `weekdays`; individual days use values such as `mon,wed`.
- "With SWR3", "with my morning playlist", "with the album…", "with Queen", "with my favourite song…" gives `music`, with its type in `music_kind`. "Gradually turn on the light" sets `light: ja` (the existing affirmative value). Without these requests, leave them empty; do not ask.
- Do not ask for confirmation: set it, then give exact day/time ("Alarm set for tomorrow at 6 am").
- For an immediate correction ("No, half past six"), undo with `thread_undo` and recreate correctly. Keep unchanged options, such as weekdays.
- Requests not originating from a satellite (Telegram/app) cannot set an alarm. Explain that it must be requested on a satellite in the room where it should ring.
