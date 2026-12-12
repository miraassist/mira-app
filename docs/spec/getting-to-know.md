# Getting to know – Spec

Status 2026-12-12: specified, every decision by the maintainer; nothing built.
Scenarios: [getting-to-know.feature](getting-to-know.feature).

## Goal

Mira should become someone the people in the house like talking to, not only a voice that switches lights. She gets
to know a person the way a curious, friendly person would: she asks, listens, asks back about what she heard, and
later comes back to it once ("Wie war eigentlich das Gartenfest?"). Where an answer shows that she could really help,
she offers it, once, in passing. She is never a nuisance: she speaks only when someone is speaking with her, she
takes a no at once, and one sentence ends it all.

The idea comes from a video of a voice AI chatting with strangers at a launch party: what made it likeable was not
the camera but being specific (it asks about the necklace, the plant, the cat's name), asking back with an opinion of
its own, and being honest about being an AI. Mira has no camera; she has the voice and what she remembers.

Not the goal:

- **Observations of the house** ("Bei dir läuft seit einer Stunde Miles Davis – Fan?"): left out for now
  (decision 2), too close to being watched.
- **A tour of features.** Mira shows what she can only by an offer that fits what the person just said (decision 3).
- **A second memory.** What Mira learns herself goes into the memory as it is, marked as a presumption
  (decisions 18 to 22).
- **A new persona.** The tone of the getting to know is the skill's; the characters' personas stay as they are
  ([Characters](characters.md)).

## The building blocks it hangs on

| Building block | What it gives | Departure |
|---|---|---|
| **A thread bound to the person** ([Threads](threads.md)) | The getting to know as a skill's thread that follows the person, with its own history ([The thread's history](thread-history.md)) | None; no plan (decision 5) |
| **The memory** ([Memory](memory.md)) | What the person tells is kept as facts in the person's memory (`memory_save`) and comes back in the person's profile and the matching facts of a turn | None |
| **Messages** ([Messages](messages.md)) | A check-in is an entry of a message to the person, with a delivery time, an expiry and a key against duplicates, said with "Übrigens …" after the person's voice turn (the afterword), worded by the model with the kind's instruction from the skill that takes it (`takes`, `## Ansage`, decisions 30 and 33 there) | **New: the kind `checkin`** (decision 6): said only as an afterword, alone, never announced, shown or sent |
| **The watch offer** ([Device watch](device-watch.md)), as the routines use it ([Routines](routines.md)) | An offer made once, as an entry said after a voice turn, at most one a day, its answer kept | The offer of the getting to know is a check-in (decision 9), its answer an ordinary turn: no thread of its own |
| **The memory's nightly job** ([Memory](memory.md), rule 4) and **a job template of a skill** ([Scheduled jobs](scheduled-jobs.md)), as the routines' night uses it ([Routines](routines.md)) | Mira's own learning at night (decision 20): a job of `kennenlernen` before the compaction, so the profiles take what it found | **New: a fact's certainty** (decision 19), and Mira as a fact's author |
| **The own history** ([Agents](agents.md), What a turn belongs to) | The person's turns of the day, which the night reads | None; a private area's turns stay out (its hard border) |
| **Speaker recognition** ([Speaker recognition](speaker-id.md)) and **persons** ([Users](users.md)) | Who speaks: by voice or the "alone at home" rule | None; nothing of this works for an unknown speaker (decision 7) |

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | What is built first (2026-12-12, maintainer) | **The getting to know as a skill, and the check-ins.** Further ideas (observations, a party introduction for guests) later |
| 2 | Observations of the house (2026-12-12, maintainer) | **None for now**: what Mira says comes from what the person told her, never from what the house shows of them |
| 3 | Showing what Mira can (2026-12-12, maintainer) | **Very carefully, only when it really fits**: an offer in one sentence, tied to what the person just said ("Tomaten, aber ich vergesse das Gießen" → "Soll ich dich abends dran erinnern?"); at most one per getting to know; no list of features, no "Übrigens, ich kann auch …" |
| 4 | When Mira speaks (2026-12-12, maintainer) | **Only inside a turn the person started.** Never into silence: no announcement on entering a room, no ring, no screen, nothing sent to a phone |
| 5 | The getting to know's shape (2026-12-12) | A thread of the skill `kennenlernen`, bound to the person, **without a plan**: the next question comes from the last answer, so a list of topics written up front would only be in the way. One question per turn, about five in all; it ends when the person wants, after about five questions, or after 30 minutes without a turn (the target's timeout) |
| 6 | The check-in (Nachfrage) (2026-12-12) | **A message of a new kind `checkin`**, one entry per thing to ask about, for the person who told it. Messages, decision 6, asks for a kind of its own where a message must behave apart; this one must: it never lights the ring or the screen, is never announced on entering a room, is never read out on request (`messages_read`, `messages_list`, the line "Wartet noch") and never sent over a channel. It is said **only as the afterword of a voice turn of its person**, and only **alone**: when other messages are said in that afterword, it waits. **At most one check-in a day per person** |
| 7 | Who (2026-12-12) | **Only a known speaker.** A check-in is kept for the speaker only, never for someone else ("Frag Ben, wie …" is not one). An unknown speaker gets no getting to know: Mira says she does not know who is speaking and how to change that (the card "Ich"), and keeps nothing |
| 8 | Who decides what (deterministic is code) (2026-12-12) | The model decides **whether** something is worth a check-in and writes its line ("Anna war am Samstag beim Gartenfest ihres Vereins") with the day it happens. The code makes the rest: the entry is due the morning after that day, expires 3 days later, keyed by the line so a second save replaces it; the receiver is the speaker |
| 9 | Offering the getting to know (2026-12-12) | **Once per person, as a check-in.** When a known person speaks by voice and there is no row for them in `getting_to_know` (decision 11), the code puts a check-in "<Name> und Mira haben sich noch nicht kennengelernt", due the next morning, expiry 7 days, and keeps that it offered. Said, the model asks whether Mira may ask a few questions; a yes opens the skill in the next turn, as any request would. Unanswered or no: never offered again; the person can still say "Lass uns uns kennenlernen" |
| 10 | "Frag mich nichts mehr" (2026-12-12) | **A switch per person, kept by code**: the tool `checkin_quiet` (on or off). Quiet: the person's open check-ins are withdrawn, `checkin_save` refuses for them, and the offer of decision 9 is not made. "Du darfst mich wieder was fragen" switches it off. The getting to know itself can always be asked for |
| 11 | What Mira keeps (2026-12-12) | **Table `getting_to_know`**, one row per person: when the getting to know was offered, when one ended, and since when the person is quiet (decision 10). The check-ins themselves are messages (table `messages`, `message_entries`), nothing beside them |
| 12 | Which subjects (2026-12-12) | **Harmless ones**: an event, a trip, a hobby, a pet, a guest. Not health, money, relationships or work trouble, because the afterword may be heard by others in the room. The tool's description says so; a skill's `## Ansage` says how to ask (once, lightly, one short question, no second one) |
| 13 | The model is told (rule "What the code models, the model is told") (2026-12-12) | The skill `kennenlernen` explains the getting to know, the check-ins worth keeping and the offer (decision 3); its `## Ansage` explains how a check-in is said; the tool descriptions of `checkin_save` and `checkin_quiet` say what each does and what the code decides |
| 14 | An unknown speaker (2026-12-12, maintainer) | **The code refuses**: a target may say it needs a known person (new target field `person: required`); starting its thread without one is refused, and the refusal says what to tell (the card "Ich"). `kennenlernen` says it. `checkin_save` refuses the same way (decision 7) |
| 15 | Channels (2026-12-12, maintainer) | **Kept on every channel, said only by voice**: a check-in may be kept in a Telegram turn of a known person; it is said only as the afterword of a voice turn (decision 6) |
| 16 | Where check-ins come from (2026-12-12, maintainer) | **Only from what the person says** in a turn; not from the calendar or other sources |
| 17 | "Frag mich nichts mehr" (2026-12-12, maintainer) | **A switch kept by code**, as decision 10 says |
| 18 | What Mira learns herself: where, and its author (2026-12-12, maintainer) | **In the memory as it is**, the person's own: no second store. A fact's author stays **who said it**. What a person says, in passing too and without "merk dir", keeps the person as its author, whoever writes it down. **Mira is the author** (`mira`, beside a person and `area:<id>`) only of what she concluded herself |
| 19 | How sure it is (2026-12-12, maintainer) | **A qualifier per fact, its certainty, with two values**: `certain` (every fact so far, and whatever someone said) or `presumed` (what Mira concluded: "Anna fährt werktags wohl früh mit dem Auto los"). A presumed fact is always Mira's |
| 20 | When Mira learns (2026-12-12, maintainer) | **At night, from the person's day**: a job reads each person's turns of the last day with what Mira knows of them (step 6). Not in the turn |
| 21 | A presumption confirmed (2026-12-12, maintainer) | **It becomes certain and the person's**: whoever confirms it said it. In a turn the model keeps what the person said (`memory_save`) and forgets the presumption (`memory_forget`); at night the job makes a presumption certain when the person said it plainly that day, with the person as author |
| 22 | How long a presumption lives (2026-12-12, maintainer) | **Until the night finds the opposite or someone deletes it**: no decay, no count |
| 23 | What the night may do (2026-12-12) | Keep **new presumed facts**; keep what the person **said plainly** that day without asking Mira to remember it, as a certain fact with the person as author (decision 18); **drop** one of Mira's presumptions the day contradicts; make one **certain** (decision 21). A fact a person said is never changed or dropped by the night. At most 5 new presumptions per person and night (decision 29) |
| 24 | Which conclusions (2026-12-12) | **About the person's habits and interests in the house**: what they ask for, like, use, when; their people and pets by name. **Not**: health, mood (decision 30), money, relationships, politics, religion, or where someone is at which time (that is presence, and the routines' matter). The same subjects a check-in leaves out (decision 12) |
| 25 | What the model is told (2026-12-12) | A presumed fact is shown like every fact, with "(Vermutung)" before it: in the matching facts of a turn and in `memory_search`'s results. The prompt's rule: **never say a presumption as a fact, never bring it up on its own**; it may guide a choice or an offer ("Soll ich dir gleich noch den Verkehr sagen?"). Asked "Was weißt du über mich?", Mira names her presumptions as such. A presumption the person corrects is forgotten, and what the person said kept instead |
| 26 | Where people see it (2026-12-12, maintainer: "es muss in der Anzeige des Gedächtnisses erkennbar sein") | **Mira's page, tab Gedächtnis**: every presumption is recognisable at a glance, with the author "Mira" and the mark "Vermutung"; deleting works as for every fact. **The memory file** ([Memory as a file](memory-file.md)): a presumed fact is written with the tag `#vermutung`; importing a line with that tag keeps it presumed and Mira's |
| 27 | The profile (2026-12-12) | The nightly compaction takes presumed facts and keeps them as presumptions in the profile's text ("vermutlich …"); its instruction says so |
| 28 | Learning off (2026-12-12) | "Frag mich nichts mehr" (decision 10) is about asking, not learning: the night learns all the same. "Merk dir nichts über mich" switches the person's learning off in their row (`getting_to_know`, decision 11): the night leaves them out, and Mira's presumptions of that person are deleted. What the person asks Mira to remember is kept as always |
| 29 | The night's bound (2026-12-12, maintainer) | **Only new presumptions are bounded**, at most 5 per person and night: the bound is against noise, and noise comes from conclusions. What the person said plainly is not bounded |
| 30 | Mood (2026-12-12, maintainer) | **Met in the turn, never kept**: Mira answers how someone sounds in their words ("Ich hatte einen furchtbaren Tag" gets a warm answer, as the persona does it); no presumption about a person's mood, and no check-in about it. Mira gets only the recognised text, not the voice's tone |

## Example dialogues

**Starting** (Anna recognised by her voice):

> Anna: „Okay Mira, lass uns uns mal kennenlernen.“ → the thread of `kennenlernen` starts, Anna's.
> Mira: „Gern! Ich fang leicht an: Womit verbringst du am liebsten einen freien Samstag?“

**The usual step**, asking back and keeping:

> Anna: „Im Garten, meistens.“ → `memory_save` „Anna gärtnert gern, meist samstags.“
> Mira: „Gemüse oder eher Blumen? Und was wächst bei dir am besten?“

**An offer, because it fits** (decision 3):

> Anna: „Tomaten. Aber ich vergesse ständig das Gießen.“
> Mira: „Da kann ich helfen: Soll ich dich abends dran erinnern, wenn es nicht geregnet hat?“
> Anna: „Ja, mach mal.“ → Mira sets it up with the tools she has for it (a task), then asks on.

**Keeping a check-in**:

> Anna: „Am Samstag ist übrigens Gartenfest bei unserem Verein.“ → `checkin_save` „Anna ist am Samstag beim
> Gartenfest ihres Vereins“, day Saturday: due Sunday morning, until Wednesday.
> Mira: „Oh, schön! Bringst du was aus deinem Garten mit?“

**Ending**:

> Anna: „So, reicht für heute.“ → the thread ends.
> Mira: „Danke dir, das war schön! Ich hab mir einiges gemerkt.“

**The check-in, days later** (Monday, after an ordinary turn):

> Anna: „Wie wird das Wetter heute?“
> Mira: „Sonnig, bis 24 Grad. Übrigens: Wie war eigentlich das Gartenfest am Samstag?“ → the satellite keeps
> listening (a question).
> Anna: „Super, wir haben den Kuchenwettbewerb gewonnen!“ → `memory_save`.
> Mira: „Glückwunsch! Mit welchem Kuchen?“

**The offer, once** (Ben recognised for the first time; the next morning):

> Ben: „Mach das Licht in der Küche an.“
> Mira: „Ist an. Übrigens: Wir kennen uns ja noch kaum. Magst du, dass ich dir mal ein paar Fragen stelle?“
> Ben: „Nee, lass mal.“
> Mira: „Klar, kein Problem.“ → never offered again.

**Quiet**:

> Ben: „Frag mich bitte nicht so Sachen.“ → `checkin_quiet` on: Ben's open check-ins are withdrawn.
> Mira: „In Ordnung, ich lass das.“

**What Mira learned herself** (the night kept "Anna fragt werktags gegen 6:45 nach dem Verkehr", presumed):

> Anna (6:40, Tuesday): „Wie wird das Wetter?“
> Mira: „Regnerisch, 12 Grad. Soll ich dir gleich noch sagen, wie der Verkehr ist?“ → the presumption guides an
> offer; it is not said as a fact.

> Anna: „Was weißt du eigentlich über mich?“
> Mira: „Du gärtnerst gern, vor allem Tomaten, und bist im Gartenverein. Und ich vermute, du fährst werktags früh
> los – stimmt das?“
> Anna: „Ja, zur Arbeit nach Mainz.“ → `memory_save` „Anna fährt werktags früh zur Arbeit nach Mainz“ (Anna's,
> certain), `memory_forget` the presumption (decision 21).

> Anna: „Merk dir nichts über mich, was ich nicht selbst sage.“ → learning off: Mira's presumptions of Anna are
> deleted, the night leaves her out.
> Mira: „In Ordnung. Ich merke mir nur noch, was du mir sagst.“

**Unknown speaker**:

> Someone: „Lass uns uns kennenlernen.“ (no voice recognised, not alone at home)
> Mira: „Ich weiß gerade nicht, wer du bist. Wenn du deine Stimme auf der Karte ‚Ich‘ anlegst, erkenne ich dich und
> kann mir merken, was du erzählst.“ → nothing is started or kept.

## What it does, step by step

1. **The getting to know** (decisions 3, 5, 7). The model opens `kennenlernen` on a request, or on a yes to its
   offer. A thread of the skill starts, bound to the speaker. Each turn: the model keeps what it learns
   (`memory_save`), may keep a check-in (step 2), asks the next question; at most one offer (decision 3). It ends on
   the person's word (`thread_cancel` or the target's end), else by its timeout.
2. **Keeping a check-in** (decisions 6, 8, 10, 12), in any turn of a known person on any channel. `checkin_save`
   with the line and the day: the code checks that the speaker is known and not quiet, computes the delivery time
   (06:00 of the day after) and the expiry (3 days later, end of day), and adds an entry to the person's `checkin`
   message with the key `checkin:<line>`. The tool says when it will come up.
3. **Saying a check-in** (decisions 4, 6). At the end of a voice turn the afterword ([Messages](messages.md),
   decision 32; `Notifier.Afterword`) gathers what waits for the room as today. A `checkin` entry of the recognised
   speaker is added only when nothing else is said and none of the person's check-ins was said today; then it is
   worded with the `## Ansage` of `kennenlernen` and marked done when said. The afterword's existing rules hold: not
   in quiet hours, not after a question of Mira's, not after `messages_read`. A check-in ends with a question, so
   the satellite keeps listening (`engine.go`: `expectsReply` reads the text with the afterword). An unsaid check-in
   expires with its entry.
4. **The offer** (decisions 9, 11). At a voice turn of a known person without a row in `getting_to_know`: the row
   is written with the time offered, and the offer's check-in is kept (step 2's entry, due the next morning, expiry
   7 days). Its answer is an ordinary next turn.
5. **Quiet** (decisions 10, 28). `checkin_quiet(on)` writes the time into the person's row and withdraws their open
   `checkin` entries; `checkin_quiet(off)` clears it. `learning_off(on)` writes it into the row and deletes Mira's
   presumptions of the person; `off` clears it.
6. **The night** (decisions 18 to 24, 27). A job of `kennenlernen` at 03:00, before the memory's compaction
   (03:30), on the model the job names. It calls `learning_days`: per person with turns in the last 24 hours and
   learning not off, the turns' text (the person's own history and the threads bound to them; not a private area's;
   tool calls left out), the person's facts with author and certainty, and their profile. For each person it calls
   `learning_keep` with new facts (presumed, or certain when the person said them), Mira's presumptions to drop and
   those made certain. The code checks: only Mira's presumptions are dropped or made certain, at most 5 new presumptions, a
   new one not already a fact of the person, a certain one only with a turn of the person named for it. It ends with
   importance 0 and nothing spoken, as the routines' night. Assumption to check first: the person's own history
   still holds the day's turns at 03:00 (a session's expiry, `sessions.expires_at`).

### When a step fails

| Step | Fails | Who learns of it |
|---|---|---|
| 1 | The speaker is unknown | The thread start's refusal (decision 14) to the model; Mira says how to change it |
| 1 | `memory_save` cannot write | The tool's error to the model ([Memory](memory.md)) |
| 2 | Unknown speaker, quiet person, a day in the past or not a date | `checkin_save` refuses and says why; the model goes on without it |
| 2 | The entry cannot be stored | The tool's error naming the line's start; a log line; Mira says she could not note it |
| 3 | The check-ins cannot be read | As the afterword today: a log line, the answer goes out without an afterword |
| 3 | The wording fails | As the afterword today ([Messages](messages.md), decision 31): the sentence of a failed model, the check-in stays and waits |
| 4 | The row or the offer cannot be written | A warning naming the person; the turn goes on; tried again at the person's next voice turn |
| 5 | The switch or the withdrawal cannot be written | The tool's error; Mira says she could not; nothing half done stays (one transaction) |
| 5 | `learning_off` cannot write or delete | The tool's error; Mira says she could not; nothing half done stays (one transaction) |
| 6 | The job's run fails (the model, its time) | As every job: the last result on the page and a warning; nothing learned that night, the compaction runs as always |
| 6 | The turns of a person cannot be read | A warning naming the person; that person is left out tonight, the others go on |
| 6 | `learning_keep` asks for what the code refuses (a person's fact, more than 5 presumptions, a duplicate, a certain one without a turn) | The tool refuses naming what and why; the model corrects it or leaves it; a log line with the person and the refused text's start |
| – | No switched-on skill takes `checkin` (`kennenlernen` off, or two skills take it) | `checkin_save`, `checkin_quiet` and the offer are not there; open check-ins wait and expire. Two takers are a repair as for every kind ([Messages](messages.md), decision 33) |

### What it costs

| Step | Does | Costs | Turn waits? |
|---|---|---|---|
| a turn of the getting to know | a turn of a thread, with its skill open | as any turn; the skill's text (about 2,000 characters) in it | yes, as any turn |
| `checkin_save` | checks, one entry | one row read (`getting_to_know`), one message read and write | yes, milliseconds |
| the afterword with a check-in | find the person's due check-ins, word it | one query more than today; the wording is the afterword's model call, which runs anyway when something waits | yes, the afterword's 1 to 3 s, only when a check-in is said |
| the offer | one row read per voice turn of a known person; once per person a write and an entry | one indexed read per voice turn | yes, milliseconds |
| `checkin_quiet` | one row write, the open entries withdrawn | grows with the person's open check-ins (a few) | yes, milliseconds |

| the night | one job run; per person with turns that day one read of their turns, facts and profile; one write per kept fact | one model run per night for all persons (a strong model, thinking welcome, time does not matter); its input grows with the day's turns (a talkative day about 20,000 characters per person) | no |
| a turn with presumptions | "(Vermutung)" before a matching fact | a few characters | – |

Nothing polls; nothing runs between turns. The check-ins grow with what people tell and go with their expiry; the
night's presumptions grow at most 5 a night per person; what a person said plainly, with what they say.

Privacy: the night's model reads the persons' turns. With a cloud model they leave the house at night; the model's
privacy setting applies as everywhere. "Merk dir nichts über mich" keeps a person out of it.

## Open

- Nothing.

## Scenarios

`KN-01` to `KN-20` in [getting-to-know.feature](getting-to-know.feature). Eval scenarios (step 3, on
gemini-flash-lite-voice as live): `kennenlernen-start` (asks one question, asks back, keeps a fact),
`kennenlernen-angebot` (one offer that fits, none where nothing fits), `kennenlernen-nachfrage` (keeps a check-in
for an event, none for something sensitive), `kennenlernen-ende` (ends on the person's word, takes "Frag mich nichts
mehr"); step 6: `lernen-nacht` (a day's turns give a presumed habit and a plainly said fact; a sensitive one is left
out; a presumption the day contradicts is dropped), `lernen-vermutung` (a presumption guides an offer, is named as
one when asked, never said as a fact; confirmed, it is kept as the person's).

## Steps

1. **The kind `checkin`** (decisions 4, 6): the kind in the store, its afterword rule (alone, one a day per person,
   the receiver recognised), left out of announcements, the ring, the screen, `messages_read`, `messages_list`, the
   line "Wartet noch" and the channels; the glossary's term. KN-01 to KN-05.
2. **`checkin_save`** (decisions 7, 8, 12): the tool, offered when a switched-on skill takes `checkin`; its
   description tells the model what to keep and what the code decides. KN-06, KN-07.
3. **The skill `kennenlernen`** (decisions 3, 5, 13, 14): the target field `person: required` and its refusal;
   `SKILL.md` in German and English, its target bound to the person without a plan, `takes: checkin` with
   `## Ansage`; the four eval scenarios. KN-08, KN-12.
4. **The offer and quiet** (decisions 9, 10, 11): the table `getting_to_know`, the offer at a voice turn,
   `checkin_quiet`. KN-09 to KN-11.
5. **A fact's certainty and Mira as author** (decisions 18, 19, 21, 25 to 27): the field in the store and its
   migration (every fact so far `certain`), the mark in the turn and in `memory_search`, the prompt's rule, the
   profile's instruction, the page, the memory file; the glossary's term. KN-13 to KN-15, KN-20.
6. **The night** (decisions 20 to 24, 28): the job template of `kennenlernen`, `learning_days`, `learning_keep` with
   its checks, `learning_off`; the two eval scenarios. KN-16 to KN-19.
