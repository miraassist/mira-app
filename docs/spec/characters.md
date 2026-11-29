# Characters – spec

Status 2026-11-29: decided (decisions 1 to 16; 5 changed); steps 1 to 6 and 8 to 10 built (step 3 in miraassist/mira, tested there with pytest; step 6 in ha-voice-rocm); step 7 run on the test HA (2026-11-29), its evals open. Builds on Home Assistant's Assist
pipelines, the persona of [Context](context.md) (layer 1), [Satellites and rooms](satellites-rooms.md) and the
announcements of the notifier. Terms: [Glossary](../glossary.md), Conversation. Scenarios:
[characters.feature](characters.feature).

## Goal

Today a house has one assistant: Mira, with one persona and one voice. A house may want several: an Echo in the
kitchen that is Mira, a singing fish on the wall that is "Billy" with a fish's humour and a deep voice, a robot in the
children's room. Each **character** has its own name, its own way of speaking and its own voice, and stands at the
satellites the user gives it. Behind every character is the same Mira: the same house, the same persons, the same
memory and threads.

Example dialogues (the kitchen's Echo has Mira, the fish in the living room has Billy):

- Living room, „Hey Billy, wie wird das Wetter?“ Billy answers in his voice and his manner: the weather, with a joke
  about water.
- Kitchen, „Okay Mira, setz Milch auf die Einkaufsliste.“ Mira answers as always.
- Living room, „Hey Billy, wer bist du eigentlich?“ Billy says he is Billy, the fish in the living room, and that
  Mira is in the kitchen.
- Living room, „Hey Billy, was hat Mira mir vorhin gesagt?“ Billy knows it: the threads and the turns' history are
  shared (decision 4).
- A reminder comes due in the living room: Billy says it, in his words and his voice (decision 3).
- Billy's satellite is switched to the pipeline of Mira in Home Assistant: from the next turn it is Mira.

## Concepts it hangs on

- **Home Assistant's Assist pipelines** (checked on live and in Home Assistant 2026.11's source, 2026-11-29). A
  pipeline has its own conversation agent, its own text to speech with its own voice, and its own wake word engine. A
  satellite chooses its pipeline with a select "Assistant" that Home Assistant itself creates for every satellite of
  `esphome`, `wyoming` and `voip` (`assist_pipeline`'s `AssistPipelineSelect`; for ESPHome every device with
  `voice_assistant`, whatever its firmware: a TECHO5 Echo and a Billy Bass on an ESP32 alike). A device with wake words
  of its own gets a second pair (select "Assistant 2" and "Wake word 2"): the wake word heard picks the pipeline. An
  announcement (`assist_satellite.announce`) speaks with the text to speech and the voice of the pipeline chosen at the
  satellite (`assist_satellite/entity.py`, `_resolve_announcement_media_id`).
- **The persona** (`prompt.persona`, layer 1 of the cached prefix): the text that gives Mira her manner.
- **A character is one of Mira's conversation agents in Home Assistant.** Nothing in a satellite's firmware, no list
  of device types: the user builds a pipeline per character (its agent, its voice, its wake word) and chooses it at
  the device under "Assistant". Mira builds only what Home Assistant lacks: more than one agent, each with its own
  persona.

## Decided (2026-11-29, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | Where the character comes to a satellite | Through Home Assistant: one conversation agent of Mira per character; the satellite's pipeline chooses it, with its voice and wake word. Not chosen: a setting "character" per satellite in Mira, with the voice as a `[voice:…]` tag in the text |
| 2 | Where characters are made | On Mira's page, stored in `mira.yaml` (1A); the integration creates an agent per character |
| 3 | Who speaks what Mira says unasked (reminders, messages, announcements) | The character of the satellite it is spoken at, in its manner; its voice comes with the satellite's pipeline (3A) |
| 4 | What characters share | Everything: the house, the persons, the memory, the threads, the turns' history (4A) |
| 5 | Whether characters know of each other | Yes: each knows the others' names and where they stand (5B). Changed 2026-11-29 (the maintainer): not by a section Mira writes into every prompt, but by text in the character's persona, written there as a starting text when the character is made (decision 15); who sets up keeps names and rooms right. No placeholder Mira fills: "too much magic" |
| 6 | The character's text and the house's persona | The character's text replaces the persona entirely (2B). Mira's own instructions (layer 1's built-in text: tools, rules) stay for every character; they name no one (decision 13) |
| 7 | A device with two wake words (two pipelines) | Where it stands and who speaks unasked there: the character of its first pair ("Assistant"), the simpler variant. Home Assistant itself speaks an announcement with the pipeline of the wake word last heard, which Mira cannot read; the second pair's character answers its own turns all the same |
| 8 | A pipeline edited in Home Assistant (its agent swapped) without a change of a select | Mira sees it at the next change of a satellite's select or her next start (2A). Home Assistant sends no event for it; reading the list at every turn is not done |
| 9 | One text to several satellites with different characters (urgent, "everywhere") | Worded once, as Mira (3A) |
| 11 | Where characters are edited (2026-11-29, the maintainer) | Made and removed only on Mira's page (tab "Characters", group "Setup"). Edited there and in the integration's options alike, once made: a menu "Characters" with a section per character (name, persona, model), as for persons and satellites; both write `mira.yaml`. The persona is no longer in the options' "General" (changed 2026-11-29, the maintainer: opened from Billy's gear, "General" showed Mira's persona and nearly got Mira's text changed for Billy's); "General" says where it went. Mira is the first entry of both: her persona is `prompt.persona` (the same field as the options' "General"), her model is the model of her voice agent (`agents: conversation.voice: model`, the same line the tab "Agents" shows: 1A); her name stays "Mira", the product's name (2B); she cannot be removed |
| 12 | When a change holds | At once, like the persona (2A): no restart. A turn reads its character and model from the running configuration; agents added or removed appear in Home Assistant at the integration's next read of the status |
| 13 | Who the assistant is (2026-11-29, the maintainer) | As Home Assistant does it: the code keeps only what the assistant needs to act (the rules of tools, confirmations, web content; what it does: controls the house, answers, speaks up), no name and no "you are". Who it is stands in the persona, which starts with a text one may change or delete: "Du bist Mira, die Sprachassistentin dieses Haushalts." A persona left empty is that starting text, and the page and the integration's options show it in the field (A), as Home Assistant fills its agents' instructions with its default. Reason: with the wake word "Alexa" the assistant may well be Alexa. Home Assistant's own split (checked in 2026.11): an editable "instructions" field with a default ("You are a voice assistant for Home Assistant. …") and a fixed part for controlling the house (the tools' rules, the house), without a name |
| 14 | Templates (3A) | Making a character, one picks a template: "Butler", "Kumpel", "Erzählerin für Kinder", or none; the persona starts with it |
| 15 | The starting text of a new character | The template (with the character's name), then a paragraph on the others, as plain text: "Außer dir gibt es noch Mira (Küche, Bad) und Martha (an keinem Satelliten). Ihr kümmert euch gemeinsam um dieses Haus und die Leute darin. Was einer von euch gesagt oder sich gemerkt hat, wisst ihr alle, auch Antworten, die ein anderer gegeben hat." Names and rooms as they are when it is made; it does not follow later changes. The last sentence matters: the history holds answers another character gave |
| 16 | A character only for talking (2026-11-29, the maintainer) | A switch per character, "Haus steuern" (`device_control`, on when absent), as Home Assistant's agents have "Device control". Off: the character gets neither Home Assistant's tools (the MCP server `ha`, the asking device's own tools too) nor its description of the house (layer 4), nor the music section; a call of such a tool anyway is an unknown tool. Mira's own tools stay (memory, timers, web search, skills), and so do the persons and the shared memory. A turn of such a character waits for nothing of Home Assistant's house: no refusal because its description or the list of what Assist may see is missing. The model is told (layer 1, before the persona): it controls no devices and knows not their state, says so briefly when asked, and never claims to have switched or checked anything; found on the test HA (2026-11-29): without it Billy said "Ich habe das Licht im Schlafzimmer angemacht" with no tool at all. With it (Flash Lite, five requests to switch or check: the light, the heating, the front door twice, the bathroom's temperature) Billy claimed nothing and said in his manner that this is not his job or that he does not know; a first wording ("Hier steuerst du keine Geräte …") was read out word for word once, so the rule asks for the model's own words. Mira herself always controls the house. Checked in Home Assistant 2026.11: "Device control" is the API `assist` (the devices' tools and the house), "Home Assistant" the admin API `homeassistant`; Mira takes only the first, through MCP |
| 10 | A model of its own | Optional: a character names one of the models in `mira.yaml` (`models`); without it, `main`. Its turns and its speculative runs use that model; `notify.compose` keeps its own model and takes only the persona (decision 3). Its prefix is its own anyway (one per character), so a model of its own adds no prefix |

## What it does

### 1. Characters in `mira.yaml`

```yaml
characters:
  - id: billy              # stable key: the agent's id in Home Assistant; letters, digits, "_"
    name: Billy            # the agent's name in Home Assistant, and what the character calls itself
    persona: |             # replaces prompt.persona for this character; at most 4,000 characters
      Du bist Billy, ein singender Fisch an der Wand im Wohnzimmer. …
    model: lite            # optional: one of models; without it, main (decision 10)
```

The house's persona (`prompt.persona`) is the character "Mira" of the agent the integration has today
(`conversation.mira`); it is not in the list. Mira's page gets a tab "Characters" (decision 11): Mira first (her
persona, her model; not her name, not removable), then the others: add, rename, change the text and the model (one
of `models`, or none for `main`), remove. Saving writes the section `characters` (and for Mira `prompt.persona` and
`agents: conversation.voice: model`) into `mira.yaml` as the settings sections do (docs/spec/editing.md, Settings
sections), and it holds at once (decision 12). A check of the config refuses a malformed `id` (lower-case letters,
digits, `_`; not `mira`), a duplicate `id`, an empty `name`, a name another character or Mira has (case ignored), a
persona over 4,000 characters (as for `prompt.persona`), and a `model` that `models` does not have; Mira's model
likewise.

### 2. A turn of a character

The integration creates one conversation entity per character beside today's, named by the character's name, its
unique id the entry's id and the character's `id`. Each sends its `id` with a turn: a new optional field `character`
in `POST /v1/conversation` (and the streaming call). The service builds that turn's prefix with the character's
persona in layer 1 instead of the house's (the first sentence naming it, decision 6), and runs its rounds with the
character's model, or else with Mira's (her voice agent's), both read from the running configuration. A model with
warm slots (docs/spec/warm-slot.md) keeps Mira's prompt warm; a character's turn does not take the warm slot and
reads its own prompt as any changed prompt is read. Without the field, or from Telegram and the conversation API without it,
it is Mira.

Interface (both ways optional): an older integration sends no `character`, every turn is Mira; an older service
ignores the field, every agent answers as Mira. The integration learns the characters from `GET /v1/status`, which
it reads already, as a new optional list `characters` (`id`, `name`); a list it does not get means none. A character
added or removed on the page appears or goes in Home Assistant at the integration's next read of the status.

### 3. Where each character stands (decision 5)

The service knows which character stands where from Home Assistant: for each satellite the state of its select
"Assistant" (the pipeline's name or "preferred"), the pipeline list (`assist_pipeline/pipeline/list`: each pipeline's
`conversation_engine` and the preferred one), and the agents of the integration (entity id → character). A satellite
whose pipeline's agent is a character's stands for that character; any other agent of Mira is Mira; an agent not
Mira's is no character.

- **Signal:** one state subscription, filtered to the satellites' pipeline selects (`select` entities with the
  translation key `pipeline` on a satellite's device, from the house structure). A changed select reads the pipeline
  list once (one call); the subscription's first message is such a signal, so the start reads once too. A satellite
  that comes or goes (a change of the house structure) subscribes anew. The agents (entity id → character) come from
  the house structure: Mira's agent by its unique id (the entry's id, which a pipeline may name as well), a
  character's by its unique id ending in `:character:<id>`. A character's agent that is younger than the structure's
  last rebuild (its debounce) is seen at the next change of a select.
- The places serve what is said unasked (4.), speculation (5.) and the starting text of a new character (decision
  15). No section on the others goes into the prompt (decision 5, changed).
- A device with two wake words has a second pair ("Assistant 2"): Mira takes the first pair for "where it stands"
  and for announcements (decision 7).

### 4. What Mira says unasked (decision 3)

A message or announcement spoken at one satellite is worded by `notify.compose` with the persona of that satellite's
character (from 3.): its instruction gets a paragraph naming the character and its persona; the agent keeps its own
model and prefix (decision 10). An afterword added to an answer is worded by the character of the device that
answers. Its voice comes from Home Assistant: the announcement speaks with the pipeline chosen at the satellite. An
urgent message "everywhere" (one announcement per room, each worded on its own as before) is worded as Mira in every
room (decision 9).

### 5. Speculation

A speculative run (docs/spec/speculative-turns.md) begins before the turn arrives and does not know the agent. It
takes the character of the satellite from 3., with its persona and its model. When the turn arrives with another `character`, its rounds are not taken
(a log line with both), as with a changed text.

### Its costs

- One prefix per character: the first turn of a character after a change of its prefix is not cached (with Gemini
  about one turn's input at full price), then it is cached as today's.
- One state subscription filtered to the satellites' pipeline selects; one pipeline list per change of such a select.
  Nothing is read per turn.
- A turn waits for nothing new.

### Error paths

| Where | What happens | Who learns of it |
|---|---|---|
| The config has a duplicate or malformed `id`, an empty `name`, a persona too long, a `model` that is not in `models` (also after a model is removed) | The config is refused, as any wrong config | The page's error with the field; the check's line |
| A turn names a character the config does not have (removed meanwhile) | The turn is answered as Mira | A log line with the `id` and the device; the next status read removes the agent |
| Reading the pipeline list fails, or a select's option names no pipeline | The characters' places stay as they were (empty at the start); announcements there are worded as Mira | A log line with the error or the option; when it fails at the start, the places are read again at the next change of a select |
| `GET /v1/status` without `characters` (an older service) | The integration keeps only today's agent | Nothing (an older partner is no error) |
| A pipeline in Home Assistant still points to the agent of a removed character | Home Assistant's own handling of a missing agent | Home Assistant (not Mira's) |

## Steps

1. **The glossary and the config** (`characters`, its check) and the page's tab, Mira first, holding at once.
   Scenarios CR-01 to CR-03, CR-17, CR-20.
2. **A turn of a character** in the service: the field `character`, the prefix per character, `characters` in the
   status, the character's model. CR-04 to CR-07, CR-18.
3. **The integration**: an agent per character from the status, the field with each turn, the options' menu
   "Characters" (decision 11); both directions of the interface. CR-08 to CR-10, CR-21.
4. **Where each character stands**: the subscription, the pipeline list, speculation. CR-11, CR-12, CR-14, CR-19
   (CR-13, the section in layer 1, retired with decision 5's change).
5. **Announcements in the character of the satellite**. CR-15, CR-16.
6. **Voices for the pipelines** (ha-voice-rocm, not Mira): the Qwen shim reports every voice of its server to
   Home Assistant, so a pipeline can choose `aiden` or `uncle_fu`.
7. **End to end on the test HA** with the fake satellite and a pipeline per character; written as evals. Run
   2026-11-29 (Gemini Flash Lite as on the test Mira; the fake Show's select "Assistent" became Home Assistant's
   pipeline select for it, [Fake devices](fake-devices.md), step 14): Billy made on the page, his agent appeared in
   the test HA within the integration's next status read; a pipeline "Billy" with his agent, the fake Show set to it:
   "Wer bist du und wer steht sonst noch im Haus?" was answered by Billy ("Blubb! Ich bin Billy, der singende Fisch …
   Mira, die in Bad und Wohnzimmer …"), and the afterword added to it was worded in his manner; set back to
   "preferred", Mira answered. Billy removed on the page: his agent was gone from the test HA after 40 s. Not run
   end to end: an announcement on motion at a satellite that stands for a character (its wording is the afterword's,
   checked; the announce path itself in CR-15). Open: the evals, which need the eval runner to set up a character
   and a satellite's assistant. Left for the maintainer: hearing a character's own voice at a real satellite.
8. **The guide** (de/en): "Several characters", with the pipeline and the select at the device. Built 2026-11-29.
9. **No one named in the code; starting texts and templates** (decisions 5 changed, 13 to 15): layer 1 and the
   tasks' judge without a name; the persona's starting text, used when it is empty and shown in the fields; the
   templates and the starting text of a new character (`GET /v1/ui/characters/start`). CR-22 to CR-25. Built
   2026-11-29.
10. **"Haus steuern"** (decision 16): the field, the turn without Home Assistant's tools and house, the switch on the
    page and in the integration's options. CR-26 to CR-28.
