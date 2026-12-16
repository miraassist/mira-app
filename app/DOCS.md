# Mira

Mira is a voice assistant for Home Assistant: conversations, tasks she keeps an eye on, memory and skills.
**This app alone is not enough.** It runs the Mira service; the **Mira integration** (from the Marketplace or
HACS; Home Assistant 2026.11 or newer) connects Home Assistant to it. Each has its own version; if one is too old for the other, Settings → Repairs
says which to update.

## Setup

1. Install and start this app.
2. Install the **Mira** integration and restart Home Assistant: Settings → Marketplace, search for **Mira**,
   **Install** (or HACS: search for **Mira**, **Download**).
3. Settings → Devices & services: Mira is under **Discovered** → **Add**. If she is not there: **Add
   integration** → **Mira**, as the address `http://localhost:8787`. The setup then asks for the AI model and the
   assistants Mira answers in.

No config file is needed. The AI model from the setup is in `mira.yaml` as `main`; change it on Mira's page under
**Models** or under Configure → **AI model (LLM)**. For what goes beyond the setup (more models, skills with settings), Mira's `mira.yaml`
is in this app's config folder (`/addon_configs/…_mira/mira.yaml`). What a skill brings along is kept there too: its
program in `programs/` (such as korb for the skill `rewe`) and the skill's own folder in `skill-data/<skill>` (a login,
say); both are in the app's backups. The guide explains everything else:
<https://github.com/miraassist/mira-app/blob/main/docs/guide/en.md>.

## Data

Mira's data (memory, messages, settings, keys, your own skills) goes into Home Assistant's backups through the Mira
integration; after a restore of Home Assistant, a repair offers to restore Mira's data. The guide's "Backup and
restore" says more. The app's own backup leaves the database out: it comes through the integration, as one
consistent copy.

## Usage statistics

Mira asks once on her page whether she may send the developer a few numbers a day (how many conversations, which
versions, which skills); nothing goes out without a yes. What is sent, and the switch: Help → Diagnostics.

## Pairing again and resetting

- Removing the Mira integration and adding it again in the same Home Assistant needs no code.
- Another Home Assistant needs the **pairing code**: it is in this app's **Log**, written when the integration was
  removed.
- **Reset data at next start** (Configuration tab): turn it on and restart the app. Mira deletes its data (memory, messages,
  settings from Home Assistant) and keeps `mira.yaml`, with the AI model; then it pairs again without a code, like a
  new install. It resets once; turn the option off again afterwards.

## Access to the Supervisor

The app may use the Supervisor's network API (the role "manager"): with the skill `geraet-einbinden` Mira brings a
new Wi-Fi device into your Wi-Fi with the Wi-Fi of the machine Home Assistant runs on, when the machine is in the network
by cable. She borrows the Wi-Fi only for the minute of the hand-over.
