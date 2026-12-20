# Questions of an automation – spec

Status 2026-12-20: steps 1 to 3 built (service 0.56.0 and the integration that names it, `QUESTION_SERVICE`). Scenarios: [automation-question.feature](automation-question.feature).
Builds on [Messages](messages.md) (a kind that waits, an answer that finds its thread through the announcement),
[Threads](threads.md) (Started by code, with fields; Assignment) and
[Messages to rooms, floors and labelled areas](room-receiver.md) (its receivers), which is built first. From issue #15
of the integration's repository.

## Goal

Some automations need a quick decision from whoever is in the room: "Die Küche wurde lange nicht gesaugt. Soll der
Sauger jetzt los?", "Möchtest du Musik zum Einschlafen?". Home Assistant's `assist_satellite.ask_question` can ask, but
the user then rebuilds what Mira does for messages (wait until someone is in the room, pick the satellite, do not talk
into another announcement, quiet hours), has to list the sentences that count as an answer, and the question passes
Mira by: nothing on her page, nothing she knows of later. A plain message does not do it either: a "ja" after its
announcement does not go back to the automation.

**An automation asks through Mira** (`mira.ask`): Mira delivers the question as she delivers a message, the model
takes the spoken answer to one of the answers the automation allows, and Home Assistant gets it as an event.

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | What it builds on (2026-12-20, maintainer) | A **thread of its own kind** with a **message that waits**, as a remote agent's question does (kind `agent_request`, [Messages](messages.md), decision 33): the message brings the question to its receiver, its entry leads to the thread, and an answer after the announcement finds the thread as every answer to an announced thread does ([Messages](messages.md), step 8). Not a plain message with answer options (asked again 2026-12-20, maintainer: A): an announced message counts as done once the next turn at that satellite is answered, so a "Wie spät ist es?" in between would close the question unanswered, while the thread stays open until it is answered or expires (corrected while building: the message is marked heard all the same, as every announced one; what stays open is the thread, see step 4); the thread brings the question, the allowed answers and `frage_beantworten` into exactly the turns that concern it, instead of a tool in every turn; its end has a hook (`Ended`) for the event `none`, a message's expiry has none; and its summary keeps the answer on the Plans tab and in the participants' history |
| 2 | How the answer comes back (2026-12-20, maintainer) | **As an event** `mira_answer`; `mira.ask` returns at once. No action that waits: it would hold the automation's run open for hours, would be gone with a restart of Home Assistant, and would keep an automation in mode `single` from starting again. An automation that goes on in the same run waits with `wait_for_trigger` on the event |
| 3 | What the answer is (2026-12-20, maintainer) | `answer`: one of the automation's `answers`, or `none` (nobody answered, the question expired or was dismissed, or what was said fits none of them); and always `text`, what was said, word for word (empty when nobody answered). Without `answers` the answer is `none` and `text` carries what was said. No asking back when an answer fits none: the automation sees the words and decides |
| 4 | How long it waits (2026-12-20, maintainer) | `expires_in` is **required**: an automation knows how long its question makes sense ("shall it go now?" not tomorrow). No default |
| 5 | When it is built (2026-12-20, maintainer) | **After** [Messages to rooms, floors and labelled areas](room-receiver.md): a question goes to a room, a floor or a label from the start |
| 6 | How an automation knows its answer (2026-12-20, maintainer) | **Only by its id**: `mira.ask` answers with `question_id`, the event carries it. No tag of the automation's own besides it: waiting on a tag or on an id is the same; a tag would only help a second automation catch an answer after a restart of Home Assistant, a nuisance not worth a second field |
| 7 | The thread's kind and where its instruction lives (2026-12-20) | A bundled skill **`frage`** (the skills stay German), always on as Mira's own targets are, with a **plan** target whose threads only Mira's code starts (built so 2026-12-20: a field target started by code is a proposal that waits for a yes, and its `thread_fill`/`thread_confirm` are what decision 8 avoids): the fields `question` and `answers`, the plan the question and the allowed answers, its source `mira.ask`. It **takes the kind `question`** (`takes: question`) and carries the announcement's instruction (`announce`), as `todo` and `termin` do ([Messages](messages.md), decisions 33, 34). The question's id is the thread's id |
| 8 | How the model gives the answer (2026-12-20) | A tool of the skill, **`frage_beantworten`** (`answer`, `text`), not `thread_fill` and `thread_confirm`: to those a "nein" reads as declining a proposal, and the thread would be cancelled instead of answering "nein". The tool takes `answer` only from the thread's `answers` (or `none`) and ends the thread as done |
| 9 | The kind of the message (2026-12-20) | A kind of its own, **`question`**: it waits for an answer like `agent_request`, gathers per receiver like the kinds that wait and counts in the line "Wartet noch"; its entry leads to the question's thread. Not `reply` (that one does not wait) and not `agent_request` (its answer goes to a remote agent) |
| 10 | Who may send it (2026-12-20) | The right **`messages.send`**, as `mira.send_message`: a question is a message that waits. No right of its own |
| 11 | Its receivers (2026-12-20) | As `mira.send_message` after [room-receiver](room-receiver.md): `receiver` (the house or a person) or one of `area`, `floor`, `label`; the house when none is given. Delivered as a message of that receiver is (also quiet hours, quiet mode, a room's quiet mode, the own room's hold). Not `private`/`confidential`: a question has no such field; to a person it goes the person's ways |
| 12 | Where the thread belongs (2026-12-20) | By its receiver ([Threads](threads.md), Assignment): a person's question to the person (`person:<key>`), a room's to the room (`area:<id>`), the house's, a floor's and a label's to the house: whoever answers in one of its rooms answers for all, as a message to the house is heard for all |
| 13 | How many answers (2026-12-20) | At most 10, each at most 60 characters; the question at most 500. A longer list is refused: the question is spoken, and nobody keeps ten options in mind |

## Example dialogues

Words and names are made up. The automation asked with `answers: [ja, nein]`, `area: kueche`, `expires_in: 1 h`.

1. **Asking** (someone enters the Küche, nothing else waits): Mira: "Die Küche wurde lange nicht gesaugt. Soll der
   Sauger jetzt los?" The satellite listens as after every announcement.
2. **A plain answer**: User: "Ja, mach." → `frage_beantworten(answer: ja, text: "Ja, mach.")`; Mira: "Gut, ich sag's
   weiter." The event: `answer: ja`, `text: "Ja, mach."`. The automation starts the vacuum; Mira does not.
3. **An answer in other words**: User: "Lieber nicht, wir kochen gleich." → `answer: nein`, `text: "Lieber nicht, wir
   kochen gleich."`.
4. **An answer that fits none**: User: "Erst in einer Stunde." → `answer: none`, `text: "Erst in einer Stunde."`;
   Mira: "Ich sag's weiter." The automation decides what that means.
5. **Something else after the announcement**: User: "Wie spät ist es?" → the model answers the time and does not call
   `frage_beantworten`; the question stays open and waits, as an unanswered announcement does.
6. **Later** (corrected while building): after the turn of 5 the message counts as heard, so "Was gibt's?" no longer
   reads it out. The thread stays open: the next turn of the same conversation still has it, and for a room's
   question every later turn in that room is shown it as waiting; an answer there goes on as in 2. A question to
   the house, a floor or a label is not shown again after that; it ends with its expiry (`none`).
7. **Dismissed**: User: "Frag mich das nicht mehr." → `frage_beantworten(answer: none, text: "Frag mich das nicht
   mehr.")`; the thread ends.
8. **Nobody answers**: after an hour the thread expires; the event `answer: none`, `text: ""`.
9. **Without answers** (`answers` left out, "Was soll ich zum Abendessen kochen?"): User: "Nudeln." → `answer: none`,
   `text: "Nudeln."`.

## What it does, step by step

1. **The action** `mira.ask` with `question`, `expires_in`, optional `answers`, and the receiver's fields (decision
   11). The integration checks that its service knows questions (version, as for room-receiver) and calls
   `POST /v1/questions` with `{"question", "answers", "expires_in" (seconds), "receiver" | "area" | "floor" |
   "label"}` and the caller's context. It answers the action with `{"question_id": "…"}` (`SupportsResponse.OPTIONAL`).
2. **The service** checks the fields (decision 13; `expires_in` above 0; the receiver as for messages) and starts the
   thread of `frage` by code (decision 7): fields `question`, `answers`, its place by decision 12, its expiry
   `expires_in` from now, the source `mira.ask` (the service does not get Home Assistant's context id). It puts the message of kind `question` with one entry, the
   question, leading to the thread, for the receiver and with the thread's expiry. It answers `201` with the thread's
   id.
3. **Delivery** is the message's: announced on entering one of the receiver's rooms (or at once where the receiver is
   heard), the ring, the afterword, `messages_read`; quiet hours and quiet modes as for every message. The
   announcement is worded with the `announce` of `frage`: say the question as it stands, without the answers read out
   as a list unless they are not yes or no.
4. **The answer**: the next turn at that satellite is linked to the thread ([Messages](messages.md), step 8), or the
   user picks it among several ("erst die Frage"). The thread's context gives the question, the allowed answers and
   the instruction of `frage`: an answer to the question goes into `frage_beantworten`, anything else is answered as
   usual and leaves the question open. The tool writes the answer into the thread's log, ends it as done, and its
   message's entry goes with it.
5. **The event**: when the thread ends (the hook `Ended`), the service fires `mira_answer` in Home Assistant over its
   connection (`fire_event`, as the alarm's cancel event): `question_id`, `answer`, `text`, `person` (the speaker's
   person key when recognised, else empty), `area` (the room it was answered in, else empty). Done: the tool's answer;
   expired or ended otherwise (`thread_cancel`, the page's "end"): `answer: none`, `text: ""`.
6. **Afterwards**: the thread's summary is kept as every thread's is (the Plans tab, the participants' history), so
   Mira knows later what was asked and answered.

## What the model is told

- The kind `question` in the kinds' list of `messages_read` and the announcement: through the `announce` of `frage`
  (decision 7), as every taking kind.
- The thread's context of a `frage` thread: the question, the allowed answers, and that `frage_beantworten` takes
  only an answer to the question; `none` with the words when they fit no answer or the user does not want to be
  asked.
- The tool's description: what `answer` and `text` are; the event is not the model's business and is not named.

## What it costs

| Step | Does | Costs | Waits? |
|---|---|---|---|
| `mira.ask` | integration → service; start a thread, put a message | 1 HTTP call; a few database writes | the automation waits milliseconds for the id |
| delivery | as a message (announcement worded) | one model call per announcement (`notify.compose`), as for every message | no turn |
| the answer | a turn linked to the thread; `frage_beantworten` | the turn's model calls as always; one database write; ends the thread | the turn waits milliseconds for the tool |
| the event | `fire_event` over the connection to Home Assistant | 1 WebSocket call per question, at its end | nothing waits |

Nothing grows with the number of questions beyond one thread and one message each.

## Errors

| What fails | What happens | Who learns of it |
|---|---|---|
| An answer is a boolean (`answers: [yes, no]` without quotes: YAML reads yes, no, on, off as true and false; found 2026-12-20 in the guide's cross-check) | the integration refuses the action: the answer was read as true or false, put the answers in quotes; nothing is sent. Not taken as the text "True": no automation would match it | the caller's error, naming the value (QA-12) |
| The service is older than questions | the integration refuses the action: "Mira {version} kennt keine Fragen; bitte den Mira-Service aktualisieren." | the caller's error (the automation's trace) |
| A field is wrong (empty question, `expires_in` ≤ 0 or missing, more than 10 answers, too long, two receivers, a place without a room, an unknown person) | refused, `400` with what is wrong; nothing started | the caller's error, naming the field and its value; a log line with the caller |
| The thread or the message cannot be stored | `500`; a thread started without its message is ended at once (it would wait for nobody), marked so that no event goes out | the caller's error; log line with the error and the question's start |
| The skill `frage` is switched off (`enabled: false` in `mira.yaml`) | `503`, nothing started | the caller's error "the skill frage is switched off; questions cannot be asked"; a log warning with the question's start |
| `frage_beantworten` with an answer not in `answers` | refused; the tool says the allowed answers | the model, from the tool's answer |
| `frage_beantworten` outside a `frage` thread, or the thread has ended | refused, as every target tool outside its thread | the model |
| `fire_event` fails | retried as [Retries](retry.md), row 13 says (a lost connection, a timeout: up to 3 attempts, exponential from 1 s); a refusal is fatal. Giving up: the answer stays in the thread's summary | log warning `could not tell Home Assistant the answer` with the question's id, the answer and the error; the automation's `wait_for_trigger` runs into its own timeout |
| The service restarts while a question is open | the thread and its message are stored and go on; its expiry is checked as every thread's | — |
| Home Assistant restarts while a question is open | the event still comes when it is answered; a run waiting in `wait_for_trigger` is gone (decision 6) | — |

## Steps

1. **The service**: the kind `question`; the skill `frage` (target, `takes`, `announce`, the tool
   `frage_beantworten`, its texts in German, English and Italian); `POST /v1/questions` with its checks; the event at
   the thread's end. What the model is told comes in this step (CLAUDE.md, design rules). Built 2026-12-20
   (`internal/question`); QA-01 to QA-09 in Go; evals `112-frage-antwort.yaml` (QA-02) and
   `113-frage-andere-frage.yaml` (QA-06), the runner's message step got `question` and `answers`.
2. **The integration**: `mira.ask` (fields with selectors, the response, the version check, texts in German,
   English and Italian), its `services.yaml`; a coded e2e test on the test HA that the event arrives with its
   `question_id`. Built 2026-12-20; QA-10 and QA-11 in pytest, QA-10's call `fire_event` in Go. No e2e test on the test
   HA (corrected while building): that `fire_event` reaches Home Assistant's bus is Home Assistant's own, and the
   service already relies on it with the same call for the urgent calls and the alarm; the action and its response
   run in pytest against Home Assistant's own code.
3. **The guide**: a paragraph in the automations' chapter (both languages) with a made-up example, `mira.ask` and an
   automation that waits for `mira_answer`. Built 2026-12-20 (chapter "In Home Assistant").

## Open

None.
