# Glossary

Status 2026-11-13: first version; its questions decided the same day.

One word for one thing, in English (repository: specs, code, comments, commits) and in German (the conversation
between the maintainer and Claude). The glossary is for precision in the chat and in the specs: it draws sharp lines
and may be technical. It is not the wording of Mira's sentences or the guide; those may say it in plainer words. Most
terms have a counterpart in the code or the database; it is named. A word in the column "Not" is not used for the term, in neither language. A new term is added here before it
is used in a spec; a term that is not here is not a term yet.

## Mira's parts

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| Mira service | Mira-Service | The Go program: conversation, messages, threads, tasks, the page | `cmd/mira`, `internal/`. Kept where stored or part of an interface: the integration's config entry key `CONF_AGENT_TOKEN` and other stored names with "agent". In texts users see it is "Mira" | agent, Mira agent, the app (except for one of Mira's helpers: agent) |
| HA app | HA-App | Home Assistant's app (add-on) that runs the Mira service. In texts for users "Mira-App" / "Mira app", as Home Assistant lists it (the repair to update it, 2026-11-18) | `app/` | the app (alone), add-on |
| integration | Integration | Mira's part inside Home Assistant: the conversation agent for Assist, the actions `mira.*`, the device "Mira" | `custom_components/mira` | component |
| Mira's page | Miras Seite | Mira's web pages in Home Assistant's sidebar | `internal/ui`, `/v1/ui/*` | dashboard, UI |
| service update | Service-Update | A newer release of the Mira service than the one that runs, shown in Home Assistant as the update entity "Mira-Service" where the service runs as a container of its own, not as the HA app ([Service update](spec/service-update.md)) | the status fields `latest_version`, `latest_release`, `runs_as_app`; `update.mira_service` (new) | integration update (that is the Marketplace's) |
| bulletin | Rundmeldung | A note the maintainer publishes for every Mira installation on mira-assist.com: a release, a security update, news of a model (a very good one, one being retired), or another note. Mira's page shows admins the bulletins that apply to the house: its versions of Mira's parts and the models it uses ([Bulletins](spec/bulletins.md)) | `bulletins.json` on mira-assist.com; `internal/bulletins` (new) | notice, Hinweis, news, message |

## Conversation

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| turn | Gespräch | One conversation as Home Assistant conducts it: a wake word to the end of listening, or the answer after an announcement; its own history. Not the page's label of a generation model's kind (see generation model) | **session** in the code and the database: `Session`, table `sessions` (`key` = channel:conversation); a synonym there, kept on purpose | dialog |
| character | Charakter | One of Mira's faces: a name and a persona of its own, offered to Home Assistant as a conversation agent of its own; a satellite's Assist pipeline chooses it, with the voice and the wake word. Behind every character is the same Mira (house, persons, memory, threads). The house's persona is the character "Mira" ([Characters](spec/characters.md)) | `characters` in `mira.yaml`; the field `character` of a turn | Figur; persona (that is its text), assistant (that is Home Assistant's pipeline), agent (that is one of Mira's helpers) |
| chat message | — | One line of a turn's history (user, assistant, tool) | table `chat_messages`, `llm.Message` | message |
| thread | Vorgang | A concern across turns, with a target, a place, a state, fields, a log, optionally a plan | `internal/threads`, table `threads`, `store.Thread` | Anliegen, concern (as a term), session |
| thread's history | Verlauf des Vorgangs | The history every turn of a thread runs in, whoever speaks ([The thread's history](spec/thread-history.md)) | a session with the key `<channel>:thread:<thread id>` (new) | the person's history (for it) |
| own history | eigener Verlauf | The history a turn has outside a thread: the recognised person's, else the conversation's, always the private area's ([Agents](spec/agents.md), What a turn belongs to) | the key `belongsTo` gives (`voice:person:<id>`, `voice:<conversation>`, `telegram:<chat>`) | |
| chat's history | Chat-Verlauf | A Telegram chat's own history: every turn of the chat, also in a thread, and Mira's delivery records ([The chat's history](spec/telegram-history.md)) | a session with the key `telegram:<the chat's notify entity>` (until its step 1: `telegram:<chat number>`) | the thread's history (for it) |
| delivery record | Zustellvermerk | Mira's record in a chat's history of what she sent into the chat by herself, as it was sent | written by the notifier after the send (new) | notification log |
| participant | Beteiligter | Whoever spoke in a thread, recorded by their own history's key | `threads.participants` (new) | member |
| thread's summary | Ergebnis des Vorgangs | Mira's record of an ended thread in each participant's own history: target, request, end, fields or plan, her last sentence | written by the code at the thread's end (new) | recap, protocol |
| exchange | Wortwechsel | One user message of a history with everything that follows from it (tool calls, results, the answer); the unit of compaction ([Context](spec/context.md), Compaction) | a user row of `chat_messages` and the rows after it | turn (that is the conversation) |
| recorded form | gespeicherte Form | What a history keeps of a request's layer 7: its time, the speaker, the text, and the events of that exchange ([What a history keeps](spec/context-history.md), decision 13) | `prompt.Turn.Recorded` (new) | transcript |
| personal tool | persönliches Werkzeug | A tool whose result belongs to one person (their memory, messages, calendars, lists); its call and result have the speaker as their owner and are woven in for that speaker only ([What a history keeps](spec/context-history.md), decision 5) | `Personal` of a tool; `personal` of an MCP server's entry (new) | private tool |
| weaving | Verweben | Loading a shared history with the messages of the person speaking now: the shared ones and those owned by that person, in their order | `chat_messages.owner` (new) | merging |
| speaker decision | Sprechererkennung | Mira's decision, from the indicators, who is speaking: a person or unknown ([What a history keeps](spec/context-history.md), decision 10) | `identify` and the conversation's kept person in `internal/conversation` | voice recognition (that is speaker-id's part) |
| indicator | Indikator | What the speaker decision decides from: speaker-id's scores of the best and second-best voice (1) and the similarity to the previous exchange's voice (2); Mira's continuation of the conversation (3), which counts only where 1 and 2 say nothing ([What a history keeps](spec/context-history.md), decision 22) | the fields of `/api/match`; the engine's follow-up of a conversation | evidence |
| speaker change | Sprecherwechsel | The speaker decision gives another speaker than the previous exchange's (a person to unknown counts too); derived, never measured | the semantic context log | |
| semantic context log | semantisches Kontext-Log | The debug record of a request: layer by layer, with where each part comes from and whom it is bound to; the stable parts as one line each | the log record `context` (new) | prompt dump |
| target | — | The kind of thread a skill defines: its fields, checks and how it ends | `Thread.Target`, a skill's `metadata.mira.target` | type |
| target tool | Vorgangswerkzeug | The tool of one target, built by Mira from the target: its parameters are the target's fields; it starts the target's thread or fills the open one; offered with its skill ([Target tools](spec/target-tools.md), decided 2026-12-06) | built in `internal/threads` (new) | thread_fill (it goes); thread_start (for plan targets only) |
| owner | Besitzer | Whom a thread belongs to: a person, a room or a chat; whom a fact of the memory belongs to: the house or a person; whom a chat message of a history belongs to: nobody (shared) or the person of a personal tool's call; on whose behalf a scheduled job's run reads: a person, every person (`alle`) or nobody (the house) ([Scheduled jobs](spec/scheduled-jobs.md), decision 16) | threads: still `place` in the code (`Thread.Place`, `threads.place`: `person:<id>`, `area:<id>`, …), kept on purpose; memory: `memory_facts.owner`; history: `chat_messages.owner` (new) | place (in prose) |
| plan | Plan | A thread's list of steps worked through, with a current one | `thread_plan`, `threads.content` | recipe, checklist |
| finisher | — | The code step that ends a thread of a target (saves, sends, creates) | e.g. `tasks.automation` | handler |
| satellite | Satellit | A voice device in a room | HA `assist_satellite.*`, `sessions.device_id` | speaker (for the satellite), Echo |
| companion app | Companion App | Home Assistant's own app on a phone or tablet; its Assist dialog talks to Mira as its device | a device of the integration `mobile_app` (its identifier `mobile_app`) | the app (alone), mobile app (in prose) |
| asking device | anfragendes Gerät | The device a turn comes from, which Home Assistant names with the turn: a satellite or a companion app; none in the browser's Assist dialog and in Telegram | `device_id` of a conversation request, `sessions.device_id`, `structure.Snapshot.AskingDevices` | requester, client |
| room | Raum | An area where Mira has satellites (Wohnzimmer, Küche): a turn's room, announcements, the ring and the screen, the morning announcement, radio and sleep timer, a room's language, threads and messages; music (the Music Assistant players of the satellite's area) and ducking, both found by the satellite's area | `ui.Room`, the integration's `rooms`; its key is the area's `area_id` (`sessions.area_id`, `messages.area_id`, `threads.area`) | zone |
| area | Bereich | Any area of Home Assistant, with or without a satellite (also Garten, Garage): the house's structure in the prompt, the area a new device goes into, a task or a target found by its area, the outside lighting of a watch | `area`, `area_id`, `internal/ha/structure` | room (for an area without a satellite) |
| scenario topic | Thema eines Szenarios | What an eval scenario is about (Calendar, Mail and post, Shopping …), for the overview's table of topics ([Evals](spec/evals.md), the overview page) | `topic` in `evals/scenarios/*.yaml` (new) | area (that is Home Assistant's) |
| floor | Etage | A floor of Home Assistant, holding areas (Keller-, Erd-, Dachgeschoss) | `floor_id`, the floor registry | level, storey |
| person | Person | A member of the household, a Home Assistant person | receiver `person:<id>`, `threads.person` | user (except HA's login), member |
| house | Haus | Everyone at once: a receiver or place that is nobody's alone | receiver/place `house` | home, household (as receiver) |
| channel | Kanal | A way Mira speaks or writes: voice, Telegram, the companion app | `internal/channels`, `sessions.channel` | transport |

## Messages

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| message | Nachricht | What waits for a receiver; lights the ring and the screen | table `messages`, `store.Message` | notice, notification, Hinweis (as a term) |
| entry | Eintrag | One item of a message: a text, often with a thread behind it | table `message_entries` | item, notice |
| kind | Art | What a message is and what happens with it, not where it came from: `simple`, `reminder`, `urgent`, `private`, `confidential`, `postfach` (until the inbox's step 10), `appointment`, `todo`, `deadline`, `voicemail`, `device`, `reply`, `agent_request`, `question` (from [Questions of an automation](spec/automation-question.md)) | `messages.kind`, `store.Kind*` | type, category |
| agent request | Agentenanfrage | A remote agent's question to the owner of its thread, because input is missing; a kind of message; the answer goes back to the agent | kind `agent_request` | reply (that is what comes back to a request), question |
| automation question | Frage einer Automation | A question an automation asks through Mira (`mira.ask`): a thread of the skill `frage` with a message that waits; the answer goes back to Home Assistant as the event `mira_answer` ([Questions of an automation](spec/automation-question.md)) | kind `question`, the thread's id is `question_id` | ask_question (that is Home Assistant's own action) |
| urgent call | Anruf bei Dringendem | Mira phoning the household's persons one after the other through Mira FRITZ!Box's line when nobody acknowledged an urgent message after five minutes, until one says in the call that they take care of it ([Calls for urgent messages](spec/urgent-calls.md)) | `internal/urgentcall` | emergency call (Mira calls no emergency service) |
| receiver | Empfänger | Whom a message is for: a person, a part of the house (one room, one floor, or the areas with one label of Home Assistant; heard only in its rooms, [Messages to rooms, floors and labelled areas](spec/room-receiver.md)), the house | `messages.receiver`: `house`, a person's key, `area:<id>`, `floor:<id>`, `label:<id>`; in the code `store.Receiver` | audience |
| quiet hours | Ruhezeiten | The night's hours of the house: no announcements and no afterword, the rings dimmed; urgent messages are announced all the same | `notifier.quiet_hours` in `mira.yaml` | night mode |
| quiet mode | Ruhemodus | A switch that silences the announcements: the house's, or one room's ([Quiet mode per room](spec/room-quiet.md)) | `switch.mira_quiet_mode`, `kv` `quiet_mode`; a room's `quiet_mode:<area>`, `PUT /v1/rooms/{area}/quiet_mode` | do not disturb |
| sender | Absender | Who put an entry: a person, a task, a skill | `message_entries.sender` | author (of a message) |
| announcement | Ansage | Mira saying waiting messages at a satellite | table `announcements`, `notify.compose` | Durchsage |
| broadcast | Durchsage | "Sag allen …": at once over all satellites, not stored | Home Assistant's own (Assist); nothing of Mira's | announcement |
| reminder | Erinnerung | A message of kind `reminder`, due at a time | `messages.kind = reminder`, `deliver_at` | alarm |
| countdown timer | Kurzzeit-Timer | "Timer auf 10 Minuten": Home Assistant's own timer on a satellite, which counts down and rings there; colloquially an egg timer (Eieruhr). Mira does not rebuild it but uses Home Assistant's tools; it is lost when Home Assistant restarts ([Scheduled actions](spec/scheduled-actions.md)) | HA's `HassStartTimer`, `HassTimerStatus` and the others, offered for a satellite with timers | kitchen timer, Küchen-Timer, timer (alone) |
| sleep timer | Schlaf-Timer | "Schalte in einer halben Stunde Musik und Licht aus": a one-time automation of Mira's in Home Assistant that stops the playback in the room and on request turns its light off | automations with the label `mira_once`, the tool `sleep_timer` | timer (alone) |
| alarm | Wecker | Waking a person at a time in a room: an automation of Mira's in Home Assistant that sets the satellite's volume and rings the wake sound there until a reaction, at every satellite; with radio and light on request ([Alarm](spec/alarm.md)). An alarm set at a TECHO5 itself is the device's alarm, not Mira's | automations with the label `mira_alarm`, the tool `alarm` | reminder, timer (for an alarm) |
| alarm volume | Wecker-Lautstärke | The volume an alarm of Mira's rings or plays at: a setting, 60 % by default, written into every alarm ([Alarm](spec/alarm.md), decision 19) | `alarm.volume` in mira.yaml | — |
| wake sound | Weckton | What an alarm of Mira's rings with: a rise, then a loop at full volume; one sound, in the Mira service | `internal/satellite/sounds` (`wake_rise`, `wake_loop`) | alarm sound, ringtone |
| draft (on Telegram) | Entwurf | An answer shown in a Telegram chat while it is still written: Home Assistant's `telegram_bot.send_message_draft`, growing with typing dots at its end, replaced by the finished message; not a message, not kept ([Writing on Telegram while the answer is written](spec/telegram-streaming.md)) | the stream lines `draft` and `part` | preview, partial message |
| picture | Bild | A picture Mira draws with Home Assistant's AI task to go with an answer, where a skill asks for it: a card on the asking satellite's screen or a photo in the Telegram chat ([Pictures](spec/pictures.md)) | the tool `draw_picture` (new); HA `ai_task.generate_image`, files under `ai_task/image/` of HA's media folder | image (alone), photo (for a drawn one) |
| indicator | Anzeige | The LED ring and the screen showing what waits | `internal/notifier` | lamp, light |
| reading (of a mail or document) | Auswertung | The isolated analysis of a mail or document by the agent `inbox.read`: what is to be done, as items of the kinds a switched-on skill takes; nothing is read out | `inbox.read`; the frame in the skill `postfach`'s `inbox.extract`, per kind the taking skill's `inbox` section (`extract`, `fields`) | Lesen, Vorlesen (for it) |
| taking skill | aufnehmender Skill | The skill whose threads a kind's entries lead to; it says so with `takes: <kind>`; at most one switched-on skill per kind | a skill's `takes` (until step 10 of the inbox: `store.KindSkill`) | — |
| Mira's inbox | Miras Postfach | Mails and documents Mira reads; a source of appointments and to-dos, no longer a kind of message (decision 16) | `internal/inbox`, kind `postfach` until the inbox's step 10 | mailbox |

## Calendars and lists (new, [To-dos with a due date](spec/todo-due.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| appointment | Termin | Something that takes place at a time, often at a place; over when its time has passed, whether one went or not | an event of a HA `calendar.*` entity; `internal/calendar` | date (alone), event (in prose) |
| to-do | To-do | Something to do, done only when ticked; optionally with a due date and a description | an item of a HA `todo.*` entity (`summary`, `due`, `description`, `status`) | task (that is a HA automation), item (in prose), Aufgabe |
| to-do list | To-do-Liste | Home Assistant's list of to-dos; a person's own lists as for the own calendar | HA `todo.*` entity; `todo_lists` of a person (new) | list (alone, where unclear) |
| own calendar | eigener Kalender | A calendar that is a person's: the ones chosen in their settings, else the one named like them or their login; one calendar may be the own calendar of several persons. Another person's calendar is one whose owners do not include the person: Mira neither reads nor writes it for them, also when it is named (since 2026-12-22; [Own calendars](spec/personal-calendars.md)) | `calendars` of a person in `mira.yaml` and on the person entity (new) | personal calendar, private calendar |
| due date | Fälligkeit | The day a to-do must be done by; past it and not ticked, the to-do is **overdue** (überfällig) | HA's `due` of an item (`due_date`) | deadline (for the field) |
| deadline | Frist | A day by which something must be done, as a document names it ("Rückmeldung bis Fr 28.11.") or the person does ("spätestens 15. März kündigen"); Mira enters it as a to-do with that due date. For a cancellation it is the **last day to cancel** (letzter Kündigungstag), worked out from the end and the notice period ([Deadlines](spec/deadlines.md)) | a `todo` item of the inbox's reading; `last_day` of a deadline thread | due date (for the item) |
| end | Ende (Vertragsende) | The day a contract, a subscription or a period ends unless it is cancelled in time; a month alone ("Ende Juni") is its last day | the parameter `end` of `frist_anlegen` (new) | expiry (that is a thread's or a message's) |
| notice period | Kündigungsfrist | How long before the end one must cancel ("drei Monate", "zum Monatsende") | the parameters `notice` and `month_end` of `frist_anlegen` (new) | deadline (for the period) |
| lead time | Vorlauf | How long before the deadline Mira first reminds of it | the parameter `lead` of `frist_anlegen` (new) | advance warning |
| deadline thread | Fristvorgang | A thread of the skill `fristen` that Mira's code starts for one deadline: it rests until its first deadline reminder, ends done when the person says it is done, cancelled when the deadline is dropped, expired after the last day | target `fristen` (a plan), `internal/deadline` (new) | contract (for the thread) |
| deadline reminder | Fristerinnerung | A message of kind `deadline`: due at a time like a reminder; its entry leads to the deadline thread, and it asks whether the thing is done | kind `deadline` (new) | reminder (for it), follow-up |
| talking point | Gesprächspunkt | Something Mira wants to bring up once with a person ("Wie war eigentlich das Gartenfest?"): its line, from when until when; it stands in that person's voice turn when due, and the model brings it up only when the turn allows it. From what the person told, or a curiosity question. Not a message (it never makes itself noticed), not a fact (it is not true about someone), not a prepared statement ([Getting to know](spec/getting-to-know.md)) | table `talking_points` (new); kept by `memory.learn`, marked brought up by `talking_point.check` (new) | check-in, Nachfrage, follow-up, reminder, Vorsatz |
| curiosity question | Neugierfrage | A talking point the learning run kept: something Mira noticed she does not know about a person ("Welche Musik hörst du am liebsten?"); at most one a day per person ([Getting to know](spec/getting-to-know.md)) | `talking_points.source` = `curiosity` (new) | — |
| learning log | Lernprotokoll | What Mira keeps, while getting to know is switched on, to learn from: each row with its source (for now a turn of a known person: their words and Mira's answer), until a learning run has read it, 24 hours at most ([Getting to know](spec/getting-to-know.md)) | table `learning_log` (new), agent `memory.learn` (new) | history, transcript (those are the turn's) |
| getting to know | Kennenlernen | The property of Mira, one switch for the house, by which she gets to know the persons on the side: talking points, the learning log, presumptions ([Getting to know](spec/getting-to-know.md)) | `memory.getting_to_know` in `mira.yaml`; the table `getting_to_know` for a person's two switches | onboarding, interview |
| learning run | Lernlauf | One run of `memory.learn` for one person, every full hour while the learning log has their rows: keeps what they said, presumptions and talking points ([Getting to know](spec/getting-to-know.md)) | agent `memory.learn` | training (that is a model's) |
| presumed fact | Vermutung | A fact Mira concluded herself from a person's turns, not one somebody said: its author is Mira, its certainty `presumed` (every other fact is `certain`); confirmed by the person it becomes certain and theirs; shown with "(Vermutung)", never said as a fact ([Getting to know](spec/getting-to-know.md)) | `memory_facts.certainty` = `presumed` (new), author `mira` | assumption, guess, inferred fact |
| resting thread | ruhender Vorgang | A thread Mira's code started that is not shown waiting (Assignment 3c) and is not the newest open one for a thread tool until a time; an announcement of it, `thread_take` and its skill's tools reach it all the same ([Threads](spec/threads.md), Resting threads) | `threads.rests_until` (new) | sleeping, dormant |
| meal plan | Essensplan | The dishes planned for the coming days, one a day, with a recipe and the number of portions; Mira proposes, the household agrees, then it lies in the meal plan calendar ([Meal plan](spec/meal-plan.md)) | the entries of the meal plan calendar; `internal/mealplan` | menu, Speiseplan |
| meal plan calendar | Essensplan-Kalender | The household's calendar in Home Assistant named "Essensplan" ("Meal plan"), one all-day entry per dish with Mira's lines `Rezept:` and `Portionen:` | a HA `calendar.*` entity found by its name | |
| staple | Grundzutat | An ingredient a household usually has (salt, pepper, oil, flour, sugar, spices, water); left off the shopping list of a meal plan | the agent's mark `grundzutat` | pantry (that is what is really there) |
| proposal | Vorschlag | One possible time of an appointment; an appointment from a source has one or more, several when one of them is to be chosen | the field `proposals` of a `termin` thread | alternative, option |

## Matter over Thread (new, [Adding a device by voice](spec/device-onboarding.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| Thread network | Thread-Netz | A mesh network of low-power radios that Matter devices may use instead of Wi-Fi; it reaches the home network through a border router | a dataset in HA's Thread integration (`thread/list_datasets`) | Thread (alone, where unclear) |
| border router | Border Router | The device or service that joins a Thread network to the home network, such as an OpenThread Border Router with a radio stick | HA's integration `otbr` (or another vendor's) | gateway, bridge (that is Zigbee2MQTT's) |
| preferred Thread network | bevorzugtes Thread-Netz | The Thread network Home Assistant puts new devices into; Mira gives its credentials to the Matter server | the dataset with `preferred: true`; its credentials from `thread/get_dataset_tlv` | default network |

## Screens of TECHO5 devices (new, [The cooking page on a TECHO5 screen](spec/techo5-cooking.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| TECHO5 add-on | TECHO5-Add-on | A program installed on a TECHO5 device from TECHO5's catalog that talks to the device through TECHO5's add-on API | TECHO5's `docs/addon-api.md` | app, HA app (that is Mira's in Home Assistant) |
| Mira's add-on | Miras Add-on | Mira's own TECHO5 add-on (id `techo5-mira`): it draws the cooking page and passes taps on it to Home Assistant | repository miraassist/mira-techo5 | the add-on (alone, where unclear) |
| cooking page | Kochseite | The page Mira's add-on shows while a thread of `kochen` runs in the device's area: the recipe, the current step, the servings, the ingredients, Back and Next; with a card over the clock | `internal/cookpage` | card (that is `display_card`'s picture card) |
| tap turn | Tipp-Turn | A turn Mira runs for a tap on the cooking page, with the words the tap stands for ("weiter"), as if they had been said at that device; its answer is spoken there | `internal/cookpage` (`Taps`) | |

## Capabilities

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| skill | Skill | A folder with `SKILL.md`, from a skill folder or a skill source: instructions, settings, optionally a target, job templates (formerly schedules), agents, an MCP server or a program, Starlark tools with a connection, skill files (skill blueprints, from which skill automations and skill scripts are made) | `internal/skills`, `skills/` | Fähigkeit (for one skill), plugin |
| capabilities | Fähigkeiten | The tab of Mira's page with skills, rules, schedule and tools | `internal/ui` | — |
| tool | Werkzeug | A function the model calls | `internal/tools`, MCP tools | action (for a tool), function |
| day expression | Tagesangabe | A day as a tool takes it from the model: `YYYY-MM-DD`, `MM-DD`, a word (`heute`, `morgen`, …), `+N`/`-N` or a weekday; the code works out the date ([Days and calculating](spec/calculating.md)) | `when.Day` | date (for the expression) |
| time expression | Zeitangabe | A day expression with a time (`morgen 07:30`), a time alone, or `+Nm`/`+Nh` from now ([Days and calculating](spec/calculating.md)) | `when.Moment` | timestamp |
| calculator | Rechner | Mira's tool for the person's questions whose answer is a calculation: arithmetic, or days between dates and weekdays ([Days and calculating](spec/calculating.md)) | the tool `calculate` | Taschenrechner |
| decision model | Entscheidungsmodell | A model that takes a state and typed questions (yes/no, choice, score) and gives back probabilities, no text; a kind of model beside the generation models ([Decision models](spec/decision-models.md)) | a model entry's `kind: decision` (new) | classifier, judge |
| generation model | Erzeugungsmodell | A model that writes text (a chat model): every model Mira had before decision models, the default kind. On Mira's page its kind is labelled "Gespräch" ("Conversation"), a deliberate exception to *turn*: users know a chat model as one they talk with ([Generation tasks](spec/generation-tasks.md)) | a model entry without `kind` | chat model (as a term), LLM (for the kind) |
| AI task entity | KI-Aufgaben-Entität | Home Assistant's `ai_task` entity through which an automation has a model generate data or answer a decision; Mira offers one per model of hers ([Decision models](spec/decision-models.md), [Generation tasks](spec/generation-tasks.md)) | the integration's platform `ai_task`, the status field `ai_task_models` | AI task agent |
| right | Recht | A named permission of the service's interface (`conversation`, `models.generate`, `memory.own`, …); every route belongs to exactly one ([Rights and roles](spec/permissions.md)) | `api.Right`, set at each route's registration (`api.Route.Right`) | scope, permission |
| role | Rolle | A set of rights, fixed in the code (`admin`, `user`, `automation`, `voice`, `integration`, `partner`, `companion`, `inbox`); a caller has one or more ([Rights and roles](spec/permissions.md)) | a token's `roles`, the roles of a signed call | group |
| signed call | signierter Aufruf | A call of the integration that carries a JWT signed with the integration's key, bound to that call, naming whom it is for ([Rights and roles](spec/permissions.md)) | the header `X-Mira-Call` | request token |
| agent | Agent | One of Mira's helpers: a model with its own context, tools and form of answer, callable like a tool | `internal/agent`, tables `agent_runs`, `agent_run_steps` | the Mira service |
| remote agent | entfernter Agent | An agent of a skill that runs elsewhere and speaks A2A: Mira sends it the work and gets the result; described by its agent card, not by a model ([Remote agents](spec/remote-agents.md)) | a skill's `metadata.mira.agents.<name>.remote`, `internal/a2a` | A2A server (for the agent), external agent |
| agent card | Agent Card | What a remote agent says about itself: name, description, skills, what it can (push, streaming), how to log in; at `/.well-known/agent-card.json` | `internal/a2a` | manifest |
| skill source | Skill-Quelle | A server Mira loads skills from with a subscription key, at her start; its skills live only in her memory, never on disk ([Skill source](spec/skill-source.md)) | `skills.source` in `mira.yaml` (new) | store, marketplace, repository (for the source) |
| subscription key | Abo-Schlüssel | The secret that lets Mira load the skills a subscription holds from a skill source | `skills.source.key`, in the secrets file (new) | license key, token (for it) |
| skill file | Skill-Datei | Any file of a skill's folder, in any subfolder, carried along with it as it is: from a skill directory or a skill source alike ([Skill files](spec/skill-files.md)) | a skill's `Files` (an `fs.FS`, new) | attachment, resource |
| skill blueprint | Skill-Blueprint | A blueprint a skill brings: a file under `blueprints/` of its folder, saved by Mira into Home Assistant under `mira_skills/<skill>/` ([Skill files](spec/skill-files.md)) | `internal/skillha` (new); HA `blueprints/automation/mira_skills/` | template, pattern |
| blueprint's interface | Schnittstelle (eines Blueprints) | A blueprint's inputs: their names, selectors, whether each has a default; what an automation made from it depends on, so an update must keep it ([Skill files](spec/skill-files.md), The interface) | `blueprint.input` | signature, API |
| skill automation | Skill-Automation | An automation a skill declares and Mira makes from one of its skill blueprints, with inputs from the skill's settings; one of Mira's own automations, a task to the user ([Skill files](spec/skill-files.md)) | a skill's `metadata.mira.automations` (new); id `mira_skill_<skill>_<id>`, `own_automations` kind `task` | rule, routine |
| skill script | Skill-Skript | A script a skill declares and Mira makes from one of its script blueprints, with inputs from the skill's settings; not exposed to Assist: Mira offers it as a tool of the skill, `<skill>__<id>`, once the skill is opened ([Skill files](spec/skill-files.md), step 5, decision 27) | a skill's `metadata.mira.scripts` (new 2026-11-18); id `mira_skill_<skill>_<id>`, entity `script.<id>` | tool, routine |
| hook | Regel | A check on every tool call: allow, confirm, deny ([Hooks](spec/hooks.md): "Regel" for users, "hook" in spec and code) | `internal/hooks`, folder `hooks/` | policy, guard (for the hook), rule (in English) |
| web content | Webinhalt | Third-party text from the web, read by a tool marked so (web search, a web page, a recipe): it locks critical actions for the rest of the turn ([Hooks](spec/hooks.md), `web.star`) | `WebContent` of a tool, `web_content` of an MCP server; `call.turn.web_read` | web text |
| third-party text | Fremdtext | Text in a turn that neither the user nor Mira wrote: web content, a calendar's entries (new, [Calendars](spec/calendar.md), decision 7), a third-party plan. After it Mira keeps and passes on nothing without the user's yes and changes no hook; critical actions ask as always | `call.turn.foreign`, `TurnState.Foreign()`; `ThirdParty` of a tool (new) | foreign text, untrusted text |
| third-party mark | Fremdtext-Markierung | Says that something holds third-party text: a turn's messages in the history, a thread, a message. It is where the text is and goes with it ([Third-party mark](spec/third-party-mark.md)) | column `foreign_text` of `chat_messages`, `threads`, `messages`, `message_entries`; `call.turn.foreign_before` | taint, flag |
| known address | bekannte Adresse | An address (URL) that the user said or a tool brought from outside, not one the model made up. After third-party text only such addresses are loaded, and those on a skill's servers ([Third-party mark](spec/third-party-mark.md), Addresses) | `call.addresses`; column `addresses` of `threads` | whitelisted, safe address |
| fixed question | feste Rückfrage | The question for a yes that Mira's code words instead of the model, after third-party text ([Third-party mark](spec/third-party-mark.md)) | built by `tools.Guard`, `TurnState.FixedQuestion()` | safe question, prompt |
| schedule | Zeitplan | When a skill acts by itself (cron): the time of a scheduled job | `skills.<skill>.jobs.<name>.cron` in `mira.yaml`, `kv` `schedule:*`; a skill's `schedules` (in `SKILL.md` and `mira.yaml`) only for compatibility | timer, job |
| scheduled job | geplanter Auftrag | What runs at a time: made by the user on a skill from one of its job templates, with a name, the template's parameters, a time and on/off; kept in `mira.yaml` under the skill ([Scheduled jobs](spec/scheduled-jobs.md)). Its time is its schedule | `skills.<skill>.jobs.<name>` in `mira.yaml` (new) | task (that is Home Assistant's), schedule (for the job itself), routine |
| job template | Auftragsvorlage | What a skill offers to schedule: the task text with placeholders for its parameters, the parameters, whether it runs per person, a first time ([Scheduled jobs](spec/scheduled-jobs.md)) | a skill's `metadata.mira.jobs` (new; replaces `schedules`) | schedule, preset |
| connection | Verbindung | A skill's sign-in at a service over OAuth, for the whole house: Mira keeps its tokens and renews them; made on the page "Verbindungen" ([Connections](spec/oauth.md)) | a skill's `metadata.mira.oauth`, `internal/oauth` | login (for the connection), account, integration |
| subscription sign-in | Abo-Anmeldung | A model entry's access through the user's subscription at the provider instead of an API key: for OpenAI a sign-in with a device code whose tokens Mira keeps and renews; for Anthropic a token of `claude setup-token`, entered like a key ([Subscription sign-in](spec/subscription-sign-in.md)) | a model entry's `token: subscription` (new, OpenAI); table `model_sign_ins` (new) | connection (that is a skill's), login, OAuth model |
| Starlark tool | Starlark-Werkzeug | A tool a skill brings as a Starlark function in its `tools.star`: its description and parameters from the docstring and the signature; it reaches the skill's service through the `api` module with the connection's token, only below the addresses of the skill's `api` section ([API tools in Starlark](spec/api-tools.md)). It replaced the web API tool (`<skill>__api_get`, 2026-11-20) | `<skill>__<function>`; a skill's `tools.star`, `internal/startools` | skill script (that is Home Assistant's), declared tool, web API tool, plugin |
| task | Aufgabe | A Home Assistant automation as the user sees it; Mira's own carry the label "Mira" | `internal/tasks`, table `own_automations` (kind `task`) | automation (to the user), job |
| assessment | Bewertung | A model's judgement a task asks for (`mira.assess`, `mira.decide`) | table `assessments`, `tasks.assess`, `tasks.decide` | evaluation |
| own automation | eigene Automation | An automation Mira saved and may delete: a task, a timer | table `own_automations` (`id`, `kind`) | — |

## Memory

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| memory | Gedächtnis | What Mira keeps about the house and each person | table `memory_facts` (`internal/store/memory.go`); as a file for people `internal/memfile` | knowledge base |
| fact | Fakt | One thing in a memory, with who said it and when | `memory_facts` row | note |
| memory profile | Gedächtnisprofil | The nightly summary of one memory | `internal/profile`, table `memory_profiles`, agent `profile.compact` | profile (alone) |

## Storage

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| key-value table | Schlüssel-Wert-Tabelle | Small marks without a table of their own; under review | table `kv` (`key`, `value`) | cache, settings |
| configuration | Einstellungen | `mira.yaml`, the one truth; the pages write it | `internal/config` | options (except HA's options dialog) |

## Access (new, [Access tokens](spec/access-tokens.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| access token | Zugangs-Token | A secret that lets a caller use the Mira service's HTTP interface; each has a name that says whose it is | the integration's: `server.token`; the others: new table `access_tokens` | API key, password |
| integration's token | Token der Integration | The access token the integration got at pairing (or `server.token` in `mira.yaml`) | `server.token`, the setup in the database | — |
| partner token | Partner-Token | An access token made on Mira's page for a partner's service (before 0.45; none are made any more); it reads only who it is and the state ([Access tokens](spec/access-tokens.md), decision 23) | `access_tokens` (role `partner`) | — |
| partner | Partner | A company that looks after Mira installations for their owners, with a service of its own; not part of Mira's open source | — | operator, reseller |
| Partner service | Partner-Service | The partner's program next to the Mira service in the house; paired with Mira as a companion service, with a companion token | separate repository `mira-partner` | partner agent |
| Partner portal | Partner-Portal | The partner's website where its people see and look after many installations | separate repository `mira-partner` | dashboard (alone) |
| partner user | Partner-User | One of the partner's people, known to the Partner service; named in `X-Partner-User` | header `X-Partner-User` | technician (as a term) |
| companion service | Begleit-Service | A program the owner installs beside Mira and pairs with her (companion pairing); it registers itself with its companion token, brings skills of its own, and its own page shows as a tab on Mira's page ([Companion services](spec/companions.md)) | table `companions` | plugin, add-on (as terms for it) |
| companion token | Begleit-Token | An access token Mira makes for one companion service when the owner allows its pairing; bound to the companion's name, it registers that companion and makes the calls a companion needs ([Companion services](spec/companions.md), decision 49) | `access_tokens` (role `companion`, its registration's `token_id`) | partner token (for it) |
| companion pairing | Kopplung eines Begleit-Service | A companion service asking Mira for a companion token, and the owner allowing it on Mira's page, comparing a code; Mira then hands the token to the companion ([Companion services](spec/companions.md), decisions 50 to 53) | `POST /v1/companions/requests`, `POST <url>/v1/paired` | linking, registration |
| pairing request | Kopplungsanfrage | A companion's request to be paired, kept in Mira's memory until the owner answers it or it expires; shown on Mira's page with its code | `POST /v1/companions/requests` | — |
| partner activity | Partner-Protokoll | What a partner or companion token did, with time and partner user, shown on Mira's page | new table `access_log` | audit trail |

## Watching (new, [Device watch](spec/device-watch.md), [Group watch](spec/group-watch.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| blueprint | Blueprint | Home Assistant's automation with named inputs; Mira's are the ones the service brings under `mira/`, a fixed way of watching, written once and checked | HA `blueprints/automation/mira/`, `internal/watch` (planned) | pattern, Muster, Vorlage, Blaupause |
| watch | Wächter (one); Überwachung (the feature) | A blueprint applied to the house: a task made from a blueprint; a device watch or a group watch | an automation with `use_blueprint`, `own_automations` kind `task` | monitor, sentinel |
| device watch | Gerätewächter | A watch over one device against its own normal, learned from its history (its device profile): a water meter, a fridge, a dishwasher | blueprints `water_runs_on`, `water_never_rests`, `daily_routine`, `duty_cycle`, `device_run` | consumption watch |
| group watch | Gruppenwächter | A watch over a group of sensors against a rule for a situation the user says: lights left on, windows open, motion while nobody is home | blueprint `left_on` (planned) | — |
| battery watch | Batteriewächter | A group watch over the house's batteries: once a day it names every battery below its limit or reported low | blueprint `battery_low`, scope `batteries` | battery monitor |
| availability watch | Erreichbarkeitswächter | A group watch over the house's devices: once a day it names every device (or entity of one) that is unreachable | blueprint `unreachable`, scope `devices` | offline watch |
| unreachable | nicht erreichbar | An entity of a device in the state `unavailable` while its integration provides it (not `restored`), for the watch's hours | the availability watch's rule ([Group watch](spec/group-watch.md), decision 38) | offline, dead (for a device) |
| watch group | Wächtergruppe | The sensors a group watch watches: a selection by device class, area or floor (combinable), or a group helper; without what carries the label "Mira: nicht überwachen" (not for a group helper) | blueprint inputs (planned) | group (alone) |
| group helper | Gruppen-Helfer | Home Assistant's group entity with fixed members ("Fenster Gast offen") | domain `group` config entries, e.g. `binary_sensor.fenster_gast_offen` | group (alone) |
| device class | device class | What an entity is within its domain (window, door, motion, …), in Home Assistant's UI "Anzeigen als" | `device_class`, `original_device_class` | device type, Gerätetyp |
| candidate | Kandidat | A device a blueprint could watch | computed, not stored: the tool `watch_candidates` lists them on request | suggestion |
| watch offer | Angebot (eines Wächters) | Mira's promise to take a device into the watching after its next run, and the offer after it: a thread of the house that waits for the run, then for the yes | target `ueberwachung-anbieten` (a skill of its own), tools `watch_wait`, `watch_accept`, `watch_decline`; `internal/watch` (`Waiter`) | suggestion |
| device profile | Geräteprofil | A device's usual behaviour: its kind (daily routine, cycle, device run) and its numbers | computed, not stored: `internal/watch` (`Profile`, `Profiler`), the tool `device_profile` | profile (alone), habit, baseline |
| daily routine | Tagesablauf | On at the same times every day | blueprint `daily_routine` | schedule |
| cycle | Takt | On and off again and again all day | blueprint `duty_cycle` | — |
| device run | Gerätelauf | A device's run of a programme, with a start and an end, now and then (a dishwasher, a washing machine) | blueprint `device_run` | run (alone: a schedule's or an agent's), programme run, cycle |

## Music (new, [Music with Music Assistant](spec/music-players.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| Music Assistant player | Music-Assistant-Player | An exposed media player of the integration Music Assistant (`platform: music_assistant`): it searches and plays Music Assistant's music | `structure.Snapshot.MusicPlayers`, `music.Player` | speaker (for it) |
| taking the music along | Mitnehmen (der Musik) | Moving what plays on one Music Assistant player, with its queue and its place in the song, to another player or room; the music stops where it was, the target keeps its volume | tool `music_move`; Music Assistant's `transfer_queue` | moving, transfer (in prose) |
| adding a player, taking a player out | Dazunehmen, Herausnehmen (eines Players) | Letting further Music Assistant players play the same as the one that plays, each at its own volume, and taking one out again; a fixed group set up in Music Assistant is its own player, not this | tool `music_group`; Home Assistant's `media_player.join` and `unjoin` | group (alone), grouping, sync |
| queue | Warteschlange | What a Music Assistant player plays after the item that plays; queueing puts a search hit next or at the end | tool `music_queue`; Music Assistant's `play_media` with `enqueue` `next` or `add` | playlist (for the queue) |
| more of the same | Mehr davon | Similar songs Music Assistant picks and appends after the item that plays, similar to it or to a search hit; songs only, not with a radio station | tool `music_more`; Music Assistant's `play_media` with `radio_mode` | radio, radio mode (in prose: not the station) |
| seeking | Springen | Winding within the item that plays: by seconds forward or back, or to a place from the start; not on a radio station | tool `music_seek`; Home Assistant's `media_player.media_seek` | scrubbing, Spulen (as a term) |
| radio station | Radiosender | A station that streams live and does not end by itself. With exposed Music Assistant players it plays through them as music (an item with `://radio/` in its `media_content_id`); without them Mira plays it from Home Assistant's Radio Browser on the room's speaker | Music Assistant's items of type `radio`; without Music Assistant the tool `radio_play` ([Radio](spec/radio.md)) | radio (alone, where unclear), more of the same (for it) |
| ducking | Absenken | Mira lowering the Music Assistant players that play in a satellite's area while it is in a turn (from listening to idle, follow-up questions included), and setting them back afterwards ([Music](spec/music-players.md), part 7). Not the satellite's own lowering of its playback, which its firmware does | `music.Ducker` (new) | muting, Stummschalten, pausing |
| part | Teil | One part of an item that plays: a podcast's episode or an audiobook's chapter, asked for by its number, words of its title (episodes), `newest` (episodes) or `next`, `previous`, `restart` (chapters); found through Music Assistant's interface ([Music](spec/music-players.md), part 12) | the field `part` of `music_play` and `music_seek` | episode, chapter (as a field); track (a song of an album) |
| Music Assistant token | Music-Assistant-Token | The token of a Music Assistant user with the role `user` that lets Mira use Music Assistant's own interface for parts; optional | `music_assistant.token` in `mira.yaml`, in the secrets file | Home Assistant token, access token |

## Setup (new, [A setup that does not finish](spec/setup-recovery.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| pairing | Kopplung | The service handing its integration's token to one Home Assistant, at "Start using Mira" (`POST /v1/pair`); afterwards it is paired and refuses others without a pairing code | `setup.Pair`, the setup in the database | registration, linking |
| setup mode | Einrichtungsmodus | The service waiting to be set up: Home Assistant's access or the model is missing; only the pairing, the setup and a page that says what to do | `runSetupMode`, `setup.Handler.SetupMode`, `/v1/health` status `setup` | — |
| limited start | eingeschränkter Start | The service started with a `mira.yaml` that cannot be read: the setup mode's server plus the problem in its status and a sentence for every turn; it starts anew once the file reads | `runLimited`, `/v1/health` status `limited` (new) | safe mode, fallback |
| kept token | aufbewahrter Token | The integration's token of a service, kept in Home Assistant's storage outside the config entry: proves later, without a code, that this Home Assistant is the one the service was paired with | `mira.rejoin` (`keep_rejoin`, `rejoin_token`) | rejoin token (as a term) |
| diagnostics file | Diagnosedatei | One JSON file with versions, the configuration in outline, problems, recent runs and warnings, without personal data, to attach to an issue; from Home Assistant's "Download diagnostics" or the tab Diagnostics ("Diagnose") ([Diagnostics](spec/diagnostics.md)) | `GET /v1/diagnostics`, `diagnostics.py` | — |

## Speculation (new, [Speculative turns](spec/speculative-turns.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| side channel | Side-Channel | An optional service beside the speech-to-text that reports what is being said while a satellite still listens: its pauses, its readings and the final transcript, as events | `sidechannel.Client`, setting `speculation.events_url`; the speech service's `/api/events` | STT (for it), stream |
| reading | Lesung | A transcript of the audio up to a pause, made while the user may still go on; replaced by the next reading when they do (it goes stale) | `sidechannel.Event` of kind `reading`, `reading.stale` | partial, interim result |
| speculative run | spekulativer Lauf | Mira's model rounds on a reading, before Home Assistant calls her: they only read, their answer is kept, not spoken. A turn whose own model request is the same takes it over | `conversation.speculation` (new) | pre-turn, shadow turn |
| taking over | Übernehmen | A turn using a speculative run's round instead of calling the model: only when the turn's request is the same as the run's, byte for byte | `conversation.adopt` (new) | reuse, merging |

## Routines (new, draft, [Routines](spec/routines.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| user action | Handgriff | A switching a person did, by voice through Mira or by hand (a switch, the app, a dashboard), not an automation or Mira on her own | by hand: read from Home Assistant's logbook; by voice: new table `user_actions` (only these, Home Assistant does not know the speaker) | event, manual action |
| movement | Fahrt | A cover's way from its start (`opening`, `closing`) to its end (`open`, `closed`); counts as one switching, with the cause and time of its start | joined from Home Assistant's logbook in `userActions` (`internal/routines`), not stored | run, transition |
| scene | Szene | One user action with what surrounded it (time, sun, who was home, brightness, weather, what changed in the 15 minutes before), built by code from the recorder | computed by the tool `routine_dossiers`, not stored | context (as a term), snapshot |
| dossier | Dossier | A candidate's scenes with what the code counted (what held in every scene, what came before how often); what the model judges a routine from | returned by `routine_dossiers`, not stored | report, summary |
| routine | Routine | A user action that comes again in a pattern: at a time, after the sun, on an event, under conditions; judged by the nightly job's model from a dossier, until its offer is answered | table `routines`, kept by `routine_found` | habit, daily routine (that is a device profile's kind: Tagesablauf), Gewohnheit |
| routine offer | Angebot einer Routine | Mira's offer to take a routine over: an entry of a message ("Mir ist aufgefallen …") with the routine's task, drafted and saved switched off; a yes switches it on, a no deletes it | a thread of the target `routine-anbieten`, its answer in the table `routines` | suggestion, proposal |

## Languages and countries (new, [Languages and countries](spec/i18n.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| skill translation | Übersetzung eines Skills | A skill's texts in another language than its own: every text of `SKILL.md` under the same keys, its guide as the body; never metadata | `SKILL.<lang>.md` beside `SKILL.md` | variant, localization file |
| identifier | Bezeichner | A word code reads or compares: a skill's name, a setting's or field's name, a job's name, a value a tool returns; never translated | names in `SKILL.md`, `mira.yaml`, tool arguments | key (for this) |
| display name | Anzeigename | The short name the page shows for an identifier, in a language: a skill's, a setting's, a job template's | `label` in `SKILL.md` and its translation | title, caption |
| server language | Server-Sprache | Home Assistant's language for the whole installation (Settings → System → General), set when it is set up | `get_config` → `language` | HA language (alone) |
| profile language | Profilsprache | The language a user chose in their Home Assistant profile; Mira's page follows it | `hass.language` on the page | |
| country | Land | Home Assistant's country of the installation (Settings → System → General); what a skill bound to a country is for | `get_config` → `country`; `metadata.mira.countries` | region, locale |

## Usage reports (new, [Usage reports](spec/usage-reports.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| usage report | Nutzungsbericht | One day's counts of how Mira was used in one house (turns, failures, versions, skills that are on), sent once a day to Mira Cloud when the owner has agreed; no texts, names or Home Assistant ids | `internal/usage` (new), `usage_reports` in `mira.yaml` | telemetry (that is the log and OpenTelemetry, `internal/telemetry`), analytics, tracking |
| usage id | Nutzungs-ID | The random id a usage report carries so Mira Cloud can tell houses apart; made when the owner agrees, deleted when the owner withdraws; never Mira's `instance_id` or a license's installation | `kv` key `usage.id` (new) | installation id, instance id (for it) |
| Mira Cloud | Mira Cloud | The vendor's server at `cloud.mira-assist.com`; for Mira's open part only the receiver of the usage reports | separate repository `mira-partner` | cloud (alone), backend |

## Model usage ([Model usage](spec/model-usage.md))

| English | German | Meaning | Code / database | Not |
|---|---|---|---|---|
| model usage | Modellverbrauch | The tokens Mira's model calls used, summed per local day and model entry: calls, input tokens, the cached part, output tokens, as the providers name them; shown on Mira's page, kept 90 days, sent nowhere | `internal/modelusage`, table `model_usage` | usage report (that is sent to Mira Cloud), costs, telemetry |

## Decided (2026-11-13)

1. A device's usual behaviour is its **device profile** (Geräteprofil); the memory's is the **memory profile** (Gedächtnisprofil); "profile" alone is not used (changed the same day: first "habit").
2. One **watch** is a Wächter; the feature is the Überwachung.
3. "Mira agent" in older documents (`docs/system.md`, the guide) is corrected to the Mira service everywhere.
4. The guide says Vorgang for a thread, also where it said "Anliegen".
5. Whom a thread belongs to is its **owner**, as a fact's; the code keeps `place` for threads (not renamed).
6. The Mira service is "service" in the system documentation, the specs, the code's comments and logs; stored names and
   interfaces with "agent" stay (above); the integration's texts for users say "Mira".
7. "session" is the code's and the database's word for a turn and stays there.
8. "notice" is not used: a message, or an entry of one.
9. A **room** is an area where Mira has satellites; an **area** is any area of Home Assistant.
10. Two kinds of watch: the **device watch** and the **group watch**; "consumption watch" is not used.
11. Mira's fixed ways of watching are **blueprints** ("Blueprint" in German too, as in Home Assistant); "pattern" and "Muster" are not used.
12. A group watch watches a **watch group**: a selection by device class, area or floor, or a group helper; "group" alone is not used. The **floor** is Home Assistant's floor.
13. The **battery watch** and the **availability watch** are group watches; a device whose entities are `unavailable` is **unreachable** ("nicht erreichbar"). Added 2026-11-13 without the maintainer, to be confirmed.
14. An agent that runs elsewhere and speaks A2A is a **remote agent** (entfernter Agent); "agent" alone stays one of Mira's helpers. Its question for missing input is an **agent request** (kind `agent_request`), not a `reply`. Decided 2026-11-14.
15. Something that takes place at a time is an **appointment** (Termin) and goes into a calendar; something to do by a day is a **to-do** (To-do) with a **due date** (Fälligkeit) and goes onto a to-do list. A document's **deadline** (Frist), payment or callback becomes a to-do. "Aufgabe" stays a task (a HA automation). Decided 2026-11-15.
16. A message's **kind** says what is to happen with it, not its source: the inbox's things become the kinds `appointment` and `todo`; `postfach` goes. Decided 2026-11-15.
17. Skills that come with a subscription come from a **skill source** (Skill-Quelle) with a **subscription key** (Abo-Schlüssel); "store" and "license key" are not used. Added 2026-11-16 with [Skill source](spec/skill-source.md), confirmed the same day.
18. A file of a skill's folder is a **skill file**; a blueprint a skill brings is a **skill blueprint**, an automation Mira makes from it a **skill automation**; a blueprint's inputs are its **interface**. Added 2026-11-16 with [Skill files](spec/skill-files.md), confirmed the same day. A script Mira makes from a skill's script blueprint is a **skill script** (added 2026-11-18).
19. The music of Music Assistant: what plays is **taken along** (`music_move`), players are **added** and **taken out** (`music_group`; "group" alone stays unused), a search hit goes into the **queue** (`music_queue`), **more of the same** is Music Assistant's radio mode (`music_more`), never a **radio station**, and **seeking** winds within the song (`music_seek`). Added 2026-11-20 for the release, to be confirmed.
20. A deadline for a cancellation is worked out from its **end** (Ende) and its **notice period** (Kündigungsfrist); the first reminder comes the **lead time** (Vorlauf) before it. The thread that carries it is a **deadline thread** (Fristvorgang), its reminders are **deadline reminders** (Fristerinnerung, kind `deadline`); a thread that is not shown until a time is a **resting thread** (ruhender Vorgang). Added 2026-11-28 with [Deadlines](spec/deadlines.md), while building, to be confirmed.
21. How Mira is used, counted per day and sent with the owner's consent, is a **usage report** (Nutzungsbericht) with a **usage id** (Nutzungs-ID); "telemetry" stays the log and OpenTelemetry. Added 2026-12-16 with [Usage reports](spec/usage-reports.md), confirmed the same day.
22. The tokens Mira's model calls used, summed per day and model entry, are the **model usage** (Modellverbrauch), not a usage report. Added 2026-12-18 with [Model usage](spec/model-usage.md), confirmed 2026-12-27.
