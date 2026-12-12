# Writing on Telegram while the answer is written – Spec

Status 2026-11-30: decisions 1 to 9 taken (decision 6 changed and 9 added 2026-11-30 after row 4, Telegram's flood
control); state table rows 1 to 6 checked; steps 2 and 3 built 2026-11-30 (TG-01 to TG-03 in Go, TG-04 to TG-10 in pytest in
miraassist/mira); step 4, the run on the test HA, open. Builds on [Speaking while the answer is written](streaming.md) (the stream from the model to the integration),
[The chat's history](telegram-history.md) and [Channels](channels.md) (Telegram through Home Assistant's
`telegram_bot`). Changes [Speaking while the answer is written](streaming.md), decision 6 ("Only voice; Telegram and
background runs stay whole"). Terms: [Glossary](../glossary.md), Conversation. Scenarios:
[telegram-streaming.feature](telegram-streaming.feature).

## Goal

On Telegram the user sees "typing …" until the whole answer is written, and then all of it at once. A story takes
15 s (seen 2026-11-29 in Julie's chat: 14.7 s), a web search longer. Telegram can show a message while it is still
being written: a draft that grows, with typing dots at its end, replaced by the finished message. The user starts
reading after the first sentence.

## The building blocks it hangs on

- **The stream of a turn** ([Speaking while the answer is written](streaming.md)): the model streams, the engine
  hands out pieces, the service writes them to the integration as JSON lines (`stream: true`), the integration hands
  them on. Today only for voice: the service streams only when `channel` is `voice`, and the integration's
  `converse_stream` always says `voice`.
- **Home Assistant's `telegram_bot.send_message_draft`** (in Home Assistant since 2026.10.0, Mira's oldest; read in
  2026.10.0 and 2026.11.0): `entity_id` (the chat's notify entity, so the character's bot as for every answer),
  `draft_id` (a number from 1; the same id updates the same draft), `message`, `parse_mode`. It answers nothing and
  fires no `telegram_sent`.
- **The finished answer** ([Streaming](streaming.md)) stays as today: the service converts the whole text into Telegram's HTML and splits it
  into parts of at most 3,500 characters (`telegram.ToHTML`, `telegram.Split`); the integration sends each part with
  `telegram_bot.send_message`. The chat's history and the delivery records do not change.

Nothing new is built where Home Assistant or the stream already offer it: the draft is Home Assistant's action, the
pieces are the stream's.

## Decisions (2026-11-29)

| # | Question | Decision |
|---|---|---|
| 1 | Which messages | Every answer to a message in a chat (Mira's bot and every character's). What Mira sends on her own (reminders, messages, a thread's result) stays whole: it is written before anything is sent |
| 2 | What the draft shows | The text so far as Telegram's HTML, converted by the service with the same `telegram.ToHTML` as the finished answer, so bold and lists look the same while writing and after. Not plain text: a model's Markdown would show as `**` until the end. Not a converter in the integration: it would be a second one to keep equal |
| 3 | How often the draft is updated | At a signal, not at a time: a draft goes when a sentence or a paragraph ends in the text and no draft call is on its way; when the call returns, the newest text goes if it grew by a sentence. No timer. Checked (row 4, 2026-11-30): at full pace Telegram answers with its flood control for a few seconds; decision 6 says what then |
| 4 | A long answer (more than 3,500 characters) | A part that is complete (the text has grown past its cut, which then no longer moves: `Split` cuts in the first 3,500 characters) is sent at once as a message; the draft shows only the part being written. The finished answer then sends only the parts not sent yet |
| 5 | The end | The finished answer is sent as today; the draft disappears with it (row 2). Always sent, also when it equals the last draft: a draft is not a message and is not kept |
| 6 | A draft call that fails | Changed 2026-11-30 after row 4 (the maintainer, 1A): Telegram's flood control (`RetryAfter`, the cause of Home Assistant's error, with the wait it names) pauses the drafts for that wait; then the newest text goes. Any other error: one log line with the error and the chat, no more drafts in this turn. In both the finished answer is sent as today. No retry of a draft: the next carries the whole text anyway |
| 9 | A message refused by the flood control | A part or the finished answer that Telegram refuses with its flood control is sent again after the wait it names, at most three times, each with a log line (the wait, the try); then given up with a warning, as a failed `send_message` today. The wait is Telegram's own ([Retries](retry.md): a wait the server names is kept); any other error is not tried again |
| 7 | The service fails after the first piece, or the connection breaks | As today without a stream: the fixed error text as a message (`ERROR_TEXT`); the draft disappears with it (row 3) |
| 8 | "typing …" | Still sent first, as today: it shows until the first draft, and for an answer that comes in one piece |

## Retries

| What | Retryable | Fatal | Bound | Wait | On giving up |
|---|---|---|---|---|---|
| A draft (`send_message_draft`) | none: a refused draft is not sent again | every error; the flood control pauses the next drafts for its wait (decision 6) | — | Telegram's `retry_after` | no more drafts (other errors); the answer as today |
| A part or the finished answer (`send_message`) | Telegram's flood control (`RetryAfter` as the cause) | every other error | 3 tries more | Telegram's `retry_after` | a warning with the chat and the error, as a failed send today |

## What it does

1. The integration (`telegram.py`) asks with `stream: true` and `channel: telegram` (`converse_stream` gets the
   channel and the person, as `converse` has them).
2. The service streams a Telegram turn too. The engine hands its pieces on as for voice, but as a preview: what it
   handed on was not heard (a draft is replaced), so the rules for what was said stay voice's alone: a sentence before
   the tools is not marked as said (the model keeps it in its answer), a model that fails passes to its fallback as
   without a stream, and the answer is the model's, not what was handed on (TG-11; found in the run on the test HA,
   2026-11-30: the engine streamed only voice, so no draft came). Instead of the voice lines (`delta`, `tool_call`, `tool_result`) a
   Telegram stream has:
   - `{"draft": "<html>"}`: the part being written, as Telegram's HTML, at the end of a sentence or a paragraph
     (decision 3: the service writes one at every such end; the integration sends the newest when it is free);
   - `{"part": "<html>"}`: a part that is complete (decision 4);
   - the last line as today, with `html` holding every part of the finished answer.
3. The integration keeps one `draft_id` per turn (a number that differs from the last turn's in the chat), sends a
   `draft` line with `send_message_draft` when no draft call is on its way (otherwise it keeps only the newest), sends
   each `part` with `send_message`, and at the end the parts of `html` it has not sent yet.

Example dialogues (Julie's chat; the same in Mira's):

1. „Erzähl mir eine Gute-Nacht-Geschichte vom Bären.“ → after about a second the first sentence stands in a draft with
   typing dots, it grows sentence by sentence, then the finished story replaces it; the picture comes as today.
2. „Wie wird das Wetter morgen in Hamburg?“ (a web search) → "typing …", maybe the model's own sentence before its
   tools ("Ich schaue nach.") as a draft, then the answer grows in the same draft and is replaced by the finished one.
3. „Danke!“ → a short answer in one piece: "typing …", then the message, as today (a draft may flash briefly).
4. „Fass mir die Nachrichten von heute zusammen.“ (longer than 3,500 characters) → the first part comes as a message
   once it is complete, the second grows in a draft below it, then stands as a message.
5. The model fails in the middle of the story → the draft is replaced by „Da ist etwas schiefgegangen.“ (decision 7).
6. A reminder comes due → a message in Mira's chat, whole, as today (decision 1).

### Its costs

- Per draft one service call to Home Assistant and one request of Home Assistant to Telegram; at most one at a time,
  at most one per sentence: a story of 15 sentences is about 15 drafts. Grows with the length of the answer, not with
  anything else.
- The service converts the part being written into HTML at every sentence end: the part is at most 3,500 characters,
  so a long answer costs a few hundred small conversions; no model call, no tokens.
- The turn waits for nothing new: drafts are sent beside the stream; the finished answer is sent when the stream
  ends, as today.

### Error paths

| Where | What happens | Who learns of it |
|---|---|---|
| `send_message_draft` refused by the flood control | No draft until the wait Telegram names is over, then the newest (decision 6) | A log line with the chat and the wait |
| `send_message_draft` fails otherwise | No more drafts in this turn; the finished answer as today (decision 6) | A log line of the integration with the chat, the bot's entity and the error |
| `send_message` of a part or the answer refused by the flood control | Sent again after Telegram's wait, at most three times (decision 9) | A log line per try; a warning when given up |
| A `draft` or `part` line that does not parse | The line is skipped; the finished answer brings the whole text | A log line with the line's start |
| A `part` sent fails | As a failed `send_message` today (a log line); the finished answer then sends it again with the rest | The log line |
| The service fails or the connection breaks after the first piece | The error text as a message (decision 7) | The integration's warning, as today |
| An older service (streams only voice) | It answers whole; the integration sends it as today | Nothing (an older partner) |
| An older integration (does not ask for the stream) | The service answers whole, as today | Nothing |

## State table

| # | Transition | Trigger | Signal | How Mira learns of it | Checked on the test HA |
|---|---|---|---|---|---|
| 1 | the draft grows | `send_message_draft` three times with the same `draft_id` and growing text, 1.5 s apart | the text grows in the chat, typing dots at its end | the maintainer sees it; the call returns (0.04 to 0.18 s), no event | 2026-11-29 (Julie's bot, plain text) |
| 2 | the finished message replaces the draft | `send_message` 2 s after the last draft | the draft is gone, the message stands; `telegram_sent` | the event | 2026-11-29 (the maintainer: "das Ersetzen sieht man nicht, der Text ist einfach irgendwann fertig") |
| 3 | the error text replaces the draft | `send_message` with another text than the draft | as row 2 | the event | 2026-11-30 (Julie's bot: three drafts, then "Da ist etwas schiefgegangen."; the calls 0.04 to 0.12 s, `telegram_sent` came; the maintainer: the display is good) |
| 4 | drafts at the pace of sentences | about 20 drafts with growing text, each sent when the last call returned | no refusal of Home Assistant or Telegram; the text grows | the call's result | 2026-11-30, **with a refusal**: the 20 drafts (0.04 to 0.06 s each, about 1 s in all) and the message after them were taken; the next draft, about 8 s later, was refused: `Flood control exceeded. Retry in 3 seconds` (Telegram's limit, passed on by Home Assistant as `home_assistant_error`); a draft 2 s later and the message were taken. Decision 3 is open again |
| 5 | a draft in Telegram's HTML | `send_message_draft` with `parse_mode: html`, bold and a list | shown formatted | the maintainer sees it | 2026-11-30 (the output of `telegram.ToHTML`: bold, italic, code, a list with •; the maintainer: the display is good) |
| 6 | a message above a draft | `send_message` of a part, then drafts with a new `draft_id` | the part stands, the draft grows below it | the maintainer sees it | 2026-11-30 ("Teil 1" as a message, three drafts of "Teil 2", then its message; all taken; the maintainer: the display is good) |

## Steps

1. **Check rows 3 to 6** on the test HA (a few messages in the maintainer's chat, announced first).
2. **The service streams a Telegram turn**: the lines `draft` and `part` (decisions 2 to 4), [Speaking while the
   answer is written](streaming.md) decision 6 changed. TG-01 to TG-03.
3. **The integration** (miraassist/mira): `stream` and `channel` for Telegram, drafts one at a time, parts, the end,
   the errors (decisions 5 to 8); both directions of the interface. TG-04 to TG-08.
4. **End to end on the test HA** in Mira's and Julie's chats (the example dialogues 1 to 4; the maintainer reads);
   the guide's Telegram line says the answer grows while it is written.
