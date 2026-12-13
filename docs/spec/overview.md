# Skills and agents at a glance

Status 2026-10-23: built (stage 1, the navigation, Lit for the new parts). 2026-12-13: decisions 8 to 10 built (the head that stays, the tab in Home Assistant's address, skills not started first).

## Goal

Mira has many skills and agents by now: 19 skills, among them threads (`termin`, `kochen`), schedules
(`briefing`, `warnungen`), mail skills (`pakete`) and skills with an MCP server (`paperless`), plus the agents Mira
brings and those described in YAML. Nowhere can one see what is there: not on Mira's page, not in Home Assistant's
options. What is switched on, what did not start and why, which agent takes which model, when a schedule runs next:
today that is in `mira.yaml`, in the `SKILL.md` files and in the log.

A view on Mira's page shows it, **read only**. Changing stays where it is (`mira.yaml`, the skill folders); see Ideas
for later.

## What the view shows

### Skills

One entry per skill, in three groups:

1. **Active:** the skills that started.
2. **Not started:** switched on, but with a problem; the problem's text, as Home Assistant shows it under Repairs.
3. **Available:** a folder in `skills.dirs` that is not switched on; only name and description, so one finds new
   skills without reading the folder.

Per active skill:

| Part | Shown |
|---|---|
| Name and description | as in `SKILL.md` |
| Kind | what it brings: guide only, thread (target with fields or plan), schedules, mail, MCP server, agents |
| Settings | name, description and value; a secret one shows only whether it is set |
| Schedules | the cron expression in words (`täglich 18:00`), per person or not, the next run |
| Target | the fields (name, description, optional, check, agent) or "plan", the finish, `confirm`, the timeout |
| MCP server | address without secrets, connected or not (with the error), the tools Mira takes, missing tools, `conversation` |
| Agents | the skill's agents, as below |
| Guide | the `SKILL.md` body, folded, as text (settings filled in, secrets not) |

### Agents

One list of all agents Mira can call, in three groups by origin: **Mira's own** (`conversation.voice`,
`delegate`, `mail.read`, …), **from `mira.yaml`**, **from a skill** (with the skill's name).

Per agent:

| Part | Shown |
|---|---|
| Name and description | |
| Model | the model's name and its privacy (`local` / `cloud`), the fallback if any; `privacy: local` of the agent |
| Context | isolated or background |
| Tools | none, read only, or the list; for a skill's agent, which of them come from the skill's MCP server |
| Rights | as words (read the house, act on the house, remember, messages, web) |
| Called from | conversation (`conversation: true`; a skill's once the skill is opened), threads (which target and field), Home Assistant (`mira.agent`, every agent), other agents (whose tool list names it) |
| Limits | `max_rounds` or the model's `max_tool_rounds` |
| Runs | a link to its runs in the tab "Agenten" (filtered to this agent) |
| Not started | the problem's text, for a YAML agent that did not start |

### Models

One entry per model, `main` first:

| Part | Shown |
|---|---|
| Where | the address, the model's name at the provider, whether a token is set (never the token); for `main` whether it comes from the setup in Home Assistant |
| How | privacy, requests at once (`parallel`), fallback, and the settings: context, reasoning, temperature, tool rounds, timeout, prompt cache, warming up |
| Who | the agents that take it (Mira's own and YAML agents), the models it is the fallback for |
| How its calls went | when it last answered, when it last failed and with which error (from the running Mira, no extra requests); what the stored agent runs of the last hour used (runs, tokens) |
| Check now | a button that asks the model once, as `mira check` does |

An agent's model is a link to the tab "Modelle". There is no count of tokens per model beyond the stored runs.

## Navigation

Mira's page had a tab per view in one row; with the skills it would be ten. Instead, as Home Assistant's own settings
page does it:

- **A start page** with a card per group. Each card names the group's pages and says in a line or two how things
  stand: messages waiting, plans running, tasks; skills active, skills not started, skills available.
- **Inside a group** its pages are tabs on top, with the way back to the start page. A group with one page has no
  tabs.
- **The groups:**

  | Group | Pages |
  |---|---|
  | Aktuell (day to day) | Nachrichten, Aufgaben, Pläne, Gedächtnis |
  | Einrichtung (setup) | Satelliten, Personen, Benachrichtigung |
  | Fähigkeiten (capabilities) | Skills, Agenten, Modelle |
  | Anleitung (guide) | three chapters of the guide by a short name, each a link into it |

- Someone who is no admin sees the start page with the pages they may open (Nachrichten, Pläne, Gedächtnis, Anleitung).
- **The house apart from the person** (decided 2026-10-25): what is a person's own is on their card "Ich" (settings,
  voice, messages to them, their memory), linked from the card on the start page like the other cards' pages; what
  is the house's is under Aktuell (messages to the house, the house's memory). Admins see all messages there; someone
  who is no admin sees the house's and marks only their own done (`/v1/ui/messages?mine=1` for the card).
- Nothing on the left: inside Home Assistant the left is HA's sidebar.
- **The head stays** (2026-12-13, decision 8): the group's icon, title and subtitle and, below them, "← Übersicht" as a
  button beside the group's tabs stay at the top while the page scrolls. Past 80 px of scrolling the head grows
  compact: a smaller icon, the subtitle beside the title, less room; the title keeps its size. It grows big again only
  at the very top, so a page just longer than the window does not flip between the two. Icon, title and subtitle move
  by transform and opacity only (the text is not set anew while it moves), so the change runs smoothly. The scroll
  is the page's own signal; nothing is polled.
- **The tab in the address** (2026-12-13, decision 9): inside Home Assistant the page writes its tab into Home
  Assistant's address (`/mira#skills`), so it shows there, can be shared or kept, and Back and Forward go through it;
  opened with a tab in the address, the page starts there. Outside Home Assistant the tab is in the page's own address,
  as before. Tried on the test HA (2026-12-13, the maintainer): Home Assistant keeps the iframe as it is when only the
  fragment changes.
- **Skills not started first** (2026-12-13, decision 10): on the tab Skills they come before the running ones, each
  with a red badge "Nicht gestartet" beside its switch, so the start page's red line leads to them at once.

## How the page is built

- The new parts (start page, navigation, skills, the agents' descriptions) are built on **Lit**, the library Home
  Assistant builds its own frontend with: small web components, no build step. Lit is one file
  (`lit-core.min.js`, BSD-3-Clause) in the binary, served with the page's own files; nothing is loaded from the
  internet.
- The components render into the page itself (no shadow DOM), so the page's styles apply to old and new parts alike.
- The older views stay as they are for now and move over one by one; until then they run inside the new frame.

## Where and for whom

- **Mira's page** (the panel in Home Assistant and `/ui`).
- **Admins only**, as the tab "Agenten": settings carry calendar names, addresses and the like; the run view is
  already admin only.
- The view reads what Mira loaded at its start (or at the last change of the configuration); it changes nothing.

## Decided

1. A new tab "Skills"; the tab "Agenten" shows the agents' descriptions above its runs.
2. Available skills (a folder, not switched on) are shown with name and description.
3. The guide text (`SKILL.md` body) is shown, folded.
4. The navigation: a start page with a card per group, inside a group its tabs on top.
5. The page's new parts are built on Lit; the older views move over one by one.
6. Models are a third tab in "Fähigkeiten": read only, with the last answer and the last error from the running Mira
   and a button "check now"; no new count of tokens.
7. The groups are called "Aktuell" (not "Alltag") and in English "Capabilities" (not "Abilities").
8. The head stays at the top and grows compact while scrolling (2026-12-13, the maintainer: "die leiste ist besser",
   then the head as a whole, smooth, the title at its size).
9. Inside Home Assistant the tab is in Home Assistant's address (2026-12-13, the maintainer: "das fragment
   funktioniert").
10. Skills not started come first with a red badge, without a heading of their own (2026-12-13, the maintainer).

## Open questions

None at the moment.

## Ideas for later

- **Stage 2, maintaining what users maintain:** switch skills on and off and set their settings in the view or in
  Home Assistant's options (one place for settings; decide which); the view's sections override `mira.yaml` as
  `notifier` and `persons` do today; the skills reload without a restart.
- **Moving the older views to Lit,** one by one.
- **Stage 3, editing definitions:** `SKILL.md` and YAML agents in the browser, with a writable skill folder, a check
  before saving and reloading. For now the editor and git are the better place.
