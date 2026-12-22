# Calls for urgent messages – spec

Status 2026-12-07: built, steps 1 to 4, run on the test HA against the fake line (Mira FRITZ!Box 0.6.0's interface);
a real call not yet (it rings a real phone). Step 5 (the event for automations and `mira.ack_message`, asked for in
miraassist/mira-app#9) built 2026-12-07, in unit tests (Go and pytest). Scenarios: [urgent-calls.feature](urgent-calls.feature).

## Goal

A water leak or a smoke alarm must reach someone. Today an urgent message (importance 3) is spoken at once on
every satellite and sent to everyone privately (Telegram, the companion app), and then nothing more happens, also
when nobody heard it. With Mira FRITZ!Box's phone line (`mira_fritz.call`, since its 0.4) Mira can phone: when
nobody acknowledged an urgent message after 5 minutes, she calls the household's persons one after the other and
tells them; the one who answers can talk with her ("Was ist los?") and says that they take care of it. Mira
FRITZ!Box 0.6.0 reports the end of every call (`call_ended`), so Mira moves on when a call is over, not after a
fixed time.

## The building blocks it hangs on

- **The urgent message** ([Messages](messages.md), kind `urgent`, decision 17): importance 3, delivered at once
  (`notifier.urgent`), acknowledged by `message_ack` or on the page. The call is one more step of its delivery, in
  the notifier; it is no new kind and no tool for the model.
- **Mira FRITZ!Box's line** (miraassist/mira-fritz 0.6.0, its spec of the line, "Calling out" and "The end of a
  call", decisions 34 to 39; asked for by this spec): `mira_fritz.call` with `number`, `message` (the words said when
  the callee answers), `conversation: true` (the line listens on, with Mira as the conversation agent). It answers
  as soon as the call is dialed: `{"result": "dialing", "call_id", "conversation_id"}`, or `{"result": "line_busy"}`
  when a call is on the line (nothing dialed). Every call dialed or taken ends with exactly one event `call_ended` of
  the event entity "Anrufe" at the device "Phone for Assist" (found by platform `mira_fritz` and unique id
  `<entry_id>_line-calls`), with `call_id`, `direction` (`out`, `in`), `reason` (`not_reached`, `hung_up`,
  `silence`, `done`, `failed`, `stopped`) and `seconds`; no number, no name. `conversation_id` is the conversation
  every turn of the call carries. It calls only numbers of the box's phone book.
- **The phone book** (`get_phonebook`, as the skill `telefon` reads it, [Phone](phone.md)) and its matching of a
  name to contacts (`phone.match`).

Departures, with the reason:

- `docs/spec/messages.md` said of `urgent`: "escalated until heard"; the code delivered it once. This spec makes the
  call that escalation; the line of messages.md names it (2026-12-01).
- None besides: the call's end is a signal of the line (`call_ended`); a time only as a safety net (decision 7).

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
| 5 | When it is on | When Home Assistant has the action `mira_fritz.call` and the entity registry the event entity of the line's calls (Mira FRITZ!Box 0.6.0 or newer with its line set up). No setting. An older Mira FRITZ!Box (the action without the entity): no calls, a line in the log at the start |
| 6 | What is said | Mira's own words, made by the model that words announcements (`notify.compose`) from the message, beginning with who calls: "Hier ist Mira mit einer dringenden Nachricht: Im Keller ist Wasser ausgetreten." In the person's language |
| 7 | When the next is called | When the call's `call_ended` comes (any reason) and the message is still open; a safety net of 15 minutes when no event comes (the event lost, Home Assistant restarting), then the same |
| 8 | The line busy | Mira waits for the next `call_ended` of the line (the call on it is over), at most 5 minutes, and calls the same person again; 3 times at most, then the next |
| 9 | Nobody took care of it | After the last person, nothing more: the message stays open, the log says that nobody was reached. No second round |
| 10 | What the model is told in the call | A turn whose `conversation_id` is the call's (from the response, until its `call_ended`) gets, in its extra context: whom Mira called and why, the message's id, and to acknowledge it with `message_ack` when the person says they take care of it; not when they only listened. No other turn gets it, a later call into the line neither. In that turn the called person counts as the asker for that message, so `message_ack` may quit it although the turn knows no person otherwise (2026-12-22, [Messages](messages.md), sender and receiver, step 4) |
| 11 | Mira stops while calling | The calls end; at her start an urgent message delivered and open is called again after its 5 minutes, counted from its delivery: when they passed, at once |

Decided 2026-12-07 (the maintainer, on miraassist/mira-app#9: a household without a FRITZ!Box, its phone at an
Asterisk and Home Assistant's "Voice over IP"; reworking Mira FRITZ!Box to register at any SIP server was too much for
that case):

| # | Question | Decision |
|---|---|---|
| 12 | Other ways to reach someone | An event on Home Assistant's bus, `mira_urgent_unacknowledged`, when an urgent message is still open 5 minutes after its delivery; whoever wants listens to it and builds what they like (a call through a VoIP satellite, an SMS, a siren) as an automation. Always fired, with the line or without (choice 3A); with the line Mira calls as well. Not chosen: a script as the line's call action (a script cannot report the call's course); a VoIP satellite as a second line (Home Assistant's VoIP calls back one SIP contact and dials no number) |
| 13 | What the event carries | The message itself: `message_id`, `text` (as it was spoken), `receiver` (the person's key, empty for the house), `language` (Mira's language for the receiver, else the house's). No words for the model: an automation that starts a conversation writes its own `extra_system_prompt` (with the id, so the model can acknowledge with `message_ack`) |
| 14 | Acknowledging from an automation | A new action of the integration, `mira.ack_message` with `message_id`: the automation decides when the message is done (an SMS answered, a button pressed, a call ended). It acknowledges any message, as the page with the service's token does; the calls of the line stop at their next check (decision 4, row 7) |

Taken while specifying (2026-12-07), confirmed by the maintainer the same day:

| # | Question | Decision |
|---|---|---|
| 15 | Mira restarts | As decision 11: an urgent message delivered and open at Mira's start gets its event after its 5 minutes, at once when they passed, also when it had one before the stop. Mira keeps no mark that it was fired: a second event after a restart is a nuisance, a lost one is not |
| 16 | The event cannot be fired | Home Assistant's connection lost or a timeout: tried again (`internal/retry`), 3 tries, waiting 1 and 2 s; a refusal (the token no admin's, a wrong request) at once. Given up: an error in the log with the message's id; the calls of the line go on |

## What it does

1. **Delivered** (as today): the notifier delivers an urgent message (spoken, private). It notes the message, due 5
   minutes after its delivery: with the line or without (decision 12; before step 5 only with the line).
2. **Due**: Mira reads the message again. Acknowledged, expired or gone: nothing. Else she fires the event
   `mira_urgent_unacknowledged` (decisions 12, 13, 16). Without the line that is all; with it she makes the list of
   whom to call (decision 2) and the words to say (decision 6), once.
3. **A call**: `mira_fritz.call` with the person's number, the words, `conversation: true`.
   - `dialing`: Mira keeps `call_id` and `conversation_id`; turns with that conversation carry the note of decision
     10. At the call's `call_ended` (or the safety net, decision 7) Mira reads the message: acknowledged: done; else
     the next person. The reason is logged (`not_reached`: nobody answered; the others: answered).
   - `line_busy`: decision 8.
   - an error of the action: the log, the next person.
4. **The end**: someone acknowledged it (in the call or elsewhere, on the page, by voice): no more calls; checked
   before every call. The list done without: decision 9.

What it costs: per urgent message open after 5 minutes one `fire_event` on Home Assistant's connection; with the
line besides one read of the phone book, one model call for the words, one action per call
(each a real phone call, which may cost money and rings real people), a read of the message before each call. The
turn waits for nothing of it: it runs in the notifier's background.

## The event and the action for automations

**The event** `mira_urgent_unacknowledged`, fired by the service on Home Assistant's bus (`fire_event` on its
connection, as `mira_started`), once per urgent message when it is due and open (decision 15 for a restart):

```yaml
event_type: mira_urgent_unacknowledged
data:
  message_id: "…"        # for mira.ack_message and for message_ack in a conversation
  text: "Im Keller ist Wasser ausgetreten."
  receiver: "stefan"     # the person's key, "" for the house
  language: "de"
```

**The action** `mira.ack_message` of the integration, field `message_id` (required): the integration calls the
service's `POST /v1/ui/messages/{id}/ack` with its token and no user header, so every message can be acknowledged.
The route is there since the service's 0.6.18: the action needs no newer service, and `MIN_SERVICE` stays. What it
does with the answer:

| The service's answer | The action |
|---|---|
| 200 | done, no response |
| 404 (no such message) | the error "Mira knows no message with this id" (translated), naming the id |
| another error, the service not reached | the error "Mira could not acknowledge the message: <error>" (translated); not tried again, the automation's trace shows it (as `mira.check`) |

An acknowledged or expired message acknowledged again: 200, its state `acked` (as on the page).

**The guide** ("Nachrichten" in both languages) shows one automation: on the event,
`assist_satellite.start_conversation` on a satellite with the text and an `extra_system_prompt` that names the
message's id and says to acknowledge it with `message_ack` when the person takes care of it; a second example
acknowledges with `mira.ack_message` (a button of a notification).

## The person's number on the page

On Mira's page, at each person (Setup → Persons): "Notruf: <contact>, <kind>" or what is missing ("Notruf: kein
Kontakt im Telefonbuch", "Notruf: mehrere Kontakte: …"). Shown only with the line. `GET /v1/ui/urgent_calls`: per
person its contact's name and the number's kind (never the number), or the problem. Cost: one read of the phone
book per opening of the page.

## The repair

With the line, a person without a contact, with more than one, or whose contact has no number to call is a problem
in Mira's status (a repair in Home Assistant). Checked at Mira's start and when the persons change.

Decided 2026-12-04 (the maintainer: "1 und A"), after the live repair read "The skill Elke is not running" with a
German sentence inside an English text:

- **Its own repair, in the user's language.** The problem carries `source: urgent_call`, the case as `kind`
  (`no_contact`, `several`, `no_number`) and its words in `args` (`names` for several, `contact` for no number);
  `name` is the person. The integration writes title and text from its own translations: "Mira cannot phone Elke
  for urgent messages" / "Mira kann Elke bei dringenden Nachrichten nicht anrufen", and what to do in the FRITZ!Box's
  phone book. `text` stays, in Mira's language, for an integration before this; both new fields are optional both
  ways.
- **Taken away when it is fixed**, like every problem of Mira's status.
- **An unknown source or case** (a newer service): the integration shows a neutral repair "Mira reports a problem:
  <name>" with `text`, and writes a warning naming the source and kind; never another kind's title. An urgent call
  without a known `kind` gets its own title with `text`.

## State table

| # | Transition | Trigger | Signal | How Mira learns it | Checked |
|---|---|---|---|---|---|
| 1 | Dialed | `mira_fritz.call` | `result: dialing` with `call_id` and `conversation_id` | its response | 2026-12-01, the fake line: Ben (the receiver) dialed on his mobile, the words worded by the model |
| 2 | The line has a call | the action | `result: line_busy` | its response | the fake line answers it (2026-12-01); the path in Go (UC-05) |
| 3 | The callee speaks | the line | a turn with the call's `conversation_id` | the turn at Mira's conversation API | 2026-12-01, the fake line: "Was ist denn genau passiert?" with the call's conversation answered from the message, not acknowledged |
| 4 | The callee takes care of it | the model in the call | `message_ack` with the message's id | the message's state `acked` | 2026-12-01, the fake line: "Okay, ich kümmere mich darum." → `message_ack`, the message `acked`, nobody else called |
| 5 | The call is over (hung up, silence, failed, stopped) | the callee, the line | `call_ended` with the `call_id` | a subscription to the state of the line's event entity, filtered to it | 2026-12-01, the fake line (`hung_up`, `silence`): the next person called, or the end; line.md: "hung up by the callee" and "ends in silence" not checked on a real box yet |
| 6 | Not reached (30 s, busy, refused) | the box | `call_ended` with `not_reached` | as row 5 | 2026-12-01, the fake line: Anna not reached, Ben called at once; line.md's "Not reached" not checked on a real box |
| 7 | Acknowledged elsewhere | the page, a satellite, an automation (`mira.ack_message`) | the message's state `acked` | read before each call | not checked |

Interrupting: acknowledging the message anywhere ends the calls (row 7); a person who answers and hangs up without a
word makes the line hang up (line.md, decision 29: `call_ended` with `silence`), and the next is called.

## Errors

| Where | What fails | What happens | Who learns of it |
|---|---|---|---|
| Due | the message's state cannot be read | taken as open: an urgent message is rather called once more than not at all (built 2026-12-01) | the log |
| Due | the event cannot be fired | decision 16: retryable errors tried 3 times, a refusal at once; the calls go on | the log (a warning per retry, an error when given up, with the message's id) |
| Due | the phone book cannot be read | read again a minute later, 3 times; then nobody is called | the log (an error at the last); the message was delivered as before |
| Due | wording fails | the message's own text is said, with "Hier ist Mira mit einer dringenden Nachricht:" before it | the log |
| A person | no contact or several | skipped | the repair (above), the log at the call |
| A call | the action fails (Home Assistant's error, the line not registered) | the next person | the log with the error |
| The end | nobody took care of it | nothing more (decision 9) | the log: "nobody was reached for the urgent message" |
| Turn | a turn without the call's `conversation_id` | no note; the model hears only the line's own prompt | — (the call goes on as a normal call) |

## Steps

1. **Try on the test HA**: the fake Mira FRITZ!Box as 0.6.0: `call` answers `dialing` with the ids or `line_busy`,
   the event entity "Anrufe" at the device "Phone for Assist" fires `call_ended` (not reached at once; an answered
   call when a test ends it, `mira_fritz.fake_end_call`), the line's `assist_satellite`; every row of the state table
   with it. A real call only with the maintainer's yes (it rings a real phone). Fill in the table. Built 2026-12-01
   with the interface before 0.6.0; to be brought to 0.6.0.
2. **The calls** in the service: the note at delivery, the due check, the list, the words, the calls and their
   answers, the note in the line's turns, the repair, `GET /v1/ui/urgent_calls`; messages.md's line. UC-01 to UC-08.
3. **The page and the guide**: the line at each person; the guide (both languages) in "Nachrichten" and Mira
   FRITZ!Box's chapter. UC-09.
4. **The repair in the user's language** (built 2026-12-04): `kind` and `args` in the service, the integration's
   translations and its handling of unknown sources. UC-10 in Go, UC-11 to UC-13 in pytest.
5. **The event and `mira.ack_message`** (built 2026-12-07; miraassist/mira-app#9, decisions 12 to 16): in the service the due check
   for every urgent message, the line or not, and the event before the calls; in the integration the action with its
   translations and `services.yaml`; the guide's examples (both languages). UC-14 to UC-17 in Go, UC-18 and UC-19 in
   pytest. Minor versions of both sides; neither minimum raised (the action uses a route of 0.6.18). Nothing to try
   on the test HA first: the event is fired as `mira_started` is, and no flow waits for a signal.
