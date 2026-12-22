# Speaker recognition at the satellite

Status 2026-12-15: steps 1 to 4 and 6 built (the service, matching, Mira's identify, enrolling on the card "Ich",
the speaker in a running conversation); steps 7 and 8 (a spoken turn is the voice's, issue #18) built 2026-12-15;
optional: without `speaker_id` in `mira.yaml` everything works as before and the card says how to set it up.
Step 9 (recordings for measuring) built 2026-12-22, step 10 (CAM++ as the model) built 2026-12-22, not released.
Scenarios: [speaker-id.feature](speaker-id.feature). User guide: "Wer spricht: Mira erkennt Stimmen".

## Goal

At a satellite Mira is talking to someone anonymous, unless the "alone at home" rule says who it is
([users](users.md)). With speaker recognition she knows who spoke from the voice: "Erinner mich morgen an den
Müll" at the kitchen Show becomes a reminder for the person who said it, even with the whole family at home.

A recognized voice counts exactly as the "alone at home" rule does: the person's memory, their personal tasks,
reminders and messages. Nothing more. A voice is a probability, not a login.

## Not part of it

- **Authentication.** A recognized voice opens nothing that "alone at home" does not open. It never stands in for
  the HA user, and Mira does not pass it on as one.
- **Listening between requests.** Only what is said to the satellite after the wake word is looked at, the same
  audio that goes to speech recognition.
- **Mira's database.** Voice prints are biometric data and stay in the service, in one place where they can be
  seen and deleted. Mira only gets the result of a turn and keeps nothing of it, not even a history.
- **The TECHO5 firmware.** Its maintainer decided against speaker recognition on the device (TECHO5 issue #200):
  it belongs to Home Assistant's side, as a proxy for speech recognition.

## The service: `services/speaker-id`

A Wyoming speech-to-text server that Home Assistant uses like any other, in front of the real one:

```
satellite → Home Assistant (Assist pipeline) → speaker-id :10310 ──audio──→ STT (faster-whisper :10300)
                                                     │                               │
                                                     │ beside it: voice print,       │ transcript, unchanged
                                                     │ compared with the profiles    │
                                                     └──────────── HA ←──────────────┘
```

- **The transcript is the upstream's,** unchanged and not delayed: the voice print takes 50 to 100 ms on the CPU and
  runs while the STT works (about a second).
- **Model:** a speaker embedding model through sherpa-onnx (WeSpeaker ResNet34 to start with, about 25 MB; since 0.12.0 CAM++, about 28 MB, step 10; others
  of sherpa-onnx's speaker models by setting). Models tried: [speaker-models.md](../../evals/speaker-models.md).
- **Per utterance** it finds the best and the second-best profile with their scores (cosine, 0 to 1), and
  no voice print under one second of speech. Every utterance is kept with its transcript, also one too short for
  a voice print and one whose recognition failed, so that Mira knows it was spoken (step 8). **Who that is, is Mira's decision** (below), with her thresholds; the
  service's page shows a decision of its own only to help enrolling.
- **Profiles** are kept per **HA person**, by the person's id (the key of [users](users.md), e.g. `anna`): several samples
  each, the profile is their mean. They are in a JSON file in the service's data directory, outside the repository
  and outside Mira.
- **No audio is kept.** The service remembers the voice prints and transcripts of the last 30 utterances in memory,
  so that they can be assigned to a person, and nothing else. The one exception is a switch for measuring,
  `SPEAKER_RECORD`, off by default (step 9).
- **Enrolling** happens in Mira's page (below); the service has no page of its own. Its API is behind a token
  (`SPEAKER_TOKEN`), which only Mira has.
- **Deployment:** its own `compose.yaml`; the data directory is a setting (`SPEAKER_ID_DATA`).
- **Releases of its own:** the service changes far less often than Mira, so it is not built with every Mira
  release. A tag `speaker-id-vX.Y.Z` builds `ghcr.io/miraassist/speaker-id` (amd64, arm64) through
  `.github/workflows/speaker-id.yml`; `compose.yaml` names that version (the workflow refuses a tag it does not
  name). The first release took Mira's version then, 0.10.0. The model is not in the image: the service downloads
  it on its first start into the data directory and keeps it there across updates.
- **Mira and the service in different versions:** the two are updated separately, so the rule of
  [Versions](versions.md) applies between them too: a new field is optional both ways, the receiver ignores what
  it does not know and copes with what is missing.

## Which utterance is the turn's

The service does not know which satellite spoke: Home Assistant does not tell a speech-to-text server. It does not
have to. Home Assistant hands the transcript on to the conversation agent unchanged, so Mira asks the service for
the utterance with **the turn's text** among the last few seconds:

- `GET /api/match?text=<the turn's text>&within=10` answers with every utterance of that text no older than 10
  seconds, latest first, each with its best and second-best person and their scores; an empty list when there is
  none.
- Texts are compared after trimming, folding case and collapsing whitespace.
- Several utterances with the same text in that window are several satellites hearing the same request. With
  TECHO5's "Nearest device answers" (on by default, with a house word) only the nearest device sends its audio, so
  this is rare; it happens when that fails, with satellites without TECHO5, or with a wake word Home Assistant
  heard itself. They are the same person heard twice: the person counts only if every one of them does (below).
- A turn that did not come through the service (typed in the app, Telegram, a pipeline with another STT) finds
  nothing, which is the same as `unknown`.

## Who is speaking, in Mira

**A spoken turn is the voice's** (decided 2026-12-15 by the maintainer, issue #18): speaker recognition recognizes
the speaker or nobody, wherever one speaks: at a satellite, in Assist in the browser, in the companion app. The
signed-in HA user counts only for a typed turn. A wall tablet signed in with its own user shows why: who speaks
is the one in front of it, not the tablet. Who is not recognized in the companion app types instead.

**Spoken or typed** Mira learns from the service: it hears every spoken turn of a pipeline that has it as its
speech-to-text, so a turn whose text it heard in the last seconds was spoken (`/api/match` with `all=1`, below);
one it did not hear was typed.

`identify` (who speaks in a turn), in this order:

1. **the voice**, if the service heard the turn: the person, if every utterance of the turn's text names the same
   person, at or above the threshold and at least 0.05 ahead of the second-best person, and the person exists in
   Home Assistant; else nobody. A signed-in user does not count then. At a satellite, nobody goes on to 3;
2. the signed-in HA user, if the service did not hear the turn (typed) and Home Assistant names one;
3. at a satellite, the "alone at home" rule;
4. otherwise anonymous.

Anything else (below the threshold, too close to the second, satellites that disagree, an utterance too short for
a voice print) is nobody. A service that is down or slow (no answer within its short timeout of 300 ms, which never
holds up the turn) leaves it unknown whether the turn was spoken: then it counts as typed (2, its warning line as
today), at a satellite on to 3.

- **What stays as it is:** a pipeline whose speech-to-text is not the service cannot be told from a typed turn; there
  the signed-in user counts, as before. Without `speaker_id` in `mira.yaml` nothing changes. An older service, which
  does not know `all=1`, leaves out the utterances too short for a voice print: such a turn counts as typed.
- **Rights do not move:** what a call may do follows the signed call of the integration and its user
  ([Permissions](permissions.md)); the voice only decides whose memory, reminders and messages a turn uses.

- **Asked by the service itself,** not by the HA integration: the service has the turn's text and decides who speaks
  already, so the integration and `converse` stay as they are.
- **Setting** in `mira.yaml`, without which nothing changes:

  ```yaml
  speaker_id:
    url: http://192.168.x.y:10311   # the service's API
    threshold: 0.7                  # the score a voice needs; 0.7 if left out
  persons:
    ben:
      voice_threshold: 0.65         # a voice that scores lower than most
  ```

- **Or a companion offers it**: without `speaker_id.url` in `mira.yaml`, a registered companion's speaker recognition
  is asked, with its token ([Companion services](companions.md), decisions 40 to 44); the threshold of `mira.yaml`
  holds for it too.

- **The threshold** is Mira's: one for everyone, and one for a person whose voice scores lower or higher than
  most. 0.7 to start with: with the first model, enrolled persons reached about 0.8, while a voice that was not
  enrolled (a synthetic one) still reached 0.55.

- **Log:** one line per turn at debug level with person and score, nothing stored.

## The speaker stays in a running conversation

Status 2026-10-26: built (in the service, after `identify`; scenarios SP-11 to SP-13 as tests).

**What goes wrong today.** In a running conversation Mira often keeps listening after her answer (a question back,
the next word of a vocabulary test); the next request comes without a wake word. Such an answer is short ("Dog",
"Ja") or carries noise or a long pause, and its score falls below the threshold more often than a whole request
does. `identify` then goes on to the "alone at home" rule or to anonymous: the turn gets another person's session or
the house's, without the conversation's history and without its thread. A plan in the middle of its work (a quiz, a
vocabulary test) is gone for that turn, and the model, seeing a bare "Book" with no context, answers "I did not
understand anything". It happened twice on 2026-10-26: a score of 0.565 for a 9.8-second answer, then the "alone at
home" rule named the admin.

**The rule.** A turn that continues a conversation at a satellite keeps the conversation's person, unless the voice
names somebody else.

- **Continues:** Home Assistant sends the same `conversation_id` that Mira's previous answer at this satellite
  carried, and Mira ended that answer with `continue_conversation` (she asked back or keeps listening). Home
  Assistant does exactly that for the follow-up turns of a satellite (seen 2026-10-26: one id over seven turns of a
  vocabulary test, `continue_conversation` true each time). No time window to guess: a new request with the wake
  word gets a new id and starts over.
- **Unless the voice names somebody else:** a voice that passes the threshold and the margin (step 2 below) and
  names another person wins; two people may take turns in one conversation (a quiz with Anna and Ben). Only a voice
  that names nobody (below the threshold, too close to the second, nothing found, the service down) keeps the
  conversation's person.

Since 2026-12-21 this rule is the third indicator of the speaker decision, the continuation, and ranks last:
speaker-id's indicators decide first, and a voice unlike the previous one, or another person clearly ahead, does not
keep the person ([What a history keeps](context-history.md), decisions 19 and 22).

The order in `identify` at a satellite becomes:

1. the voice, if it names a person (as above);
2. the signed-in HA user, for a typed turn (since 2026-12-15, step 7);
3. **the conversation's person,** if the turn continues a conversation whose person was known;
4. the "alone at home" rule;
5. otherwise anonymous.

- **Naming:** a person kept this way counts as recognized: the turn says how Mira knows them ("Es spricht: Anna (im
  laufenden Gespräch)") and the naming rule below applies.
- **Why not a lower threshold for follow-ups:** it would hand a stranger's short answer to whoever scores highest;
  keeping the conversation's person needs no score at all and does not move anyone into a conversation they were
  not in.
- **What it costs:** somebody else who answers in Anna's conversation without being recognized speaks as Anna for
  that turn. That is what the conversation was until a moment ago, at the same satellite, and the "alone at home"
  rule takes the same risk for longer; what is personal is named, so a mix-up is noticed.
- **Where:** in the service, which keeps the session and its `conversation_id` already; the integration and the
  service stay as they are. The engine remembers, per conversation id, whose conversation Mira's last answer left
  listening at which satellite (for at most a voice session's time) and applies the rule after `identify`: a
  signed-in user and a recognized voice keep what `identify` said; "alone at home" and nobody give way.

## Naming the person

What Mira does for a person she only recognized can go to the wrong one, and nobody would notice. So the turn
tells the model how she knows the person, and to name them when it does something personal for them:

- **Recognized** (by the voice or by "alone at home"): "Es spricht: Ben (an der Stimme erkannt)", or "(allein zu
  Hause)", then what is the person's alone (remembering something, reminders, tasks, messages for them, "ich",
  "mir", "mein"), and: name them briefly when doing something personal like that, so a mix-up is noticed;
  otherwise not, and not in every answer. "Licht an" gets no name, "Merk dir …" does ("Hab ich mir für dich
  gemerkt, Ben").
- **Told** (signed in to the app, or writing from their messenger): the same line without the source and without
  naming.
- **No score and no "not quite sure":** what reaches the model has passed the threshold already, and a vague doubt
  would leave the model nothing to do with it. Asking back on a narrow score would be a rule of its own in the
  code, not the model's judgment.

## Enrolling in Mira's page: the card "Ich"

Every person has a card: on the start page as **"Ich"** for whoever is signed in (if Home Assistant links a person
to their login), and for admins from the list of persons, which shows a line per person with their voice and
settings and opens the same card.

- **Settings:** a person sets their own "alone at home, the satellites are me" and whose messages they take; the
  channels and the voice threshold are an admin's. Inside Home Assistant the integration keeps them on the HA
  person, as before; a person's own go through `/api/mira/settings/me`, which takes only those two fields.
- **Voice:** how many sentences are enrolled; "Stimme anlernen" and "Stimme löschen". Enrolling opens a window
  of three minutes and asks for four sentences, drawn from a fixed list of eight per language (German, English;
  harmless requests such as "Wie spät ist es gerade?", `enrollSentences` in `internal/ui/voice.go`, no setting).
  Said at a satellite with the wake word, so the profile is made through the same microphone and echo
  cancellation it is recognized through. Each one can be taken as this person's ("Das war ich").
- **What the card shows while enrolling** (hardened 2026-10-27): only what the satellites heard **from that
  moment on** that **is one of the sentences asked for** (most of its words, at most two more), and not in
  someone else's voice: neither enrolled for another person nor heard as another person with a score at their
  threshold (the service gives `person` and `score` with every utterance since 0.11.0). Nothing else the house
  says reaches the page, so enrolling, which every person may start for their own voice, cannot be used to read
  along. Only what the card shows can be enrolled.
- **Rights:** everyone their own voice; an admin anyone's, a child's without a login too. Mira's API checks
  this (`/v1/ui/voice/{person}`), not only the page.

## Steps

1. **The service** as a proxy with its own enrollment page: built.
2. **Matching by text and persons as keys:** `/api/match`; profiles are named by the HA person's id. The service
   gets no access to Home Assistant for this: the page takes the id as typed, and Mira ignores an id Home
   Assistant does not have (SP-06). Choosing from Home Assistant's persons comes with enrolling in Mira's page
   (step 4).
3. **Mira:** the setting and the source in `identify`; scenarios SP-01 to SP-10.
4. **Enrolling in Mira's page:** the card "Ich" and the admins' list of persons (above); the service's own page
   goes, the API gets a token.
5. **A better model,** if short requests (one to two seconds, the usual case) turn out too uncertain.
6. **The speaker stays in a running conversation** (above): scenarios SP-11 to SP-13. Built.
7. **A spoken turn is the voice's** (decision of 2026-12-15, above): `identify` asks the service for every voice
   turn, also one with a signed-in user, with `all=1`; a turn the service heard is decided by the voice alone, a
   turn it did not hear by the signed-in user. Replaces SP-04 by SP-14; scenarios SP-14 to SP-17. When it fails: a
   service that is down or slow writes its warning line as today and the turn counts as typed. Touches Mira only.
   Built 2026-12-15.
8. **The service keeps every utterance** it heard, with its transcript: one under a second (no voice print) and
   one whose recognition failed or came late as well, with `decision` `unavailable` or `failed`. `/api/match` gives
   them only with `all=1`, so an older Mira sees what it saw; every entry carries `voiceprint` (true or false), a
   field an older Mira ignores. When it fails: nothing new; a recognition that fails logs its error as before.
   Touches the service only (its release 0.12.0); scenario SP-18, tested with `unittest` in
   `services/speaker-id/test_match.py`. Built 2026-12-15.
9. **Recordings for measuring** (decided 2026-12-22 by the maintainer): on the Show, a synthetic voice that
   sounds clearly different scored 0.80 for one person and 0.76 for another, and the person's own voice 0.84 to
   0.94 ([What a history keeps](context-history.md)). Whether the model or the audio it gets is the cause can only
   be measured on real satellite audio, which the service so far never keeps. `SPEAKER_RECORD=true` in
   `compose.yaml` (off by default) keeps each utterance as the satellite sent it: `recordings/<UTC time>_<id>.wav`
   in the data directory, with a `.json` beside it (the transcript, the length, the decision, the best and second
   person with their scores). The id is the one `/api/match` gives, so Mira's log line `speaker-id … heard=` names
   the file; a failed recognition is kept as `_failed`. A switch of its own, not `SPEAKER_DEBUG`: it keeps voices,
   not only log lines; the service says at its start that it is on. Nothing is deleted by the service: the switch
   is for one measurement, then off, and the files are deleted by hand. The file is written after the transcript
   went to Home Assistant, so a turn never waits for it. When it fails: a file that cannot be written leaves a
   warning with its path and the error, and recognition and the transcript go on as with the switch off. Touches
   the service only; scenario SP-19, tested with `unittest` in `services/speaker-id/test_recording.py`. Built
   2026-12-22.
10. **CAM++ as the model** (decided 2026-12-22 by the maintainer): the measurement of step 9 showed that resnet34
    does not tell a person and a different voice apart, CAM++ (`3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced`)
    does ([Speaker models](../../evals/speaker-models.md)). It is the default of `SPEAKER_MODEL`; the thresholds stay as
    they are (a person's threshold is set on the persons page; whoever wants another model sets `SPEAKER_MODEL`).
    When it fails: voice prints of another model cannot be compared with the new one's; at its start the service
    keeps such a file aside (`speakers.json.<time>.old`), logs a warning naming it and that the voices are to be
    enrolled again, and starts with none, so it recognizes nobody until they are. The release notes say it. Scenario
    SP-20, tested with `unittest` in `services/speaker-id/test_store.py`.
