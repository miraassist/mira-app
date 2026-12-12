# Diagnostics – spec

Status 2026-12-01: built, steps 1 to 4; run on the test HA (the file from the service and from Home Assistant's
"Download diagnostics", the tab's parts). 2026-12-09: step 5 (the log in a file) built. Scenarios:
[diagnostics.feature](diagnostics.feature).

## Goal

When something does not work ("this morning no report came"), a user can see why without a terminal, and can send
what a developer needs to reproduce it. Two parts:

- **The view "Diagnose"** on Mira's page: read-only views of what Mira keeps and did, for the household's admin.
- **The diagnostics file**: one JSON file with versions, configuration in outline, problems, the recent runs and the
  warnings and errors, without personal data, to attach to an issue or a mail.

Seen 2026-12-01: a skill's job sent nothing; the reason could only be looked for in the database and the container's
log, and the job's run was not stored at all ([Agents](agents.md), decided 49 since).

## The building blocks it hangs on

- **The run view** ([Agents](agents.md), Run view): the stored runs with their steps, on Mira's page. The view
  "Diagnose" links to it instead of showing runs again.
- **Home Assistant's diagnostics**: every integration can offer "Download diagnostics" (Settings → Devices & services
  → the integration → ⋮), a JSON file with Home Assistant's version, the installed custom integrations and what the
  integration adds (`async_get_config_entry_diagnostics`). Users know it from other integrations' issues. The
  integration adds the service's file to it; nothing of it is rebuilt.
- **Mira's status** ([Problems and repairs](repairs.md), `GET /v1/status`): the version and the problems the integration shows as repairs.

## Decided (2026-12-01, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | What the view shows | A tab "Diagnose" (under Help, admins only), read-only: the warnings and errors since Mira's start, the last result of every scheduled job, open threads, waiting messages and announcements, the task log (the recent assessments); each with a link to its run where there is one (choice 2A). Not chosen: only extending the existing views; a browser over all tables |
| 2 | Where the file comes from | Home Assistant's "Download diagnostics" on the integration Mira, which fetches the service's part; and a button on the tab "Diagnose" that downloads the service's part alone (choice 3A) |
| 3 | What the file holds | Versions (service, integration, Home Assistant, Music Assistant), the configuration in outline without secrets and names, the open problems, the runs of the last 3 days without their texts, the warnings and errors of the last 24 hours (choice 4) |
| 4 | How log lines lose personal data | Only the message and a list of safe fields; in the error text addresses, host names, URLs, e-mail addresses, person names and entity ids are replaced (choice 5A). Not chosen: whole lines cleaned by patterns; only counts |
| 5 | Does the user see it first | Yes: it is a readable JSON file the user attaches himself (choice 6A); no preview on the page |

Taken while specifying (2026-12-01), to be confirmed by the maintainer:

| # | Question | Decision |
|---|---|---|
| 6 | Where the warnings and errors are kept | In memory: every log record of level warning or error also goes into a ring of the last 500, since Mira's start. A restart empties it; the file names the start. Not chosen: a table in the database (writes on every warning, and the log of the container has them anyway) |
| 7 | How much the view shows | Each part newest first, at most 100 rows; a part with more says "and N more" |
| 8 | Names on the page | The page shows the household's own data as it is (names, rooms, texts): it is for the household's admin, as the run view. Only the file is cleaned |
| 9 | A part that cannot be read | It is left out of the file with its error (`{"error": "…"}` in its place); the rest is still written. On the page the part says what failed |

Decided 2026-12-09 (the maintainer, choice 1A):

| # | Question | Decision |
|---|---|---|
| 10 | Where the whole log is kept | Where the service runs in a container, its log lives as long as the container: an update that makes a new one loses the log of before, and with it the evidence a later evaluation needs. `telemetry.log_file` names a file the service also writes every log line to, as on standard error, appended. Without it nothing changes. Rotating it is the host's (logrotate with `copytruncate`): the service keeps the file open and writes at its end, so a file emptied under it goes on from its start. Not chosen: Docker's journald driver (the log in the journal, no file); a job on the host that copies `docker logs` (lines twice or lost) |

## What it does

### The tab "Diagnose"

Under Help, beside the guide; for admins only, like the run view. The card Help on the start page links to it
after the guide's chapters (2026-12-01, the maintainer: inside the guide the tab is out of sight once the page is
scrolled). Each part is a card; the tab reads them once when
opened and on "Aktualisieren".

1. **Mira**: version, started at, the integration's version as last seen, Home Assistant's version; the open
   problems (the repairs) with their text.
2. **Warnings and errors since the start**: time, level, component, message, the fields of the line; newest first.
   A line with a `call_id` links to that run in the run view.
3. **Scheduled jobs**: per job its skill, name, last start, how long, result (`done` with the text, `nothing`,
   `failed` with the error), next start; the run of that start in the run view.
4. **Open threads**: type, owner, state, fields filled, last change.
5. **Waiting messages and announcements**: kind, importance, to whom, since when, expires.
6. **Task log** ("Protokoll der Aufgaben"): the recent assessments of all tasks: time, the task, the result ("nichts gemeldet" when it said nothing; yes or no for a decision).

What it costs: one request per part when the tab opens (each one query of the database, bounded by 100 rows; the
warnings from memory). Nothing grows but with the rows shown.

### The diagnostics file

`GET /v1/diagnostics` (the integration's token) and `GET /v1/ui/diagnostics` (the page) give the same JSON:

```json
{
  "mira": {"version": "0.45.0", "min_integration": "0.40.0", "started": "2026-12-01T07:12:03Z", "go": "go1.27.3",
           "os": "linux/amd64", "language": "de", "time_zone": "Europe/Berlin"},
  "config": {
    "models": [{"name": "main", "privacy": "cloud", "model": "gemini-3-flash", "context_tokens": 1048576}],
    "skills": {"shipped": ["briefing", "wecker", "x"], "own": 2},
    "jobs": 7, "persons": 2, "satellites": 4, "areas": 5, "characters": 1,
    "notifier": {"quiet_hours": true, "morning_trigger_areas": 2},
    "mcp_servers": 3, "companions": ["pro"], "speaker_id": true, "alarm_volume": 60
  },
  "problems": [{"kind": "remotedown", "skill": "recherche", "text": "… [host] …"}],
  "counts": {"threads_open": 1, "messages_waiting": 3, "tasks": 6, "alarms": 2, "timers": 0},
  "runs": [{"agent": "skill.task", "origin": "schedule", "skill": "x-recherche", "status": "done", "started": "…",
            "ms": 2627, "model": "main", "model_calls": 2, "tokens": 49539, "error": ""}],
  "log": [{"time": "…", "level": "WARN", "msg": "could not show waiting messages on the screen",
           "component": "notifier", "error": "… Not connected to [host] @ [address]! …"}],
  "log_dropped": 0
}
```

- **Versions**: the service's; the integration adds its own, Home Assistant adds its own and the custom
  integrations' to its file; Music Assistant's server version the integration reads from its device in Home
  Assistant (absent without Music Assistant).
- **Configuration in outline**: the models with their name, privacy, model name and context size, not their address
  or key; the shipped skills that are on by name, the user's own skills only counted (their names are the user's);
  counts of persons, satellites, areas, characters, jobs, MCP servers; which companions; switches. No names of
  persons, rooms, entities; no addresses, tokens, keys.
- **Problems**: kind and skill of each open problem; its text cleaned as below.
- **Runs**: of the last 3 days (as kept, [Agents](agents.md), decided 49), at most 200, newest first: agent, origin,
  the skill of a skill's job, status, start, duration, model, model calls, tokens, the error cleaned. Never the
  input, the steps or the output.
- **Log**: the warnings and errors of the last 24 hours from the ring (decision 6), at most 200, newest first: time,
  level, message, and only these fields: `component`, `skill`, `job`, `agent`, `call_id`, `status`, `attempt`, `ms`,
  `model`, `tool`, `kind`, `code`, `error`. `log_dropped` counts the lines beyond 200.
- **Cleaning** (decision 4), applied to every `error` and problem text: an IP address → `[address]`; a URL →
  `[url]`; a host name (with a dot and a known ending such as `.local`, `.box`, `.de`) → `[host]`; an e-mail address →
  `[email]`; the name of every person Mira knows (Home Assistant's persons, the names in `persons`, from 3 letters) →
  `[person]`; an entity id (`domain.object_id` of a Home Assistant domain) → `[entity]` with its domain kept
  (`light.[entity]`); an absolute path of two parts or more (`/home/…/skills`) → `[path]`. Square brackets, not angle brackets: JSON would write `<` as `\u003c`. The message of a log line is Mira's own
  fixed text and stays; the fields not listed are left out, so a text, a title or a name in another field never
  comes along.
- **The integration's part** ("Download diagnostics"): `{"integration": {"version", "min_service", "data", "options",
  "state"}, "music_assistant": "<version>", "service": <the service's file>}`. Of the entry's data and options only
  the names of the keys (built 2026-12-01: the options hold a character's text and names, which no redaction list
  knows in advance); Music Assistant's server version from its loaded entry, `null` without it.

What it costs: one request; the service reads the runs (one query, at most 200 rows), the ring, the configuration in
memory and the counts (one query each). Nothing is written.

## The log in a file

With `telemetry.log_file` set, the service opens the file at its start (its folder is made if missing) and writes
every line it logs to standard error to the file too, the same text, appended; the file is closed when the service
stops. A restart of the service opens it again and goes on at its end. The lines of the time before the service
reads its configuration (the start until `mira.yaml` is read, the setup mode) stay on standard error only.

What it costs: one write to the file per log line, beside the one to standard error. The file grows with the log
(on a household with a few dozen voice turns a day a few MB a day at `info`); rotating it is the host's.

## Errors

| Where | What fails | What happens | Who learns of it |
|---|---|---|---|
| File | a part cannot be read (the database) | that part is `{"error": "…"}`; the rest is written (decision 9) | the user, in the file; the log (the part, the error) |
| File | the service is not reachable or older than the endpoint (404) | the integration's part says `"service": {"error": "not reachable: …"}` or `"older than 0.45.0"`; the rest of Home Assistant's file is there | the user, in the file |
| View | a part cannot be read | that card says what failed; the others show | the admin on the page |
| Ring | more than 500 warnings since the start | the oldest go; the file and the view name how many went | the user, by the count |
| Log file | `telemetry.log_file` cannot be opened (no right, a folder that cannot be made) | the service runs and logs to standard error only | a warning naming the file and the error, at the start (also in the ring) |
| Log file | a write to it fails (the disk is full) | the line is on standard error all the same; the service goes on | nothing more: standard error has every line |

## The interface between the integration and the service

New, optional both ways ([Versions](versions.md)): an integration before this step has no diagnostics of its own; a
service before it answers 404, which the integration's file names as "older than 0.45.0". Neither side needs a
new minimum version.

## Steps

1. **The service**: the ring of warnings and errors (a log handler beside the output), the file
   (`GET /v1/diagnostics`, `GET /v1/ui/diagnostics`) with the cleaning; the parts the view reads
   (`GET /v1/ui/diagnose`). DG-01 to DG-06.
2. **The page**: the tab "Diagnose" under Help with its cards and the button "Diagnose herunterladen". DG-07.
3. **The integration**: `diagnostics.py` with its part and the service's file; Music Assistant's version. DG-08 and
   DG-09 (in the integration's repository).
4. **The guide** (both languages): where the view is, how to download the file and attach it; the issue template's
   field "Diagnostics" beside the log. Run on the test HA: a job that failed shows on the tab and in the file.
5. **The log in a file** (decision 10): `telemetry.log_file`, in `mira.example.yaml`. DG-10 and DG-11.
