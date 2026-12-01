# Calls for urgent messages – spec

Status 2026-12-01: specified, not built. Scenarios: [urgent-calls.feature](urgent-calls.feature).

## Goal

A water leak or a smoke alarm must reach someone. Today an urgent message (importance 3) is spoken at once on
every satellite and sent to everyone privately (Telegram, the companion app), and then nothing more happens, also
when nobody heard it. With Mira FRITZ!Box's phone line (`mira_fritz.call`, since its 0.4) Mira can phone: when
nobody acknowledged an urgent message after 5 minutes, she calls the household's persons one after the other and
tells them; the one who answers can talk with her ("Was ist los?") and says that they take care of it.

## The concept it hangs on

- **The urgent message** ([Messages](messages.md), kind `urgent`, decision 17): importance 3, delivered at once
  (`notifier.urgent`), acknowledged by `message_ack` or on the page. The call is one more step of its delivery, in
  the notifier; it is no new kind and no tool for the model.
- **Mira FRITZ!Box's line** (miraassist/mira-fritz, its spec of the line, "Calling out"): `mira_fritz.call` with
  `number`, `message` (the words said when the callee answers), `conversation: true` (the line listens on, as on a
  call taken, with Mira as the conversation agent); it answers `answered`, `not_reached` (30 s without answer, busy,
  refused) or `line_busy` (a call is on the line), not at the call's end. It calls only numbers of the box's phone
  book.
- **The phone book** (`get_phonebook`, as the skill `telefon` reads it, [Phone](phone.md)) and its matching of a
  name to contacts (`phone.match`).

Departures, with the reason:

- `docs/spec/messages.md` says of `urgent`: "escalated until heard"; the code delivers it once. This spec makes the
  call that escalation; the line of messages.md is changed to name it.
- The wait after an answered call is a time, not a signal: the line reports no end of a call (its spec has none), so
  Mira cannot see when the callee hung up. Decision 7 names it; an end event of the line would replace it.

## Decided (2026-12-01, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | When Mira calls | When nobody acknowledged the urgent message 5 minutes after it was delivered (choice 1A). Not chosen: at once beside the announcement; only when nobody is at home |
| 2 | Whom | The persons, one after the other, until one says they take care of it (2A): first the receiver of the message when it is for one person, then the others in the order of Home Assistant's person list (by name). Answered without that: the next is called too (follow-up A) |
| 3 | The number | From the FRITZ!Box's phone book, by the person's name as "Ruf Stefan an" finds it (3A): the contact whose whole name it is, else the one that has every word of it; of its numbers the mobile, else the main one, else the only one. No contact, or more than one: the person is not called, and a repair says so. The page shows each person's number's contact and kind ("Notruf: Stefan Rinke, Handy") |
| 4 | When the message is done | When the callee says in the call that they take care of it: Mira acknowledges it then (`message_ack`, 4B). Answering alone is not enough |

Taken while specifying (2026-12-01), to be confirmed by the maintainer:

| # | Question | Decision |
|---|---|---|
| 5 | When it is on | When Home Assistant has the action `mira_fritz.call` (Mira FRITZ!Box 0.4 or newer with its line set up). No setting |
| 6 | What is said | Mira's own words, made by the model that words announcements (`notify.compose`) from the message, beginning with who calls: "Hier ist Mira mit einer dringenden Nachricht: Im Keller ist Wasser ausgetreten." In the person's language |
| 7 | How long after an answered call | 3 minutes for the callee to say they take care of it; then the next person. A time, as the line reports no end of a call (above) |
| 8 | The line busy | The same person again after 1 minute, at most 3 times; then the next |
| 9 | Nobody took care of it | After the last person, nothing more: the message stays open, the log says that nobody was reached. No second round |
| 10 | What the model is told in the call | A turn from the line while an urgent call is open gets, in its extra context: whom Mira called and why, the message's id, and to acknowledge it with `message_ack` when the person says they take care of it; not when they only listened. The same for a call into the line while the message is open |
| 11 | Mira stops while calling | The calls end; at her start an urgent message delivered and open is called again after its 5 minutes, counted from its delivery: when they passed, at once |

## What it does

1. **Delivered** (as today): the notifier delivers an urgent message (spoken, private). With the line (decision 5),
   it notes the message for calling, due 5 minutes after its delivery.
2. **Due**: Mira reads the message again. Acknowledged, expired or gone: nothing. Else she makes the list of whom to
   call (decision 2) and the words to say (decision 6), once.
3. **A call**: `mira_fritz.call` with the person's number, the words, `conversation: true`.
   - `answered`: while the call goes on, turns from the line carry the note of decision 10. After 3 minutes
     (decision 7) Mira reads the message: acknowledged: done; else the next person.
   - `not_reached`: the next person at once.
   - `line_busy`: decision 8.
   - an error of the action: the log, the next person.
4. **The end**: someone acknowledged it (in the call or elsewhere, on the page, by voice): no more calls; checked
   before every call. The list done without: decision 9.

What it costs: per urgent message one read of the phone book, one model call for the words, one action per call
(each a real phone call, which may cost money and rings real people), a read of the message before each call. The
turn waits for nothing of it: it runs in the notifier's background.

## The person's number on the page

On Mira's page, at each person (Setup → Persons): "Notruf: <contact>, <kind>" or what is missing ("Notruf: kein
Kontakt im Telefonbuch", "Notruf: mehrere Kontakte: …"). Shown only with the line. `GET /v1/ui/urgent_calls`: per
person its contact's name and the number's kind (never the number), or the problem. Cost: one read of the phone
book per opening of the page.

## The repair

With the line, a person without a contact or with more than one is a problem in Mira's status (a repair in Home
Assistant): "Für einen Notruf findet Mira <name> nicht im Telefonbuch der FRITZ!Box …". Checked at Mira's start and
when the persons change.

## State table

| # | Transition | Trigger | Signal | How Mira learns it | Checked |
|---|---|---|---|---|---|
| 1 | The call is answered | `mira_fritz.call` | the action answers `answered` | its response | on a real box by Mira FRITZ!Box (line.md, "Callee answers", 2026-12-01); the fake line answers the same (2026-12-01) |
| 2 | Not answered in 30 s, busy, refused | the action | `not_reached` | its response | the fake only (2026-12-01); line.md's row "Not reached" is not checked on a real box |
| 3 | The line has a call | the action | `line_busy` | its response | the fake only (2026-12-01); line.md names it (Calling out), no row of its table |
| 4 | The callee speaks | the line | a turn from the line's device (its `assist_satellite` of the platform `mira_fritz`) | the turn at Mira's conversation API | not checked |
| 5 | The callee takes care of it | the model in the call | `message_ack` with the message's id | the message's state `acked` | not checked |
| 6 | The callee hangs up | the callee | none: the line reports no end | not known; decision 7 | — |
| 7 | Acknowledged elsewhere | the page, a satellite | the message's state `acked` | read before each call | not checked |

Interrupting: acknowledging the message anywhere ends the calls (row 7); a person who answers and hangs up without a
word makes the line hang up (line.md, decision 29), and the next is called after decision 7's time.

## Errors

| Where | What fails | What happens | Who learns of it |
|---|---|---|---|
| Due | the message cannot be read | no call now; tried again after 1 minute, 10 times (a retryable error of the database, [Retries](retry.md)) | the log |
| Due | the phone book cannot be read | no call; the same retry | the log; the message was delivered as before |
| Due | wording fails | the message's own text is said, with "Hier ist Mira mit einer dringenden Nachricht:" before it | the log |
| A person | no contact or several | skipped | the repair (above), the log at the call |
| A call | the action fails (Home Assistant's error, the line not registered) | the next person | the log with the error |
| The end | nobody took care of it | nothing more (decision 9) | the log: "nobody was reached for the urgent message" |
| Turn | the line's device unknown | the note is not added; the model hears only the line's own prompt | — (the call goes on as a normal call) |

## Steps

1. **Try on the test HA**: the fake Mira FRITZ!Box gets `call` (answers per number: answered, not reached, line
   busy; records what was asked) and a line device with an `assist_satellite`; rows 1 to 5 and 7 of the state table
   with it. A real call only with the maintainer's yes (it rings a real phone). Fill in the table.
2. **The calls** in the service: the note at delivery, the due check, the list, the words, the calls and their
   answers, the note in the line's turns, the repair, `GET /v1/ui/urgent_calls`; messages.md's line. UC-01 to UC-08.
3. **The page and the guide**: the line at each person; the guide (both languages) in "Nachrichten" and Mira
   FRITZ!Box's chapter. UC-09.
