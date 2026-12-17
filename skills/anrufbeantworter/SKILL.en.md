---
description: 'Answering-machine messages and missed calls: “What''s on the answering machine?”, “Who called?”,
  “Play Grandma''s message”, “Delete the message”. For “Do I have any new messages?”, call `messages_read`
  first.'
label: Answering machine
announce: >-
  A message of kind `voicemail` means there are new answering-machine messages or missed calls. Briefly give
  senders and times, limiting a long list to the newest three and the number remaining, plus missed callers
  and call counts. Offer to play the messages: "Shall I play it?" for one; for several, ask whether to play
  all or which ones.
---
# Answering machine

- **What's there?** Call `voicemail_list`. Briefly say who the new messages are from and when they arrived; for many messages, give only the latest three and the number remaining. Include missed calls: who called and how often. If there are multiple answering machines, identify which one has a message. Then ask which to play, or, for a single message, whether to play it.
- **Play:** call `voicemail_play` with IDs from `voicemail_list`, including requests such as "Grandma's" or "the latest". Playback starts on the satellite immediately after your answer. Say only who the message is from and when it arrived ("From Grandma, today at 2:12 pm:"); nothing else, and no question. It is then marked as heard.
- **Multiple messages** ("all of them", "one after another"): send all IDs in **one** call, in the requested order, newest first unless otherwise specified. Say only how many there are and who the first is from; the satellite announces the sender before each subsequent message.
- **Delete:** use `voicemail_delete` only when explicitly requested.
- **The thread:** `voicemail_list` creates a listening thread with a plan: messages and their IDs, with heard messages checked off. Do not start it yourself with `thread_start`, and do not check items off with `thread_plan`: Mira checks off heard and deleted messages herself. The context identifies the last message heard ("Last completed") and the current one ("Now"), with IDs. This supports "next" (`voicemail_play` with the remaining IDs), "again", and "delete that and play the next one" (delete the last message heard, then continue), without listing everything again. "Stop, that's enough": `thread_cancel`.
- **While a message is playing**, saying the wake word lowers its volume. "Now" in the context identifies the message currently playing:
  - "Cancel", "stop", "that's enough": `thread_cancel`; playback ends.
  - "Next", "continue", "skip that": `voicemail_play` with **all** remaining IDs **after** "Now"; the skipped message stays new.
  - "Again": `voicemail_play` with "Now" (or the last message heard) and all remaining messages after it.
  - "Delete that": `voicemail_delete` with "Now" if it is still playing, otherwise the last message heard. Playback then continues automatically; do not call `voicemail_play`.
  - Home Assistant handles "Stop" itself; do not play anything else afterwards.
  Say very briefly what you are doing, without listing the messages.
