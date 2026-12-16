# Usage reports – spec

Status 2026-12-16: draft; decisions 1 to 5 by the maintainer, 6 to 19 taken while writing and confirmed by the maintainer the same day.
Nothing built. Scenarios: [usage-reports.feature](usage-reports.feature). The receiving side, Mira Cloud, has its own
spec in the closed repository `mira-partner` (`docs/spec/usage.md`); the report's format below is the interface
between the two.

## Goal

The maintainer wants to know how Mira is used in the field: how many houses run her, how many turns a day they have,
which versions and which skills are on. Each house sends, **only when its owner has agreed**, one small **usage
report** a day to Mira Cloud: counts of the past day, no texts, no names, no Home Assistant ids. Houses are told
apart by a random **usage id** that belongs to nothing else ([Glossary](../glossary.md), Usage reports).

The report is pseudonymous, not anonymous: the usage id tells one house's days apart from another's. The texts for
users say so, and the owner can withdraw at any time; the id is then deleted here and at Mira Cloud.

## The building blocks it hangs on

- **The diagnostics file** ([Diagnostics](diagnostics.md)): it already outlines the configuration without personal
  data (versions, models, shipped skills by name, the user's own skills counted; `diag.SkillsOf`). The report takes
  that outline's parts, not a second way to read them.
- **The conversation engine** (`conversation.Engine.Handle`): every turn passes it once, with its channel and its
  asking device; the counting hangs there.
- **`internal/retry`** ([Retries](retry.md)) for sending, **`internal/clock`** for the daily moment and every wait.
- **`mira.yaml` as the one truth**: the owner's answer is a setting the page writes.

Departure: this is the first call of Mira's open part to a server of the vendor. It goes out only after the owner's
yes, carries nothing but the report, and needs no account, key or token.

## Decided (2026-12-16, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | Where the owner agrees | A switch on Mira's page that shows what is sent, plus a question asked once while setting up. Off until the owner says yes (choice 1A) |
| 2 | How houses are told apart | A random id of Mira's own; withdrawing deletes it, agreeing again makes a new one. Not chosen: Home Assistant's id of the installation (it can be linked to other data) (choice 2A) |
| 3 | Skills | Skills of Mira's catalog by name, the user's own skills only counted (choice 3A) |
| 4 | Where the reports go | Mira Cloud, in a table of their own with no link to accounts or installations (choice 4A) |
| 5 | How fine | One report a day with the day's counts; never single events (choice 5A) |

## Decided while writing (2026-12-16, confirmed by the maintainer)

| # | Question | Decision |
|---|---|---|
| 6 | The term | **usage report** / **usage id** (Nutzungsbericht / Nutzungs-ID). "telemetry" stays what it is in the code: the log and OpenTelemetry (`internal/telemetry`, `telemetry:` in `mira.yaml`) |
| 7 | The question "while setting up" | A **card on the start page of Mira's page** for admins, until it is answered: two buttons, "Ja, teilen" and "Nein". Shown right after setup, since the setup ends on Mira's page, and to houses that were set up before this version. Not chosen: a checkbox in the integration's setup dialog (an interface change of both sides, and houses set up before would never be asked) |
| 8 | The setting | `usage_reports.send` in `mira.yaml`: absent = not asked yet (the card shows), `true` = agreed, `false` = declined or withdrawn. The card and the switch write it; there is no second place |
| 9 | The usage id | 16 random bytes (`crypto/rand`), written as 26 characters of base32 (lowercase, no padding); kept in `kv` as `usage.id`. Made when `send` turns `true`, deleted when it turns `false`. Not Mira's `instance_id` (Home Assistant knows that one) and nothing Mira Cloud knows from a license |
| 10 | What is counted | While `send` is `true` only: per local day, the turns by where they come from (`satellite`, `app`: a companion app, `browser`: a voice turn without an asking device, `telegram`), the turns that ended in an error, and each turn's duration in five ranges. Background runs, jobs and agents are no turns and are not counted |
| 11 | Skills from a skill source | Named like the shipped ones: their names are the vendor's, not the user's. The user's own skills are counted |
| 12 | Counts as they are | The number of satellites, persons and characters is sent as a number, as the diagnostics file does; no ranges |
| 13 | When it is sent | Once a day at a minute fixed per usage id between 01:00 and 05:00 local time (the id's first bytes pick it, so the houses do not all come at once): every finished day not sent yet, oldest first, one request per day. Days older than 7 are dropped |
| 14 | What retries | A lost connection, a timeout, 429 (its `Retry-After` kept) and 5xx: again after 1 minute, doubling up to 1 hour, until the next day's moment, which takes the day along. Any other answer (400, 404, 413, other 4xx) is fatal for that day: it is dropped |
| 15 | Withdrawing | Counting stops at once; the counts and the id are deleted; the old id goes into `kv` as `usage.forget` and Mira sends `DELETE /v1/usage/<id>` to Mira Cloud (retried as decision 14, also after a restart, for at most 7 days) |
| 16 | What the page shows | Beside the switch: when the last report went out, and the report as it would go out now (today's counts so far), as readable JSON. Decision 1's "shows what is sent" |
| 17 | The address | `https://cloud.mira-assist.com/v1/usage`, fixed in the code. `usage_reports.url` in `mira.yaml` replaces it, only for the test stack; it is not on the page and not in the guide |
| 18 | What the request carries | The report as JSON, `User-Agent: Mira/<version>`; no token, no cookie, no other header of Mira's. Mira Cloud keeps no IP address (its spec) |
| 19 | Errors shown to the user | None: a report that does not go out costs the user nothing. Every failure is a log line (and so in the diagnostics' ring); no repair, no sentence |

## What it does

### Asking

On the start page of Mira's page, while `usage_reports.send` is absent and the signed-in user is an admin, a card
"Nutzungsstatistik" says (German; English likewise):

> Darf Mira einmal am Tag ein paar Zahlen an den Entwickler schicken? Zum Beispiel, wie viele Gespräche es gab,
> welche Version läuft und welche Skills an sind. Nie, was gesagt wurde, und keine Namen. Damit die Tage deines
> Zuhauses zusammengehören, tragen die Zahlen eine zufällige Kennung. Du kannst es jederzeit unter Einstellungen
> wieder ausschalten. [Was genau gesendet wird]

Not "anonym": the random id makes the report pseudonymous, and the text says so in plain words. The buttons write
`usage_reports.send` (`PUT /v1/ui/usage`, admins only) and the card goes. Users who are not admins never see it.

### The switch

In the card "Einstellungen" of the start page: "Nutzungsstatistik teilen" (on/off), and below it, folded, "Was
gesendet wird": the time of the last report sent (or "noch keiner") and the report as it would go out now.
`GET /v1/ui/usage` gives `{send, last_sent, report}`. Switching it writes `usage_reports.send` as the card does.

Switching on: a new usage id, counting starts with the next turn. Switching off: decision 15.

### Counting

After `Engine.Handle` returns (also with an error), while `send` is `true`, one upsert per count into the table
`usage_counts` (`day` = the local date of the turn's start by the clock, `name`, `count`):

- `turns.satellite`, `turns.app`, `turns.browser` or `turns.telegram`: the asking device is a satellite
  (`Snapshot.SatelliteDevices`), another asking device (a companion app), none, or the channel is Telegram;
- `failed`: `Handle` returned an error;
- `ms.lt1000`, `ms.lt2000`, `ms.lt4000`, `ms.lt8000`, `ms.more`: from the start of `Handle` to its return.

A write that fails is a warning (`usage count not kept`, the day, the error) and the turn goes on; it never delays the
answer: the counting runs after the answer is handed back.

### The report

Built from the day's counts and the configuration at the time it is sent; the same builder gives the page's preview.

```json
{
  "schema": 1,
  "id": "k3q7m2v9x4b8n5c1t6r0w2y8za",
  "day": "2026-12-15",
  "mira": "0.48.0",
  "integration": "0.42.0",
  "ha": "2026.12.1",
  "music_assistant": "2.7.3",
  "install": "app",
  "os": "linux/amd64",
  "language": "de",
  "country": "DE",
  "turns": {"satellite": 41, "app": 3, "browser": 2, "telegram": 5},
  "failed": 1,
  "ms": {"lt1000": 4, "lt2000": 18, "lt4000": 22, "lt8000": 6, "more": 1},
  "models": [{"name": "main", "privacy": "cloud", "model": "gemini-3-flash"}],
  "skills": {"shipped": ["briefing", "wecker"], "source": ["x"], "own": 2},
  "satellites": 4, "persons": 2, "characters": 1,
  "companions": ["pro"]
}
```

- `schema`: the report's version. A new field is optional for both sides ([Versions](versions.md)); a field that
  changes its meaning raises `schema`.
- `mira`, `integration` (as last seen, `null` before the integration reported), `ha`, `music_assistant` (`null`
  without it): as the diagnostics file reads them.
- `install`: `app` when the service runs as the HA app (`SUPERVISOR_TOKEN` set), else `container`.
- `language`, `country`: Home Assistant's server language and country.
- `models`: the configured models as the diagnostics file outlines them, without the context size.
- `skills`: `diag.SkillsOf` for the skills that are on; `source` names the skills from a skill source (decision 11).
- `satellites`, `persons`, `characters`, `companions`: as in the diagnostics file.
- Never: names, rooms, entity or device ids, addresses, texts, tokens, the time of a turn.

### Sending

A timer to the day's moment (decision 13), set at start and after each send. At the moment: for every day in
`usage_counts` before today, oldest first, `POST <url>` with its report; on `2xx` the day's rows are deleted and
`kv` `usage.last` gets the time. A day with no turns at all is sent too (zero counts tell that the house runs). At
start, when today's moment has passed and an earlier day is waiting, it sends at once.

### Withdrawing

`send` becomes `false`: the rows of `usage_counts` and `usage.id` are deleted in one transaction, `usage.forget` is
written with the old id, and `DELETE <url>/<id>` is sent. `2xx` or `404` deletes `usage.forget`. Agreeing again later
makes a new id; a waiting `usage.forget` is still sent.

## Errors

| Where | What fails | What happens | Who learns of it |
|---|---|---|---|
| Counting | the upsert fails | the turn is not counted; the turn goes on | log warning `usage count not kept` with the day and the error |
| Sending | no connection, timeout, 429, 5xx | tried again (decision 14) until the next moment | log info per try `usage report not sent, retrying` with the day, the status or error, the next try |
| Sending | 400, 404, 413, other 4xx | the day is dropped | log warning `usage report refused` with the day, the status and the answer's start (200 characters) |
| Sending | a day older than 7 days | dropped without sending | log info `usage report too old, dropped` with the day |
| Report | a part cannot be read (the database, the configuration) | the day waits for the next moment; after 7 days it is dropped | log warning `usage report not built` with the part and the error |
| Usage id | `crypto/rand` fails | `send` stays as it was; the page says it could not be switched on | the admin on the page; log error with the error |
| Setting | `mira.yaml` cannot be written | nothing changes; the page says so | the admin on the page (as every setting) |
| Withdrawing | `DELETE` fails | retried (decision 15) for at most 7 days, then given up | log info per try; log warning `usage id not forgotten at Mira Cloud` with the id when given up |
| Config | `usage_reports.url` is no valid https URL | the service starts, sends nothing | log error at the start naming the value; a problem in the status (repair "Nutzungsstatistik: Adresse ungültig") |

## What it costs

- Per turn, while on: one upsert of two or three rows in `usage_counts`, after the answer; nothing the turn waits for.
- Per day: one HTTPS request of about 1 KB (up to 7 after a pause), one read of the counts and the configuration.
- Rows: about 10 per day, at most 8 days kept; `kv`: `usage.id`, `usage.last`, at most `usage.forget`.
- Nothing grows with the number of devices or skills beyond the report's lists.

## The interfaces

- **Integration ↔ service**: unchanged.
- **Service → Mira Cloud**: new: `POST /v1/usage` with the report, `DELETE /v1/usage/<id>`. Mira Cloud answers
  `204`; `400` for a report it cannot take (its spec names why), `413` when too large, `429` with `Retry-After`.
- **The model**: nothing it reads changes.

## Tests

- Unit (Go): counting per source and duration with a fake clock across midnight; the report from fixed counts and a
  fixed configuration (golden JSON, and that no name, id or address of the test configuration is in it); the moment
  from the id; sending against an `httptest` server that answers in turn 503, 429 with `Retry-After`, 400 and 204,
  with the clock moved by the waits; withdrawing with a failing and then a succeeding `DELETE`; the card's states.
- The format is checked on both sides with the same example report (this spec's JSON, kept as
  `internal/usage/testdata/report.json`; Mira Cloud's test keeps a copy and says where it came from).
- No e2e test on the test HA: nothing here needs Home Assistant beyond what the diagnostics file reads, which its
  tests cover. A run against the test cloud (`usage_reports.url`) is the maintainer's, once, before the release.

## Steps

1. **Counting and the report** (service): `usage_reports` in the configuration, the table `usage_counts` (migration,
   [Database](../database.md)), `kv` keys `usage.id`, `usage.last`, `usage.forget` described there; counting after
   `Handle`; the report's builder. UR-01 to UR-05.
2. **Sending and withdrawing**: the daily moment, the retries, the days kept, `DELETE` on withdrawing. UR-06 to UR-10.
3. **The page**: the card on the start page, the switch with "Was gesendet wird", `GET`/`PUT /v1/ui/usage`; texts in
   German and English. UR-11 and UR-12.
4. **Documents**: the guide (both languages) with a section "Nutzungsstatistik" (what is sent, the random id, how to
   withdraw), `mira.example.yaml`, DOCS.md of the HA app, SECURITY. Left for the maintainer: the privacy text on the
   homepage, which names Mira Cloud as the receiver, the fields, the keeping time and how to have data deleted.
