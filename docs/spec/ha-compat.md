# Compatibility with Home Assistant – Spec

Status 2026-11-05: step 1 built, released. Scenarios: [ha-compat.feature](ha-compat.feature).

## Goal

Mira relies on things Home Assistant does: the MCP server of the Assist API, its prompt, websocket commands, actions,
the OAuth helper. A new Home Assistant version can change any of them, and Mira then works worse without anybody
noticing: Home Assistant 2026.11 renamed the prompt, and Mira ran without it for hours. The suite checks what Mira
relies on against the running test Home Assistant, after every update of it, as fixed checks instead of improvised
ones.

## Decisions (2026-11-05)

1. **A command of `testha`**: `go run ./cmd/testha compat`. It runs against the test Home Assistant in `testenv/`,
   not in `scripts/check.sh` (that needs no running Home Assistant).
2. **Mira's own code makes the calls**: the checks use Mira's MCP host, its prompt cache and its websocket client, as
   the service does, as the user `mira` (no admin). What is checked is Mira's way, not a copy of it.
3. **It runs after every update of the test Home Assistant** (step in [system.md](../system.md), Testing).
4. **Small first**: step 1 has the checks without a model. The turns (a follow-up with the same conversation id,
   `start_conversation` with an answer by voice) are step 2.

## The building blocks it hangs on

The concept it hangs on is `testha contract`: a command that compares the test Home Assistant with what Mira
expects and says per item whether it matches. Departure: `contract` compares the fakes with the real devices,
`compat` compares Home Assistant with Mira.

## What it does

Each check prints `ok` or `FAIL` with its evidence (what came, what was expected); the command ends with an error when
one failed. The checks, step 1:

| Id | What Mira relies on | Checked |
|---|---|---|
| HC-01 | Home Assistant's MCP server at `/api/mcp/assist` answers Mira's token (the owner's) | Mira's MCP host connects with the token `TESTHA_ADMIN_TOKEN` |
| HC-02 | The tools Mira relies on by name are there: `GetLiveContext`, `GetDateTime`, `HassTurnOn`, `HassTurnOff` | in the host's list, with any prefix; `GetLiveContext` and `GetDateTime` are read-only by Home Assistant's own annotation |
| HC-03 | Home Assistant's prompt is there, the device lines at its end | Mira's prompt cache with the satellites: a text, no problem, and each satellite's own part is less than a tenth of it |
| HC-04 | The websocket commands the service sends answer Mira's token | the registries (areas, devices, entities, none empty), the states, the actions, the history of one entity, the statistics of one sensor and the recorded action calls of the covers ([Routines](routines.md), decision 24) |
| HC-05 | The actions Mira calls exist | `assist_satellite.announce`, `assist_satellite.start_conversation`, `tts.speak`, `media_player.play_media`, `media_player.media_stop`, `notify.send_message`, `light.turn_on`, `light.turn_off` in Home Assistant's actions |
| HC-06 | The integration loads cleanly | Home Assistant's log since the container's start has no deprecation of the integration's use of Home Assistant ("deprecated", "breaks in", "will stop working") and no failed setup ("Error setting up", "Setup failed", "Error loading"); that the Mira service was not reachable for a while is no matter of compatibility |
| HC-07 | The OAuth helper can send the secret as HTTP Basic | `LocalOAuth2Implementation` has `token_auth_method` |
| HC-08 | The commands of Matter over Thread ([Adding a device by voice](device-onboarding.md), rows T1 to T3) | `thread/list_datasets` names a network, `thread/get_dataset_tlv` of the preferred one (or the first) gives its credentials, `matter/set_thread` takes them; the credentials are never shown. Needs the test HA's border router (added 2026-11-16); without a Thread network (the thread integration not set up, or no network known) it says "skip" and does not fail (decided 2026-11-18, HC-09) |
| HC-10 | The weather forecasts ([Weather](weather.md), step 3) | `weather.get_forecasts` of every weather entity, per day and hour by hour where offered, read by Mira's tool `weather_forecast` with a line for tomorrow |
| HC-11 | The order of Mira's cleanup ([Removing Mira](removal.md)) | a probe blueprint under `mira_compat/` and an automation from it: `blueprint/delete` is refused as "Blueprint in use"; after the automation's delete and `automation.reload` it deletes the blueprint; the probe is removed in any case |
| HC-12 | Home Assistant reports a change of a user ([Rights and roles](permissions.md), Open 2) | a probe user made, made admin: the event `user_updated` comes with its `user_id`, and `config/auth/list` then shows it as an admin (`is_owner`, or `is_active` and the group `system-admin`); the probe user is deleted | `checkUserEvents`; checked on the test HA 2026-12-12 |
| HC-13 | Music Assistant's interface answers the service's client ([Music](music-players.md), part 12) | with `MA_TOKEN` from `testenv/.env` (a Music Assistant user who is not an administrator) and the address from the first device whose `configuration_url` is Music Assistant's (`/#/settings/editplayer/`): the library's first show and audiobooks, the show's newest episode, that episode found again by its title, and the chapters of the first of 25 audiobooks that has some (each with a length). Only reads, nothing plays. Without the token or such a device it says "skip" | `checkMusicAssistant`; checked on the test HA 2026-12-19 |
| HC-14 | Mira's code knows Home Assistant's tools by their real names ([The third-party mark](third-party-mark.md), [Hooks](hooks.md), A script called as a tool) | the tool that ends in `HassTurnOff` gives the question "Soll ich Probe aufschließen?" for a lock, not the general wording; every tool `script__…` has its script entity in the house structure. No call of its own |

**Costs:** HC-01 to HC-05 are calls to Home Assistant: one MCP connection with its tool list, the prompt once and once
per satellite, eight websocket calls, and three for HC-08 (which gives the Matter server the Thread network it may have already), and for HC-10 one more and one or two per weather entity, and seven for HC-11; HC-13 opens up to 28 connections to Music Assistant (the library, two episode searches, one per audiobook looked at, at most 25). HC-06 reads the container's log (`docker logs`), HC-07 runs one line of Python
in the container. No model, no device, no download; a few seconds.

**Where a check's logic is tested:** against the fakes (`fakemcp`, `fakeha`), in Go: a check that passes with what
Home Assistant serves and fails with what is missing. The log check and the OAuth check read text; they are tested
with recorded lines.

## Steps

1. **The checks without a model** HC-01 to HC-08, HC-10 and HC-11, with `testha compat`. Scenarios HC-01 to HC-05 and HC-09 to
   HC-11. Built (HC-08 and HC-05 2026-11-16, HC-09 2026-11-18, HC-10 2026-12-05, HC-11 2026-12-08, HC-12 2026-12-12, HC-13 2026-12-19, HC-14 2026-12-29).
2. **The turns** (follow-up with the same conversation id; `start_conversation` with Mira's token and an answer by voice
   at a fake satellite), with the model, switchable off. Not built.
