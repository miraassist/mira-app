# Speculative turns

Status 2026-11-25: decisions 1 to 7 decided; steps 1 to 3 built (the subscription, the runs, taking over); decision 8 (the conversation Home Assistant keeps) decided and built 2026-12-02; step 4 (through Mira on the test HA) open; step 6 (log lines to measure what it saves) built 2026-12-09. Optional: without
`speculation.events_url` in `mira.yaml` nothing changes. Scenarios: [speculative-turns.feature](speculative-turns.feature).

## Goal

At a satellite a turn reaches Mira only after Home Assistant has decided the user is done (the satellite's or Home
Assistant's silence wait) and the speech-to-text has finished. Then the model starts. Measured on 241 real turns of
one house (2026-11-25): from the last word to the text at Mira 0.87 s (p50), 1.96 s (p90); the first round of the model
comes on top.

A **side channel** beside the speech-to-text reports what is being said while the satellite still listens: at each
pause a **reading** of the audio so far, with a guess whether the user is done. Mira starts the model on a reading, a
**speculative run**: it only reads, keeps its answer and speaks nothing. When Home Assistant calls with the turn and the
turn's model request is the same as the run's, the turn **takes over** the run's rounds instead of calling the model.
On 241 real turns the reading 200 ms after the last word was the final text in 89 %.

What it saves is the wait for the first round, mostly; with a cloud model (Gemini Flash Lite) also its network time.
Nothing is said or done earlier than today: the answer still starts when Home Assistant calls, and every action
still runs inside the turn.

## Not part of it

- **Answering before Home Assistant calls.** Home Assistant decides when the user is done; a run is never spoken. A
  turn Home Assistant handles itself (a local intent) or drops leaves the run unused.
- **Acting before Home Assistant calls.** A run runs only tools that only read. Everything else waits for the turn.
- **Changing the end of speech.** The satellite's and Home Assistant's silence waits stay as they are.
- **The integration, Home Assistant.** Neither changes; the side channel needs no field of the conversation API.
- **The side channel itself.** It belongs to the speech services, not to Mira: the reference is the Qwen3-ASR server
  of `ha-voice-rocm` (its `docs/side-channel.md`). Mira reads its events and needs nothing else of it.

## The building blocks it hangs on

- **The turn as it is** ([Context](context.md), `conversation.Engine.Handle`, `turn`): the run builds its model request with the same code,
  only without what changes state (below), and the turn decides, round by round, whether a run's round is its own.
- **speaker-id** ([Speaker recognition](speaker-id.md)): the same pattern of an optional service beside the
  speech-to-text that Mira asks by the turn's text and time; off without a URL.
- **Ducking** ([Music](music-players.md), part 7): Mira already watches the satellites' states; `listening` names
  the satellite a side-channel turn belongs to.
- **The model's places** ([Agents](agents.md), `agent.Runtime.Acquire`, `parallel`): a run takes a free place or none.
- **Retries** ([Retries](retry.md)): the subscription to the side channel is one more row of the table.

Departure: a run is not an agent run (`agent.Runtime.Call`). It is the first part of a turn computed early, not a
helper with a job of its own; it writes no run row and has no result of its own.

## Decided (2026-11-25)

| # | Question | Decision |
|---|---|---|
| 1 | Which satellite, room and person a run is for | The one satellite in `listening` when the side channel opens its turn gives the device and its room; with none or several in `listening` there is no run. The person is found as a turn finds it, with the voice taken from the last person speaker-id recognized at this satellite (speaker-id knows the turn's voice only after the transcript); the conversation's person in a running conversation. Whether the guess was right decides the request comparison (2). The voice and the language are kept in the database per satellite (`speculation.<device id>`, [Database](../database.md); decided 2026-11-25: after a restart the first run at each satellite guessed nobody) |
| 2 | When a turn takes over | Only when the turn's model request for a round is the same as the run's for that round: the same messages and the same tools, the same model and settings, compared as their hash. The time in the prompt is by the minute already (`i18n.FormatTime`); a run across a minute's change is simply not taken |
| 3 | A tool call that does not only read | The run stops at the round that calls it and keeps the round. Taken over, the turn runs that round's calls itself, as always, and goes on from there with its own rounds |
| 4 | Which tools only read | Only a tool marked so (`tools.Spec.ReadOnly`: an MCP tool's `readOnlyHint`, `read_only_tools`, an own tool marked read-only). Not the rights' classes: Mira's own tools count as `ReadHouse` there even when they write |
| 5 | Turns that take something | No run while the conversation has a confirmation waiting, a note of an interrupted answer waiting, a thread the turn would run in, or a history long enough to be compacted: a run cannot build their request without taking or changing them |
| 6 | The model's places | A run takes a place only when one is free, never waits for one. A turn that waits for a place ends the runs on its model that hold one |
| 7 | Setting | `speculation.events_url` in `mira.yaml`; off without it. Not on Mira's page: it is for a few setups with such a speech service |
| 8 | The conversation a run builds on (2026-12-02, the maintainer, A) | The conversation of the satellite's last turn while that turn ended at most five minutes ago, else a new one, whether the answer left the satellite listening or not. Home Assistant does the same: a satellite keeps its conversation id and sends it with the next run while the conversation was used less than five minutes ago (`homeassistant/helpers/chat_session.py`, `CONVERSATION_TIMEOUT`; `assist_satellite/entity.py`). Until then a run built on that conversation only after an answer that left the satellite listening: on the live system on 2026-12-02 every next turn after an answer that ended (music started, `stay_silent`, a phone call's first answer) differed in its messages (`speculation request differed … where=messages`) and was never taken. The five minutes are Home Assistant's rule, not a wait of Mira's; a guess wrong at the edge costs a model round, never a wrong answer (decision 2) |
| 9 | What the log tells to measure it (2026-12-09, the maintainer, choice 2d) | Measured on the live system (2026-12-05 to 12-09, 38 runs taken): a run started a median 17 ms before its turn, so it saved hardly anything, but the log could only show this by subtracting timestamps, and the model's time of a taken round was not in it at all (`model round … ms` of a taken round is the turn's wait). The `speculation` line of a taken run says how long the run's rounds took at the model, what that saved the turn, and how far the run was ahead; the `turn done` line of a voice turn names the side-channel turn of its satellite (the id the speech service logs too), when the turn began and when its first text went to Home Assistant |

## What it does

### 1. The side channel

```yaml
speculation:
  events_url: http://<speech host>:10312/api/events
```

Mira subscribes to the URL (Server-Sent Events) at start and keeps the subscription. The events
(`ha-voice-rocm/docs/side-channel.md`) carry the side channel's own turn id:

| Event | What Mira does |
|---|---|
| `turn.started` | Notes the side-channel turn with the satellite in `listening` now (decision 1), or with none |
| `reading` | Starts a run on its `text`, ending the turn's earlier run, whatever `complete` says (decided 2026-11-25, A1: from 0.5 on, runs on "Nein, übermorgen" or "Ist die Stehlampe an?" started only with the final text; a reading that goes stale ends its run, mostly within 100 ms). Not for a reading of less than 1 s of audio (`audio_s`): that is the wake word's tail ("irá.", "lá." after "Okay Mira", seen 2026-11-25), as the request starts a second or more into the turn's audio |
| `reading.stale` | Ends the run of that reading |
| `turn.final` | When no run has its `text`: starts one. Then keeps the side-channel turn for 10 s (below) |
| `speech.started`, `speech.paused`, others | Nothing (an unknown event is ignored, decision of [Versions](versions.md)) |

At most one run per side-channel turn at a time.

### 2. A speculative run

Built as `Handle` and `turn` build a turn, with what Home Assistant will most likely send:

- **Device:** the satellite of decision 1. **Text:** the reading's.
- **Conversation id:** the one of the satellite's last turn while it ended at most five minutes ago, as Home Assistant
  keeps it (decision 8), else a new one. An anonymous new turn's history is empty either way.
- **Language:** the one Home Assistant sent with this satellite's last turn (Mira notes it per device, in memory);
  the language rule reads it without remembering it.
- **Person:** decision 1; Mira notes per device the person the voice named in its last turn, in memory.

Then:

- **The same code as the turn** (`Engine.build`, peeking): the session is read, not opened (none or an expired one:
  an empty history); the confirmation and the interruption note are looked at, not taken; the language is not
  remembered. The context is marked read-only (`internal/peek`): the threads' context would link a thread or open a
  thread's skill not yet open, and leaves it. Any of them there, a thread the turn runs in, a history due for
  compaction, or a model with warm slots (its served prompt is a turn's): no run (decision 5), its log line says
  which (`skipped: …`).
- **Rounds** as in `turn`, without streaming, on the turn's model; not on a fallback (a failing model ends the run).
  Each round keeps the hash of its request and the model's message.
- **Tools:** a call of a tool marked read-only runs as in a turn, through the guard; the first call that is not ends
  the run after this round (decision 3), and no call of that round runs. A round's text is marked as already said
  in its last tool result, as a streamed voice turn does.
- **Stored:** nothing. No chat messages, no session, no run row, no `heard` mark, no follow-up note.

The run lives until it is ended (a stale reading, a newer reading, a turn waiting for its place) or 10 s after the
side channel's `turn.final`, whichever is first; a run whose side-channel turn never ends goes after 30 s (a safety
net: no signal comes when the side channel loses a turn). Taken over, it is the turn's until the turn is done.

### 3. The turn takes over

In `turn`, before each model round:

1. Its request's hash is compared with the round of the same number of every run kept for its device.
2. **The same:** the turn takes the run's message. If the run's round is still on its way, the turn waits for it
   instead of asking the model a second time; at round 0 it first waits until each run of its satellite has built
   its request (milliseconds). The message's text goes to the stream at once; its calls run now, as in every turn,
   the read-only ones too (a second read, cheap, and never a stale state): the next round is the run's only when
   their results are the same.
3. **Not the same, or no run:** the turn calls the model as always; the runs of its device are ended.

From the first round not taken on, the turn is a normal turn. Everything a turn stores, it stores as today.

One log line per run: `speculation` with the side-channel turn, the device, the text's start, how it ended
(`taken` with `rounds_taken`, `waited_ms`, `run_round_ms`, `saved_ms`, `lead_ms` and the round that differed, if one; `stale`, `replaced`, `no_match`,
`expired`, `yielded`, `skipped: <reason>` for decision 5 and a model without a free place, `failed`), and how its
rounds ended (`done`: an answer or a call that does not only read). A failed run's error has a line of its own; each
round a turn took logs `model round taken from a speculative run`; a turn whose request differs from a run's logs
`speculation request differed` with the round and the first message that differs, both texts from where they part
(or the tools and settings). A run whose rounds are done logs `speculative run ready` with the number of rounds
at debug: the trace that it only waits to be taken (and the signal a test waits for).

What a taken run's line measures (decision 9): `run_round_ms` is how long the taken rounds took at the model in the
run (from the request to its answer); `waited_ms` how long the turn still waited for them; `saved_ms` the difference,
the model's time the turn did not wait for (negative when waiting for the run cost more than it saved); `lead_ms` how
long before the turn began the run started (negative when the turn came first).

The `turn done` line of a voice turn carries `began` (when the turn began), `first_text_ms` (from then until its first
text went to Home Assistant; left out when nothing was said) and `side_turn`: the side-channel turn whose final
transcript came last at the turn's satellite, at most 10 seconds before the turn began (as long as a run waits for its
turn); left out without one. The speech service logs the same id with the times of the turn's audio (in
`ha-voice-rocm`, its `docs/side-channel.md`), so a turn can be followed from the end of speech to its first word.

### 4. What the model is told

Nothing new: a round taken over is the round the model would have been asked for, with the same request.

### Cost

- **Per side-channel turn:** one subscription event each, no call to Home Assistant.
- **Per run:** the reads a turn makes before its first round (session, history, profile, memory search, device
  lines, structure: all in memory or the database), one model request per round, and the read-only tools it calls
  (the same calls the turn would make).
- **Paid for nothing:** a run not taken. With a cloud model each costs the prompt tokens of a turn's first round (and
  the tokens written until it was ended). Measured at the test HA's Show (2026-11-25, Gemini Flash Lite, 34 turns):
  0.5 to 0.7 requests not taken per turn, each about 19 to 21k prompt tokens of which 16 to 18k cached: about
  +10 to 14k prompt tokens per voice turn (+30 %), hardly any output; most were ended within 100 ms, whether such a
  request is billed is not known. Mira's log line per run counts them.
- **The turn waits for:** a hash of its request per round (microseconds); for a round still on its way, its rest.
- **Grows with:** the number of satellites listening at once (one run each at most).

### Fails

| What | Who learns of it | What happens |
|---|---|---|
| The side channel cannot be reached, the connection breaks, a 5xx | a warning at the first failure and when the error changes, info when connected again | reconnect, exponential from 1 s to 60 s, never given up (row 5 of [Retries](retry.md)'s table, for the side channel); no runs meanwhile, turns as always |
| The URL answers 404 or not `text/event-stream` | an error naming the URL and the answer's start | no runs until the setting changes; turns as always |
| An event that does not parse | a warning with the event's start | the event is left out; the next one counts |
| No satellite or several in `listening` | debug | no run for that side-channel turn |
| No free place at the model | `speculation … skipped: no free place at the model` | no run |
| The model fails in a run | `speculation … failed` with the error | the run ends; the turn calls the model as always and finds the error itself |
| A read-only tool fails in a run | its result says so, as in a turn | the next round is built on that result; the turn runs the tool again, and the next round is taken only when it fails the same way |
| The turn's request differs | `speculation … no_match`, the round | the turn calls the model; nothing was done twice |
| A turn comes for a device that has no run | nothing | as always |

The worst case is a run that read a state a second before the turn ("the light is off") and is taken over: the same
as a turn that read it a second earlier.

## Steps

1. **The side-channel client** (`internal/sidechannel`): setting, subscription with reconnect, the events as types,
   the side-channel turn with its satellite; a fake side channel in the tests (a recorded stream of the reference
   server). SC-01 to SC-05 (built 2026-11-25).
2. **The run** (`conversation`): building a turn's request without changing state, the rounds with read-only tools,
   the end of a run. SC-06, SC-08 to SC-11, SC-18, SC-20, SC-21 (built 2026-11-25); SC-22, the conversation Home
   Assistant keeps (decision 8, built 2026-12-02).
3. **Taking over** in `turn`, round by round, with waiting for a round on its way and the model's places. SC-12 to
   SC-17, SC-19 (built 2026-11-25).
4. **Through Mira on the test HA**: a fake side channel in `testenv` driven together with `techo5_fake.say`, every
   scenario once end to end; the log lines.
5. **At home** (the maintainer): the reference server with `ASR_SPECULATE=1`, a week of turns; the share of runs
   taken and the time saved from the log lines.
6. **Log lines to measure it** (decision 9): `run_round_ms`, `saved_ms`, `lead_ms` on the `speculation` line;
   `side_turn`, `began`, `first_text_ms` on `turn done`. SC-23, SC-24 (built 2026-12-09).
