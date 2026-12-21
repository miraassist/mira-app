# Bulletins: news for every Mira installation – spec

Status 2026-12-21: decided and specified; steps 1 to 6 built, not released; step 7 (the first file on mira-assist.com) and the release open. Scenarios: [bulletins.feature](bulletins.feature).

## Goal

Users learn early of new releases and security updates of every part of Mira, and of news about models, and they see
it prominently on Mira's page. Today a newer release shows in three places at most, none of them Mira's own: the
integration's in HACS or the Marketplace, the HA app's from the Supervisor, a container's service as the update entity
"Mira-Service" ([Service update](service-update.md)). Nobody learns of a newer speaker-id or Mira FRITZ!Box, nothing
says that an update closes a security hole, and news about models (a model with very good eval results, a model being
retired) has no way to the user at all.

So the maintainer publishes **bulletins** ([Glossary](../glossary.md)) in one file on mira-assist.com. The Mira
service reads it once a day, keeps the bulletins that apply to the house (its versions of Mira's parts, the models in
`mira.yaml`), and Mira's page shows them to admins at the top of its start page.

## The building blocks it hangs on

- **The newest-release watch** ([Service update](service-update.md), `internal/releasewatch`): one call a day to a
  fixed address, at the start and then every 24 hours on the service's clock, with the retry and the `User-Agent`.
  The bulletins are read the same way; the watch itself stays as it is (decision 7).
- **The status the integration reads every minute** (`GET /v1/status`): it already brings the integration's version
  (a header) and Music Assistant's (the query parameter `music_assistant`, `coordinator.py`,
  `music_assistant_version`). Mira FRITZ!Box's version comes the same way, as a new optional parameter (decision 8).
- **The retry** ([Retries](retry.md), `internal/retry`).
- **Comparing versions:** first the strict check for `X.Y.Z` (with or without `v`), as `releasewatch.Releasable`
  makes it; then `updates.Older` (`internal/ha/updates`), which compares major, minor and patch as numbers (`0.9.0`
  is older than `0.10.0`) and decides the integration's minimum already. `Older` alone reads leniently (`0.9` as
  `0.9.0`, a suffix like `-dev` ignored); the strict check before it makes every version that is not `X.Y.Z` match
  nothing. Pre-releases are not needed: Mira publishes none.
- **Mira's page, its start page and the admin check** it has (`isAdmin`).
- Departure: the page shows the bulletins itself instead of a repair or a notification of Home Assistant (decision 3).
  A repair is for a problem of this house; Home Assistant's notifications are not Mira's to keep.

## Decided (2026-12-21, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | Where the file is | On mira-assist.com: `https://mira-assist.com/bulletins.json` (1B). Not chosen: a file in the repository on GitHub; GitHub's security advisories |
| 2 | What a bulletin may be | A release, a security update, news of a model (good or bad), or another note (2A) |
| 3 | Where Mira shows them | On Mira's page only, as cards at the top of the start page (3B). Not chosen: a repair in Home Assistant for security bulletins; Mira saying them in the morning briefing |
| 4 | Who sees them | Admins only (4A): only they can update |
| 5 | Where links may go | Only to `https://mira-assist.com/…` and `https://github.com/miraassist/…` (5A). A bulletin with another link is shown without it; the log says so. Protects the house if the website is ever taken over |
| 6 | How often | At the start and then every 24 hours after the last read ended, on the service's clock (6A), as the newest-release watch. **Polling, and why:** a website tells nobody of a change, and a push would need an address of the house reachable from the internet |
| 7 | The newest-release watch and the update entity "Mira-Service" | Both stay as they are (7A); the bulletins come beside them |
| 8 | Mira FRITZ!Box's version | The integration reads it from Home Assistant and sends it with the status read, as Music Assistant's (1A of the second round) |
| 9 | speaker-id's version | speaker-id learns its real version from its build and tells it at a new endpoint `/api/version` (2A of the second round); it is released together with the service and the integration that bring the bulletins, so the new version has the endpoint |
| 10 | How the file is written | By hand, the JSON itself (4A). Nothing generates it |
| 11 | The format | JSON, as below; the maintainer asked for a format to publish and show (2026-12-21) |

Decided while specifying (2026-12-21, confirmed by the maintainer the same day):

| # | Question | Decision |
|---|---|---|
| 12 | Where a dismissed bulletin is kept | In the service's database, per HA user (table `bulletin_dismissals`): an admin who dismissed it on the phone does not see it again in the browser |
| 13 | A switch to turn them off | None (few settings), as decision 8 of [Service update](service-update.md): one call a day that sends nothing of the house. The guide names the call |
| 14 | A bulletin of a kind, a tone or a component the service does not know | Left out (kind, tone) or not matching (component), so that a newer file never shows wrong things in an older service; the log says it once per bulletin. A bulletin every service should show uses `kind` `info` |
| 15 | The HA app | Reads the bulletins too (unlike the newest-release watch, decision 5 there): the Supervisor shows its updates, but no security note and no model news |
| 16 | A build that is no release (`dev`, `main-…`) | Reads the bulletins; a condition on its own version does not match (no version to compare), a condition on models does |
| 17 | The address on the test stack | `https://mira-assist.com/bulletins.json` is fixed in the code; `bulletins.url` in `mira.yaml` replaces it, only for the test stack (the maintainer, 2026-12-21), as `usage_reports.url` does ([Usage reports](usage-reports.md), decision 17). Not on the page, not in the guide. The test stack points it at a test file in the test HA's `www` folder, which Home Assistant serves at `/local/bulletins.json` |

Decided after the build (2026-12-21, by the maintainer):

| # | Question | Decision |
|---|---|---|
| 18 | A speaker-id older than `/api/version` | It counts as version `0.11.0`, the last release without the endpoint. A 404 at `/api/version` is no unknown version but the clear answer "older than the first version with the endpoint"; no release of speaker-id before had it, so without this rule a bulletin about speaker-id would reach none of them. The only release before, 0.10.0, was the newest for one day (2026-10-26), so practically every older speaker-id is a 0.11.0; the page shows it as such. A speaker-id that cannot be reached, or answers otherwise, still has no version and matches nothing |

## The format

One JSON object, at most 256 KiB:

```json
{
  "schema": 1,
  "bulletins": [
    {
      "id": "2026-12-21-service-security",
      "kind": "security",
      "published": "2026-12-21",
      "applies": [
        { "component": "service", "from": "0.40.0", "below": "0.56.1" }
      ],
      "title": { "de": "Sicherheits-Update für den Mira-Service", "en": "Security update for the Mira service" },
      "text": {
        "de": "Version 0.56.1 schließt eine Lücke im Zugang von außen. Bitte bald aktualisieren.",
        "en": "Version 0.56.1 closes a hole in outside access. Please update soon."
      },
      "link": "https://github.com/miraassist/mira-app/releases/tag/v0.56.1"
    },
    {
      "id": "2026-12-20-fritz-0.9.0",
      "kind": "release",
      "published": "2026-12-20",
      "applies": [{ "component": "fritz", "below": "0.9.0" }],
      "title": { "de": "Mira FRITZ!Box 0.9.0", "en": "Mira FRITZ!Box 0.9.0" },
      "text": { "de": "Anrufbeantworter mit mehreren Ansagen.", "en": "Answering machines with several greetings." },
      "link": "https://github.com/miraassist/mira-fritz/releases/tag/v0.9.0"
    },
    {
      "id": "2026-12-18-model-retired-flash-2-5",
      "kind": "model",
      "tone": "warning",
      "published": "2026-12-18",
      "until": "2027-03-01",
      "applies": [{ "model": "gemini-2.5-flash", "uses": true }],
      "title": { "de": "Gemini 2.5 Flash wird abgeschaltet", "en": "Gemini 2.5 Flash is being retired" },
      "text": {
        "de": "Google schaltet das Modell am 1. März ab. Wechsle auf Gemini Flash (latest).",
        "en": "Google retires the model on 1 March. Switch to Gemini Flash (latest)."
      },
      "link": "https://mira-assist.com/models"
    },
    {
      "id": "2026-12-15-model-qwen4",
      "kind": "model",
      "tone": "good",
      "published": "2026-12-15",
      "applies": [{ "model": "qwen/qwen4-35b", "host": "openrouter.ai", "uses": false }],
      "title": { "de": "Qwen4 35B: sehr gute Ergebnisse", "en": "Qwen4 35B: very good results" },
      "text": {
        "de": "Im Eval-Lauf 92 von 98 Szenarien bestanden, schnell und günstig.",
        "en": "Passed 92 of 98 scenarios in the eval run, fast and cheap."
      },
      "link": "https://mira-assist.com/models#qwen4"
    }
  ]
}
```

The fields (the examples above are made up):

| Field | Required | Meaning |
|---|---|---|
| `schema` | yes | The format's version, now `1`. A file of another version is not read (Errors) |
| `bulletins` | yes | The list; may be empty |
| `id` | yes | Fixed and unique, never reused; the page remembers what an admin dismissed by it |
| `kind` | yes | `release`, `security`, `model` or `info` |
| `tone` | no | `good`, `warning` or `info` (without it: `info`; for `security` always `warning`): the colour of the card |
| `published` | yes | A date (`YYYY-MM-DD`); the newest are shown first |
| `until` | no | A date: from that day on the bulletin is not shown |
| `applies` | no | Whom it applies to (below); without it, to every installation |
| `title`, `text` | yes | By language (`de`, `en`, `it`); `en` is required, the others optional. Plain text, no HTML or Markdown |
| `link` | no | Where "more" leads; only to the hosts of decision 5 |

### Whom a bulletin applies to (`applies`)

- `applies` is a list of conditions: the bulletin applies when **one** of them matches. Within a condition **every**
  field must match.
- **A component**: `component` with `from` (the first version affected, included) and `below` (the first version not
  affected, not included), both optional, both `X.Y.Z`. So a release or security bulletin vanishes by itself after
  the update.
  - `service`: the Mira service, however it runs; its own version.
  - `app`: the Mira service when it runs as the HA app (`SUPERVISOR_TOKEN` set); its own version.
  - `integration`: the version the integration sends with every status read.
  - `fritz`: Mira FRITZ!Box's version, as the integration sends it (step 3).
  - `speaker_id`: speaker-id's version from its `/api/version` (step 4); `0.11.0` for a speaker-id older than that
    endpoint (decision 18).
  - A component that does not run here, or whose version is unknown or not `X.Y.Z`, does not match.
- **A model**: `model` is the model's id as it stands in a model entry of `mira.yaml` (`model:`), compared exactly;
  `host` (optional) is the host of that entry's address (`openrouter.ai`), compared exactly. `uses: true` matches
  when some entry has it (for a model being retired), `uses: false` when none has it (for a recommendation); without `uses` it is `true`.
- A condition that names a component and a model is no condition (Errors).

## What it does

### The service

1. **At the start**, once the service runs: the first read. Then every 24 hours after the last read ended, with an
   answer or given up (decision 6). Every installation reads, the HA app and a build that is no release too
   (decisions 15, 16).
2. **The read:** `GET https://mira-assist.com/bulletins.json` (or `bulletins.url`, decision 17) with `User-Agent: Mira/<version>` and nothing else of
   the house, bounded by 15 s (`// real time:` a call to another server); at most 256 KiB are read.
3. **Checking the file** (see Errors): the whole file is refused for another `schema` or JSON that does not parse; a
   single bulletin is left out when a required field is missing or wrong; a link to another host is dropped from its
   bulletin. Every leaving out writes a log line with the bulletin's `id` and what is wrong, once per id and file.
4. **What it keeps:** the checked bulletins in memory, with when they were read; nothing in the database. After a
   restart it reads again (step 1). A failed read keeps the last good list.
5. **speaker-id's version** (with `speaker_id.url` set): read at the start and with every read of step 2, `GET
   <speaker_id.url>/api/version` with the token it uses for speaker-id, bounded by 5 s. A speaker-id without the
   endpoint (a 404: older than step 4) counts as `0.11.0` (decision 18); the log says so once.
6. **Which apply:** asked by the page, the service matches the kept bulletins against the versions it knows at that
   moment (its own, the HA app, the integration's and Mira FRITZ!Box's from the last status read, speaker-id's from
   step 5) and the model entries of the running configuration; drops those past `until`; leaves out those the asking
   admin dismissed (decision 12); sorts the newest first.
7. **The page's API:**
   - `GET /v1/ui/bulletins`: for an admin the bulletins that apply, each with `id`, `kind`, `tone`, `published`,
     `title` and `text` in the page's language (`en` where that language is missing), `link` and `dismissable`
     (false for `security`); beside them `versions`, the versions of Mira's parts the service knows (`service`,
     `integration`, `fritz`, `speaker_id`; an unknown one left out) and `runs_as_app`; for anyone else an empty list.
   - `POST /v1/ui/bulletins/dismiss` with `id`: an admin dismisses a bulletin that is not `security`; stored in
     `bulletin_dismissals` (HA user, bulletin id, when). A `security` bulletin is refused with 400 and the reason.

### Mira's page

8. **The start page** asks `GET /v1/ui/bulletins` when it opens and shows the bulletins below the card "Ich" (the
   maintainer, 2026-12-21: that card stays at the top) and above the groups. Above the bulletins one line says which
   versions run here ("Bei dir läuft: Mira-Service (HA-App) 0.56.0 · Integration 0.56.0 · …"), so the admin sees what
   they have (the maintainer, 2026-12-21); it shows only with bulletins. Each bulletin is a card: the title, the text, "Mehr dazu" / "More" when there is a link (opens in a new tab), and a cross
   to dismiss when it is dismissable. The tone gives the card's colour; `security` has a mark of its own ("Sicherheit"
   / "Security"). No bulletins, no cards. A failed request shows nothing and writes nothing on the page: the start
   page is not about bulletins.

### The integration

9. **Mira FRITZ!Box's version:** with a config entry of `mira_fritz`, the status read sends the query parameter
   `fritz` with the version of that integration as Home Assistant's loader knows it (from its manifest), as
   `music_assistant` today. Without it, no parameter. The service keeps the last value it got, as the integration's
   version.

### speaker-id

10. **Its version from its build:** the image's build passes the tag's version (`speaker-id-vX.Y.Z`) as a build
    argument into the environment (`SPEAKER_ID_VERSION`); a local build without it says `dev`. The hard-coded
    `__version__ = "0.1.0"` goes: speaker-id tells this version in its description to Home Assistant too (Wyoming's
    `Info`), which today says 0.1.0 whatever runs.
11. **`GET /api/version`**, behind the same token as the other endpoints: `{"version": "0.13.0"}`.

## Older partners ([Versions](versions.md))

- **An older integration** sends no `fritz`: the component `fritz` does not match; everything else works.
- **An older service** ignores the parameter `fritz`.
- **An older speaker-id** answers 404 at `/api/version`: the component `speaker_id` is `0.11.0` (decision 18), so a
  bulletin `below` a newer version reaches it.
- **A file of a newer schema** is not read by an older service (Errors); a new kind, tone or component inside schema
  1 is left out or does not match there (decision 14). The format grows within schema 1 only by optional fields.
- No minimum version rises.

## Errors

| What fails | Who learns of it | What happens |
|---|---|---|
| mira-assist.com not reached, a timeout, a 5xx, a 429 – retryable | the log: a line per retry, one on giving up with the URL and the error | tried again up to 3 times in all, waiting 1 and 2 minutes (exponential; a wait the server names is kept up to an hour); given up, the last good list stays; next read in 24 hours |
| A 404 or another 4xx – fatal | the log: one line with the URL, the status and the start of the answer | no retry; the last good list stays; next read in 24 hours |
| More than 256 KiB | the log: one line with the URL and the size read | as a fatal error |
| JSON that does not parse, or no object | the log: one line with the URL and the start of the answer | as a fatal error |
| `schema` missing or not `1` | the log: one line with the URL and the schema found | as a fatal error; the last good list stays |
| A bulletin without `id`, with an `id` twice, without a valid `kind`, `published`, `title.en` or `text.en`, with a date or a version that does not parse, or with a condition naming a component and a model, or neither | the log: one line per bulletin, with its `id` (or its place in the list) and the field | that bulletin is left out; the others are kept |
| An unknown `kind` or `tone` | the log: one line per bulletin, Info | left out (decision 14) |
| An unknown `component` | the log: one line per bulletin, Info | the condition does not match (decision 14) |
| A `link` to another host, or not `https` | the log: one line with the `id` and the link | shown without the link (decision 5) |
| `bulletins.url` is no http or https address | the log: an error at the start naming the value; no repair (the setting is only for the test stack) | nothing is read |
| speaker-id not reached, or an answer without a version | the log: one line with the URL and the error, per read | no version: `speaker_id` does not match until the next read |
| speaker-id answers 404 at `/api/version` | the log: one line, once per start | version `0.11.0` (older speaker-id, decision 18) |
| The database refuses a dismissal | the page: the service's error as for every other save | the card stays |
| `GET /v1/ui/bulletins` fails | the log of the service, where it fails | the start page shows no cards (step 8) |

No error stops the service, the status or the start page: a bulletin is a note, not a function.

## Costs

- **The service:** one HTTPS call a day to mira-assist.com (the file a few KB), at most three on a bad day; one call
  a day to speaker-id where it is set. The bulletins in memory. Matching runs per request of the start page over the
  bulletins (a few dozen) and the model entries: no call to Home Assistant or elsewhere.
- **The integration:** one more parameter on the status read it makes anyway; reading the version from Home
  Assistant's loader, no call to the outside.
- **The page:** one request each time the start page opens.
- **The database:** one row per dismissed bulletin and admin.
- **The maintainer:** writing a bulletin and uploading the file to the website; the website's address sees each
  installation's address and version once a day.

## What the user is told

- **The guide** (de, en), chapter "Einrichtung" / "Setup": where bulletins show, who sees them, that Mira reads them
  once a day from mira-assist.com and sends nothing but its version; [Install](../install.md) says the same for a
  container.
- **Release notes** of the release that brings them: first, for users, that Mira's page now shows news and security
  updates of every part of Mira.

## Steps

1. **The service** (`internal/bulletins`, new: reading, checking, keeping, matching; `internal/config`:
   `bulletins.url`; `cmd/mira`: started, the versions passed in; the store: `bulletin_dismissals`; `internal/ui`: the two endpoints). Scenarios BU-01 to BU-11 and BU-18.
2. **Mira's page:** the cards at the top of the start page, dismissing (de, en, it). Scenarios BU-12, BU-13, in the
   page's acceptance tests (`tests/ui/test_bulletins.py`, Playwright against the test stack; skipped without it).
3. **The integration and the service's parameter:** `fritz` on the status read (`coordinator.py`), the service keeps
   it (`internal/channels/haconv`). Scenario BU-14 (Go); the integration's part in its pytest (`test_bu15_…`).
4. **speaker-id:** the version from the build (Dockerfile, `.github/workflows/speaker-id.yml`), `/api/version`, the
   Wyoming description; the service reads it (step 5). Scenarios BU-16 (Go) and BU-17 (speaker-id's own tests).
5. **The guide** (de, en: "Mira aktualisieren" / "Updating Mira"), **Install**, **the glossary**, and the release: service, integration and speaker-id
   released together (decision 9).
6. **The test stack:** `testenv/mira.yaml` sets `bulletins.url` to the test HA's `/local/bulletins.json`; the test
   file is `testenv/ha/www/bulletins.json` (tracked like the waste calendar beside it), with bulletins of each kind
   that apply to the test stack and one about Mira FRITZ!Box (the fake in the test HA is 0.2.0), so Mira's page on the test HA
   shows them.
7. **The first file on mira-assist.com**, uploaded by the maintainer before the release, with one bulletin `info`
   that says what bulletins are; the first start after the release reads it (its log line "bulletins read").
