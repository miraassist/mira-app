# The service as a Home Assistant app

Status 2026-10-26: built, not yet tried on Home Assistant OS (see Testing). Home Assistant calls apps "apps" now (the official repository is
`home-assistant/apps`); this document uses its words: app, app store. See also [Versions](versions.md) (why the service and the
integration drift apart) and [Setup](setup.md).

## Goal

On Home Assistant OS and Supervised installs, the service comes as an app: installed from Home Assistant's app
store, updated there, with the same release as the integration. Whoever updates the integration in HACS sees the
app's update next to it; the two stay together without anyone editing an image tag.

Not for Home Assistant as a container (no Supervisor, no apps): there the service stays a container of its own,
with the repair from [Versions](versions.md) when the two drift apart.

## What an app is made of

- **A repository** Home Assistant is given once (Settings → Apps → App store → Repositories): a
  `repository.yaml` (name, maintainer, address) and a folder per app. Since 2026-11-24 it is
  `https://github.com/miraassist/mira-app`, apart from the integration ([Two repositories](repositories.md)).
- **The app's `config.yaml`:** name, `version`, `slug` (`mira`), description, the architectures (`amd64`,
  `aarch64`, the ones the image is built for), the image, the port (8787), what it may reach, and which folders it
  gets.
- **An image:** the one there is, `ghcr.io/miraassist/mira`, built for both architectures by the release workflow.
  Supervisor pulls the image of the app's version.
- **Documentation and pictures:** `DOCS.md` (shown in the app's page), `icon.png`, `logo.png`, a `CHANGELOG.md`
  for the update dialog.

## How Mira runs in it

- **Folders:** the database in the app's own `/data` (kept across updates, in Home Assistant's backups);
  `mira.yaml` in the app's config folder (`addon_config`), so it can be read and edited like any other config
  file. The service reads both paths from its environment already (`MIRA_CONFIG`, `MIRA_DATA`, set by the
  Dockerfile); the app sets them to its folders in `config.yaml`. The image stays the same for container and
  app.
- **One image, run as root:** Supervisor gives an app folders owned by root and starts the container as the
  image's user; an image running as `nonroot` could not write to `/data`. So the image runs as root (distroless
  `static-debian12`, not `:nonroot`). Whoever runs Mira as a container of their own starts it with
  `--user nonroot` (Compose: `user: nonroot`); the image's data folder `/var/lib/mira` belongs to that user, so a
  named volume works as before. README and guide say so. No second image.
- **Options in the app's page:** as few as possible: the setup goes through the integration as today (model,
  pairing). [Fewer settings, one place.] One option, **Reset data at next start** (`reset_data`, since 0.11.0; named so since 2026-11-26, as it acts at the next start): the app has no
  terminal for `mira reset`, so the option does it at the next start, once until turned off and on again
  ([Setup](setup.md), Reset). The service reads it from Supervisor's `/data/options.json`. The pairing code for
  another Home Assistant is in the app's log.
- **Home Assistant from inside:** the service keeps the token from the integration's setup, as today: since 0.18 the
  owner's, given with an admin's consent ([HACS default catalog](hacs-default.md)). Not the app's Supervisor token:
  that one reaches the Supervisor too, which Mira does not need.
- **Finding it:** since 2026-12-04 the app announces itself through Supervisor's discovery, and Home Assistant
  lists Mira under **Discovered** (see Found by Home Assistant). Typing `http://localhost:8787` still works (the
  app's port is published on the host).
- **Not in it:** local models (LM Studio), the speaker-id service, Music Assistant: services of their own, as
  today.

## One release channel

- **In this repository** (decided 2026-10-26): a `repository.yaml` at its root, next to HACS's `hacs.json`, and the
  app's folder `app/` (`config.yaml`, `DOCS.md`, `CHANGELOG.md`, icon, logo). A few files are not worth a
  repository of their own.
- **The version is set by the release workflow, after the image:** Home Assistant offers an app update as soon as
  the `version` in `config.yaml` changes on the default branch, at the push, not at the release. Raised in the
  release commit, it would be offered for the minutes until the image is built, and an install in that time would
  fail. So the release commit does not touch the app; once the images of the tag are on ghcr.io, the workflow
  sets `version` in `app/config.yaml` to the tag and commits that to `main` (the workflow needs write access to the
  repository's contents for it). Only then does Home Assistant see the update.
- **The changelog is written by hand, and checked** (2026-12-24, the maintainer): Home Assistant shows
  `app/CHANGELOG.md` for an update of the app. It was forgotten from 0.51.0 to 0.57.0
  ([#24](https://github.com/miraassist/mira-app/issues/24)), so `scripts/check.sh --release` stops at once when it has
  no text under the heading of the version in `cmd/mira/main.go`, and says so.
- The other three places of the one version (`cmd/mira/main.go`, `const.py`, `manifest.json`) stay as they are: the
  release commit raises them, the workflow refuses a tag that does not match.
- The integration from HACS and the app from the store are still two updates, each offered when its own checker
  sees it (HACS refreshing the repository, the Supervisor reloading the store), not necessarily at the same time
  (seen 2026-11-10: the app first, the integration only after a restart of Home Assistant). The repair from
  [Versions](versions.md) reminds of the second; the order is in [System](../system.md), Release and updates.

## Testing

The test house is Home Assistant as a container: no Supervisor, no apps. An app needs a Home Assistant OS
install to try (a VM). Tried on 2026-10-26 by hand, as a container: the image as root with fresh root-owned
volumes on `/data` and `/config` and the app's environment starts, answers `/v1/health` and creates `mira.db` in
`/data`; with `--user nonroot` and a named volume on `/var/lib/mira` the same.

## Built

- `repository.yaml` at the repository's root.
- `app/`: `config.yaml` (version set by the release workflow, not by hand), `DOCS.md`, `CHANGELOG.md`,
  `icon.png`, `logo.png`.
- `Dockerfile`: root instead of `:nonroot`, a comment on `--user nonroot`.
- Release workflow: the job "App version" after the images, which commits the tag's version to `main`.
- README and guide: the app as the way on Home Assistant OS, `--user nonroot` in the container examples.

## Found by Home Assistant (2026-12-04)

Some users installed only the app and did not get further: that Mira is two parts (the app and the integration) was
not said where they looked, and with the app Mira was never under **Discovered**. The mDNS announcement does not
leave the app's network (the app has no `host_network`), so the address had to be typed.

### Decisions (2026-12-04, the maintainer: "A und C")

1. **The app's page says it needs the integration.** The description (shown in the app store and above the app's
   page) names the integration from the Marketplace; the app's link (`url`) leads to the guide's setup, not to the
   source code. The app cannot install the integration itself: copying files into `custom_components` would go round
   the Marketplace and its updates.
2. **The app announces itself through Supervisor's discovery**, service `mira`: Home Assistant then offers "Mira
   found" under **Discovered** once the integration is installed. No new building block: the integration's dialog
   for a found Mira is the one for mDNS (a confirm, then the overview), with the same rules for a Mira it knows.
3. **The address in the announcement is the app's host name on the Supervisor's network** (the container's host
   name; the Supervisor sets it to the app's slug with `-` for `_` and registers it in its DNS, `supervisor/docker/
   app.py`, read 2026-12-04) and the port of `server.listen` inside the container. It does not depend on the port
   published on the host, which the user may change. A Mira already set up with `http://localhost:8787` keeps that
   address while it answers, as for mDNS.
4. **The same switch as mDNS:** `server.announce` (default on) also turns this announcement on and off; nothing new
   to set.

### What happens

- **At the start of the service** (setup mode and the full start alike), when `SUPERVISOR_TOKEN` is set (only in an
  app): one `POST http://supervisor/discovery` with `{"service": "mira", "config": {"host": <host name>, "port":
  <port>, "id": <instance id>}}`. It runs beside the start and holds nothing up. Cost: one call per start; the
  Supervisor keeps the message, passes it to Home Assistant (now and at every start of Home Assistant) and ignores
  the same message sent again. The Supervisor accepts only a service the app lists under `discovery` in its
  `config.yaml` (`supervisor/api/discovery.py`, read 2026-12-04); `app/config.yaml` lists `mira`.
- **Home Assistant** starts the integration's dialog with source `hassio` for the domain `mira`
  (`homeassistant/components/hassio/discovery.py`, read 2026-12-04, any integration's domain). The integration takes
  `http://<host>:<port>` and the `id` and goes on as for a Mira found by mDNS.
- **Where it fails, and who learns of it:**
  - No host name, no port in `server.listen`, no instance id: nothing is sent; a log line says what is missing and
    that Mira is added by address.
  - The Supervisor not reached, a timeout or a 5xx (it may be restarting): tried again, at most 5 attempts, waiting
    2 s, doubling up to 30 s ([Retries](retry.md)). On giving up a warning in the app's log: Mira is not under
    Discovered, add her with `http://localhost:8787`.
  - A 4xx (the service not listed in `config.yaml`, a refused token, a wrong request): no retry; the same warning
    with the Supervisor's answer.
  - An announcement without `id`, `host` or `port` reaching the integration: the dialog ends with "Mira announced
    herself without her id or address; update Mira" (the reason of mDNS without an id, its text widened), and a
    warning in Home Assistant's log names what came.
  - An older integration (without the `hassio` step): Home Assistant's default opens the dialog for the address
    under Discovered; the user types it as before. Nothing breaks.

### Steps

1. **Service and app** (built 2026-12-04): the announcement to the Supervisor in `internal/announce`, called at both
   starts; `discovery: [mira]`, the description and the link in `app/config.yaml`. AP-01 to AP-04.
2. **Integration** (built 2026-12-04): `async_step_hassio`, sharing the mDNS step's rules. AP-05 to AP-07 in
   pytest.
3. **Texts** (2026-12-04): the app's `DOCS.md`, README and the guide in both languages: with the app Mira is under
   Discovered.

The real run is on a Home Assistant OS install, which the test house does not have (see Testing): it is left for the
maintainer.

## Not for now (2026-10-26)

- **Options in the app's page:** none.
- **A Home Assistant OS VM for testing:** not set up yet.
