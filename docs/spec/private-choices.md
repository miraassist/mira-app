# Choices in a private question (buttons) – Spec

Status 2026-11-24: decided (decision 1 by the maintainer, 2 to 12 taken while writing); the state table checked on
the test HA (2026-11-24, the test HA's Telegram bot and the maintainer's phone); steps 2, 3, 5 and 6 built (released
in 0.41.0); step 4 withdrawn. Scenarios: [private-choices.feature](private-choices.feature) (PC-01 to
PC-10; PC-07 and PC-08 withdrawn).

## Goal

Mira asks a person privately: over their channel, Telegram or the Home Assistant companion app, not at a speaker
others may hear. Today the person answers by writing back (Telegram) or by speaking to the app's Assist. A quick
answer should be a tap: "Ja" or "Nein", or one of up to three proposals. A changed answer is still written or spoken.

## The building blocks it hangs on

- **A person's channels** ([Channels](channels.md), [Messages](messages.md)): private messages go over the person's
  Home Assistant notify targets.
- **A thread bound to the person** ([Threads](threads.md)): it follows the person to every satellite and into
  Telegram; an answer there lands in the same thread.
- **A pending confirmation** ([Hooks](hooks.md), `confirm`): a call parked until the user's yes.

New is only the tap: buttons on the private message, and the tap as the answer.

## Decisions

### By the maintainer (2026-11-24)

| # | Question | Decision |
|---|---|---|
| 1 | How a person answers a private question | Both: buttons for the quick answer, a message (Telegram chat, the app's Assist) for a changed one |
| 1a | Where a chosen proposal goes (2026-11-24, A) | The thread's target names the field, `chosen: <field>`; its proposals are the lines of its field `proposals` (as `termin` has). A tap on proposal n puts line n into that field and says yes. A target without `chosen` gets no proposal buttons; `chosen` naming no field, or a target without `proposals`, is a problem of the skill |

### Taken while writing (2026-11-24)

| # | Question | Decision |
|---|---|---|
| 2 | Which questions get buttons | A thread waiting for a yes (its buttons "Ja" and "Nein"), and a thread waiting for a choice among proposals (one button per proposal, at most three, and "Nein"); asked over a private channel only. Every other private message stays without buttons |
| 3 | Telegram | `telegram_bot.send_message` with `inline_keyboard` (one row per button, "Label:/data", no space after a comma: it goes into the next label); the data **must begin with "/"**: without it Home Assistant takes the whole pair as an upper-cased label (seen 2026-11-24: "Vorschlag 2:mira:t1:2" became the label "ORSCHLAG 2:MIRA:T1:2"). The tap arrives as the state of the bot's event entity with `event_type` `telegram_callback`: `data`, `command` and `args` (the data split at spaces), `chat_id`, `user_id`, `id` (a string), `message.message_id`. Mira answers it with `telegram_bot.answer_callback_query` **at once** (minutes later Telegram refuses: "Query is too old") and removes the buttons with `telegram_bot.edit_replymarkup` (an empty list); that edit fires a `telegram_sent` state of the same entity, which Mira passes over |
| 4 | The companion app | `notify.mobile_app_<device>` with `data.actions` (`action`, `title`; one more with `behavior: textInput` for a typed answer) and a `tag`; the tap arrives as the event `mobile_app_notification_action` with `action`, `reply_text` (for the typed answer), `tag`, every action's key and title, `device_id`, and in its `context` the `user_id` of the app's Home Assistant user (seen 2026-11-24 on an Android phone). Android shows three actions: so with proposals the first two and "Antworten", whose typed text ("nein", "den dritten") is a turn of the person (decision 12); Telegram shows all three and "Nein". The message lists the proposals numbered (at most three). The buttons show when the notification is expanded; a tap on the notification itself only opens the app |
| 5 | Tying a tap to its question | `<id>`, a short id of the question Mira keeps (12 characters), and `<choice>`, `yes`, `no` or `1` to `3`. In Telegram the data is `/mira <id> <choice>` (decision 3: it must begin with "/"; it comes back as `command` `/mira` and `args`); in the app the action is `mira:<id>:<choice>`. Telegram allows 64 bytes of data (its Bot API); the companion app's docs advise an id in the action, since actions are shared across notifications |
| 6 | Who may answer | Only the person asked: in Telegram the chat the question went to, in the app a tap whose event's `context.user_id` is the person's Home Assistant user. Another tap: refused, a log line |
| 7 | What a tap does | Code, no model: "Ja" confirms the thread (`thread_confirm`'s path); a proposal fills the thread's field with it and confirms; "Nein" ends the thread as declined. The same as the person's typed "ja", "nein" or "den zweiten", only without a turn |
| 8 | ~~A tap on a pending confirmation~~ | Withdrawn 2026-11-24 (the maintainer, C): a held thing (a mail to a new recipient) is a thread, not a pending confirmation; `confirm` stays the guard for one call in a turn (a lock). Instead: decision 13 |
| 9 | After the tap | Telegram: the callback is answered at once ("Erledigt.", "Abgelehnt."; before the thread's work, which may take longer) and the buttons removed, so a second tap cannot come; the app: the notification stays until the person clears it (removing it is not in the app's docs read) |
| 10 | A tap that comes late | The thread or the pending confirmation is gone (ended, expired): the tap does nothing; Telegram's callback answer says "Das ist schon erledigt."; a log line with the id |
| 11 | How Mira hears taps | Push: a subscription to the Telegram bots' event entities' state changes (filtered to them) and to the event `mobile_app_notification_action`; the handler only passes the tap on (the subscription rule) |
| 13 | A thread that asks privately (2026-11-24, the maintainer, C and A) | A target may say `private: true`: when its thread proposes (waits for a yes), the proposal is not said in the turn but goes to the thread's person as a private message of the thread, with its buttons; the turn gets "asked privately" and says only that. Its text: the request and the fields, one per line, the long ones last |
| 15 | A server tells a thread's finish from a model's call | The finish `tool` puts `io.mira-assist/thread` (the thread's id) into its call's `_meta`; calls of a turn never carry it. A server may then do a step (send to a new recipient) only on a thread's finish, after the person's yes |
| 14 | Such a thread without a known person, or the person without a private channel | Taken while writing: the proposal is said in the turn as for any thread, with a log line naming the thread and why; the person may still answer by voice |
| 12 | A typed answer | Unchanged: the Telegram message or the app's Assist is a turn of the person and finds the thread; the app's "Antworten" text (`reply_text`) is taken as such a turn |

### Buttons that say what they do (2026-11-24, the maintainer, 1A, 2A, 3A)

Seen in the first run with a reply to a mail: "Vorschlag 1" and "Nein" do not say what a tap does.

| # | Question | Decision |
|---|---|---|
| 16 | Who names the buttons | The thread's target, `labels` per language (`de`, `en`): `yes`, `no` (a yes/no question), `choose` (a proposal, with `{n}` for its number), `other`, `dismiss` (with proposals), `ask` (the question after `other`). Mira takes the person's language; a label the target does not name is Mira's ("Ja", "Nein", "Vorschlag {n}", "Nein", "Was soll ich stattdessen schicken?"; no "other" button). `choose` without `{n}` is a problem of the skill. The mail skill: "Senden" / "Nicht senden" for a release, "Vorschlag {n} senden", "Was anderes senden", "Ignorieren", "Was soll ich stattdessen antworten?" (1A) |
| 17 | The button "other" | Only when the target names `other`. Telegram: a tap answers the callback, removes the buttons, writes `ask` into the thread's log as Mira's and sends it into the chat; the person's next message there is a turn that sees the open thread with that question. The app: `other` is the action with a text field (`behavior: textInput`), the typed text is that turn (decision 12), with `ask` in the thread's log first |
| 18 | What the turn does with it | The model writes up to three new proposals from the person's sentence into `proposals` and leaves the chosen field empty (3A); a thread of a target that asks privately sends the new proposals privately with their buttons again |
| 19 | The app's three actions (2A) | With proposals: `choose` 1, `other` (text field), `dismiss`. The message lists all proposals; "2" or "3" typed into the field is a turn that picks it |
| 20 | A chosen proposal is the yes | A tap on `choose`, or a turn that fills the chosen field with one of the proposals, is the person's yes: the thread finishes without a second question. Before, the fill made the thread propose and a private yes/no question was left until the finish withdrew it (seen 2026-11-24, six seconds; a delivery in between would have asked after the mail was sent) |
| 21 | `dismiss` (and "Nein") with proposals | Ends the thread as declined also while it waits for a choice (before, a "Nein" with proposals was refused as "waits for no yes") |
| 22 | A button of replaced proposals | A proposal's button carries a short mark of the proposals it belongs to (`/mira <id> 2.<mark>`, `mira:<id>:2.<mark>`; the first six hex digits of their SHA-256). A tap whose mark is not the thread's proposals' does nothing; Telegram's answer says "Das ist schon erledigt."; a log line. Seen while building: new proposals after a typed answer leave the old message's buttons in Telegram, whose "2" would send the new second proposal |

## The state table

| # | Transition | Trigger | Signal | How Mira learns of it | Checked on the test HA |
|---|---|---|---|---|---|
| 1 | The question with buttons arrives | Mira's send | Telegram: the send's answer with `message_id`; the app: none | the action's response | 2026-11-24: Telegram's `message_id` |
| 2 | A tap in Telegram | the person | the bot's event entity changes, `event_type` `telegram_callback`, `data` `/mira <id> <choice>` | the state subscription (decision 11) | 2026-11-24, the test HA's bot (`event.mira_ereignis_aktualisieren`): `data` `/mira t1 yes`, `command` `/mira`, `args` [t1, yes], `chat_id`, `user_id`, `id` |
| 3 | A tap in the app | the person | event `mobile_app_notification_action`, `action` `mira:<id>:<choice>` | the event subscription | 2026-11-24, the maintainer's phone: `action` `mira:t4:2`, `tag`, `device_id`, `context.user_id` |
| 4 | A typed answer in the app | the person | the same event with `reply_text` | the event subscription | 2026-11-24: `action` `mira:t6:reply`, `reply_text` "ja das geht" |
| 5 | The buttons go (Telegram) | Mira after the tap | `answer_callback_query` and `edit_replymarkup` succeed when sent at once; the edit fires `telegram_sent` | the actions' responses | 2026-11-24: both succeeded at once; minutes later the answer was refused ("Query is too old") |

Built only when every row is checked.

## Fails

| Step | Failure | Who learns of it |
|---|---|---|
| sending | the channel refuses the buttons (an older bot, a target without actions) | the message goes out without buttons, as today; a log line with the channel and the error. The answer by message still works |
| tap | from someone else (decision 6) | nothing happens; a log line; Telegram's callback answer says "Das ist nicht deine Frage." |
| tap | late (decision 10) | as decision 10 |
| tap | the confirming fails (a finish's error) | the thread's own error path: the person gets the error as the thread's message |
| after | answering the callback or removing the buttons fails | a log line; a second tap is a late one (decision 10) |

## What it costs

A question: one notify or Telegram call, as today. A tap: one event, then the thread's work as for a typed yes; for
Telegram two more calls (the answer, the buttons removed). Two subscriptions for the service's life. Nothing grows
with the number of questions but the ids of the open ones.

## Steps

1. **The state table** on the test HA: its Telegram bot and the maintainer's phone in the companion app.
2. **Ja and Nein for threads** (decisions 2 to 7, 9 to 12, for a thread waiting for a yes): the buttons on the
   private message, the subscriptions, the person's check, the answer at once in Telegram, the typed answer in the
   app as a turn. PC-01, PC-03, PC-05, PC-06. Built 2026-11-24 (`internal/choices`, the notifier's `sendTo`).
3. **Proposals as buttons** (decisions 1a, 2, 7): `chosen` in a target, the numbered proposals in the message, a
   tap fills the field and confirms (`threads.ChooseThread`). PC-02, PC-04. Built 2026-11-24.
4. ~~A tap on a pending confirmation~~ (decision 8, withdrawn): PC-07 and PC-08 withdrawn.
5. **A thread that asks privately** (decisions 13 to 15): `private: true` on a target; the thread's id in its
   finish tool's `_meta`. PC-09, PC-10, PC-11. Built 2026-11-24.
6. **Buttons that say what they do** (decisions 16 to 21): `labels` on a target, the button "other", new proposals
   asked again, a chosen proposal as the yes, "dismiss" while waiting, the mark of the proposals. PC-12 to PC-18.
   Built 2026-11-24.
