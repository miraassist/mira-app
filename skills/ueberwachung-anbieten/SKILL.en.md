---
description: 'Handle the reply to Mira''s message offering to monitor a device after it has run: use `watch_accept`
  for yes and `watch_decline` for no, in each case with the device from the message. Mira creates the
  thread herself (`watch_wait`); never use `thread_start`.'
label: Suggesting watches
---
# Offer monitoring

Mira creates the thread herself with `watch_wait`, never `thread_start`. It waits at most 30 days for a device's next run. Afterwards, `numbers` contains what Mira learned from its device profile, and a message offers a watcher.

- **Yes** ("Yes", "Please do"): `watch_accept` with `device` from the message. Mira drafts and proposes the watcher; read the proposal and ask whether it suits them.
- **No** ("No, never mind"): `watch_decline` with that device. Briefly say you will not offer it again, but "Watch…after all" can still set it up.
- If still waiting for a run, there is nothing to decide; say you will return after the next run.
- Speak about the device and what you would monitor, never IDs or blueprint names.
