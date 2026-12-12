# Companion services – Spec

Status 2026-11-23: decisions 1 to 4 by the maintainer (in the companion's own repository, 2026-11-23: its settings on
Mira's page, no second panel in Home Assistant, a path convention, the companion registers itself); 5 to 12 taken while
writing, to be confirmed. Not built. Decisions 22 to 27 by the maintainer 2026-11-24 (a companion's skills from the
companion, its address checked at registration), built the same day (steps 8, 9). Decisions 28 to 31 by the
maintainer 2026-11-24 (a companion's skills on a tab of its own, groups, Home Assistant for the companion), built the
same day (steps 10 to 12). Decision 37 by the maintainer 2026-11-27 (the integration names a caller's address),
built the same day (step 13). Decisions 40 to 42 by the maintainer 2026-11-27 (a companion offers speaker
recognition), built the same day (step 14). Decisions 45 to 48 by the maintainer 2026-11-29 (pairing a
companion instead of a copied partner token; 49 to 60 to be confirmed), being built. Scenarios: [companions.feature](companions.feature) (`BS-…`).

## Goal

A **companion service** is a program the owner installs beside Mira and connects to her with an access token
([Access tokens](access-tokens.md)): it brings skills of its own (a skill directory both share, an MCP server) and has
settings and a state of its own. The owner should see and change them on Mira's page, inside Home Assistant's one
panel of Mira, not in a second panel or a page of its own somewhere else. And when the companion changes the skills it
brings, Mira should take them without the owner restarting her.

Mira gets only what is general: a companion registers with a name, an address and a token; Mira shows a tab for it
that holds the companion's own page, and passes that page's calls on. Mira knows nothing of the companion's settings.

## The building blocks it hangs on

- **Mira's page** ([Editing](editing.md), `internal/ui`): its files under `/ui/…` need no token, its data comes from `/v1/ui/…`; tabs fixed in
  `index.html` (`ALL_TABS`).
- **The integration's panel** (`custom_components/mira/panel.py`): page files at `/api/mira/panel/…` without sign-in
  (only what `PAGE_FILES` lets through), `/api/mira/proxy/v1/ui/…` to Mira with the user and whether they are an
  admin; for non-admins an allow-list.
- **Access tokens** ([Access tokens](access-tokens.md)): a partner token may call only `whoami` and `status`
  (decision 23). A companion uses such a token.
- **Skills** are loaded at Mira's start ([Skill source](skill-source.md), decision 6; [Skill files](skill-files.md)).

Departures, each with its reason:

- **Departure: a partner token may do two more things** (decision 5; [Access tokens](access-tokens.md), decision 23): register its companion and ask for the skills to be read
  again. Neither reaches Home Assistant or anything of the owner's: the reason for decision 23 of the access tokens
  holds. (No longer true since decision 31 hands Home Assistant to a registered companion; the proposal "Pairing a
  companion" below gives a companion a token of its own kind instead.)
- **New: Mira passes on what she does not understand** (decision 7): only for admins, only to the registered address.

## Decided (2026-11-23, by the maintainer, in the companion's repository)

| # | Question | Decision |
|---|---|---|
| 1 | Where a companion's settings are kept | With the companion. Not in `mira.yaml`, not in Mira's database |
| 2 | Where they are shown | On Mira's page, inside Home Assistant's one panel of Mira; never a second panel |
| 3 | How the two are joined | A convention in the path: a companion's page and data are under `companion/<name>/`, on Mira's routes and through the integration's two routes |
| 4 | Who joins them | The companion registers itself with Mira (name, address, a token it makes); only while it is registered its tab and its paths are there |

## Decided while writing (2026-11-23, to be confirmed)

| # | Question | Decision |
|---|---|---|
| 5 | What a partner token may do besides (widens [Access tokens](access-tokens.md), decision 23) | `PUT` and `DELETE /v1/companions/{name}` (its own registration) and `POST /v1/skills/reload`. Every other call stays refused with 403 |
| 6 | Registering | `PUT /v1/companions/{name}`, body `{"title", "url", "token"}`. A name is `[a-z][a-z0-9-]{0,31}`; the title at most 32 characters; the URL `http` or `https` with a host; the token not empty. Kept in Mira's database (table `companions`) with the token that registered it; the newest registration of a name wins, also from another partner token (the maintainer, 2026-11-24: a new token made because the old one was lost must work; any partner token may register a name of its own anyway, so binding a name to its first token guarded little; it had been 409). `DELETE` removes it, only by the token of the registration that holds. 204 on success, 400 per field otherwise (a registration's answer is `200` with Mira's Home Assistant since decision 31) |
| 7 | Passing on | `GET /ui/companion/{name}/{path...}` from `<url>/ui/{path}` (the companion's page files; no token, like Mira's own); `/v1/ui/companion/{name}/{path...}` from `<url>/api/{path}` for admins only (as Mira's page's other routes), with `Authorization: Bearer <the companion's token>` instead of the caller's. Methods GET, PUT, POST, DELETE; bodies up to 1 MiB; 10 s per call. An unknown name: 404. The companion unreachable: 502 `companion <name> cannot be reached` |
| 8 | The tab | `GET /v1/ui/companions` lists name and title. Each registered companion is a tab after Mira's own in the group "Einrichten" / "Setup", for admins only, holding an iframe of `companion/<name>/` on the page's own origin (the CSP's `default-src 'self'` allows it) |
| 9 | The integration | `PAGE_FILES` lets `companion/<name>/…` through; the proxy passes `v1/ui/companion/…` for admins only (not on the non-admins' allow-list) |
| 10 | Reading the skills again | `POST /v1/skills/reload`: 202, then Mira restarts as after saving settings on her page (the simple variant: skills are wired at the start, [Skill source](skill-source.md), decision 6). A companion calls it only when its skill folder really changed |
| 11 | Trust | A companion's page runs in the same origin as Home Assistant and Mira's page: it can use the Home Assistant token of the admin who opens it, as Mira's page can. The owner installed the companion and gave it its token |
| 12 | Its activity | A partner token's calls stay in the partner activity (access-tokens.md, decision 12), registering and reloading too |

## A companion asks one of Mira's models (decided and built 2026-11-24)

A companion may need a language model for a step of its own (to judge a text, to word one), but the models, their
addresses and keys are set up once, in Mira. It asks Mira to run one call on one of her models; the key never leaves
Mira, and the models stay in one place.

### By the maintainer (2026-11-24)

| # | Question | Decision |
|---|---|---|
| 13 | How a companion gets a model | Through Mira: a call to her that runs a prompt on one of her models (1A). Not chosen: Mira handing out the models' settings with their keys; the companion reading `mira.yaml` and the secrets from a shared volume |
| 14 | Which model | The one the companion names by its name in `mira.yaml`; without one, Mira's main model (2A) |
| 15 | Authentication | Always a token, also from the home network: the partner token, as for every other call of a companion |

### Taken while writing (2026-11-24)

| # | Question | Decision |
|---|---|---|
| 16 | The call | `POST /v1/complete`, body `{"model", "system", "text", "local_only"}`; the partner token may call it (widens decision 5). Answer 200 `{"text", "model", "privacy", "input_tokens", "output_tokens"}` |
| 17 | What it is | One completion: the system prompt and the text, no tools, no memory, no history, no turn. The model's answer as it comes |
| 18 | Privacy | The answer names the model's `privacy` (`local` or `cloud`). With `local_only: true`, a cloud model is refused (400), so a companion can keep private text in the house |
| 19 | Bounds | The text and the system prompt together at most 64 KiB; the call at most 60 s (the model's own timeout when shorter) |
| 20 | Its trace | A log line `companion model call` with the token's name, the model, the tokens and the time, never the texts; the call is in the partner activity (decision 12) like the companion's other calls |

### A companion's registration wakes its MCP servers (decided 2026-11-24, the maintainer, A)

Seen 2026-11-24: after mira-pro restarted, Mira noticed the dropped MCP session at once, but connected again only
with her retry loop (every 30 s, longer after failures); a call in between failed ("mcp server not connected"). A
companion registers at every start (`PUT /v1/companions/{name}`): that is the signal it is up again.

| # | Question | Decision |
|---|---|---|
| 21 | What a registration does to MCP | After it is kept, Mira connects every MCP server whose address lies under the companion's (`<url>/…`, a skill's `mcp.url`) anew, at once, its waits started anew; also one that counts as connected: its session is of the companion's last run, and Mira may not have noticed its end yet (seen on the test HA 2026-11-24: the end noticed 0.5 s after the registration). The old session is retired, not closed: calls on it finish ([MCP connections](mcp-connections.md), decision 8). A connect that fails is the retry loop's again, with its log line. The answer to the registration does not wait for it. Left: a call between the companion's start and its registration (seconds) still fails; a call on a dropped connection is not retried (Mira's private TODO) |

### Step by step

1. The companion calls `POST /v1/complete` with its partner token. No token, or another token than a partner's or the
   owner's: 401/403 as for every call.
2. Mira checks the body (decision 19), finds the model (decision 14), refuses a cloud model with `local_only`.
3. Mira sends one request to the model with the system prompt and the text, as her other model calls (the model's
   endpoint, key, timeout and retries).
4. Mira answers with the model's text, its name, its privacy and the tokens; logs decision 20's line.

### When something fails

| Fails | Who learns of it |
|---|---|
| No `text`, too long, a model Mira does not have | 400 naming what is wrong (an unknown model with the names there are) |
| `local_only` and a cloud model | 400 `<model> is a cloud model` |
| The model fails or does not answer in time | 502 with the model's error (its start); a log line with the model and the error; the companion decides what it means |
| Mira is limited (her settings cannot be read) | 503, as her other calls then |

**Cost:** one model call per request, the companion's; the tokens are the house's like any other. Nothing kept.

### Scenarios

- **BS-09** A companion's prompt runs on the model it names: the answer has the model's text, name, privacy and
  tokens; without a model, the main one.
- **BS-10** Without a token, or with a token that is no partner's or owner's, the call is refused, also from the home
  network.
- **BS-11** With `local_only`, a cloud model is refused; a local one answers.
- **BS-12** A text over 64 KiB, an unknown model, a failing model: 400, 400 naming the models, 502 with the error;
  never the texts in the log.

## A companion's skills from the companion, and its address checked (decided 2026-11-24, the maintainer)

Proposed 2026-11-24 for the companion mira-pro (its repository's `docs/spec/setup.md`), in general terms; decisions 22
to 27 confirmed by the maintainer the same day as proposed. Built the same day (steps 8, 9).

Seen 2026-11-24 while setting up mira-pro beside a test Mira: a companion's skills reach Mira only through a folder
both share (`skills.dirs` on her side, a folder of the companion's on the other), and a companion learns only from its
own log that Mira cannot reach the address it registered. On Home Assistant OS, where most owners run Mira and a
companion as two apps, each app has folders of its own; a companion on another machine has none in common with Mira.
The companion's setup should end with "Mira loaded your skills" and "Mira reached me", each seen, not guessed.

The concept it hangs on: the **skill source** ([Skill source](skill-source.md)): `GET <url>/v1/skills` with a key at
Mira's start, the skills' files in memory only, never shown, never in the history; and the **registration** above
(decision 6).

Departures, each with its reason:

- **Every registered companion is a skill source of its own**, beside `skills.source`: its skills come from it, not
  from a folder (decision 22). The rules of the skill source hold for them unchanged.
- **A registration is kept only when Mira reaches the companion** (decision 26): the registration is the moment the
  companion can show its owner what Mira saw.

| # | Question | Decision |
|---|---|---|
| 22 | Where a companion's skills come from | **From the companion**: at her start Mira asks every registered companion `GET <url>/v1/skills` with the companion's token (the one it registered), in the skill source's format and with its rules (decisions 8 to 12 there: in memory only, not shown, not in the history, not in the log; a name taken twice: the owner's skill from a folder wins). Not chosen: a folder both share (two apps on Home Assistant OS have none of their own; the Supervisor's `/share` both could map is again a folder both must be set to, and none for a companion on another machine) |
| 23 | Which companions | Those registered when Mira starts. A companion whose skills change asks for a reload (decision 10), as today; its first registration does the same |
| 24 | A companion without skills | Answers `200` with `{"skills": []}`. A `404` counts the same (a companion that brings none, or one older than this): one log line, no repair |
| 25 | When a companion cannot be asked | As the skill source (its errors table): retried at the start (three tries, 2 s and 4 s, each at most 10 s), then Mira starts without its skills, with a repair naming the companion's title; `401`/`403` not retried, a repair "<title> refuses Mira's token; it registers anew at its next start". The companions are asked side by side: the start waits for the slowest, at most the bound of one |
| 26 | The check at registration | Before she keeps a registration, Mira calls `GET <url>/v1/ping` with the companion's token, once, at most 5 s. `2xx`: kept as today. Anything else: not kept, `422` with `Mira cannot reach <url>: <error>` (the error as Mira saw it: refused, timeout, the status), so the companion can show it. Not retried by Mira: the companion registers again (it does at every start). A companion older than this answers `404` and is refused: no partner runs one yet |
| 27 | The owner's folders | Unchanged: `skills.dirs` stays for the owner's own skills and any companion that still writes a folder |

### What it does

1. **Registering** (decision 26): after the checks of decision 6, Mira calls `<url>/v1/ping`; only on `2xx` she keeps
   the registration and logs `companion registered` as today; otherwise she answers `422` and logs `companion not
   reached` with the name, the URL and the error.
2. **Loading at the start** (decisions 22 to 25): before `skills.Load`, besides `skills.source`, one
   `GET <url>/v1/skills` per registered companion, side by side; their skills go to `skills.Load` as one more
   directory in memory each, after the folders.
3. From there a companion's skill is loaded, switched on and wired like any other (the tab "Fähigkeiten", its MCP
   server from `metadata.mira.mcp` in its `SKILL.md`).

### When something fails

| Fails | Who learns of it |
|---|---|
| Mira cannot reach the companion at registration | the companion: `422` with Mira's error; Mira's log `companion not reached` (name, URL, error) |
| A companion cannot be reached at the start, a timeout, `429`, `5xx` | Mira's log per try; after the last a repair naming the companion; Mira starts without its skills |
| A companion refuses Mira's token (`401`, `403`) | a repair naming the companion; the log with the URL and the status |
| A companion's answer is not the expected JSON | a repair naming the companion; the log with the URL, the status and the answer's start |
| A skill of a companion does not load | as every skill's problem, without its text (skill source, decision 11) |

### Cost

- One call per registration (the ping), one per registered companion at each start (its skills, typically tens of
  kilobytes, kept in memory); the start waits for the slowest companion, at most one bound (about 36 s when one
  cannot be reached).
- Nothing grows while Mira runs; a companion's skills change only with a reload (a restart).

## A companion's skills on a tab of its own, groups, and Home Assistant for the companion (decided 2026-11-24, the maintainer)

Proposed 2026-11-24 for the companion mira-pro (the spec `pro-skills.md` of its repository), in general terms. The
maintainer's wish of 2026-11-24: a paid skill is listed and set on its companion's own tab "<title> Skills" in the
group "Fähigkeiten", exactly as Mira's tab "Skills"; it is on as soon as it is set up; Mira's list gets groups; Mira
hands her Home Assistant to the companion; the companion serves the skills page and Mira only shows it. Decisions 28
to 31 confirmed by the maintainer the same day as written; built the same day (steps 10 to 12). The details below
under "Taken while building" are to be confirmed.

| # | Question | Decision | Why |
|---|---|---|---|
| 28 | A companion's skill (`metadata.mira.tier`, any value) | Not listed on the tab "Skills" but on its companion's tab (decision 29); on whenever it is loaded, without an entry under `skills` in `mira.yaml`. When it cannot load, the repair in Home Assistant (Settings → Repairs) still says so, as for every skill | Its companion serves it only when it is set up, so loaded means set up; a second switch in Mira would contradict that |
| 29 | A companion's skills page | A registration may name a second page (`skills_page`, a path under its page, e.g. `skills/`); Mira's page shows it as a tab "<title> Skills" in the group "Fähigkeiten", an iframe of `companion/<name>/<skills_page>` as its first page in "Einrichten" (decision 8); its calls pass on as the first page's (decision 7). Mira draws nothing of it (the maintainer, 2026-11-24: the companion serves and saves it; independence over a little code repeated) | A companion's skills are set where they are listed, and the companion that uses the settings keeps them; no interface hands settings between the two |
| 30 | Groups (`metadata.mira.category`) | The tabs of skills group them by their category, shown as it is; skills without one under "Weitere" / "More" | The list is easier to read; a fixed list of categories can follow |
| 31 | Home Assistant for a companion | The answer to a registration is `200 {"home_assistant": {"url", "token"}}` with Mira's `ha.url` and `ha.token`, instead of `204` | A companion needs Home Assistant with an administrator's token, as Mira does; the owner set it once, in Mira; it registers at every start, so a new token reaches it then |

### Taken while building (2026-11-24, to be confirmed)

| # | Question | Decision | Why |
|---|---|---|---|
| 32 | A skill with a tier that `mira.yaml` switches off (`enabled: false` under `skills`) | Not read for it: the skill is on all the same, and the log says `a companion's skill is on whenever its companion serves it; enabled: false under skills is not read for it` with the skill's name. An entry's settings are kept | Decision 28 says on whenever loaded, and a second switch in Mira would contradict it; the log line leaves the trace of an entry that does nothing |
| 33 | Which `skills_page` Mira takes | A relative path under the companion's page: not empty only if given; refused with 400 (`skills_page`) when it holds `..`, starts with `/`, has a scheme or a host, or is longer than 64 characters. Kept as written; a registration without it leaves the companion without one (the newest registration wins, decision 6) | Mira's page puts it after `companion/<name>/`: nothing in it may lead out of the companion's page |
| 34 | The tab's id and place | `companion-<name>:skills` (a name has no `:`), after Mira's own tabs in the group "abilities" ("Fähigkeiten"), for admins only as the first page's tab; its title `<title> Skills` in every language | `companion-skills-<name>` could clash with a companion named `skills-…` |
| 35 | Headings when no skill names a category | The tab "Skills" shows no headings then, as before; once one skill names a category, every list (active, not started, available) is grouped: categories as written, sorted by name, "Weitere" / "More" last | A single heading "Weitere" over every skill says nothing |
| 36 | The answer's form | `200` with `{"home_assistant": {"url": "<ha.url>", "token": "<ha.token>"}}`, as `application/json`; the values as Mira runs with them (`ha.url` without a trailing `/`; set by the integration's setup where it set them). Mira's full service runs only with both set (the setup's check), so the answer always carries them | The companion needs both; an empty pair never goes out |

### Steps of this part

**10.** `tier` and the companion's skills page (decisions 28, 29). BS-20 to BS-24. **11.** `category` (decision 30).
BS-25, BS-26. **12.** The registration's answer (decision 31). BS-27.

### What it does

1. **Loading** (decision 28): before `skills.LoadWith`, every skill of the loaded roots (folders, the skill source,
   the companions) whose `SKILL.md` names `metadata.mira.tier` is added to the skills switched on (`skills.Tiered`,
   the first root of a name wins, as for loading). From there it loads, and fails, as every skill.
2. **The tab "Skills"** (decisions 28, 30): its data (`GET /v1/ui/catalog`) leaves out every skill with a tier, as
   active, not started or available; each skill carries `category` from `metadata.mira.category` (trimmed, as
   written). The tab groups each list by it.
3. **Registering** (decisions 29, 31): `skills_page` is checked with the other fields (decision 33), kept in the table
   `companions` (column `skills_page`, migration `0037_companion_skills_page`), listed by `GET /v1/ui/companions`
   (`skills_page`, left out when empty). The answer is `200` with Mira's Home Assistant (decision 36); the log line
   `companion registered` names the skills page, never a token.
4. **The skills tab** (decision 29): Mira's page adds, for each companion with a skills page, the tab
   `<title> Skills` in the group "Fähigkeiten" holding an iframe of `companion/<name>/<skills_page>`; its files and
   calls pass on as the first page's (decision 7).

### When something fails

| Fails | Who learns of it |
|---|---|
| A wrong `skills_page` | the companion: 400 with `skills_page` and why; Mira's log `a companion's registration refused` with the name |
| A skill with a tier does not load | as every skill's problem: the log and the repair in Home Assistant; not on the tab "Skills" |
| A skill with a tier switched off in `mira.yaml` | the log, at Mira's start (decision 32); the skill is on |
| The skills page cannot be reached | as the first page: 502 `companion <name> cannot be reached` in the tab, Mira's log |

### Cost

- Reading which skills have a tier: one more read of each skill folder's `SKILL.md` at Mira's start and per view of
  the tab "Skills" (the folders and the companions' skills in memory; grows with the number of skills).
- The skills tab: nothing while it is closed; open, its files and calls as the first page's.
- The answer to a registration: a few hundred bytes more; nothing grows.

## The integration names a caller's address (decided 2026-11-27, the maintainer)

Proposed for the companion mira-pro (its spec `speaker-id.md`, decision 5, and `setup.md`, decision 10a), in general
terms. A companion that offers Home Assistant a service of its own (a Wyoming server, an MCP server) needs the address
under which Home Assistant reaches it. Its own end of a connection does not tell it: in a container with a bridge
network that is the container's address. Home Assistant sees the address that reaches it, so the integration says
it. Decided by the maintainer 2026-11-27 (an endpoint in the integration, used by mira-pro for its Wyoming entry and
as the default of its MCP address); the details below were taken while building, to be confirmed.

| # | Question | Decision | Why |
|---|---|---|---|
| 37 | The call | `GET /api/mira/caller` on Home Assistant, with a Home Assistant token (any user's; the answer is only the caller's own address). Answer `200 {"address": "<address>"}` | Not partner-specific: any service in the house may ask; the integration's other routes are under `/api/mira/` |
| 38 | Which address | The one Home Assistant's HTTP server gives the request (`request.remote`): behind a reverse proxy Home Assistant trusts (`http: trusted_proxies`), the address it forwarded; otherwise the connection's end. IPv6 as written, without brackets | Home Assistant's own rules for forwarded addresses decide, none of the integration's |
| 39 | Without Mira set up | Answered all the same: the route is registered with the integration, not with its entry | It reads nothing of Mira |

### Step of this part

**13.** `GET /api/mira/caller` in the integration (decisions 37 to 39). BS-28, BS-29, tested in pytest.

### When something fails

| Fails | Who learns of it |
|---|---|
| No token or a refused one | the caller: 401, Home Assistant's own answer and log |
| Home Assistant gives no address (none known for the request) | the caller: 500 `no address known for this request`; a log line of the integration |

### Cost

One answer per call, nothing kept; a companion asks once when it sets something up.

## A companion offers speaker recognition (decided 2026-11-27, the maintainer)

Proposed for the companion mira-pro (its spec `speaker-id.md`, decision 6), in general terms: a companion that runs
the speaker-id service's API ([Speaker recognition](speaker-id.md)) names it in its registration, and Mira asks it
while `mira.yaml` names none. Decisions 40 to 42 by the maintainer 2026-11-27 (1A, 2A, 3A), the rest taken while
writing, to be confirmed.

| # | Question | Decision | Why |
|---|---|---|---|
| 40 | When it takes effect | **At Mira's start**, as a companion's skills (decision 23): the registrations kept then name it. A companion whose `speaker_id` changed (turned on or off) registers anew and asks for a reload (decision 10) | Mira's speaker-id client is wired at the start, for the turns and the card "Ich"; the simple variant |
| 41 | Several companions offer it | **The first by name** is used; for each other one a log line at the start names it and the one used | One service recognizes the voices; which is a matter for the owner, rare |
| 42 | The check at registration | **The form only**: `speaker_id.url` `http` or `https` with a host, `speaker_id.token` not empty; otherwise `400` per field (`speaker_id.url`, `speaker_id.token`). Nothing called | A service that does not answer shows in the turn as today (`speaker-id did not answer`) |
| 43 | The field | Optional `"speaker_id": {"url", "token"}` in the body of `PUT /v1/companions/{name}`; kept in the table `companions` (columns `speaker_url`, `speaker_token`, migration `0038_companion_speaker_id`); a registration without it keeps none (the newest registration wins, decision 6) | Mira needs no other client: the address is the service's API (`/api/match`, …), as `speaker_id.url` in `mira.yaml` |
| 44 | `mira.yaml` and the companion | `speaker_id.url` in `mira.yaml` wins; then a companion's is not used, and a log line at the start says so. `speaker_id.threshold` of `mira.yaml` holds for either | The owner's own setting wins, as for skills |

### Step of this part

**14.** `speaker_id` in the registration (decisions 40 to 44). BS-30 to BS-33.

### What it does

1. **Registering**: `speaker_id` is checked with the other fields and kept; the log line `companion registered` names
   its address, never its token.
2. **At Mira's start**: without `speaker_id.url` in `mira.yaml`, the first registered companion (by name) with a
   `speaker_id` gives the address and token of the speaker-id client. One log line names the source:
   `speaker recognition from mira.yaml` or `speaker recognition from a companion` (its name and the address); a
   companion not used gets `a companion's speaker recognition not used` with its name and the reason (`mira.yaml
   names one` or the companion used).

### When something fails

| Fails | Who learns of it |
|---|---|
| A wrong `speaker_id` | the companion: 400 with the field; Mira's log `a companion's registration refused` with the name |
| The companions cannot be read at the start | the log line of today (`the companions could not be read`), naming the speaker recognition too; Mira runs without a companion's |
| The companion's service does not answer in a turn | as today: a warning `speaker-id did not answer`, the turn goes on without the voice |

**The run on the test HA (2026-11-27)** with a fake companion `speakfake` (it answered `/v1/ping` and `/v1/skills`):
registered with `speaker_id` (200, its address in the log, its token not), refused with a wrong one (400 naming both
fields); after the reload, with `speaker_id` in `mira.yaml`: `speaker recognition from mira.yaml` and
`a companion's speaker recognition not used … because="mira.yaml names one"`; started with a copy of `mira.yaml`
without it: `speaker recognition from a companion`, and a voice turn at the fake Show asked the companion's
`/speaker-id/api/match` with its token (the fake answered 404: a warning, the turn went on). Registration and token
removed afterwards.

### Cost

Nothing per turn beyond today's speaker recognition; two columns per companion; one read at the start, the one
already made for the companions' skills.

## Pairing a companion (decided 2026-11-29)

Status: decisions 45 to 48 by the maintainer 2026-11-29 (1A, 2A, 3A, 4A); 49 to 61 taken while writing and building,
to be confirmed. Steps 15 to 17 built 2026-11-29; step 18 (the run on the test HA) open. Asked for by the maintainer 2026-11-29 after a review ("make it secure and simple"). The companion's side:
mira-pro's `docs/spec/setup.md`, section E.

### Why

Decision 31 stays: a companion needs Home Assistant with an administrator's token, as Mira does. But with it the
token a companion registers with is worth as much as the owner's Home Assistant token, and today it is not treated so:

- It is **copied by hand**: the owner makes a partner token on Mira's page and pastes it into the companion's setup
  page. Whatever holds it later (the companion's page, its settings, a clipboard) holds the house.
- **Deleting it withdraws nothing**: the registration it made stays, with its skills, its MCP servers and its
  speaker recognition, and the owner has no way to remove it.
- **Any partner token may take over a companion's name** (decision 6): the newest registration wins, with the
  speaker recognition of that name.
- A companion's skill is on without the owner (decision 28), **also one that starts a program** in Mira's container
  (an MCP server with `transport: stdio`).
- The specs **contradict** decision 31: [Access tokens](access-tokens.md), decision 23, and the departures above say a
  partner token reaches nothing of Home Assistant.

And it is not simple: the owner makes a token on one page, copies it, pastes it on another (mira-pro's setup step 3,
whose decision 1 already named "a consent in Home Assistant that makes it without copying" as the later way).

### The concept it hangs on

- **The pairing of the integration** ([Setup](setup.md), section 2): the service hands its token to the one Home
  Assistant that completes the setup; nobody types a token. Here the other way round: Mira hands a token to a
  companion, and the consent is a click of a Home Assistant admin on Mira's page, behind Home Assistant's sign-in.
- **The registration and its check** (decisions 6 and 26): the companion names its address and its own token, Mira
  calls `GET <url>/v1/ping` with it before she keeps anything.
- **Access tokens** ([Access tokens](access-tokens.md)): a random value, only its hash kept, a kind, a name; deleting
  it is the withdrawal.

Departures, each with its reason:

- **A new kind of access token, `companion`** (decision 49): made only by a pairing, bound to one companion's name, with
  the calls a companion needs. The partner token goes back to what decision 23 of the access tokens says (who it is,
  the state).
- **Mira calls the companion to hand over its token** (decision 53): a push, not a long wait of the companion's request
  and not polling; Mira already calls a companion with its token (the ping, its skills).

### Decided (2026-11-29, by the maintainer)

| # | Question | Decision |
|---|---|---|
| 45 | How the owner learns of a pairing request | A card on Mira's page (Setup → Connections) and a notification in Home Assistant ("Mira Pro möchte sich mit Mira verbinden" with the link to Mira's panel), gone when answered (A). Not chosen: the card only |
| 46 | Partner tokens made by hand on the page | The section "Zugangs-Tokens" makes none any more: mira-pro was their only user, and the state it asks comes with the companion token (A). Tokens made before stay listed and deletable. Not chosen: keeping it for a program that only reads who it is and the state |
| 47 | A companion registered with a partner token today | A clean cut: the partner token may register no longer; the companion's next registration gets 403 and its setup asks to pair once (A; only test and own installations run one). Not chosen: both ways for one release |
| 48 | A companion's skill that starts a program (`mcp` with `transport: stdio`, or `program`) | Refused: a companion's skill names an MCP server over HTTP only, at the companion; the skill does not load, with its problem (A; mira-pro's skills already do so). Not chosen: allowed after a second click of the owner |

### Taken while writing (2026-11-29, to be confirmed)

| # | Question | Decision | Why |
|---|---|---|---|
| 49 | The companion token | Kind `companion` in `access_tokens`, made by Mira when the owner allows a pairing, bound to the companion's name (the row in `companions` names the token's id). Only its hash kept, as every access token. It may call `GET /v1/whoami`, `GET /v1/status`, `PUT` and `DELETE /v1/companions/{its name}`, `POST /v1/skills/reload` and `POST /v1/complete`; anything else 403, before any handler, and kept in the partner activity as a partner token's calls | The calls of decisions 5 and 16, for the one companion that was allowed; a name cannot be taken by another token |
| 50 | The pairing request | `POST /v1/companions/requests`, **without a token**, body `{"name", "title", "url", "token"}` (the fields of a registration, decision 6). Mira checks them as a registration's, calls `GET <url>/v1/ping` with the token (decision 26), and keeps the request in memory only. Answer `202 {"code": "<4 digits>", "expires": "<time>"}`; `422` when the ping fails, `400` per field | Only a companion Mira reaches shows up; nothing is written before the owner says yes |
| 51 | The code | Four random digits, made by Mira, shown by the companion on its page and by Mira on the card; the owner compares them | The owner sees that the request on Mira's page is the one of the companion in front of them, not one of another device in the network |
| 52 | Bounds of requests | At most 5 open at once (a sixth: `429`), each 15 minutes (Mira's clock); a new request with the same `url` replaces the old one. A restart of Mira drops them | Nothing to keep; a request is answered in minutes, and the companion can ask anew |
| 53 | Allowing | The card shows title, address, code, and "ersetzt die bisherige Verbindung" when a companion of that name is paired. "Erlauben" (`POST /v1/ui/companions/requests/{id}/allow`, admins only, as the page's other routes): Mira makes the companion token, keeps the registration (as decision 6, with the request's fields) and calls `POST <url>/v1/paired` with `Authorization: Bearer <the request's token>` (the companion's own token of decision 50, which Mira's ping used; not the companion token it gets) and the body `{"token": "<companion token>"}`, once, at most 5 s. On `2xx` the request is done; a companion paired before under that name loses its token and its registration | The owner's click behind Home Assistant's sign-in is the consent; the companion learns of it by a signal, not by asking |
| 54 | Declining | "Ablehnen" (`POST /v1/ui/companions/requests/{id}/decline`) drops the request; nothing is called | The companion sees no answer and its page says so after its own bound (mira-pro's setup, decision 18) |
| 55 | After pairing | The companion registers as today, at every start, with the companion token (`PUT /v1/companions/{name}`, decisions 6, 26, 31); its answer brings Home Assistant as today | One way to register; a new Home Assistant token reaches the companion as before |
| 56 | Disconnecting | The section "Zugangs-Tokens" lists a companion token as its companion (its title, "Begleit-Service, verbunden <date>") with "Trennen" instead of "Löschen"; it deletes the token (`DELETE /v1/ui/tokens/{id}`, admins only), and its registration goes in the same transaction: its tab goes, its skills go at Mira's next start. A companion that removes its own registration (`DELETE /v1/companions/{name}`) loses its token too. Changed while building: no second list and no route of its own (the page's rule: no duplicates) | Deleting is the withdrawal, of everything it brought |
| 57 | A companion's name | Belongs to the companion token it was paired with. `PUT /v1/companions/{other name}` with it: 403. Another companion takes it over only by a new pairing the owner allows (decision 53) | The newest registration no longer wins by itself (changes decision 6) |
| 58 | The notification (with 45 A) | A persistent notification in Home Assistant (`persistent_notification.create`, id `mira_pairing_<id>`), dismissed when the request is allowed, declined or expires; the card is the place to answer | The owner's next click, in Home Assistant where they are |
| 59 | The pairing request's route and the setup mode | There only while Mira's full service runs (a route of its interface); in setup mode or a limited start the route is not there (`404`, as every route of the full service then). Changed while building: not a `503` of its own | A companion needs Mira's Home Assistant; there is none to hand yet |
| 60 | Its trace | Log lines `companion pairing requested` (name, URL, never a token), `… allowed` / `… declined` (by which Home Assistant user), `… expired`, `companion disconnected`; the partner activity keeps the companion token's calls as a partner token's | The owner sees who allowed what |
| 61 | A deleted partner or companion token | Refused by the access check itself with `401` `this token is no longer valid`, never passed on: a bearer with the prefix of a partner token (`mira_p_`) or a companion token (`mira_c_`) that Mira does not know. Taken while building | A disconnected companion learns it from its next call (mira-pro's setup opens step 3); before, a deleted token was passed on and refused by each handler as it liked (`403` at a registration) |
| 62 | A restart while a call is on its way (2026-12-01, found in the run on the test HA) | A restart that Mira's interface asks for while the full service runs (reloading the skills, the page's "Neu starten", a restore, a pairing of Home Assistant) goes as a stop: the HTTP server takes no new connection and lets the requests on their way finish, then the turns and the store close, then Mira starts anew. The bound is the stop's (3 s for the requests, 10 s for the turns), a safety net only. Before, the restart replaced the process at once (`exec`): mira-pro asked for the reload right after the hand-over, and the owner's "Erlauben" lost its answer and its notification stayed | The caller of a restart is one of several; the others finish (Endings) |

### What it does

1. **The request** (decision 50): the companion sends its name, title, address and own token. Mira checks the fields,
   pings the address, keeps the request in memory and answers the code. With 45 A she creates the notification.
2. **The card** (decision 53): Mira's page lists the open requests (`GET /v1/ui/companions/requests`, admins only) on
   Setup → Connections, with title, address and code.
3. **Allowing**: Mira makes the companion token, keeps the registration, hands the token to the companion by
   `POST <url>/v1/paired`, removes the request and the notification.
4. **From there** as today: the companion registers at each start with its token, gets Home Assistant, its tab and its
   skills (decisions 22 to 31).
5. **Disconnecting** (decision 56): token and registration go together.

### When something fails

| Fails | Who learns of it |
|---|---|
| A field of the request is wrong | the companion: `400` per field; Mira's log with the name |
| Mira cannot reach the companion's address | the companion: `422` with Mira's error (as decision 26); Mira's log `companion not reached` |
| Too many open requests | the companion: `429` `too many pairing requests; try again in a few minutes`; a log line |
| Mira is in setup mode or limited | the companion: `404` (decision 59) |
| The request expired or Mira restarted before the click | the owner: the card is gone, "Erlauben" on a stale page answers `404` and the page says "Die Anfrage ist abgelaufen; starte sie in Mira Pro neu"; the companion: no answer, its page says so after its bound |
| The hand-over (`POST <url>/v1/paired`) fails | the owner: the card stays with "Mira Pro antwortet nicht: <error>" and "Erlauben" can be clicked again; the token made is deleted at once (nothing half paired); Mira's log with the URL and the error. Not retried by Mira: the owner's next click is the retry |
| The notification cannot be made | Mira's log line; the card is there all the same |
| A companion token calls something else | `403` (decision 49), kept in the partner activity |
| A disconnected companion registers | `401` `this token is no longer valid` (decision 61); the companion's setup opens for a new pairing (mira-pro's setup, decision 20) |

### Cost

- A request: one ping to the companion; in memory until answered (at most 5).
- Allowing: one token, one row, one call to the companion, one notification made and dismissed.
- Nothing per turn; nothing grows while Mira runs.

### Steps of this part

**15.** The companion token and the pairing (decisions 49 to 57, 59 to 61; with 47 A the partner token's registration
removed, with 48 A the companion's programs refused). BS-34 to BS-45. **16.** The notification (decisions 45, 58).
BS-46. **17.** The page: the card, the companion tokens with "Trennen" (with 46 A the section without "Neues Token
anlegen"). BS-47. **18.** The run on the test HA with mira-pro: paired from its setup page, a restart of both,
disconnected, paired anew. **19.** A restart lets the calls on their way finish (decision 62). BS-48.

Built: steps 15 to 17 (2026-11-29, branch `companion-pairing`), step 19 (2026-12-01). Step 18 run 2026-12-01.

**The run on the test HA (2026-11-29 and 2026-12-01)** with mira-pro from its branch in Test-Pro's place: the request
from mira-pro's setup page showed the code there and on the card, its notification in Home Assistant came; a form post
and a foreign `Origin` were refused by mira-pro. The first run (2026-11-29) found the order: mira-pro asked for the
reload right after `POST /v1/paired`, Mira's restart cut the owner's "Erlauben" (no answer) and left the notification;
the registration after it was not tried again; mira-pro asked to reload before it was paired (`401`). Fixed by decision
62 here and mira-pro's setup decisions 23 and 24. The second run (2026-12-01): "Erlauben" answered at once, mira-pro
registered, then asked for the reload, Mira let the calls on their way finish and restarted, loaded mira-pro's two
skills, and the notification was gone; a restart of mira-pro registered it again without a reload, a restart of Mira
loaded its skills from the kept registration; "Trennen" deleted token and registration, mira-pro learnt it at its next
round of the watch (`401`, within its minute) and opened step 3; a new pairing held. What it showed besides: the log line
`companion disconnected` (decision 60) was missing; added.

## What it does

1. **Registering** (decision 6): a companion calls `PUT /v1/companions/{name}` with its partner token; Mira checks the
   fields, keeps the registration and logs `companion registered` with name and URL (never the token).
2. **The tab** (decision 8): Mira's page asks `GET /v1/ui/companions` at its start; each companion becomes a tab for
   admins. The tab holds an iframe of the companion's page through Mira.
3. **Passing on** (decision 7): Mira serves the companion's page files and passes its data calls on with the
   companion's token, the caller's dropped.
4. **Reloading** (decision 10): `POST /v1/skills/reload` answers 202 and restarts Mira. The answer goes out with its
   length and flushed before the restart: a chunked answer lost its end to the restart (seen on the test HA). The
   restart goes as a stop, the other calls on their way finish first (decision 62).

## When something fails

| Fails | Who learns of it |
|---|---|
| A field of a registration is wrong | 400 with the field and why; a log line with the name |
| A name taken over by another token | Kept (decision 6); a log line `a companion's name taken over by another token` with the name, the new token's name and the old token's id |
| The companion cannot be reached when its page is used | 502 `companion <name> cannot be reached`; a log line with the name, the URL and the error; the tab shows it |
| The companion answers 401 (Mira's stored token is no longer its) | 502 `companion <name> refuses Mira's token`; a log line; the companion registers anew at its next start |
| A non-admin calls a companion's path | 403 (Mira's page's rule; the integration does not pass it for non-admins) |
| Reloading cannot restart | A log line `cannot restart` with the error, as for the page's restart |

## Cost

- One registration per start of a companion; one row per companion.
- Loading a companion's tab: its files and its calls, each through Home Assistant and Mira to the companion; nothing
  while it is closed.
- A reload is a restart of Mira (seconds without her).

## Steps

1. **Registering**: the table, `PUT`/`DELETE /v1/companions/{name}`, the partner token's two new calls.
2. **Passing on and the tab**: `/ui/companion/…`, `/v1/ui/companion/…`, `GET /v1/ui/companions`, the tab.
3. **The integration**: `PAGE_FILES` and the proxy.
4. **Reloading**: `POST /v1/skills/reload`.
5. **The run on the test HA** with a companion: registered, its tab in the panel, its page loading and saving, a reload.
6. **A companion asks one of Mira's models** (decisions 13 to 20): `POST /v1/complete`. BS-09 to BS-12. Built
   2026-11-24.
7. **A registration wakes the companion's MCP servers** (decision 21). BS-13.
8. **A companion's skills from the companion** (decisions 22 to 25, 27): decided 2026-11-24. BS-14 to BS-17.
9. **The check at registration** (decision 26): decided 2026-11-24. BS-18, BS-19.
10. **A companion's skills on its own tab** (decisions 28, 29, 32 to 34): `tier`, `skills_page`, the tab. BS-20 to
    BS-24. Built 2026-11-24.
11. **Groups** (decisions 30, 35): `category` on the tab "Skills". BS-25, BS-26. Built 2026-11-24.
12. **Home Assistant for the companion** (decisions 31, 36): the registration's answer. BS-27. Built 2026-11-24.
13. **The integration names a caller's address** (decisions 37 to 39): `GET /api/mira/caller`. BS-28, BS-29, in
    pytest. Built 2026-11-27.
14. **A companion offers speaker recognition** (decisions 40 to 44): `speaker_id` in the registration. BS-30 to
    BS-33. Built 2026-11-27.

Built: steps 1 to 4 and 8 to 12 (2026-11-24). BS-07 (a non-admin through the integration) has no coded test yet.

**The run on the test HA (2026-11-24)** with mira-pro as the companion `pro`: it registered with its partner token
(again 5 s later when Mira restarted under it); the tab Pro is in Setup in the panel; its page loads through
`/api/mira/panel/ui/companion/pro/` and reads and saves through `/api/mira/proxy/v1/ui/companion/pro/…`; a reload
restarted Mira, who then read mira-pro's skill folder and connected its MCP server; in a conversation she called its
tool. What it showed: the restart's answer lost its end (fixed, above), and calls arriving during a restart fail with a
lost connection (the companion tries again).
