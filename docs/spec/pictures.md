# Pictures – spec

Status 2026-11-29: steps 1 to 4 built (`internal/picture`, the integration's repair, the skill `geschichte`, the
guide); the run on the test HA as eval scenarios 64 to 66. Tried before (2026-11-29): a picture drawn through Home
Assistant's AI task, shown as a card on the real Show and sent to a Telegram chat. Scenarios:
[pictures.feature](pictures.feature).

## Goal

Mira draws a **picture** to go with what she says or writes, where a skill asks for it: a picture to the bedtime story
on the Show's screen, the same picture in the Telegram chat when the story was asked for there. A picture is
decoration, never the only place a thing is said.

Not a goal: drawing on request without a skill ("mal mir einen Hund") as a feature of its own; editing photos; a
gallery.

## The building blocks it hangs on

- **A tool of Mira's** like `display_card` ([Satellite](satellite.md), Cards): always offered, used only where a
  skill's text says so. One tool draws and shows, so the model passes no address on (the code passes data, not the
  model).
- **Home Assistant's AI task** draws (`ai_task.generate_image`): Mira calls the action herself over the WebSocket, as
  she calls `notify` or `play_media`. Whatever image provider the user has in Home Assistant draws: Google, OpenAI, or
  a local server through a custom integration. Mira brings no image model and no setting of her own.
- **The card** ([Sounds and cards](satellite.md)) on a satellite with a screen is the one of `display_card` (`esphome.<node>_notify_picture`).
- **Telegram** gets the picture into the chat the turn came from, by `telegram_bot.send_photo`, as Mira already
  calls `telegram_bot` for choices ([Private choices](private-choices.md)).

Why not through Home Assistant's MCP server: `/api/mcp/assist`, which Mira uses, offers no generic action; a script
exposed to Assist works (tried 2026-11-29: `script.bild_erzeugen`, then `display_card`), but needs a script in every
house and passes the address through the model. `/api/mcp` would offer `call_action`, but with every action of the
owner's token to the model in every turn (decided 2026-11-29: stay on `/api/mcp/assist`).

## Decided (2026-11-29)

| # | Question | Decision |
|---|---|---|
| 1 | Who draws | Home Assistant's AI task, called by Mira over the WebSocket (`ai_task.generate_image`); not a script, not an image API of Mira's own (decided by the maintainer) |
| 2 | Which AI task entity | None named: Home Assistant takes its own preferred image entity (`ai_task/preferences`, `gen_image_entity_id`), which the user sets in Home Assistant. No setting in Mira |
| 3 | A tool or a skill | A tool of Mira's; a skill says when to use it (decided by the maintainer: "an extra skill or a tool the bedtime story skill allows and names?") |
| 4 | Where the picture goes | Where the turn is: the asking satellite's screen as a card, or the Telegram chat as a photo. Elsewhere (a satellite without a screen, the companion app, Home Assistant's chat) it is not drawn |
| 5 | Does the turn wait | No. The tool checks where the picture would go, starts drawing and answers at once; the picture comes when it is done (about 22 s with a local model, see below). The story is told meanwhile |
| 6 | Old pictures | Mira deletes them (decided by the maintainer); how, decision 8 |
| 7 | The words with it | A title and one line, as on a card; on Telegram the photo's caption is title and line as plain text (`parse_mode: plain_text`; Markdown broke on an underscore, tried 2026-11-29) |
| 8 | Old pictures, how | `ai_task.clear_images` with `days` 1, every day; it deletes every AI picture older than a day, also those of the user's own automations (Home Assistant has no action for one picture), and the guide says so (decided by the maintainer) |

## What Home Assistant gives (checked on the test HA, 2026-11-29)

- `ai_task.generate_image` with `task_name`, `instructions`, optionally `entity_id` and `attachments`; without
  `entity_id` it takes the preferred image entity and fails with `no_entity` when none is set (HA's
  `ai_task/task.py`, `_async_get_entity`). Answer: `media_source_id` (`media-source://ai_task/image/<date>_<time>_<task
  name>.png`), `url` (a path signed for one hour, loads without a token), `mime_type`, `width`, `height`, `model`.
- The picture is a file in Home Assistant's first media folder under `ai_task/image/`, shown in the media browser as
  "AI generated images". It stays until `ai_task.clear_images` (optionally `days`: only older ones) deletes it;
  Home Assistant deletes nothing by itself. No action deletes a single picture: `media_source/local_source/remove`
  takes only the `media_source` domain.
- Measured: stable-diffusion.cpp (`sd-server`, 512×512, 16 steps) through the custom integration
  [local_openai](https://github.com/skye-harris/hass_local_openai_llm): 22 to 26 s. A cloud provider was not measured.

## What it does, step by step

### The tool `draw_picture`

- **Arguments:** `description` (what the picture shows, in English, a short image prompt: the model writes it),
  `title` (at most 40 bytes) and `line` (one line, about 50 characters), as with `display_card`.
- **In the turn** (what the turn waits for; no call to Home Assistant):
  1. Where it goes: the turn's channel is Telegram → the chat's notify entity (the turn's conversation,
     [The chat's history](telegram-history.md), decision 4); else the asking device's card action
     (`esphome.<node>_notify_picture`, as `display_card` finds it). Neither → the tool answers that there is no
     place for a picture here; the model goes on without it and does not mention it.
  2. The tool answers at once: the picture is being drawn and comes by itself; the model goes on and does not wait.
- **After the turn** (one job per call, bound to the service, not to the turn):
  3. `ai_task.generate_image` with `task_name` "Mira", `instructions` the description, no `entity_id`; Mira waits for
     the action's answer (the signal that the picture is there). Cost: one call; the time is the provider's. The call
     has a bound of its own, 3 minutes (`picture.DrawBound`, real time): the WebSocket's 15 s for a command are
     shorter than a local model takes.
  4. To the satellite: the card, as `display_card` puts it (`CardData`): the picture's address is Home Assistant's
     address as satellites reach it plus the signed `url`, seconds 0. To Telegram: `telegram_bot.send_photo` to the
     chat's notify entity with the picture and the caption.
  5. A log line with where, how long drawing took, the provider's model.
- **Two pictures for one satellite:** a picture whose call is older than the card shown last on the same satellite is
  dropped (a log line), so a slow first picture does not replace a later card. A Telegram chat keeps every picture:
  each is sent when it is drawn.
- **The service stops** while a picture is drawn: the job ends with the service's context, a log line names the
  place; nothing is shown.
- **Rights:** `draw_picture` acts on the house (`act_on_house`, like `display_card`): it calls Home Assistant's
  actions and shows on a device or sends into a chat.

### What the model is told (with step 1)

The tool's description, German and English, says: draws a picture to go with the answer and shows it on the screen
of the satellite being spoken at or sends it into the Telegram chat; takes about half a minute and comes by itself,
so go on talking; `description` in English as a short image description; only where a skill says so; what is on it
is also said.

### Deleting old pictures (step 3, decision 8)

Once at the start and then every 24 hours (a time, because nothing in Home Assistant signals that a picture grew
old): `ai_task.clear_images` with `days` 1. A picture on its way to Telegram is younger than a day, so the deletion
never takes one that is still sent.

## Errors

| Where | What fails | What happens, who learns of it |
|---|---|---|
| step 1 | No place for a picture | The tool's answer says so; the model goes on without. No log line (not an error) |
| step 3 | No preferred image entity (`no_entity`), or it cannot draw (`generate_image_not_supported`): Home Assistant's `service_validation_error` | A log line with the error; a **repair** "Mira cannot draw pictures" with Home Assistant's message and the next click (Settings → System → AI → Image generation tasks), the problem `picture` of `/v1/status`; it goes when a picture is drawn (or the service restarts); nothing is shown. The answer was already given: the user hears or reads no error. An integration older than this step shows it as a skill's repair ("The skill draw_picture is not running"): a wrong title, no harm, so the minimum version stays |
| step 3 | The provider fails (`home_assistant_error`, e.g. "Error talking to API"), Home Assistant is not reachable | A log line with the error and the description's start; **no retry**: a picture is decoration, and a second try may draw (and with a cloud provider pay) twice. Nothing is shown |
| step 3 | The answer has no `url` or no `media_source_id` | A log line with the answer's start; nothing is shown |
| step 4 | The card action or `send_photo` fails | A log line with the action, the place and the error; no retry (the picture was drawn, the place refused it) |
| step 3 (delete) | `clear_images` fails | A log line; tried again at the next run. Home Assistant without the AI task (the action not found): an info line, not a warning |

## State table (a flow that drives devices in sequence)

| # | Transition | Trigger | Signal | How Mira learns of it | Checked on the test HA |
|---|---|---|---|---|---|
| 1 | Drawing → drawn | `ai_task.generate_image` | The action's answer with `url` | The call returns (WebSocket `call_service` with response) | 2026-11-29 (REST; 22 to 26 s) |
| 2 | Drawn → on the screen | `esphome.<node>_notify_picture` | The device logs "picture up" | The call returns; the device's log only by hand | 2026-11-29 (real Show, through `display_card`) |
| 3 | Drawn → in the chat | `telegram_bot.send_photo` with `url` (Home Assistant's address and the signed `url`) | The action's answer with `message_id` | The call returns with response | 2026-11-29 (Home Assistant loads the picture from itself; `file` with a path in its media folder works too, but Mira does not know that folder) |

Interruptions: "stop" or "cancel" end the story, not the drawing; the picture still comes (it is decoration, and a
card goes with a tap). A new story's picture replaces the old one's card.

## Example dialogues (the skill `geschichte`, step 4)

1. **Start at the Show:** "Erzähl mir eine Gute-Nacht-Geschichte mit einem Igel." → `random_pick`, then
   `draw_picture` (a hedgehog with a lantern in a forest at night, title "Der Igel und die Laterne", a line); Mira
   begins the story at once. About half a minute later the card appears while she tells it.
2. **Start on Telegram:** the same words written → the story comes as the answer; the photo with the title as its
   caption follows in the chat when it is drawn.
3. **Another one:** after a story, "Noch eine, mit einem Pinguin." → `random_pick` with the penguin fixed,
   `draw_picture` again, the story at once; the new card replaces the first. (The skill asks back only when it lacks
   what it needs; "Erzähl eine Geschichte" starts at once, eval run 2026-11-29.)
4. **At a satellite without a screen (Echo Dot):** the tool answers that there is no place; the story is told,
   nothing is said about a picture.
5. **Interrupted:** "Stopp." in the middle → the story ends; the card still comes and goes with a tap.
6. **No image generator in Home Assistant:** the story is told; the card does not come; a repair appears once.

## Steps

1. **The tool `draw_picture` at a satellite**, with its description (what the model is told), the job after the
   turn, the order of two pictures, the errors and the repair. Test HA: the preferred image entity set. Scenarios
   DP-01 to DP-07.
2. **Telegram**: the photo into the turn's chat with its caption. Scenarios DP-08, DP-09.
3. **Deleting old pictures** (decision 8), and the guide says it deletes every AI picture older than a day.
   Scenario DP-10.
4. **The skill `geschichte`** names the tool (a picture before the story, on Telegram too); its run on the test HA as
   eval scenarios: 64 start at the Show, 65 start on Telegram, 66 another one. A satellite without a screen is not in
   the test HA (every satellite there has a card action); DP-03 covers it. Scenario DP-11.
