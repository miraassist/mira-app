# A newer Mira service, shown in Home Assistant – spec

Status 2026-12-19: decided and specified; steps 1 to 3 built 2026-12-19 (the integration's part with its release 0.53.0), not released. Scenarios: [service-update.feature](service-update.feature).

## Goal

Users see updates where Home Assistant shows them: the Marketplace and HACS show updates of the **integration** only,
and the **HA app** gets its update from the Supervisor. A Mira service that runs as a container of its own (Docker,
a server beside Home Assistant) is updated by nobody: its user does not learn that a newer release is out. The
service's releases come more often than the integration's (0.53.0 and 0.54.0 changed the service only).

So Home Assistant shows a newer service the way it shows every other update: under Settings → Updates, as an update
entity of the integration, with the version that runs, the newest, the release's title and a link to its notes. It
does not install anything: a container is updated by its user ([Install](../install.md), "In a container of your own", says how).

## The building blocks it hangs on

- **Home Assistant's update entity** (the `update` platform): an entity with `installed_version`, `latest_version`,
  `release_summary` and `release_url`; Home Assistant compares the versions, shows the entity under Settings →
  Updates when they differ, and offers "skip" itself. Without the feature `INSTALL` it has no install button. Nothing
  of it is rebuilt.
- **The status the integration reads every minute** (`GET /v1/status`, `coordinator.py`): it carries the service's
  `version` already; the newest release comes with it as new optional fields ([Versions](versions.md), the rule for
  the interface).
- **The retry** ([Retries](retry.md), `internal/retry`) for the call to GitHub.
- **Whether the service is the HA app:** `SUPERVISOR_TOKEN` is set in the HA app only (as `cmd/mira/usage.go` reads
  it already).

## Decided (2026-12-19, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | Where a newer service shows | As an update entity of the integration, "Mira-Service", under Settings → Updates (1A). Not chosen: a repair (repairs are for problems, not for updates); an integration release with every service release (users would update an integration that did not change) |
| 2 | Who asks for the newest release | The service (2A), and it passes it on in its status; the integration only shows it. Not chosen: the integration asking GitHub itself; Mira Cloud (only who signed up would see it) |
| 3 | Where the service asks | GitHub's API for the newest release of the service's repository, `GET https://api.github.com/repos/miraassist/mira-app/releases/latest`, without a token. It answers the newest release that is neither a draft nor a pre-release. The `User-Agent` names Mira and its version only (GitHub asks for one), nothing of the house |
| 4 | When | At the start (once the service runs) and then every 24 hours on the service's clock. **Polling, and why:** GitHub tells nobody of a new release without a webhook, and a webhook would need an address of the house reachable from the internet; once a day is far below GitHub's bound for calls without a token (60 an hour per address) |
| 5 | The HA app | Asks nothing and shows nothing: the Supervisor shows the app's update already, and a second one for the same thing would confuse. The service sends `runs_as_app` true, and the integration makes no update entity |
| 6 | A build that is no release | A service whose own version is not `X.Y.Z` (a local build, `dev`, `main-…`) asks nothing: there is nothing to compare. It sends no `latest_version`, and the integration makes no update entity |
| 7 | What the entity shows | `installed_version` the service's version, `latest_version` the newest release's tag without its `v`, `release_summary` the release's name ("0.54.0: A particular podcast episode, and chapters in audiobooks", cut to Home Assistant's 255 characters), `release_url` the release's page. Home Assistant decides whether it is newer |
| 8 | A setting to switch it off | None (few settings): one call a day to GitHub, which hosts the service's image anyway. The guide names the call |
| 9 | Older partners | Both new fields are optional. An older service sends neither: the integration makes no update entity. An older integration ignores them: nothing shows, as today. The release that brings the entity is an integration release; the service's minimum version of the integration does not rise |

## What it does

### The service

1. **At the start:** with `SUPERVISOR_TOKEN` set (decision 5), or a version that is not `X.Y.Z` (decision 6), the
   newest-release watch does not start; a log line says why, once.
2. **The call** (decision 3): `GET …/releases/latest` with `Accept: application/vnd.github+json` and `User-Agent:
   Mira/<version>`, bounded by 15 s (`// real time:` a call to another server). From the answer only `tag_name`,
   `name` and `html_url` are read. A `tag_name` that is not `vX.Y.Z` or `X.Y.Z` is no answer (see Errors).
3. **What it keeps:** in memory, the newest release (version without `v`, name, URL) and when it was read; nothing in
   the database. After a restart it asks again (step 1).
4. **Every 24 hours** after the last call that ended (with an answer or given up), on the service's clock: step 2 again.
5. **The status** (`GET /v1/status`) gets three optional fields:
   - `runs_as_app` (bool): true in the HA app;
   - `latest_version` (string): the newest release's version, only once one was read, never in the HA app or in a
     build that is no release;
   - `latest_release` (object, with `latest_version` only): `title` and `url` of that release.

### The integration

6. **The update entity** "Mira-Service" (`update.mira_service`, a new platform `update`): made when the status has a
   `latest_version` and `runs_as_app` is not true; with the device "Mira" as its other entities. Without the feature
   `INSTALL`: no install button; Home Assistant's "skip" works as for every update.
7. **Its state** from each status read (every minute): `installed_version` = `version`, `latest_version`,
   `release_summary` = `latest_release.title`, `release_url` = `latest_release.url`. A status without
   `latest_version` (a restart of the service before its first answer from GitHub, or GitHub not reached) keeps the
   last `latest_version` the entity had, so the update does not blink away; after an integration restart the entity
   comes once the service has one.
8. **What the user does:** the entity's dialog shows the title and the link to the notes; [Install](../install.md),
   "In a container of your own", says how to update it (pull the new image, start the container anew).

## Errors

| What fails | Who learns of it | What happens |
|---|---|---|
| GitHub not reached, a timeout, a 5xx, a 429 or 403 with a wait named (`Retry-After`, `x-ratelimit-reset`) – retryable | the log: a line per retry, one on giving up with the URL and the error | tried again up to 3 times in all, waiting 1 min and 2 min (exponential; a named wait is kept if it is shorter than 1 hour, else given up); given up, the last known newest release stays, and the next try is in 24 hours |
| A 404 or another 4xx – fatal | the log: one line with the URL, the status and the start of the answer | no retry; the last known release stays; next try in 24 hours |
| An answer that does not parse, or a `tag_name` that is no version | the log: one line with the URL and the start of the answer (decision 5 of [Silent fallbacks](fallbacks.md): the input is named) | as a fatal error |
| The service never reached GitHub since its start | nobody but the log | the status has no `latest_version`; no entity is made, or an existing one keeps its last value (step 7) |
| The integration gets a `latest_version` it cannot read as a version | Home Assistant: the entity shows the text as it is; its comparison decides | nothing of Mira's own |

No error stops the service or the status; the update is a hint, not a function.

## Costs

The service: one HTTPS call a day to GitHub (the answer about 5 to 20 KB: the release's notes and its files' list
come with it), at most three on a bad day; a few hundred bytes in memory. The status grows by about 200 bytes. The
integration: one entity more, no call of its own. Nothing grows with the house.

## What the user is told

- **[Install](../install.md)**, "In a container of your own": Home Assistant shows a newer Mira service under
  Settings → Updates; how to update the container; that the service asks GitHub once a day for it.
- **The guide** (de, en), chapter "Einrichtung" / "Setup": one sentence where updates show (the HA app's from the
  Supervisor, a container's as "Mira-Service" under Settings → Updates).
- **Release notes**: the integration's release that brings the entity says it first, for users.

## Steps

1. **The service** (`internal/releasewatch`, new: the call, the retry, the 24-hour wait; `internal/channels/haconv`:
   the status fields; `cmd/mira`: started unless decision 5 or 6). Scenarios NV-01 to NV-06.
2. **The integration** (`update.py`, the platform `update`; `coordinator.py` keeps the last `latest_version`).
   Scenarios NV-07 to NV-09, tested in the integration's pytest (`tests/ha/test_service_update.py`, `test_nv07_…` to
   `test_nv09_…`); the scenario map of this repository checks Go tests only, so step 2 is not in it. An integration
   release. The entity is named "Service" on the device "Mira": `update.mira_service`, shown as "Mira Service".
3. **Install and the guide** (de, en), and the release notes of both sides.
4. **On the test HA:** what only Home Assistant shows (the entity with the two versions, Home Assistant's comparison)
   is covered by the pytest of step 2, which runs Home Assistant itself; the run with the real GitHub is the service's
   first start after the build (its log line "newest Mira release read"), nothing played by hand.
