# What a history keeps, and who is speaking – spec

Status 2026-12-22: decided (decisions 1 to 22); steps 1 to 5 built, not released; the open
questions (below) are for the maintainer. Builds on [Context](context.md) (composition, history, compaction),
[The thread's history](thread-history.md) and [Speaker recognition](speaker-id.md). Terms: [Glossary](../glossary.md).
Scenarios: [context-history.feature](context-history.feature).

## Goal

Every request is built anew from parts with different owners and lifetimes (the house, a satellite, a person, a
thread, a skill), and its history is only appended to. Until now the whole rendered layer 7 of every exchange went
into the history verbatim ([Context](context.md), §7 "Deliberately not", which named no reason). That has three
faults:

1. **Doubled**: the speaker's memory profile, the memory hits, the thread's block (for a plan: the skill's whole
   instructions) are rebuilt on every request, and each stored exchange kept another copy of them.
2. **Stale**: a memory hit fitted the question of its exchange, not of a later one.
3. **Someone else's**: a thread's history is shared by everyone who speaks in it (decision 1 there). Anna's profile
   and memory hits, stored with her exchange, reached the model when Martin spoke next (found as A11; checked in the
   code: `engine.go`, the rendered layer 7 is stored whole). At a room's thread (a quiz, cooking, the answering
   machine) "Was weißt du alles über Anna?" could be answered from them.

And who is speaking decides which personal parts a request gets. A missed or wrong speaker took parts away and broke
things before; it is in no log and no eval today.

## Decided (2026-12-21, with the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | What a history keeps of a request | Only what is an event or whose past is needed later ("was war vor 5 min"): what was said, when, and by whom. What is built fresh on every request never goes into a history, in no history: it would only be doubled, stale, or someone else's |
| 2 | Cache | Comes after correctness: no wrong, foreign or doubled parts for the sake of "only append". A slimmer stored exchange costs the recomputation of the last exchange on the next request; the history before it stays cached |
| 3 | Threads | Stay shareable: in many cases that is their point. Therefore personal things do not go into a thread's history |
| 4 | Answers and tool results a person caused in a thread | Stay in the thread's history: a thread does not work without them |
| 5 | Which tool results are personal | Decided by the kind of the tool, not by who called it: a **personal tool** delivers what belongs to one person (their memory, their messages, their calendars and lists). Start with the list below (1A) |
| 6 | How a tool is known as personal | A mark on the tool, like read-only: Mira's own tools set it; a skill's or a companion's server names its personal tools (`personal` in its server entry). Without it a tool is not personal (2A) |
| 7 | A personal call in a shared history | The call and its result are not written into the shared part at all, no placeholder (3A). They are written with their **owner**, the speaker, and woven in for that speaker only |
| 8 | Weaving | Every chat message of a thread's history has an owner: none (shared) or a person. A request loads the shared messages and those of the person speaking now, in their order. Unknown speaker: only the shared ones |
| 9 | The semantic context log | At debug level, one block per request: layer by layer, with where each part comes from and whom it is bound to; the stable parts (house structure, rules, tools) as one line each. The changing parts with their full text (1A): personal data in the log are clear, it is for finding faults |
| 10 | Who is speaking | speaker-id delivers **indicators** only; Mira's **speaker decision** decides from them who is speaking: a person or unknown. Unknown is no special case but the unknown speaker. A **speaker change** is derived: the decision differs from the previous exchange's speaker |
| 11 | The indicators | (1) the scores speaker-id gives today, best and second best, are used, not thrown away; (2) new: the similarity of this utterance's voice to the previous exchange's utterance in the same conversation, in the result of `/api/match` when Mira names the previous one, no new endpoint; backward compatible both ways by the optional query parameter |
| 12 | Content signals ("Ich bin Martin") | Not used |
| 22 | The continuation of a conversation (2026-12-22) | **Indicator 3, Mira's own:** the same conversation at the same satellite, which Mira's answer left listening. When speaker-id says nothing about the voice (no voice print: an answer shorter than a second, such as "ja", "das zweite") and hears no other speaker, the conversation continues: the speaker is still the conversation's person. It ranks last: it decides only where indicators 1 and 2 say nothing. So keeping the conversation's person (`ByConversation`) is no way of its own beside the speaker decision but its third indicator. Found while specifying: dropping it would put a short answer into another own history (an unknown speaker's is `voice:<conversation>`, not `voice:person:anna`), without the question it answers |

### The personal tools (decision 5, the start)

| Tool | Why personal |
|---|---|
| `memory_search` | the person's facts (and the house's) |
| `memory_save`, `memory_forget` | their arguments carry the fact |
| `messages_read`, `messages_list` | messages to the person |
| `calendar_events` | appointments; a person's own calendars (issue #17) |
| `todo_due` | a person's own lists (issue #17) |
| `reminder_list` | reminders to and from the person (who may see which: [Messages](messages.md), sender and receiver) |
| `talking_points_quiet`, `learning_off` | the person's settings |

Not personal, whoever calls them: Home Assistant's tools, the weather, the web, the answering machine (a room's or
the house's), adding a device, recipes and the meal plan, a quiz.

## Decided while building (2026-12-21, by Claude; confirmed by the maintainer 2026-12-22)

| # | Question | Decision |
|---|---|---|
| 13 | The stored form of a request | Its time, the speaker's name (when known), the text; and the parts that are events of that exchange: what was announced (decision 14), the note that the previous answer was cut off (with what was heard), and Home Assistant's `extra_system_prompt` (an automation's question). Not stored: the channel line, the device's lines, the memory profile, the memory hits, the talking point, the thread's block and the line of waiting threads, the open confirmation, the reply language |
| 14 | The message context | Stored **once**, with the first exchange that has it, as the event it is: Mira's announcement of a thread reached the thread's history only this way (TV-08 failed without it: the answer "ins Wohnzimmer" without the question). A later exchange within the 2 minutes gets it fresh in layer 7, but its stored form leaves it out when the history holds that text already |
| 15 | Weaving in the own history | Not needed: an own history is one person's or one conversation's, all of it the owner's. The owner is written in every history (the speaker of a personal call), so a history that becomes a thread's later (a turn moved in, decision 6 there) carries it |
| 16 | Who the speaker is for weaving | The person of the speaker decision, also a person kept by the continuation (decision 22) |
| 17 | An exchange whose model answer calls a personal and another tool at once | Stored as two assistant messages, each followed by its results: the shared calls first, then the personal ones with their owner. Every tool call keeps its result right after it |
| 18 | The previous speaker | Each stored user message carries its speaker (`chat_messages.speaker`, a person key or empty); the semantic log compares with it |
| 19 | The speaker decision now | For a request that continues a conversation and that `identify` could not place: indicator 2 says "same voice" → the conversation's person (no change; the model reads "an der Stimme wie eben"); "other voice" → the conversation's person is not kept, `identify`'s answer holds (the "alone at home" rule or unknown). Indicator 1: another person is the best match and at least the margin (0.05) ahead of the second → not kept either. With neither, indicator 3 decides: the conversation continues, the person is kept (decision 22). An utterance shorter than a second has no voice print and so no indicator 1 or 2 |
| 20 | The bounds of indicator 2 | Similarity at or above 0.7: same voice; below 0.45: other voice; between: no statement. Starting values without measurements: between two different voices a score of 0.5 to 0.6 is common with the first model (`speakerid.Threshold`), so only a similarity as high as an enrolled person's score says "same voice". The semantic log shows every similarity, to set them from what the house shows |
| 21 | Evals | None in this step (the maintainer: decided afterwards) |

## Open questions (for the maintainer)

1. **A personal sentence in an answer** in a shared history ("Dein Termin ist morgen um 9") stays, as decided in 4;
   whether that needs more is open.
2. **A condition on two components** in a bulletin (the service from X and speaker-id below Y) is not in the format.

## What it does

### 1. The semantic context log (step 1)

With the log at debug level, every request of a conversation writes a block of lines, one log record `context` per
line with the session (Mira's text log would write one record of many lines as one line with escaped line breaks):

```
context session=voice:thread:7f… (thread 7f…, quiz) exchange 4
speaker: anna (voice 0.82; second martin 0.41; same voice as before 0.71) — previous: unknown — speaker change
prefix: rules 2.1k #a1b2 · house structure 3.4k #c3d4 · music 0.4k · house profile 1.2k · tools 61 (38k) · examples 6 · style voice
history: 9 messages, 3 exchanges (2 woven for anna)
  12:01 unknown: Ich habe ein neues Matter-Gerät → devices_found
  12:02 anna: ins Wohnzimmer → device_assign → memory_search [anna]
layer 7:
  time (request) 12:03
  channel (satellite, room Wohnzimmer) …
  device lines (satellite, Home Assistant) …
  memory profile (person anna, 812 chars) <full text>
  memory hits (person anna + house, 3) <each>
  talking point (person anna) …
  message context (satellite, 2 min) …
  thread (thread 7f…) <full text>
  text: …
```

- **Prefix**: one line per part, with size and a short hash, never the text; the hash shows when a part changed.
- **History**: one line per exchange: time, speaker, the start of the text (60 characters), the tools called; a
  woven message is marked with its owner.
- **Layer 7**: every part with where it comes from and whom it is bound to, the changing ones with their full text.
- **Speaker**: the speaker decision with its indicators, the previous exchange's speaker, and "speaker change" when
  they differ.
- **Cost**: nothing at info level; at debug one record per line, built only when debug is on.
- **Fails**: nothing can fail but writing the log.

### 2. What a history keeps (step 2)

The request is sent as before. Stored is the **recorded form** of layer 7 (decision 13), not the rendered one:

```
## Zeit
Zeit: Montag, 21. Dezember 2026, 12:03
Es spricht: Anna

## Nachricht
ins Wohnzimmer
```

The tool calls, their results and the answer are stored as before (with step 3's owners). [Context](context.md) §7
changes accordingly. **Cache**: the next request differs from the previous one from its last user message on: one
exchange is computed again; everything before stays cached (decision 2). Speculative runs and the warm slots build
from the stored history as before.

**Fails**: as storing the exchange today (the caller's error `store transcript`).

### 3. Personal tools, owners and weaving (step 3)

- `tools.InternalTool` and `tools.Spec` get `Personal`; the tools of the list above set it. An MCP server's entry
  gets `personal: [tool, …]` (as `confirm`), for skills and companions.
- `chat_messages` gets `owner` (a person key or empty) and `speaker` (on user messages: the speaker's person key or
  empty). Migration `0050_chat_owner`.
- **Storing an exchange**: a tool call of a personal tool and its result get the speaker as owner; when the speaker
  is unknown they are shared (nobody's personal data was read: the tools give an unknown speaker only the house's).
  A model answer with personal and other calls is split (decision 17).
- **Loading a history**: the shared messages and those whose owner is the person speaking now. In an own history all
  of them (decision 15).
- **Compaction** counts the stored exchanges as today; an exchange is cut whole, its owned messages with it.
- **Moving** a turn into a thread's history (decision 6 there) moves the owners with the messages.
- **Fails**: a store error is the caller's as today; an owner of a person who no longer exists stays unread (that
  person never speaks again).

### 4. speaker-id: the indicators (step 4)

`GET /api/match?text=…&all=1&previous=<id>`:

- Every utterance in the answer gets its `id` (the one `/api/heard` already names).
- With `previous`, every utterance with a voice print gets `previous_similarity`: the cosine similarity of its voice
  print to the one of utterance `previous`, when that is still among the recent ones and has a voice print; else the
  field is left out.
- Without `previous`, or for an unknown id, the answer is as before. An older speaker-id ignores `previous` and sends
  neither field: Mira then decides by indicator 1 alone.
- **Cost**: one vector comparison per utterance; nothing stored.
- **Fails**: an id that is gone is no error, only no field.

### 5. The speaker decision in Mira (step 5)

After `identify`, for a request at a satellite that continues a conversation (as today: the same conversation id,
the same satellite, Mira's answer kept listening):

1. A recognized voice or a signed-in user stays (as today).
2. Otherwise the indicators of decision 19 decide: "same voice" keeps the conversation's person; "other voice" or
   another person clearly ahead keeps `identify`'s answer, with a log line at info naming the indicators; neither
   keeps the conversation's person (indicator 3, decision 22).
3. Mira remembers, per conversation, the id of the utterance of the exchange and passes it as `previous` on the next
   request of the conversation.

The model is told how the speaker is known, as today ("Es spricht: Anna (im laufenden Gespräch)"); "same voice as
before" says "(an der Stimme wie eben)".

- **Fails**: speaker-id down or slow: no indicators 1 and 2; indicator 3 decides (the conversation's person is kept).

## Steps

1. **The semantic context log** (decision 9). Scenarios CX-01, CX-02.
2. **The recorded form** (decisions 1, 13, 14). Scenarios CX-03, CX-04.
3. **Personal tools, owners, weaving** (decisions 3 to 8, 15 to 18). Scenarios CX-05 to CX-08.
4. **speaker-id's indicators** (decision 11). Scenario CX-09 (speaker-id's own tests), CX-10. Released as speaker-id
   0.12.0, together with `/api/version` ([Bulletins](bulletins.md), step 4), as `compose.yaml` names it (the
   maintainer, 2026-12-22).
5. **The speaker decision** (decisions 10, 19, 20). Scenario CX-11.
