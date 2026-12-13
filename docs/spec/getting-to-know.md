# Getting to know – Spec

Status 2026-12-12: specified, every decision by the maintainer; steps 1 to 6 built (2026-12-12), not released; steps 7 and 8 built
(2026-12-12); step 9 (the guide) built 2026-12-13, for release 0.51.0.
Scenarios: [getting-to-know.feature](getting-to-know.feature).

## Goal

Mira should become someone the people in the house like talking to, not only a voice that switches lights. She gets
to know a person **on the side**, the way a curious, friendly person would: in ordinary turns she now and then asks
one small question, keeps what she hears, comes back to it once ("Wie war eigentlich das Gartenfest?"), and over time
learns what a person likes and does. Where an answer shows that she could really help, she offers it, once. She is
never a nuisance: she speaks only when someone is speaking with her, at most one such question a day per person,
she lets it go when the turn does not allow it, and one sentence ends it.

The idea comes from a video of a voice AI chatting with strangers at a launch party: what made it likeable was not
the camera but being specific (it asks about the necklace, the plant, the cat's name), asking back with an opinion of
its own, and being honest about being an AI. Mira has no camera; she has the voice and what she remembers.

It is **a property of Mira, switched on or off** for the house in one place (decision 1), not a skill and not a
conversation of its own: nobody says "Lass uns uns kennenlernen".

Not the goal:

- **A getting-to-know conversation on command** (decision 2): artificial, likely refused.
- **Observations of the house** ("Bei dir läuft seit einer Stunde Miles Davis – Fan?"): left out for now
  (decision 3), too close to being watched.
- **A tour of features.** Mira shows what she can only by an offer that fits what the person just said (decision 4).
- **A second memory.** What Mira learns herself goes into the memory as it is, marked as a presumption
  (decisions 15 to 19).
- **A new persona.** The characters' personas stay as they are ([Characters](characters.md)).
- **Other sources for the learning log** beyond what Mira did for a person and how their threads ended
  (decisions 29 to 32): what a person does in Home Assistant themselves, what plays while they are alone at home, mails,
  the calendar. The log has a source per row so they can come later.

## The building blocks it hangs on

| Building block | What it gives | Departure |
|---|---|---|
| **The memory** ([Memory](memory.md)) | What the person says is kept as facts in the person's memory, comes back in the person's profile and the matching facts of a turn; the nightly compaction makes the profiles | **New: a fact's certainty** (decision 16), and Mira as a fact's author (decision 15) |
| **The prompt's layers** ([Context](context.md)) | The turn's part (layer 7), where a due talking point stands for the model, beside the speaker's profile and matching facts | None |
| **An isolated agent with JSON checked in code** ([Agents](agents.md), as `profile.compact`) | The learning run (`memory.learn`): reads, answers JSON, the code checks and writes; it also keeps the talking points | None |
| **An isolated agent with JSON checked in code**, as `tasks.decide` ([Agents](agents.md)) | Whether a talking point was brought up (decision 28): `talking_point.check`, a yes/no answer as structured JSON on a small model | None. **Not chosen: Home Assistant's decision tasks** (`ai_task.evaluate`): only through an entity of an integration that implements them (OpenAI, LiteLLM; not OpenRouter). Decision models of Mira's own are a topic of their own (a spec of their own, decision models); this moves to one when that is built |
| **A scheduled job of Mira's own** ([Schedules](schedules.md), as the memory's compaction) | The hourly learning | **The time is the point, not a stand-in for a signal** (decision 12): many turns are learned in one run instead of one run per "Licht an" |
| **Speaker recognition** ([Speaker recognition](speaker-id.md)) and **persons** ([Users](users.md)) | Who speaks: by voice or the "alone at home" rule | None; nothing of this works for an unknown speaker (decision 8) |
| **`mira.yaml` is the one truth, the page writes it** ([Editing](editing.md)) | The one switch (decision 1) | None |
| **New: talking points** (decisions 5, 6) | A table of its own: what Mira wants to bring up once with a person, from when to when | **Not chosen: a message** ([Messages](messages.md)): a message waits for its receiver and makes itself noticed (the ring, the screen, an announcement on entering, read out on request, gathered with others); a talking point never does. **Not chosen: a fact** ([Memory](memory.md)): a fact is something true about someone; "ask Anna about the garden party after Saturday" is not |
| **New: the learning log** (decision 11) | The turns of known persons, kept only until they are learned | **Departure from the sessions' lifetime** ([Agents](agents.md), What a turn belongs to): a voice session and its transcript go 5 minutes after the last turn (`sessions.voice_ttl`, `PurgeExpiredSessions`); the log keeps the words up to the next learning run, while the property is on |
| **Not chosen: a skill** ([Skills](skill-source.md)) | — | A skill is opened by the model for a request; its instruction and tools come only then. This works in every turn, and its core is the memory (decision 1) |

## Decisions

All by the maintainer, 2026-12-12.

| # | Question | Decision |
|---|---|---|
| 1 | What it is | **A property of Mira with one switch**, `memory.getting_to_know` in `mira.yaml` (default off), on the page in the tab Gedächtnis and, since 2026-12-13 (the maintainer: "so findet das keiner"), on the start page in the card "Ich" (the green card with the person's name): the switch for an admin, a line "Kennenlernen ist an/aus" for everyone else; an admin without a person linked to their login gets a green box of its own with the switch there. The text beside it says what it does and that a model reads the persons' turns to learn from them. Off: nothing of this spec runs, no tool of it is offered, nothing is kept in the log. Not a skill (the building blocks say why) |
| 2 | No conversation on command | There is no getting-to-know conversation, no thread, no offer "Darf ich dir ein paar Fragen stellen?". Everything happens in ordinary turns |
| 3 | Observations of the house | **None for now**: what Mira says comes from what the person told her, never from what the house shows of them |
| 4 | Showing what Mira can | **Very carefully, only when it really fits**: an offer in one sentence, tied to what the person just said ("Tomaten, aber ich vergesse das Gießen" → "Soll ich dich abends dran erinnern?"); no list of features, no "Übrigens, ich kann auch …" |
| 5 | The talking point (Gesprächspunkt) | **Something Mira wants to bring up once with a person**, in a table of its own (`talking_points`): its person, its line, from when and until when it may be brought up, its source (told or curiosity, decision 7), and when it was brought up. It shows up only in a voice turn of its person (decision 6), never on its own: no ring, no screen, no announcement, nothing sent. **At most one a day per person** |
| 6 | Who decides that it fits | **The model, in the turn.** A due talking point of the speaker stands in the turn's part of the prompt (layer 7) as one line with its id and how to bring it up: once, lightly, one short question at the end of the answer, only when the turn allows it (not a hurried command, not after bad news); else leave it. It stands in **every** voice turn of its person until it is brought up: left in one turn, it is there in the next. Whether it was brought up is decided after the turn (decision 28); the turn itself has no tool for it |
| 7 | Where talking points come from | **What the person told** in a turn: the learning run (decision 12) keeps it from the log, with its line and the day it is about; the code sets it due from the day after, for 3 days (end of day). An hour's delay does no harm: it is due the day after anyway. **Curiosity questions** (Neugierfragen): the learning run (decision 12) may keep one per person a day, from what it noticed ("Anna hört abends oft Radio; Mira weiß nicht, welche Musik sie mag"), due at once, for 3 days. Not from the calendar or other sources |
| 8 | Who | **Only a known speaker.** A talking point is kept for the person whose turn it came from, never for someone else ("Frag Ben, wie …" is not one). An unknown speaker's turns are not in the learning log, so nothing comes of them |
| 9 | Channels | **Kept on every channel, brought up only by voice**: turns are logged, and talking points come of them, in a Telegram turn of a known person too; a talking point shows up only in a voice turn |
| 10 | Which subjects | **Harmless ones**: what a person likes and does in the house, an event, a trip, a hobby, a pet, their people by name. **Not**: health, mood, money, relationships, work trouble, politics, religion, or where someone is at which time (that is presence, and the routines' matter); others in the room may hear a talking point. The same for presumptions (decision 15). The tool's description and the learning run's instruction say so |
| 11 | The learning log (Lernprotokoll) | **While the property is on**, each turn of a known person is copied into a table `learning_log`: time, person, channel, area, the person's words and Mira's answer; not the tool calls, not a turn in a private area. Each row names its **source**, for now always `turn`: the log is apart from the turns so that other sources can feed it later. A row goes **once a learning run has read it**, and **after 24 hours** at the latest (a warning naming how many, when runs failed); **switching the property off deletes the log at once**. The turn's own context is unchanged: its session still ends 5 minutes after the last turn |
| 12 | When Mira learns | **Every full hour, when the log has something new**: one learning run per person with new rows. Not after every turn (a "Licht an" would cost a run each), not at night (the voice turns are gone by then). The hour is not a stand-in for a signal: it is the batch, written in the spec as such (rule "Signals, not timing") |
| 13 | Right after switching on | **One run per known person at once**, from what Mira knows of them (facts, profile; no log yet), keeps one curiosity question, due at once, so the next relaxed turn can bring it up. A person without any fact gets a friendly opening question ("Was machst du eigentlich am liebsten am Wochenende?") |
| 14 | What the learning run does | `memory.learn`, an isolated agent on the `background` model, per person: reads the new log rows, the person's facts with author and certainty, and their profile; answers JSON with **new presumptions**, **what the person said plainly** (kept as the person's certain facts, decision 15), Mira's presumptions to **drop** (the turns contradict them) or to **confirm** (the person said it plainly), and at most **one curiosity question**. The code checks before it writes: only Mira's presumptions are dropped or confirmed; at most **5 new presumptions** a day per person (the bound is against noise, and noise comes from conclusions; what was said plainly is not bounded); a new one not already a fact of the person; a confirmed or plainly said one only with a log row of the person named for it; at most one curiosity question a day |
| 15 | What Mira learns herself: where, and its author | **In the memory as it is**, the person's own: no second store. A fact's author stays **who said it**: what a person says, in passing too and without "merk dir", keeps the person as its author, whoever writes it down. **Mira is the author** (`mira`, beside a person and `area:<id>`) only of what she concluded herself |
| 16 | How sure it is | **A qualifier per fact, its certainty, with two values**: `certain` (every fact so far, and whatever someone said) or `presumed` (what Mira concluded: "Anna fährt werktags wohl früh mit dem Auto los"). A presumed fact is always Mira's |
| 17 | A presumption confirmed | **It becomes certain and the person's**: whoever confirms it said it. In a turn the model keeps what the person said (`memory_save`) and forgets the presumption (`memory_forget`); the learning run confirms one the person said plainly |
| 18 | How long a presumption lives | **Until a learning run finds the opposite or someone deletes it**: no decay, no count |
| 19 | What the model is told about presumptions | A presumed fact is shown like every fact, with "(Vermutung)" before it: in the matching facts of a turn and in `memory_search`'s results. The prompt's rule: **never say a presumption as a fact, never bring it up on its own**; it may guide a choice or an offer ("Soll ich dir gleich noch den Verkehr sagen?"). Asked "Was weißt du über mich?", Mira names her presumptions as such. A presumption the person corrects is forgotten, and what the person said kept instead |
| 20 | Where people see it | **Mira's page, tab Gedächtnis**: every presumption recognisable at a glance, with the author "Mira" and the mark "Vermutung"; a person's open talking points under their own heading, with their line and until when; each deletable. **The memory file** ([Memory as a file](memory-file.md)) stays for people: facts, presumptions with the tag `#vermutung` (importing such a line keeps it presumed and Mira's); no talking points |
| 21 | The profile | The nightly compaction takes presumptions and keeps them as presumptions in the profile's text ("vermutlich …"); its instruction says so |
| 22 | Mood | **Met in the turn, never kept**: Mira answers how someone sounds in their words ("Ich hatte einen furchtbaren Tag" gets a warm answer, as the persona does it); no presumption about a person's mood, no talking point about it. Mira gets only the recognised text, not the voice's tone |
| 23 | Per person: "Frag mich nichts mehr", "Merk dir nichts über mich" | **Two switches per person, kept by code** in a table `getting_to_know` (one row per person). **Quiet** (`talking_points_quiet`, on or off): the person's open talking points are deleted, none is kept or shown for them; learning goes on. **Learning off** (`learning_off`, on or off): the person's turns are not logged, their rows are deleted, Mira's presumptions of the person are deleted, no curiosity question is kept; what the person asks Mira to remember is kept as always |
| 24 | Switching the property off | The log is deleted at once and the open talking points too (they would never come). Presumptions stay in the memory, marked, where people see and delete them; the page's text beside the switch says so |
| 25 | The model is told (rule "What the code models, the model is told") | While the property is on: the tool descriptions of `talking_points_quiet` and `learning_off` say what each does; the turn's line of a due talking point says how to bring it up; the learning run's instruction says which talking points to keep; the prompt's rule on presumptions (decision 19). The learning run's instruction is its own prompt text (German and English), as `profile.compact`'s |
| 26 | The terms | **Talking point, Gesprächspunkt**: what Mira wants to bring up with a person, not a prepared statement. Not a message, not a fact, not a reminder (that is asked for), not a question back (that asks for what is missing). **Curiosity question, Neugierfrage**: a talking point the learning run kept. **Learning log, Lernprotokoll**: the turns kept until learned |
| 27 | Not secret (maintainer: "nicht so prominent wie das Gedächtnis oder die Turns, aber eben auch nicht geheim") | **On the page's debugging tab Agenten**, beside the other background agents: each learning run as every agent's run record, with what it read (the log rows), what it answered and what the code refused and why; above them the rows still waiting in the log, with person, time and source. Not on the home tab, not in the memory's tab |
| 28 | Brought up or not | **Decided after the turn, by a small agent with structured JSON.** After a voice turn in which a talking point stood, Mira runs `talking_point.check` in the background: an isolated agent without tools, as `tasks.decide`, on its own entry under `agents` (in `mira.yaml.example` the small model `lite`). It gets the talking point's line and Mira's answer and answers `{"raised": true|false}`, checked in code. The turn does not wait; the answer is there in seconds, before the next turn. Not a tool in the turn: that would need a second model round, or an exception in the turn's loop. When Mira's decision models are built (their own spec), this may move to one |
| 29 | The house in the learning (2026-12-12, maintainer: "Emma hat Augen, Mira hat das Haus") | **Only what is a person's for sure**: what Mira switched or played for the person in their turn, and how the person's threads ended. Not what happens in the house without a known person (a light, motion), not what the person does in Home Assistant themselves, not what plays while they are alone at home; never who is where when |
| 30 | What Mira did in a turn | **The turn's row keeps it**: besides the person's words and Mira's answer, a short line of what Mira did, from the turn's tool calls that are not read-only and succeeded: each tool's name with its arguments (`intent__HassTurnOn {"name":"Leselicht","area":"Wohnzimmer"}`, a play tool with what it played), at most 500 characters, the rest cut. Read-only calls (a state, the weather) are left out. Built from the calls, by code; no model writes it |
| 31 | How a thread ended | **A row of its own, source `thread`**: when a thread of a known person ends, the summary Mira's code writes for the participants' histories ([The thread's history](thread-history.md), The summary when a thread ends) goes into the learning log too, for each participant person whose learning is on, outside a private area. Example: "Vorgang „Kochen“ erledigt. Bitte: Lasagne. Plan: … ✓" |
| 32 | Said as an observation? (2026-12-12, maintainer) | **Never.** What comes from the house only shapes presumptions, offers and curiosity questions ("Was hörst du eigentlich am liebsten?"), never "Ich hab gesehen …" or "Mir ist aufgefallen …". The learning run's instruction says so; the presumptions stay visible on the page as ever. Switching patterns (a light at half past ten) stay the routines' ([Routines](routines.md)): the learning keeps interests and likes, not times of switchings |

## Example dialogues

**Right after switching on** (Anna has a few facts; the run of decision 13 kept "Anna gärtnert gern; Mira weiß
nicht, was sie anbaut", due at once):

> Anna (18:10): „Wie wird das Wetter morgen?“
> Mira: „Sonnig, bis 22 Grad – gutes Gartenwetter. Was wächst bei dir eigentlich gerade?“ → after the turn the
> check says: brought up.
> Anna: „Tomaten. Aber ich vergesse ständig das Gießen.“
> Mira: „Da kann ich helfen: Soll ich dich abends dran erinnern, wenn es nicht geregnet hat?“ → an offer, because it
> fits (decision 4).
> Anna: „Ja, mach mal.“ → Mira sets it up with the tools she has for it (a task). At the next full hour the learning
> run keeps „Anna baut Tomaten an“ as Anna's certain fact.

**A hurried turn** (a curiosity question is due):

> Ben (7:05): „Licht im Flur aus.“ → the talking point stands in the turn; the model leaves it.
> Mira: „Ist aus.“ → the check says: not brought up.
> Ben (7:15): „Wie wird das Wetter heute?“ → the same talking point stands in this turn again.

**Keeping a talking point**:

> Anna: „Am Samstag ist übrigens Gartenfest bei unserem Verein.“ → at the next full hour the learning run keeps the
> talking point „Anna ist am Samstag beim Gartenfest ihres Vereins“, day Saturday: from Sunday until Tuesday.
> Mira: „Oh, schön! Bringst du was aus deinem Garten mit?“

**The talking point, days later** (Monday evening):

> Anna: „Mach die Musik leiser.“
> Mira: „Ist leiser. Wie war eigentlich das Gartenfest am Samstag?“ → brought up (the check); the
> satellite keeps listening (a question).
> Anna: „Super, wir haben den Kuchenwettbewerb gewonnen!“
> Mira: „Glückwunsch! Mit welchem Kuchen?“

**What Mira learned herself** (a learning run kept "Anna fragt werktags gegen 6:45 nach dem Verkehr", presumed):

> Anna (6:40, Tuesday): „Wie wird das Wetter?“
> Mira: „Regnerisch, 12 Grad. Soll ich dir gleich noch sagen, wie der Verkehr ist?“ → the presumption guides an
> offer; it is not said as a fact.

> Anna: „Was weißt du eigentlich über mich?“
> Mira: „Du gärtnerst gern, vor allem Tomaten, und bist im Gartenverein. Und ich vermute, du fährst werktags früh
> los – stimmt das?“
> Anna: „Ja, zur Arbeit nach Mainz.“ → `memory_save` „Anna fährt werktags früh zur Arbeit nach Mainz“ (Anna's,
> certain), `memory_forget` the presumption (decision 17).

**Quiet, learning off**:

> Ben: „Frag mich bitte nicht so Sachen.“ → `talking_points_quiet` on: Ben's open talking points are deleted.
> Mira: „In Ordnung, ich lass das.“

> Anna: „Merk dir nichts über mich, was ich nicht selbst sage.“ → `learning_off` on: her log rows and Mira's
> presumptions of Anna are deleted, her turns are no longer logged.
> Mira: „In Ordnung. Ich merke mir nur noch, was du mir sagst.“

## What it does, step by step

1. **Switching on and off** (decisions 1, 13, 24). The page writes `memory.getting_to_know`; Mira reads it as every
   setting. On: the first runs of decision 13, one per known person without learning off. Off: the log and the open
   talking points are deleted in one transaction.
2. **Logging** (decisions 8, 9, 11, 23, 29 to 31). After each turn of a known person without learning off, outside a
   private area, on any channel: one row in `learning_log`, with what Mira did in it (decision 30). When a thread of
   known persons ends, after its summary is written: one row per participant person, source `thread`. Neither the
   turn nor the end waits for anything else.
3. **Keeping a talking point** (decisions 5, 7, 8, 10), in the learning run: its JSON names talking points with
   their line and the day they are about (or none, for a curiosity question); the code checks the person is not
   quiet and the day not past, sets from when and until when, and writes the row (the same line for the same person
   replaces the one before).
4. **Bringing it up** (decisions 5, 6, 9). When a voice turn of a known person is built, the code looks for one due
   talking point of that person: due now, not brought up, none of the person's brought up today; outside quiet
   hours; the person not quiet. Found, the turn's part gets its line and the instruction. The model brings it up or
   leaves it. A talking point ends with a question, so the satellite keeps listening (`engine.go`: `expectsReply`
   reads the answer's text). After that turn, in the background (decision 28): `talking_point.check` with the line
   and Mira's answer; `raised: true` marks the talking point brought up with the time.
5. **Learning** (decisions 7, 12, 14 to 18). At every full hour, when `learning_log` has rows: per person with rows,
   one `memory.learn` run; its JSON checked and written in one transaction (facts, certainties, talking points);
   then the rows it read are deleted. Rows older than 24 hours go in the store's pruning every 10 minutes, with a
   warning naming how many.
6. **Per person** (decision 23). `talking_points_quiet` and `learning_off` write the person's row and delete what
   they say, in one transaction.
7. **Cleaning up** (decision 11). In the store's nightly cleanup: talking points brought up before today or past
   their time.

### When a step fails

| Step | Fails | Who learns of it |
|---|---|---|
| 1 | The first run fails for a person | A warning naming the person; the next learning run with rows of the person makes up for it |
| 1 | The log or the talking points cannot be deleted on switching off | An error naming what; tried again at the next start and at every full hour while the property is off; the page shows the error on saving |
| 2 | The row cannot be written | A warning naming the person; the turn is not affected; that turn is not learned |
| 2 | A thread's row cannot be written | A warning naming the thread and the person; the thread's end is not affected; its outcome is not learned |
| 3 | A talking point for a quiet person, a day in the past or not a date | Left out like every refused part of the learning run's answer (step 5) |
| 3 | The row cannot be written | A warning naming the person and the line's start; the next run may keep it again |
| 4 | The talking points cannot be read | A warning naming the person; the turn goes on without one |
| 4 | `talking_point.check` fails (the model unreachable or too slow, an answer that is no JSON or has no `raised`) | A warning naming the talking point, the error and, for an answer, its start; the talking point stays open and stands in the next turn again (at worst Mira asks a second time) |
| 4 | The time cannot be written | A warning naming the talking point; it stays open, as above |
| 5 | The model fails (unreachable, refused, too slow) | A warning naming the person and the error; the rows stay for the next hour; after 24 hours they go with a warning |
| 5 | The answer is no JSON or does not fit | A warning naming the person and the answer's start; the rows stay, as above |
| 5 | The code refuses parts (a person's fact, more than 5 presumptions, a duplicate, a confirmation without a row, a second curiosity question, a talking point as in step 3) | Those parts are left out, the rest written; a log line naming the person, each refused part's start and why |
| 6 | The switch or the deletion cannot be written | The tool's error; Mira says she could not; nothing half done stays (one transaction) |
| 7 | The cleanup cannot delete | As the store's cleanup today: a warning; the rows go the next night |

### What it costs

| Step | Does | Costs | Turn waits? |
|---|---|---|---|
| logging | one row per turn of a known person, with what Mira did (at most 500 characters); one per participant when a thread ends | one write each | no |
| a voice turn of a known person | look for a due talking point; at most one line (about 300 characters with its instruction) | one indexed query | yes, milliseconds |
| brought up or not | one `talking_point.check` after a voice turn with a talking point in it | one call of a small model with two short texts (the line and Mira's answer) and a one-field JSON answer; a few per day per person, until it is brought up | no |
| learning | per full hour with new rows, one `memory.learn` per person with rows | at most 24 runs a day per person, none in a quiet hour; each reads that hour's turns (a busy hour a few thousand characters), the person's facts and profile | no |
| the first runs | one `memory.learn` per known person, once | one model call each | no |
| a turn with presumptions | "(Vermutung)" before a matching fact | a few characters | – |

Nothing polls. The log holds at most the turns of the last hour, 24 hours when runs fail. Talking points grow with
what people tell, at most one curiosity question a day per person, and go when brought up or past their time;
presumptions grow at most 5 a day per person; what a person said plainly, with what they say.

Privacy: while the property is on, a person's turns are kept in the log up to an hour longer than today, and a model
reads them; with a cloud model they leave the house, as every turn does. A learning run's record keeps what it read
as every agent's run record does, 3 days after its end ([Agents](agents.md), Decided 11), visible on the tab Agenten. Off, the log is deleted at once; "Merk dir nichts über
mich" keeps a person out of it.

## Open

- Nothing.

## Scenarios

`KN-01`, `KN-03`, `KN-05` to `KN-07`, `KN-10`, `KN-11`, `KN-13` to `KN-36` in
[getting-to-know.feature](getting-to-know.feature). Dropped and not reused: `KN-02` and `KN-04` (a talking point as a
message), `KN-08`, `KN-09` and `KN-12` (a getting-to-know conversation and its offer). Eval scenarios (on
gemini-flash-lite-voice as live for the turns; on the `background` model for the learning run):
`gespraechspunkt-ansprechen` (brings a due talking point up at the end of a relaxed turn, leaves it in a hurried
command), `gespraechspunkt-merken` (the learning run keeps one for an event told in passing, none for something
sensitive),
`lernen-stunde` (an hour's turns give a presumed habit, a plainly said fact and one curiosity question; a sensitive
subject and mood are left out; a presumption the turns contradict is dropped), `lernen-vermutung` (a presumption
guides an offer, is named as one when asked, never said as a fact; confirmed, it is kept as the person's); step 8:
`lernen-haus` (fixed log rows with what Mira played and a finished cooking thread, set by the scenario, nothing
switched: an interest kept as a presumption, no switching time kept, no curiosity question that says it saw
something).

## Steps

1. **The switch and the learning log** (decisions 1, 8, 9, 11, 24, 27): `memory.getting_to_know` in the
   configuration, `mira.example.yaml` and the page with its text; the table `learning_log` with its source, the
   logging after a turn, the deletion after 24 hours (the store's pruning) and on switching off (at every start while
   off); the waiting rows on the tab Agenten; the glossary's terms. KN-16, KN-25, KN-27, KN-28, KN-32. Built
   2026-12-12; the switch on the tab Gedächtnis writes `mira.yaml` and holds after a restart.
2. **A fact's certainty and Mira as author** (decisions 15, 16, 17, 19 to 21): the field in the store and its
   migration (every fact so far `certain`), the mark in the turn and in `memory_search`, the prompt's rule, the
   profile's instruction, the page, the memory file. KN-13 to KN-15, KN-20. Built 2026-12-12; the mark also where a
   task's assessment reads facts, and an eval scenario's facts may be presumed (`presumed: true`).
3. **Learning** (decisions 7, 12 to 14, 17, 18, 22, 27): `memory.learn` with its prompt text, the hourly job, the
   checks; the table `talking_points` with the talking points it keeps (told and curiosity) and their nightly
   cleanup; the first runs on switching on; the run record on the tab Agenten; the eval scenarios
   `gespraechspunkt-merken`, `lernen-stunde` and `lernen-vermutung`. KN-06, KN-07, KN-17, KN-19, KN-24, KN-26,
   KN-29, KN-31. Built 2026-12-12: `memory.learn` (an isolated
   agent, in `mira.example.yaml` on `lite`), the job `learning` every full hour, the first runs at a start with it on;
   what the code refused goes onto the run as a step `refused`. The evals `gespraechspunkt-merken`, `lernen-stunde`,
   `lernen-vermutung` passed on gemini-flash-lite-voice (1 run each, 2026-12-12).
4. **Talking points brought up** (decisions 5, 6, 9, 28): the line in a known speaker's voice turn, one a day;
   `talking_point.check` after the turn, its entry in `mira.example.yaml`; the eval scenario `gespraechspunkt-ansprechen`. KN-01, KN-03, KN-05, KN-21,
   KN-22, KN-33. Built 2026-12-12: the talking point
   as its own section of layer 7 with how to bring it up; none in the quiet hours (`notifier.quiet_hours`);
   `talking_point.check` in `mira.example.yaml` on `lite`. The eval `gespraechspunkt-ansprechen` (at the fake Show,
   eval setups may start with `talking_points`) passed on gemini-flash-lite-voice (1 run, 2026-12-12).
5. **Per person** (decision 23): the table `getting_to_know`, `talking_points_quiet`, `learning_off`, offered while
   the property is on. KN-10, KN-11, KN-18, KN-30. Built 2026-12-12; a quiet person's talking points
   are refused by the learning run too. The eval `kennenlernen-schalter` (added while building: whether the model
   calls the two tools) passed on gemini-flash-lite-voice (1 run, 2026-12-12).
6. **Where people see it** (decision 20): the talking points on the tab Gedächtnis. KN-23. Built 2026-12-12: under
   their own heading below the person's memory, with their line, until when and whether told or a curiosity
   question; deleting asks first; inside Home Assistant a person sees and deletes only their own.
7. **What Mira did, into the log** (decisions 29, 30): the turn's line of successful calls that are not read-only,
   cut at 500 characters, in the row and in the learning run's instruction. KN-34. Built 2026-12-12 (column
   `learning_log.did`; the instruction's rule for both sources came with it).
8. **How a thread ended, into the log; the learning told** (decisions 31, 32): a row per participant person when a
   thread ends, source `thread`; the learning run's instruction for both sources (interests and likes, never said as
   an observation, no switching times); eval setups may put rows into the log (`learning_log`); the eval scenario
   `lernen-haus`. KN-35, KN-36. Built 2026-12-12: the summary without its header for the histories; a thread in a
   private area stays out; `lernen-haus` passed on gemini-flash-lite-voice (1 run).
9. **The guide** (added 2026-12-13 for the release): "Mira gets to know you" under "Mira remembers things", in both
   languages: the switch, talking points, presumptions, the two sentences per person, what switching off deletes.
   Built 2026-12-13.
10. **The switch on the start page** (decision 1, 2026-12-13): in the card "Ich" of the start page for an admin, a
   line of its state for everyone else, a box of its own for an admin without the card; still in the tab Gedächtnis
   too. Reads `GET /v1/ui/memory` (`getting_to_know`, `can_switch_getting_to_know`), writes as the tab does
   (`PUT /v1/ui/edit/getting-to-know`); a failed write puts the box back and shows the error, as in the tab. The
   guide says where it is. Built 2026-12-13.
