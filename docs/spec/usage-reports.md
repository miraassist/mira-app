# Usage reports – spec

Status 2026-12-16: decisions 1 to 5 by the maintainer, 6 to 19 taken while writing and confirmed by the maintainer
the same day, 20 taken while building (to be confirmed), 21 and 22 by the maintainer. Steps 1 to 6 built, not released: `internal/usage`,
the hook `Counted` of the conversation engine, `cmd/mira/usage.go`, the page's card and switch. Scenarios:
[usage-reports.feature](usage-reports.feature). The receiving side, Mira Cloud, has its own spec in the closed
repository `mira-partner` ("Mira Cloud: usage reports"); the report's format below is the interface between the two.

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
| 9 | The usage id | 16 bytes, written as 26 characters of base32 (lowercase, no padding); kept in `kv` as `usage.id`. Since decision 22 the bytes are the start of the SHA-256 of the house's usage key, which is random. Made when `send` turns `true`, deleted when it turns `false`. Not Mira's `instance_id` (Home Assistant knows that one) and nothing Mira Cloud knows from a license |
| 10 | What is counted | While `send` is `true` only: per local day, the turns by where they come from (`satellite`, `app`: a companion app, `browser`: a voice turn without an asking device, `telegram`), the turns that ended in an error, and each turn's duration in five ranges. Background runs, jobs and agents are no turns and are not counted |
| 11 | Skills from a skill source | Named like the shipped ones: their names are the vendor's, not the user's. The user's own skills are counted |
| 12 | Counts as they are | The number of satellites, persons and characters is sent as a number, as the diagnostics file does; no ranges |
| 13 | When it is sent | Once a day at a minute fixed per usage id between 01:00 and 05:00 local time (the id's first bytes pick it, so the houses do not all come at once): every finished day not sent yet, oldest first, one request per day. Days older than 7 are dropped |
| 14 | What retries | A lost connection, a timeout, 429 (its `Retry-After` kept) and 5xx: again after 1 minute, doubling up to 1 hour, at most 25 tries (about a day); then the next day's moment takes the day along. Any other answer (400, 404, 413, other 4xx) is fatal for that day: it is dropped |
| 15 | Withdrawing | Counting stops at once; the counts, the id and the key are deleted; the old id and key go into `kv` as `usage.forget` and Mira sends `DELETE /v1/usage/<id>` to Mira Cloud (retried as decision 14, also after a restart, for at most 7 days) |
| 16 | What the page shows | Beside the switch: when the last report went out, and the report as it would go out now (today's counts so far), as readable JSON. Decision 1's "shows what is sent" |
| 17 | The address | `https://cloud.mira-assist.com/v1/usage`, fixed in the code. `usage_reports.url` in `mira.yaml` replaces it, only for the test stack; it is not on the page and not in the guide |
| 18 | What the request carries | The report as JSON, `User-Agent: Mira/<version>` and its signature (decision 22); no token, no cookie, no other header of Mira's. Mira Cloud keeps no IP address (its spec) |
| 19 | Errors shown to the user | None: a report that does not go out costs the user nothing. Every failure is a log line (and so in the diagnostics' ring); no repair, no sentence |

## Decided while building (2026-12-16, to be confirmed by the maintainer)

| # | Question | Decision |
|---|---|---|
| 20 | Where the switch is | On the tab **Diagnose** (Help → Diagnose), admins only: the start page has no card of settings for the house, and the tab already shows what Mira sends a developer (the diagnostics file). The card's text names the place |
| 21 | The integration's and Music Assistant's versions (the maintainer, 2026-12-16, choice A) | **In the report**, from the status call the integration makes every 60 seconds. The integration's version is the header `X-Mira-Integration` it already sends with every call ([Versions](versions.md), how the service learns the integration's version); Music Assistant's is new: the parameter `GET /v1/status?music_assistant=<version>`, only with Music Assistant loaded. Optional both ways: an older service ignores the parameter, an older integration sends none and the report says `null`. The service takes them only from the integration's own call, keeps the last ones in memory (a restart forgets them until the next status call) and takes a value only of at most 40 characters of letters, digits, `.`, `+` and `-`; another is left out with a log line. The parameter and the header are not part of the call's signature (it binds the path); they are what the integration says of itself, nothing that acts. Not chosen: a parameter for the integration's version too (the header is there already); a call of its own (a route for two strings) |
| 22 | Signed reports (the maintainer, 2026-12-16) | Every call to Mira Cloud is **signed**, so that a report copied from the page ("copy as cURL") and changed, or a captured call sent again, is refused, and nobody can change or delete another house's reports. When the owner agrees, Mira makes an **Ed25519 key** of the house's usage (kept in `kv` as `usage.key`, its 32-byte seed; never on the page or in a log); the **usage id is derived from its public key** (the first 16 bytes of its SHA-256, base32 as decision 9 says), so Mira Cloud checks that key and id belong together without keeping a key. The signature is a JWT in the header `X-Mira-Usage`, in the form of Mira's signed calls ([Rights and roles](permissions.md), the signed call): `alg` EdDSA, `typ` `mira-usage+jwt` (its own type: a usage JWT is no call to Mira, nor the other way round), `kid` and `jwk` with the public key; claims `sub` (the usage id), `iat`, `exp` (5 minutes later), `jti` (16 random bytes), `htm`, `htu` (method and path) and `bh` (the body's SHA-256). Five minutes, not the 60 seconds of a call to Mira: a house's clock may be off by a minute or two, and a refused report is lost for the day. Mira Cloud refuses an unsigned, wrong, expired or repeated JWT with 401, which Mira takes as fatal (decision 14). Withdrawing keeps the old key with the id to forget, to sign the `DELETE`. Not chosen: a fixed key in the code (the code is open); a registration with Mira Cloud first (a table and a call more, for the same) |

## What it does

### Asking

On the start page of Mira's page, while `usage_reports.send` is absent and the signed-in user is an admin, a card
"Nutzungsstatistik" says (German; English likewise):

> Darf Mira einmal am Tag ein paar Zahlen an den Entwickler schicken? Zum Beispiel, wie viele Gespräche es gab,
> welche Version läuft und welche Skills an sind. Nie, was gesagt wurde, und keine Namen. Damit die Tage deines
> Zuhauses zusammengehören, tragen die Zahlen eine zufällige Kennung. Du kannst es jederzeit unter Hilfe → Diagnose
> wieder ausschalten. [Was gesendet wird]

Not "anonym": the random id makes the report pseudonymous, and the text says so in plain words. "Was gesendet wird",
folded, shows the report's form (no id and no counts yet). The buttons write `usage_reports.send`
(`PUT /v1/ui/usage`, admins only) and the card goes. Users who are not admins never see it; the page's texts come in
German, English and Italian.

### The switch

On the tab Diagnose (decision 20), a card "Nutzungsstatistik" with a sentence on what is sent, the switch
"Nutzungsstatistik teilen" (on/off), and below it, folded, "Was gesendet wird": the time of the last report sent (or
"noch nichts") and the report as it would go out now. `GET /v1/ui/usage` (admins only) gives
`{asked, send, last_sent, report}`. Switching it writes `usage_reports.send` as the card does; it holds at once,
without a restart.

Switching on: a new usage id, counting starts with the next turn. Switching off: decision 15.

### Counting

At the end of `Engine.Handle` (also with an error), while `send` is `true`, one transaction of upserts into the table
`usage_counts` (`day` = the local date of the turn's start by the clock, `name`, `count`). A request that is no turn
(an empty text, an unknown channel) is not counted:

- `turns.satellite`, `turns.app`, `turns.browser` or `turns.telegram`: the asking device is a satellite
  (`Snapshot.SatelliteDevices`), another asking device (a companion app), none, or the channel is Telegram;
- `failed`: `Handle` returned an error (a model that failed or refused, a turn that could not be built); a turn its
  caller ended (the wake word, "Stopp") is no failure;
- `ms.lt1000`, `ms.lt2000`, `ms.lt4000`, `ms.lt8000`, `ms.more`: from the start of `Handle` to its return.

A write that fails is a warning (`usage count not kept`, the day, the error) and the turn goes on. The turn's caller
gets its answer after this one write (a few milliseconds of SQLite); a streamed answer is already spoken by then.

### The report

Built from the day's counts and the configuration at the time it is sent; the same builder gives the page's preview.

```json
{
  "schema": 1,
  "id": "k3q7m2v6x4b5n5c4t6r7w2y3za",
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
- `mira`: the service's version; `ha`: Home Assistant's version from `GET /api/config`, read once at the start with
  its country; `null` when it could not be read (that start's log has the warning).
- `integration`, `music_assistant`: as the integration last named them with its status call (decision 21); `null`
  before it did, with an older integration, and `music_assistant` without Music Assistant.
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

`send` becomes `false`: the rows of `usage_counts`, `usage.id` and `usage.key` are deleted in one transaction,
`usage.forget` is written with the old id and key, and `DELETE <url>/<id>` is sent, signed with that key. `2xx` or `404` deletes `usage.forget`. Agreeing again later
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
| Config | `usage_reports.url` is no http or https address | the service starts, counts, sends nothing | log error at the start naming the value; no repair: the setting is only for the test stack |

## What it costs

- Per turn, while on: one transaction of two or three upserts in `usage_counts` at the end of the turn.
- Per day: one HTTPS request of about 1 KB (up to 7 after a pause), one read of the counts and the configuration.
- Rows: about 10 per day, at most 8 days kept; `kv`: `usage.id`, `usage.last`, at most `usage.forget`.
- Nothing grows with the number of devices or skills beyond the report's lists.

## The interfaces

- **Integration → service**: `GET /v1/status` takes the optional parameter `music_assistant` and reads the header
  `X-Mira-Integration` the integration already sends (decision 21). New, optional both ways ([Versions](versions.md)); no minimum version is raised.
- **Service → Mira Cloud**: new: `POST /v1/usage` with the report, `DELETE /v1/usage/<id>`. Mira Cloud answers
  `204`; `400` for a report it cannot take (its spec names why), `413` when too large, `429` with `Retry-After`.
- **The model**: nothing it reads changes.

## Tests

- Unit (Go): counting per source and duration with a fake clock across midnight; the report from fixed counts and a
  fixed configuration (golden JSON, and that it has no field the spec does not name); the moment from the id; sending
  against an `httptest` server that answers in turn 503, 429 with `Retry-After`, 400 and 204, with the clock moved by
  the waits; withdrawing with a failing and then a succeeding `DELETE`; the engine's hook (a turn that answers, one
  whose model fails, a request that is no turn); the page's routes and rights.
- The format is checked on both sides with the same example report (this spec's JSON, kept as
  `internal/usage/testdata/report.json`; Mira Cloud's test keeps a copy and says where it came from).
- No e2e test on the test HA: nothing here needs Home Assistant beyond what the diagnostics file reads, which its
  tests cover. A run against the test cloud (`usage_reports.url`) is the maintainer's, once, before the release.

## Steps

1. **Counting and the report** (service): `usage_reports` in the configuration, the table `usage_counts` (migration,
   [Database](../database.md)), `kv` keys `usage.id`, `usage.last`, `usage.forget` described there; counting after
   `Handle`; the report's builder. UR-01 to UR-05.
2. **Sending and withdrawing**: the daily moment, the retries, the days kept, `DELETE` on withdrawing. UR-06 to UR-10.
3. **The page**: the card on the start page, the switch with "Was gesendet wird" on the tab Diagnose,
   `GET`/`PUT /v1/ui/usage`; texts in German, English and Italian. UR-11 and UR-12.
4. **Documents**: the guide (both languages) with a section "Nutzungsstatistik" (what is sent, the random id, how to
   withdraw), `mira.example.yaml`, DOCS.md of the HA app, SECURITY. Left for the maintainer: the privacy text on the
   homepage, which names Mira Cloud as the receiver, the fields, the keeping time and how to have data deleted.
5. **The integration's versions** (decision 21): the header and the parameter at `GET /v1/status` in the service, the
   integration sends Music Assistant's (its repository, pytest), the report's fields. UR-13 and UR-14.
6. **Signed reports** (decision 22): the usage key, the id from it, the JWT on every call, the old key kept for the
   `DELETE`. UR-15.
