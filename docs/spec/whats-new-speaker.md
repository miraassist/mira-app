# "What's new?" for the recognised speaker – spec

Status 2026-12-20: steps 1 and 2 built (service 0.56.0). Scenarios: [whats-new-speaker.feature](whats-new-speaker.feature).
Builds on [Messages](messages.md) (reading out, Who sees which open messages) and
[Speaker recognition at the satellite](speaker-id.md). From issue #16 of the integration's repository.

## Goal

"Was gibt's?" at a satellite reads out everything that may be spoken in that room: the house's messages and those of
every person at home ([indicate.go](../../internal/notifier/indicate.go), `ReadOut`; the route of
[notifier.go](../../internal/notifier/notifier.go)). Who asks does not matter today, even when Mira knows it from the
voice. In a home with several people, Ben then hears Anna's messages. **When Mira knows who asks, she reads out what
is for them**: their own messages first, then the house's, and of the others' only that something waits.

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | When it applies (2026-12-20) | In a turn at a satellite whose speaker is **recognised**: by the voice or by "alone at home" ([Speaker recognition](speaker-id.md): a recognised voice counts exactly as "alone at home"), that is the turn's person. Without a recognised speaker everything stays as today |
| 2 | The order (2026-12-20, maintainer) | **The speaker's own messages first, then the house's.** The house's are all that are addressed to no person: the house, and after [room-receiver](room-receiver.md) the room's, its floor's and its label's |
| 3 | The others' messages (2026-12-20, maintainer) | **Not read out, only named**: "Für Anna liegt auch noch etwas." Left out completely, the ring would still light for Anna's message while Ben hears there is nothing new. No setting. Named are only the persons whose messages would be spoken in that room (the same choice the ring shows); never what or how many |
| 4 | `messages_list` (2026-12-20, maintainer) | **The same choice**: with a recognised speaker it lists the speaker's and the house's, and names the others' persons only, as reading out does. Both tools keep showing the same ([Messages](messages.md), Who sees which open messages) |
| 5 | What counts as heard (2026-12-20) | Only what was read out. A message only named in the hint stays waiting for its person (its ring stays lit), as today an unread one does |
| 7 | The afterword ("Übrigens: …") (2026-12-20, maintainer) | **The same split**: after an answer to a recognised speaker, the afterword says the speaker's messages first, then the house's, and only names the others' persons. Else Ben would hear Anna's message there instead of at "Was gibt's?". With nothing for the speaker or the house there is no afterword (decided while building, 2026-12-20): an afterword only to name Anna would come after every answer, as nothing of hers is heard |
| 6 | Where the order is made (2026-12-20) | In the code: the reading gives the speaker's messages and leads first, the house's after; the wording (`notify.compose`) is told to keep that order and to end with the hint. The model does not sort |

## What it does, step by step

1. **`messages_read` at a satellite** with the turn's person P (decision 1). The notifier takes what waits in the room
   as today (`w.in(area)`) and splits it: P's own, the house's (decision 2), the others'.
2. P's own and the house's are read out as today (the worded text and the leads), P's first. The others' are not:
   the reading carries the names of their persons (`Others`), sorted, each once.
3. **The wording** gets the messages in that order and the names, with the instruction to say P's first, then the
   house's, and to end with one sentence naming the others ("Für Anna liegt auch noch etwas."). With nothing of P's
   and the house's, the answer is only that sentence.
4. **Heard**: only the messages read out are marked delivered and recorded in the announcement (decision 5).
5. **`messages_list`** splits the same way: it lists P's and the house's, and gives the others' persons as a line of
   its own, without their messages.
6. **The afterword** (`Afterword`) after an answer to P splits the same way (decision 7): P's and the house's are
   said, the others' persons named; only what was said is heard.
7. **Without a person**, at a satellite: as today, unchanged. In a person's own chat (Telegram): as today (the
   person's and the house's; the others' are never there).

## What the model is told

- `messages_read`'s and `messages_list`'s descriptions: with a known speaker they give the speaker's messages first,
  then the house's, and name persons for whom something else waits; those are not to be read out or guessed at.
- The wording's instruction (`notify.compose` for a reading): keep the order given; end with the hint sentence for the
  names given, without saying what waits for them.

## What it costs

Nothing more: the same database query and person states as today; the split is in memory. The hint adds a few words
to the wording's prompt and answer.

## Errors

| What fails | What happens | Who learns of it |
|---|---|---|
| The database cannot be read | as today: the tool's error | the user, Mira says she cannot see the messages |
| A person entity's state cannot be read | as today: that person might be there (`whoIsHome` marks them unknown), so their normal messages wait in the room and the ring shows them; for a recognised speaker they are named, not read out (corrected while building: the spec said neither; only a confidential message errs towards privacy) | log line as today |
| The wording fails | as today (Messages, decision 31): the sentence of a failed model; nothing is marked heard | log warning as today |
| The turn's person is not among the persons of `mira.yaml` any more | the turn counts as without a person: as today | — |

## Steps

1. **The service**: the split in `ReadOut`, `Open` and `Afterword` by the turn's person, `Others` in the reading and in the list,
   the order and the hint in the wording, the tools' descriptions (what the model is told comes in this step).
   Built 2026-12-20; WN-01 to WN-09 in Go; the eval `114-was-gibts-sprecher.yaml` (the order and the hint, as the
   model says them).
2. **The guide**: a sentence in the messages' chapter (both languages): with a recognised voice, "Was gibt's?" brings
   your own messages first, then the house's, and only names that something waits for others. Built 2026-12-20.

## Open

None.
