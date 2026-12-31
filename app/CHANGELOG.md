# Changelog

The HA app has the version of the Mira service; what changed is in the release notes:
<https://github.com/miraassist/mira-app/releases>

## 0.59.0

### New

- **Better web search with your own SearXNG.** If you run a [SearXNG](https://docs.searxng.org) server at home, Mira can
  now search with it. Enter its address on Mira's page under **Setup → Connections → Web search**. Its hits fit far
  better than Bing's: in our comparison with 24 everyday questions (in German) all 24 times, Bing's only 7. If it does
  not answer or finds nothing, Mira asks Bing as before. The guide says how to set it up. Idea by @Wolkiano, thank you!
- **Set the volume while nothing plays.** "Set the volume to 40 percent" or "two steps quieter" now changes the device
  you speak to when no music plays in the room. While music plays, it is the music, as before. Idea by @gxaris, thank
  you!

### Changes

- **More careful after web pages, mails and calendar events.** Such text can hide instructions meant for Mira. As long
  as it belongs to the conversation, she now asks before critical actions such as locks, and before she remembers
  something, sends a message, reminds someone else or deletes a task. The question names exactly what she would do, and
  your yes counts only for that. She then opens only web addresses that you named, that she found, or that belong to a skill.
  Lights, music and timers work as always.
- **Scripts that need a yes.** The label **"Mira: confirm first"** now works on a script exposed to Assist too. Mira
  also asks when you hand a script a lock or something else that needs a yes.

### Fixes

- **Rules of your own apply again.** Since Home Assistant 2026.10, a rule that names a Home Assistant tool, such as
  `HassTurnOff`, was skipped without a word. If you have such rules, please update.
- **New rules are written again.** "Remember a rule: never open the garage door after 11 pm" ended without a rule,
  because Mira's helper lacked its tools; the helper for recipes had the same fault. A rule "after 11 pm" now holds
  until 6 am instead of midnight, and Mira says so before she saves it. Found by @Wolkiano.
- **New tasks with DeepSeek and similar models** often ended without a proposal. Found by @Wolkiano.
- **"Too little history for routines" although enough days were set.** With some recorder settings Mira counted 0 days.
  She now reads the setting itself, and the message goes after the restart. Needs the Mira service and the integration
  in 0.59.0. Found by @DeepCoreSystem.
- **Mira's page** no longer shows an error or the wrong content when you change tabs while one is loading. Found by
  @LordJsus.
- **Tasks and locks.** A task never switches a lock or the alarm. The check now also catches less common ways to name
  them in a task. Needs the integration 0.59.0.

## 0.58.0

### New

- **See how many tokens your models use.** Under **Capabilities → Models**, Mira's page now shows for each model the
  calls and the tokens (input, the part from the cache, output) of today, yesterday and the last 7 and 30 days. It
  counts from this update on. The numbers stay in your home; the exact bill is with your provider.
- **UV index and sun protection.** "Do I need sunscreen today?", "How high is the UV index tomorrow?" Mira names the
  level and from when until when protection is needed. It comes from the weather in Home Assistant, if your weather
  integration provides a UV index (Met.no, for example). Idea and rules by @LordJsus, thank you!
- **Music on the only player in the room.** If the device you speak to has no player of its own, Mira takes the only
  Music Assistant player in its room instead of asking. If there is none or there are several, she asks as before.
- **Routines with shutters set to a position.** If you often set a shutter to 20 percent on a dashboard, in the app or
  through Mira, she can now notice that too and offer to take it over.

### Fixes

- **Routine suggestions only for what people do.** Mira could offer to open the shutters at sunrise although an
  automation already did. What automations and schedules do no longer counts as done by hand, nor do a satellite's
  screen and LED ring, or devices that were unavailable for a while. Mira now looks only at devices you have exposed
  to Assist.
- **The nightly search for routines.** In homes with many devices it could fail without a word, so that Mira never
  suggested anything. It now reads the history day by day, and a failure is in the log.
- **The app's changelog in Home Assistant** ended at 0.50.0. It is complete again.

## 0.57.0

### New

- **Speaker recognition tells voices apart much better – please enroll your voice again.**
  Speaker recognition (speaker-id 0.12.0) uses a new speaker model. On the satellites' audio the old one mixed up two clearly different
  voices; the new one keeps them apart. Voices enrolled with the old model do not fit the new one: after the update
  speaker-id puts them aside, and everyone enrolls their voice once more on their card (**Enroll the voice**). Until then
  Mira recognizes nobody by voice. Who wants to stay with the old model sets `SPEAKER_MODEL` in speaker-id's
  `compose.yaml`.
- **Mira notices when someone else speaks.** In a running conversation Mira now checks whether the voice is still
  the one she was talking to, and does not give one person's calendar or messages to the next voice. Needs
  speaker-id 0.12.0.
- **Your calendars and lists stay yours.** A person's own calendars and to-do lists are chosen in the person's
  settings, several each ("Anna private", "Anna work", "Anna & Ben"). The briefing names all of them; adding without a
  calendar named takes yours or asks among them. Mira reads and changes a person's own calendars and lists only for
  that person, also when someone names them; a voice Mira does not recognize gets only the house's. By voice your
  own come only with speaker recognition (or when you are home alone), in your own chat always.
- **Reminders like messages.** "What reminders do I have?" names yours and the house's, and the ones you set for
  others; other persons' reminders Mira does not read out. What you set or sent for someone else you can take back.
- **News from Mira on the start page.** Admins see short notes on Mira's start page: a new release, a security
  update, news about a model. Mira reads them once a day from mira-assist.com; nothing about your home is sent.
- **Who a scheduled job runs for.** A skill's job template can name an `owner` (a person, or `alle` for everyone):
  its run reads that person's own calendars, lists and reminders. Without one, a job reads only what belongs to the
  house.

### Fixes

- **Timers.** "Stell einen Timer auf 10 Minuten" could get the answer that the timer does not run, although it did
  (Home Assistant answers a started timer with nothing). Mira now says it started.
- **Task drafts with stricter model servers.** Some servers (OpenAI's, Anthropic's, strict OpenAI-compatible ones)
  refused the form Mira gave the model for a task draft. It now has a form every one of them takes.

## 0.56.0

### New

- **Messages for one part of the house.** An automation can send a message to a room, a floor or the rooms with one
  label of Home Assistant instead of the whole house: `mira.send_message` and `mira.assess` take `area`, `floor` or
  `label`. Such a message is announced, shown on the ring and read out only in those rooms. In conversation too:
  "Sag in der Küche, dass das Essen fertig ist". With the integration 0.56.0.
- **Automations can ask a question.** `mira.ask` lets an automation ask whoever is in the room, delivered like a
  message (when someone comes in, not into another announcement, quiet hours kept): "The kitchen hasn't been vacuumed
  in a while. Shall the robot go now?". The answer, also in other words, comes back as the event `mira_answer` with
  one of the answers you allow, or `none`, matched by the `question_id` the action returns. Write the answers in
  quotes (`["yes", "no"]`): unquoted, YAML reads yes and no as true and false, and the action says so. With the
  integration 0.56.0.
- **Quiet mode per room.** Every room with a satellite gets a switch "Quiet mode ‹room›": no announcements there, the
  ring dimmed, reminders sent to the phone; urgent messages are still announced. Switch it by any automation, also a
  whole floor at once with `mira.set_quiet`. With the integration 0.56.0.
- **Home Assistant starts Mira's scheduled jobs.** `mira.run_job` runs a job of a skill whenever your automation says
  (a wake-up time, a schedule helper, presence). A job that is switched off on the page still runs when started this
  way. With the integration 0.56.0.
- **"What's new?" for the one who asks.** When Mira knows who speaks (by the voice, or "alone at home"), she reads out
  that person's messages first, then the house's, and only says that something waits for the others, without what.
  The same for "Übrigens" after an answer and for the list of open messages.
- **The ring at night.** During quiet hours the LED rings no longer pulse: they glow dimmed and steady while Mira's
  messages wait. Urgent ones show as by day; the answering machine's ring waits for the morning.

### Fixes

- **Tasks made in conversation work again.** "Sag Bescheid, wenn die Nachttischlampe nachts angeht" could end in
  "Das konnte ich leider nicht als Aufgabe anlegen": Mira refused a correct draft written in Home Assistant's older
  spelling (`trigger:` instead of `triggers:`). She now reads both.

## 0.55.0

### New

- **Home Assistant shows a newer Mira.** If you run Mira as a container of your own (Docker), Home Assistant now
  shows a newer Mira service under Settings → Updates as **Mira Service**, with its release notes; with the
  integration 0.55.0. You update it yourself as before: `docker compose pull` and `docker compose up -d`. For this the
  service asks GitHub once a day for its newest release; nothing about your home goes with it. As the HA app, Mira
  gets its updates from Home Assistant's app store as before.

## 0.54.0

### New

- **A particular podcast episode, and chapters in audiobooks.** With a token of Music Assistant, Mira plays a
  particular episode of a podcast by its number or words of its title, or the newest one, and in audiobooks she jumps
  to a chapter: "Play Gartenfunk, episode 12", "Play Der Leuchtturm from chapter 12", "Next chapter", "This chapter
  again from the start" (the names are examples chosen at random). Make a user in Music Assistant who is not an
  administrator, create a long-lived token for it and enter it on Mira's page under Setup → Connections → Music
  Assistant; Mira tries it before she saves it. Without the token everything stays as before: a podcast plays from its
  first episode.
- **Music you stopped elsewhere comes along.** "I listened to the podcast in the bathroom earlier, play it on here"
  fetches music that was stopped in another room and goes on where it stopped; before, only music that played or was
  paused could be taken along.
- **Rules can check any label.** In your own rules (Starlark), `has_label(e, "Kinderzimmer")` takes a label's name or
  its id, and a rule sees every label of a device's entity, not only "Mira: nachfragen". Rules with
  `"mira_confirm" in e.labels` keep working.

### Changes

- **Calendar entries count as third-party text,** like a web page: after reading the calendar, Mira asks before she
  keeps or passes on anything from it, and rules cannot be changed in that conversation. Critical actions are not
  locked; they ask as always.
- **Podcasts and audiobooks are asked for by their kind,** so Music Assistant finds them by their name.
- The cards under Setup → Connections start closed.

### Fixes

- Links into the guide work in Italian too: on Mira's page and for the skills.

### Other

- For skill authors: `chapter` in a skill's `SKILL.md` is now the key of a guide chapter (`chapter: cooking`), not a
  heading; a `chapter` in a translation is left out with a log line.

## 0.53.0

### Fixes

- **Announcements in English and Italian.** With Mira set to English or Italian, messages from the answering
  machine, found devices, deadlines, and appointments and to-dos from the mail were not announced, and Home Assistant
  showed the repair "The skill … is not running" for these skills
  ([#20](https://github.com/miraassist/mira-app/issues/20)). They are announced again, and the repairs are gone.
  For skill authors: how a skill's kind of message is announced is now the entry `announce` under
  `metadata` → `mira` (beside `takes`), no longer a section `## Ansage`; the guide says so.

### Other

- For an OpenAI model, Access on Mira's page also offers signing in with a ChatGPT subscription instead of an API key.

## 0.52.0

### New

- **Mira speaks Italian.** Mira's own texts, her page, the integration and every bundled skill now come in Italian
  too, beside German and English. What Mira makes in Home Assistant (scripts, automations, repairs) is made in your
  Home Assistant's language. A skill made for one country (school holidays, official warnings) is marked on Mira's
  page in a house set to another country.
- **Cooking with your own Mealie.** The new skill **Kochen mit Mealie** cooks with the recipes of your own
  [Mealie](https://mealie.io) instead of chefkoch.de: "Lass uns Pfannkuchen machen" finds the recipe in your Mealie,
  and Mira goes through it step by step, scales the amounts for other portions and shows the recipe's picture on the
  cooking page of an Echo Show with Mira's add-on (from [version 0.4.0](https://github.com/miraassist/mira-techo5/releases/tag/v0.4.0)).
  **Kochen** and **Kochen mit Mealie** cannot be on at the same time: switching one on asks whether to switch the
  other off. The guide has the new section "Kochen mit Mealie".
- **Offers at Lidl and Aldi.** The new skill **Supermarkt-Angebote**: "Ist Kaffee gerade bei Lidl oder Aldi im
  Angebot?" or "Was gibt's nächste Woche bei Aldi an Obst?" Mira searches this or next week's offers of Lidl and
  Aldi Süd and names the hits with price and the price before. It reads the integrations **Lidl Weekly Offers** and
  **ALDI/Hofer Weekly Offers**, whose offer sensors you expose to Assist; the guide has the new section "Angebote
  bei Lidl und Aldi".
- **Usage statistics, only if you agree.** To improve Mira, it matters a great deal to understand what people do with
  her and how well it works. Mira asks an admin once whether your house may send Mira Cloud a small daily report:
  counts, versions and which skills are on, no texts, no names, no Home Assistant ids. You see what goes out, and
  switch it off again, under Help → Diagnostics. Nothing is sent without your yes.

### Changes

- **Your voice counts in the browser and the app too.** When you speak to Mira in Home Assistant's browser or the
  Companion App, speaker recognition decides who speaks, not the signed-in user: at a wall tablet, whoever stands in
  front of it is recognised ([#18](https://github.com/miraassist/mira-app/issues/18)). This needs speaker recognition
  as the pipeline's speech recognition; typed, the signed-in user counts as before.
- **Stop an alarm from a script.** A ringing Mira alarm stops with the event `mira_alarm_cancel`, so a button or a
  dashboard can end it; the guide shows the script.

### Fixes

- **Access tokens on Mira's page** no longer vanish when they cannot be read: the section says what failed.
- **Repairs** from the service appear whole in your Home Assistant's language.

## 0.51.1

### Fixes

- **Adding Mira works again.** Since 0.51.0, every new setup of Mira ended in "Mira is paired but does not start:
  token rejected" ([#15](https://github.com/miraassist/mira-app/issues/15)). The Mira integration 0.51.1 fixes it
  on its own; with this release, Mira also takes the setup of an integration 0.51.0.
- **The connection to Home Assistant stays.** In rare cases, a request Mira gave up on closed her whole connection
  to Home Assistant, and she connected anew.

## 0.51.0

### New

- **Mira gets to know you.** Switch on **Getting to know** on the start page of Mira's page, in the green card with
  your name, and Mira gets to know the people in the house on the side, the way a curious, friendly person would:
  now and then, at most once a day, she ends an answer with a small question or asks how something went ("How was the
  garden party?"), and offers help where it fits. What she only presumes stays marked as her presumption, is never
  said as a fact, and you see and delete it under Memory. "Don't ask me anything any more" and "Don't remember
  anything about me" end it for you. It stays off until you switch it on; the guide has the new section "Mira gets to
  know you".
- **Cooking on screen.** With Mira's add-on for [TECHO5](https://github.com/miraassist/mira-techo5) an Echo Show
  shows the whole recipe while you cook: the step in large letters, how far along you are, the servings and the
  ingredients, the recipe's picture, and Back, End and Next to tap. The add-on is in TECHO5's add-on
  catalog; without it, the picture card per step stays.
- **Mira's models in Home Assistant's AI tasks.** Every model of Mira's is now an AI task entity "Mira ‹name›":
  automations and scripts write text with `ai_task.generate_data`, and decision models answer `ai_task.evaluate`.
- **Decision models.** On Mira's page a model now has a kind: Conversation, or Decision for a model that answers
  questions about a state with probabilities only, fast and cheap (such as `typesafe/jev-1.14` at OpenRouter).
- **A page that keeps its bearings.** The page's head with "← Overview" and the tabs stays at the top while you
  scroll, and grows compact; Back in the browser goes to the tab before, and a tab has its own address you can keep
  or share. Skills that did not start come first, marked red. A change that needs a restart takes
  effect by itself 15 seconds after your last click; a note at the bottom shows when Mira is back.
- **Better access security.** A new model of rights is now used everywhere: every caller, whether a user, an
  automation or a satellite, may do only what it needs (least privilege). A user who is no admin does not change
  Mira's settings. If Mira no longer recognises your Home Assistant, a repair says what to do.
- **Needs Home Assistant 2026.11 or newer.**

### Breaking change

- **Paperless inbox:** the setting `inbox_token` of the skill paperless is no longer read. After the update, make a
  token on Mira's page (Setup → Connections → Access tokens → **Make a token for Paperless**) and enter it in
  Paperless's workflow; a repair says the same until you do.

## 0.50.0

- **Mira notices your routines.** What you do the same way again and again, Mira now notices at night: the living
  room light off around half past ten, the shutters down an hour after sunset, the hall light on when someone comes
  home in the dark. At most once a day she offers to take one over ("I noticed … I would … Is that all right?"), after
  your next question to her or when you ask for your messages. She has the task ready, switched off: yes switches it
  on, no deletes it, and she never suggests that habit again. Locks and the alarm panel are never suggested. Home
  Assistant should keep three weeks of history (a repair tells you how).
  **Your habits stay yours if you want:** the nightly search sees who was at home and what was switched. Give its job a
  local model on Mira's page, and nothing of it leaves your house; or switch the job off, and Mira does not look at
  all. With a cloud model (Google, OpenAI and others) the search goes to that provider, as every model call does.
- **A model for each scheduled job.** In a job's form on Mira's page you can now choose the model it runs on, say a
  strong one for a job at night.
- **Music by name, on the device you speak to.** "Play SWR3" plays right away on the player of the device you are
  talking to, never on a player that is not there, and Mira says it plays only once it does.
- **Your day in one go.** "What's on today?" and the briefing now read the weather, your appointments, your parcels
  and your due to-dos in one step, so nothing is forgotten; other persons' calendars stay out of your briefing.
- **Clearer skill settings.** The skills' settings show readable names on Mira's page instead of their keys.
- **Wi-Fi devices from IoTorero** (Tasmota) are found too, and "I have a new device" makes Mira look for one first.
- **A reference written by hand in `mira.yaml`** (such as `${WLAN_SSID}`) now stays when you save a form on the page.
- **One more model tested:** Qwen4 35B-A3B over OpenRouter passed 87 of 91 scenarios, see the
  [eval page](https://github.com/miraassist/mira-app/blob/main/evals/README.md).

## 0.49.1

- **Questions in Greek and other scripts keep the microphone open.** After a question in Greek (ending in `;`),
  Arabic, Chinese or Japanese, the satellite now keeps listening for your answer
  ([#12](https://github.com/miraassist/mira-app/issues/12)).

## 0.49.0

- **Who am I** (skill `wer-bin-ich`): "Let's play Who am I." – "Think of a fairy-tale character." Mira draws a
  well-known person or character and answers your yes/no questions; she gives a hint when you ask, and a fanfare for
  whoever names the right one.
- **Removing Mira cleans up.** When you delete the Mira integration, Mira first deletes what she made in Home
  Assistant: her automations, the skills' scripts, her blueprints and her labels. The guide says in which order to
  remove the integration and the app.
- **Keeping the whole log.** With `telemetry.log_file` Mira also writes her log to a file, so an update of her
  container no longer loses it.

## 0.48.0

- **More models tested.** 84 everyday scenarios (calendar, lists, mail and post, devices, cooking, weather, timers
  and more) ran three times each against five cloud models: Claude Haiku 5.5, Gemini 4 Hydrogen, GPT-6 Luna,
  Qwen3.7 Flash and Mistral Small. Which model passes how many, how fast each answers, and a verdict are on the
  [eval page](https://github.com/miraassist/mira-app/blob/main/evals/README.md).
- **Urgent messages for your own automations.** An urgent message that nobody has acknowledged after 5 minutes now
  fires the event `mira_urgent_unacknowledged` in Home Assistant, also without Mira FRITZ!Box. Your automation can
  call you through any phone, for example one connected with Home Assistant's Voice over IP, and acknowledge the
  message with the new action `mira.ack_message`. The guide shows an example
  ([#9](https://github.com/miraassist/mira-app/issues/9)).
- **Mistral's thinking models work.** With Mistral's own server, a model that thinks (such as Mistral Large) failed at
  its first word with "cannot unmarshal array" ([#8](https://github.com/miraassist/mira-app/issues/8)). Mira now
  reads these answers and leaves the thinking out.
- **Mail, letters and tasks with every provider.** Where Mira needs a fixed form from the model (reading your mail and
  letters, drafting a task), she now describes it exactly and sends it the way each provider requires. With
  Anthropic's models this failed until now.
- **"Yes, both" after reading your post.** When one letter brings an appointment and a deadline and you answer "yes,
  both", Mira now enters both. And "only the first" means the first one of the letter.
- **Room for models that think.** Unless you set `max_tokens`, every model may now answer with up to 8192 tokens, so a
  model that thinks first no longer runs out before it says anything.

## 0.47.0

- **The weather forecast** (skill `wetter`): "What's the weather tomorrow?" – "Do I need an umbrella this afternoon?" –
  "What will the weekend be like?" Mira reads the forecast of the weather in Home Assistant, day by day or hour by
  hour, and says how far it reaches instead of guessing.
- **A local model that was off is warmed up again.** If your model runs on a computer that sleeps or goes off now and
  then, Mira notices when it answers again and warms it up by herself, so the first question afterwards no longer
  runs into a timeout.

## 0.46.0

- **Home Assistant finds the app by itself:** with the Mira app, Mira now shows up in Home Assistant under
  Settings → Devices & services → **Discovered**. The app's page says that the Mira integration is needed too. Needs
  the integration 0.46.0; with an older one you enter the address `http://localhost:8787` as before.
- **Other portions while cooking:** "There are only three of us after all." Mira works out the amounts of all
  ingredients for the new number herself, from the recipe on chefkoch.de, and rounds eggs and garlic cloves up.
- **Never everything in a room by mistake:** when Mira misheard a device and would switch on or off a whole room or
  floor without saying what, she asks instead ("What should I switch on in the living room?").
- **Waste collection on the right weekday:** Mira could name the wrong weekday for a date in a calendar. Now every
  date she reads from a calendar comes with its weekday already written out.

## 0.45.2

- **Claude models newer than 4.6 work again.** With Claude Haiku 5.5, Sonnet 5.5, Opus 5.5 and the other Claude
  models from 4.7 on, every answer failed with "`temperature` is deprecated for this model": these models take no
  temperature, and Mira sent one. Now she leaves it out for them.

## 0.45.1

- **Messages were lost at a satellite that was off.** When one of a room's satellites was unavailable, Mira could
  announce waiting messages there and count them as said, though nobody heard them. Now she speaks at a satellite of
  the room that is on, and when none is, the messages keep waiting.

## 0.45.0

- **Plan the week's meals** (skill `essensplan`): a dish for each day in a calendar named "Meal plan", the
  ingredients on the shopping list, a reminder the evening before, and cooking it on the day.
- **Mira calculates instead of guessing:** percentages, days until a date, weekdays, how long until a time; a time
  alone is its next time ("at 7" in the evening means tomorrow morning).
- **A call for something urgent** with Mira FRITZ!Box 0.6.0: when nobody acknowledges an urgent message within 5
  minutes, Mira phones the household until someone takes care of it.
- **The tab Diagnose** under Help, with a diagnostics file for bug reports.
- **Alarm volume** as a setting (Setup → Satellites → Alarm); an alarm with a radio station no longer plays at full
  volume.

## 0.44.0

- **A picture to the bedtime story** (skill `geschichte`): Mira draws one with Home Assistant's AI task and shows it
  on the Show's screen or sends it into the Telegram chat. It needs an image generator in Home Assistant (Settings →
  System → AI → Image generation tasks); without one, Home Assistant shows a repair that says so.
- **A character on Telegram:** each character can have a Telegram bot of its own; you write to it in its own chat,
  beside Mira's. Choose the bot on Mira's page under Setup → Characters. Needs the integration 0.44.0.
- **Telegram answers grow while Mira writes:** the answer appears sentence by sentence, a very long one in several
  messages. Needs the integration 0.44.0.

## 0.43.2

- **Volume by voice, the second part:** "Musik lauter" now turns the music that plays in the room louder by a
  noticeable step (10 %), counted from its volume before Mira listened, and the music comes back at the new volume
  when she has answered. Mira finds the player herself; "Musik auf 20 Prozent" and "Fernseher leiser" work as well.

## 0.43.1

- **Volume by voice while music plays:** "Musik lauter", "Musik auf 20 %" no longer jumps back to the old volume
  when Mira has answered. While Mira listens, she turns the music in the room down and back up afterwards; she
  now notices that you changed the volume in that conversation and leaves the new volume.

## 0.43.0

- **Several characters:** besides Mira, other faces of her with their own name, personality, AI model and voice,
  such as a butler in the hall or a storyteller in the children's room. Made on Mira's page under Setup →
  Characters (templates: butler, buddy, storyteller for children); each is a conversation agent in Home Assistant
  that you choose in a voice assistant, and that assistant at the device. They share the house, the people and the
  memory; announcements at a device are worded by its character. A character can be only for talking, without
  control of the house. With integration 0.43.0 they can be edited under Configure → Characters too.
- **Mira's personality** is now under Characters (on the page and in the integration's options, no longer under
  General). Her name is no longer built into her instructions: an empty personality starts with "Du bist Mira, die
  Sprachassistentin dieses Haushalts." **If you wrote your own personality**, begin it with who she is, such as that
  sentence; otherwise she may not call herself Mira.
- **Curious facts** (skill `kurioses`): "Erzähl mir was Kurioses", "Was ist der Fakt des Tages?" A true fact from
  German Wikipedia's "Schon gewusst?" archive, a new one every day; with the skill switched on, the morning briefing
  ends with it.
- **Deadlines and contracts** (skill `fristen`): Mira works out the last day to cancel, reminds you and asks whether
  you did.
- **Going through a list** (skill `liste-durchgehen`): tick off a packing or to-do list by voice, also while walking
  from room to room.
- **"Play it here"** means the device you speak to, not the room: the music moves to that satellite's own Music
  Assistant player. Without one, Mira says so and names the room's players.
- **Skills by group:** every built-in skill names its group on the tab Skills.
- **For skill authors:** a job template can name other skills under `uses`, whose tools its run gets; Mira's
  requests carry `User-Agent: Mira/<version> (https://github.com/miraassist/mira-app)`.

## 0.42.0

- **Things in the house with HomeBox** (skill `homebox`): ask Mira where something is and what is in a place, tell
  her what you put where or that something moved; a place that is missing she creates after a yes. Needs your own
  HomeBox (0.27 or newer) and an API key from it.
- **For skill authors:** a skill without a login can send a key from its settings to its web API (`token` in the
  `api` section); web addresses may start with `http` as well as `https`, also for skill sources and programs.
- **Wake word "Hey Mira"** for Echo devices running TECHO5, with how to install it: `wakeword/hey_mira`.
- **Speaker recognition from a companion service:** without `speaker_id` in `mira.yaml`, Mira uses one a companion
  service offers.

## 0.41.1

- **Departures** (skill `fahrplan`): buses and trams of every network the timetable service knows, also VBN (Bremen
  and Oldenburg) and the other HAFAS networks; Mira sees all of the next departures now, not only the first. An
  unknown network or a stop that is not found is said, with how to write it.

## 0.41.0

- **Moved to this app with 0.40.0 and stuck in the setup?** The keys of your AI models were not in `mira.yaml` (only
  references to them); write them into it or enter them again on Mira's page under Models. Then turn on the option
  **Reset data at next start**, restart the app, remove the old Mira entry and add Mira again.
- **The AI model is in `mira.yaml`** as `main`; change it on Mira's page under Models or under Configure → AI model
  (LLM). An installation's model moves there at the first start.
- **The setup and a `mira.yaml` that cannot be read:** the setup says so at once and what to do (with integration
  0.41.0); Mira's page says the same.
- **The option is called "Reset data at next start"**; it no longer says the AI model is deleted.
- **Each side has its own version:** the Mira service and the integration name the oldest version of the other they
  work with; a repair only below it.
- **For skill authors:** a thread can ask its person privately with buttons (Telegram, companion app), offer proposals
  to choose from, finish with a tool of its skill; a skill can bring its own kind for Mira's inbox.

## 0.40.0

- **The app moved to its own repository: <https://github.com/miraassist/mira-app>.** Home Assistant's new
  Marketplace checks repositories more strictly than HACS did: a repository may hold only one thing, and none with an
  app. So the integration stays at `https://github.com/miraassist/mira`, and the app is now here. To Home Assistant
  this is a new app: add `https://github.com/miraassist/mira-app` under Settings → Apps → App store → Repositories,
  install Mira from there, copy `mira.yaml` from the old app's config folder into the new one, then remove the old app
  and the old repository. Mira's memory, messages and other data stay with the old app; the new one starts without
  them. Corrected in 0.41.0: the keys of the AI models are not in `mira.yaml` and must be brought along, and the
  integration needs a new entry (remove the old one, add Mira again).
- **Share prices** (skill `boerse`): "Wie steht die SAP-Aktie?", "Wo steht der DAX?"
- **A `mira.yaml` that cannot be read** starts Mira limited, with a repair naming the file, the line and the error.
- **For skill authors:** Starlark tools that only compute, tools that read Mira's own tools (`mira.tool`), a web API
  without a sign-in, and `read_only_tools` for a skill's MCP server.
- Many fixes of the inner workings: remote agents and MCP servers are reconnected and their calls never run twice,
  a running task is no longer cut off by a change of the settings or by another one finishing.

## 0.30.1

- **Fix:** a single device whose Home Assistant entry has a number where text is expected no longer stops Mira
  from answering ([issue 8](https://github.com/miraassist/mira/issues/8)).

## 0.30.0

- **An alarm at every satellite.** "Weck mich morgen um 6": Mira's wake sound grows louder until you say the wake
  word, with the speaker at 90 % and back afterwards. "Nein, halb sieben" corrects it.
- **Wake with music and light.** "… mit SWR3", "… mit meiner Morgen-Playlist", "… mit Queen" (playlists, albums and
  artists through Music Assistant), "… und mach langsam das Licht an".
- **"Welche Timer habe ich?"** names sleep timers and countdown timers.

## 0.29.0

- **Music with Music Assistant.** "Nimm die Musik mit in die Küche", "Spiel das auch im Bad", "Spiel danach Bohemian
  Rhapsody", "Spiel mehr davon", "Spring 30 Sekunden vor". Radio plays through Music Assistant too where it has
  players, so it can be taken along as well. While you talk to a satellite, other music in its room goes quieter.
- **Skills bring tools in Starlark** for a service's web API, tried out on Mira's page. New skill `youtube`.
- **Scheduled jobs.** A skill's jobs (when, for whom, on which topics) are set up on its entry under **Geplante
  Aufträge**; existing schedules keep working.

## 0.28.0

- **Shopping at REWE** (skill `rewe`, German). "Bestell den Einkaufszettel bei REWE": Mira fills a basket from the
  shopping list, picks a delivery slot and orders after a yes, never above your limit. Set up on Mira's page under
  **Set up**: sign in at REWE and choose the delivery service.
- **Skills bring their program.** A skill can name a program for its tools; Mira downloads it, checks its sum and
  keeps it with the skill's own folder in the app's config folder. Its setup steps are buttons on Mira's page, never
  something a model can call.
- **Telegram keeps one conversation.** A chat is one history, also while a matter runs in it, and what Mira sends into
  the chat by herself belongs to it: "Was hast du mir eben geschickt?" works. `/neu` empties it.

## 0.27.0

- **Mira notices when you cut her off.** Interrupt a long answer with the wake word, and "Wie ging es weiter?" goes on
  from the last sentence you heard. "Stopp" after an interruption, or "Sei still": Mira says nothing at all.
- **Calendar conflicts.** If the calendar already has something at that time, Mira says so before entering and asks.
- **Skills `flug` and `strava`.** Follow a flight (Flightradar24 from HACS) with a message when it has landed; read
  your Strava activities through a Strava app of your own.
- **Matter over Thread.** Adding a Matter device by voice also works for Thread devices.
- **Access for a partner**, with its own named token and a list of what it did; Home Assistant through Mira's
  interface (`/v1/ha/…`) and the interface's description at `/v1/openapi.yaml`.
- **Skills bring Home Assistant parts**: blueprints, automations and scripts; a skill's script is a tool of that skill
  only. Skills can also come from a skill source.
- The screen hint goes once everything is heard; one history per dialog, whoever speaks; the repair to update the
  service names the Mira app on Home Assistant OS.

## 0.26.0

- **To-dos with a due date.** "Setz die Steuererklärung auf meine Liste, bis Montag": Mira puts it on your own to-do
  list (the one named like you), never on another person's, and only on a list that can keep a due date. What is due
  today or overdue (up to 30 days) is in your personal morning briefing, and on request ("Was steht heute an?").
- **Mira's inbox finds appointments and to-dos.** In a document from Paperless or a mail she tells an appointment
  (parents' evening on Thursday at 7 pm) from a to-do with a deadline (pay the invoice by the 30th). Each becomes a
  thread of its own: an appointment goes into your calendar, with several proposed dates you choose one; a to-do goes
  onto your list. Several found things are offered together, and a "ja" enters them one after another.
- **Skills say what they take up.** A skill's new field `takes` names the kind of message it handles (`appointment`,
  `todo`, `voicemail`, `device`). Only one switched-on skill may take a kind; if two do, Mira's page shows a problem.
  The skill `postfach` now only tells the model how to read a document. The tool `calendar_create` is gone: skills
  enter appointments with the finish `calendar.create`, to-dos with `todo.create`.
- The guide has an explainer video on to-dos and describes `takes`, `{{person_list}}` and the two finishes.

## 0.25.0

- **Mira hands work to other agents.** A skill can name an agent on another device that speaks A2A, such as
  [Hermes Agent](https://github.com/NousResearch/hermes-agent). Mira passes your question on, brings its questions
  back to you ("Hermes fragt: …") and announces the result as a message; "Vergiss es" stops it. The bundled skill
  `recherche` hands a thorough web research to such an agent when you name it: "Frag Hermes, welche Wärmepumpe zu uns
  passt". Automations start such a skill with `mira.agent` and its new field `skill`.
- **Hard questions with the skill Nachdenken.** What needs the strongest model (the one under `agents.delegate`) now
  goes through the skill `nachdenken`. It is on without an entry; `nachdenken: { enabled: false }` under `skills`
  switches it off.
- **Announcements know what a message is about.** For devices Home Assistant found, Mira offers to add them, one or
  several. When different things wait, say a letter and two new devices, she names each and asks what to start with.
  Every announcement is worded by the model, the "Übrigens" too; if that fails, Mira says she cannot answer right now,
  and the messages keep waiting.
- The guide opens its chapters with short explainer videos and has a chapter on the answering machine; README and the
  example configuration are up to date again.

## 0.24.0

- **Mira watches your devices.** "Pass auf die Spülmaschine auf" or "Achte aufs Aquarium": Mira learns from a
  device's history what is normal for it (a daily routine, a fridge's cycle, a dishwasher's run) and tells you when it
  departs from it. "Gibt's Geräte, die du überwachen könntest?" names the devices she could watch; for a device
  without enough history she waits for its next run and then offers the watch.
- **Mira watches groups of devices.** Lights left on, a window open while nobody is home, open at night or too long,
  motion while nobody is home or at night, too cold or too warm, a battery running low, a device no longer reachable:
  for a kind of device, an area or a floor. A device you name as an exception gets the label "Mira: nicht
  überwachen". While nobody is home, everyone gets the entry on their phone.
- **"Ist alles zu?"** Mira names what is still open and what does not report; scripts get the same with the action
  `mira.check`.
- Every watch is an automation from a blueprint of Mira's, so you can switch it off, for example by a holiday script.
- **Fixed:** Assist in the Home Assistant app on a phone was always refused ("Mir fehlt gerade die Beschreibung des
  Hauses"). Thanks for the report!

## 0.23.0

- **Mira's inbox.** Documents you tag "Mira" in Paperless and mails of an IMAP device "Postfach <login>" reach Mira.
  She reads them, tells their owner what they ask for (appointments, deadlines, callbacks, a choice among proposals)
  and enters the appointments you choose into your calendar.
- **Messages gather.** While a message is unheard, what comes after joins it instead of making a message of its own:
  the mails, the answering machine's recordings, the devices found. "Habe ich neue Nachrichten?" says what waits and
  asks what to start with. On an Echo the ring is amber for the answering machine.
- **You give Mira her access yourself.** At the setup you paste a long-lived token of an administrator (your
  profile → Security → Long-lived access tokens → Create token); the integration no longer makes one. If the token
  is revoked, the repair "Mira hat keinen Zugang mehr" asks for a new one. After this update the token
  "Mira (Integration)" the integration made before is revoked, and the repair comes once: paste a token there.
- **Mira deletes only the tasks and timers she created herself**, by her own record, no longer whatever carries her
  label. Those from before are taken over once.
- Messages from before this version are not kept.

## 0.22.1

- **Fewer "neues Gerät gefunden".** Home Assistant's iBeacon integration makes a device for every Bluetooth beacon it
  sees once, also the one in a car driving by (a speed camera warner, a driving log plug). Mira no longer reports
  those. Other Bluetooth integrations (Bermuda, Private BLE Device) only make devices you chose, and stay as they are.

## 0.22.0

- **Matter devices by voice.** "Ich hab ein neues Matter-Gerät": at an Echo Show Mira reads the QR code with its
  camera, at every other satellite you read the eleven digits beside it out (she checks them before she uses them).
  Then she looks for the device over Bluetooth, gives it your Wi-Fi and asks for its room and name as for every
  device. Home Assistant needs its Matter integration; Matter over Wi-Fi, Thread comes later.
- **Mira keeps listening when she asked you for something** — for the setup code, the room, which Zigbee network —
  however she words it. Until now the satellite listened on only when her sentence ended with a question mark.
- **A message that cannot be delivered no longer tries for ever.** Mira tells apart what may heal (Home Assistant not
  reachable, a channel that is down) from what will not (no channel, an unknown person): the first is tried again
  with growing waits and given up after ten attempts, the second ends at once and the message is "nicht zustellbar"
  on the Messages tab. The same rule holds for reminders, for model calls (a model that asks to wait is waited for)
  and for the connections to Home Assistant and to a skill's MCP server, whose token, when refused, is not tried
  again until something changes.
- **"Welche Nachrichten sind offen?" now shows what you may hear** — what would be read out where you are, your own
  in your chat, never another person's private ones.
- **After a restart Mira knows her satellites and persons at once** instead of up to a minute later: she tells Home
  Assistant that she started, and the integration sends its settings right away.
- **A scheduled job that falls into a restart waits for Home Assistant** (up to five minutes) instead of failing;
  when Home Assistant comes back, Mira asks it for the house description at once.
- **A helper that answers nothing says why** (what it asked for instead, whether it only thought), and its last
  round is told that it is the last, so a long research ends with an answer instead of silence.

## 0.21.0

- Devices Home Assistant found (a bridge, a Shelly in the Wi-Fi, a Bluetooth sensor, a lamp from a maker's app) are
  said once as a message; on your yes Mira takes them in: room, name, values for voice. "No, that's the neighbour's"
  ignores one for good. "Any new devices?" lists what still waits.
- A new Wi-Fi device in its setup mode (Shelly, Tasmota, ESPHome, WLED) is brought into your Wi-Fi by voice, with the
  Wi-Fi of the machine Mira runs on while it stays on its cable. Enter your Wi-Fi (and for Tasmota the MQTT broker)
  at the skill `geraet-einbinden`. The app gets the Supervisor's role "manager" for the machine's Wi-Fi.
- Zigbee devices on ZHA, too; with Zigbee2MQTT and ZHA both, Mira asks which network.
- While Mira waits for a device, the satellite shows it: a turquoise ring on an Echo Show, the light ring on an Echo.
- A device's entity ids follow the name Mira gives it.
- The integration's update and the app's are offered together; Mira asks Home Assistant to look for the other one at
  once.
- Errors in the log name what they failed on (the file, the address, the start of an answer that could not be read).

## 0.20.0

- New skill `geraet-einbinden`: add a Zigbee device by voice. "Ich hab ein neues Zigbee-Gerät" opens pairing in
  Zigbee2MQTT; once the device is there Mira asks for its room, proposes a name and exposes its values to voice.
  Needs Zigbee2MQTT connected to Home Assistant; turn the skill on under Capabilities → Skills.
- A skill's schedule can send its result to one person: `to` names the person (usually from a setting of the skill).
  The message comes at once and only over that person's channels, such as Telegram, and is never read aloud. Good
  for a list with links.
- The Messages tab marks such a message "private".
- A list or device just added in Home Assistant is known to Mira at once, not only up to a minute later.
- Mira no longer confirms an item on a list that does not exist; she says the list is missing.

## 0.19.0

- A running plan (a recipe, a quiz) can be ended on the page: tab Plans, "End". Everyone who sees the plans may end
  one.
- A model that fails (a key the server refuses, a server that does not answer) is said in the answer and shown as a
  repair until it answers again.
- Quizzes, vocabulary and stories vary more: Mira picks at random instead of always the same.
- Local models can be warmed up: the switch "Warm up" on the page Models, so the first answer does not take long. A
  model with warm slots now warms them at the start too; the log says when a warm-up begins.
- An answer ended by you or by Home Assistant is one line in the log with what was said; no longer an error.
- The evening briefing no longer names the waste collection; the skill Waste reminds you of it.
- HACS installs the integration from a zip of the release.

## 0.18.0

- New skill `musikquiz`: Mira plays 30 seconds of a song, you guess the artist, title, year or decade. The Echo Show
  shows only "Musik-Quiz" while it plays, and a card with the song and its cover after your answer.
- Mira now works with an access in the name of whoever set Home Assistant up, with admin rights: she saves your tasks
  and timers through Home Assistant's own automation editor interface. Existing installs: confirm "Mira needs a new
  access" under Settings → Repairs; until then new tasks and timers wait. The old user "Mira" may be deleted.
- The AI model can no longer be taken over from another integration; enter its key for Mira.
- A missing calendar for mails ("Pakete") is a repair you confirm; Mira no longer creates it by herself.

## 0.17.0

- Answers spoken while they are written no longer repeat themselves: a quiz asked some questions twice with
  models that write a sentence next to their tool calls (DeepSeek, for example).
- A sound (the quiz's fanfare) no longer cuts Mira's answer off: it plays under her voice, and as an announcement
  only when music or the radio plays, so the radio goes on after it.
- After a question the satellite listens again even when the question was not the last sentence.
- "Spiel SWR 3" with a space finds the station at once.
- Version 0.16.0 told the integration it was 0.15.2 and showed a wrong "versions do not match" repair; fixed.
- More is in Mira's log: retried model calls, and errors that were handled without a trace before.

## 0.16.0

- Connections: a skill can sign in at a service (OAuth). On the new page Setup → Connections you enter the client ID
  and secret of your own app at the service and click "Connect"; Home Assistant does the sign-in, Mira keeps the
  sign-in fresh. Needs Home Assistant 2026.11.
- New skill `x`: reads posts on X (search, what an account posted, your timeline, mentions). Every post read costs a
  little at X, so Mira fetches only a few.
- Home Assistant 2026.11 renamed the prompt that describes the house; Mira found it no longer and worked with less.
  She now takes the prompt Home Assistant offers, under any name.
- Without that description of the house Mira no longer answers with less: she says so in one sentence, and Home
  Assistant shows a repair until it is back.
- Installing and updating now point to the Marketplace (HACS before Home Assistant 2026.11).
- Questions before deleting or disconnecting are the page's own dialog, no longer a browser alert.

## 0.15.2

- When Home Assistant has started, the integration tells Mira at once what Assist sees, instead of only at the next
  check a minute later.
- Radio on the speaker you are talking to is confirmed briefly ("SWR3 läuft."); elsewhere Mira says only the room
  ("SWR1 läuft im Bad"), no longer the speaker's name.
- Mira answers questions about the past: "When was the bathroom window open today?", "How long did the washing machine
  run yesterday?", up to 31 days, from Home Assistant's history.
- Mira speaks while she writes the answer: a long answer (a story, the briefing) starts seconds earlier. Before a
  longer task she may first say what she is doing. The speech engine and the satellite must stream too (Phonon does; TECHO5: reply delivery "Early").
- For a local model on llama.cpp: the new setting "Always keep a warm slot" (`warm_slots`) keeps Mira's prompt warm in
  one of two slots while a changed one is read into the other, so a turn no longer waits half a minute after Home
  Assistant changed something. The server needs two slots of its own (see the guide).
- A story or an answer from general knowledge is no longer cut off as "Das habe ich nicht ausgeführt.": Mira no
  longer checks the model's answer for words like "eingeschaltet" or a number with a unit.

## 0.15.1

- Entities you expose to Assist all reach Mira, also those Home Assistant marks as diagnostic (the GitHub
  integration's stars, for example) or hides; before, Mira left them out.
- A large tool result (a whole house's sensor list) is no longer cut at a fixed size: the limit follows the model's
  context, and when something is cut, Mira is told how much is missing.
- Mira answers a fragment that makes no sense in her own words instead of a fixed sentence.

## 0.15.0

- New page **Capabilities → Schedules**: every schedule of the skills and Mira's own, with the last run and what came
  of it, the next run, the time with weekdays, a switch, and "Run now". A change holds at once and goes into
  `mira.yaml`.
- Mira's data goes into Home Assistant's backups through the integration; after a restore of Home Assistant a repair
  offers to restore Mira's data. The app's own backup leaves the database out.
- A satellite without an area is reported as a repair; a room may have several satellites, with a main satellite.
- "Spiel SWR3" shows the station's name and logo on a TECHO5 satellite.
- People are shown with their picture from Home Assistant.

## 0.14.1

- The persona set in the integration's options is saved again: it goes into `mira.yaml` under `prompt: persona:`.
  Saving it failed in 0.14.0 with an error about `mira.yaml`. A persona set before 0.14.0 was kept in Mira's
  database, which 0.14.0 no longer reads: enter it again in the options (Mira's integration, Configure, General).

## 0.14.0

- Mira's pages show their entries as cards: opened, a card offers what can be changed right there, skills and tasks
  have a switch, each fact in the memory is a text field, satellites and people save one entry at a time. Every page
  links to its chapter in the guide.
- Settings saved on the pages (notifications; satellites and people without the integration) go into `mira.yaml`,
  only what differs from the defaults, and hold at once. "Back to mira.yaml" is gone; changes Mira kept in her
  database before are no longer read.
- New skill `aufgabe-aendern`: change a task in the conversation, also one made in Home Assistant ("Das
  Abendlicht soll erst um 19 Uhr angehen").

## 0.13.1

- Fixes from a review: the reply to an announcement no longer waits, satellites' speakers and actions are looked
  up without reading Home Assistant's registries each time, reminders no longer hold up other announcements, and
  old finished messages, announcements and threads are cleaned up.

## 0.13.0

- New skill `anrufbeantworter`: the FRITZ!Box's answering machine at the satellites (needs the integration
  Mira FRITZ!Box from HACS). The skill `telefon` reads its phone book there too; its own FRITZ!Box settings in
  `mira.yaml` are no longer read.
- A satellite's LED ring is found by itself; the setting is only needed for another light.

## 0.12.0

- Hooks: rules of your own as `.star` files in the folder `hooks` next to `mira.yaml` (this app's config folder).
- `security.confirm_domains`, `confirm_entities` and `confirm_tools` in `mira.yaml` are no longer read; use the label
  "Mira: nachfragen" in Home Assistant or a hook.

## 0.11.0

- New option **Reset data**: deletes Mira's data at the next start and keeps `mira.yaml`.
- Pairing with another Home Assistant takes the code from this app's log.

## 0.10.0

- First version as a Home Assistant app.
