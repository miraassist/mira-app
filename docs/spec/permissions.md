# Rights and roles – Spec

Status 2026-12-12: steps 1 to 5 and 7 built (mira-pro's side of step 3 in miraassist/mira-partner, setup.md section F); step 6 built on the service's side; the release cut (2026-12-13, the maintainer): `MinIntegration` stays, an older integration keeps working unsigned (stage 1 until its update pins a key); the integration keeps sending the old page headers for now and `MIN_SERVICE` stays; step 8 (the column `kind` goes) after the release that no longer reads it; step 9 (the right at the route and in the description) built 2026-12-13.
Scenarios: [permissions.feature](permissions.feature).

## Goal

Who may call what on the Mira service's interface is decided in three unconnected places today:

- `access.allowed` lets a partner and a companion token call a fixed list of routes;
- the integration's page proxy lets a Home Assistant user who is no admin call a few page routes (`panel._allowed`);
- everything else that comes with the integration's token may do everything: an automation, a user who is no
  admin calling an action or an `ai_task` entity, a turn typed in Home Assistant's chat.

The integration's token is the most powerful key Mira has, it is the same on both sides, and it is valid forever.
Instead:

1. **Named rights** (`conversation`, `models.generate`, `memory.own`, …) cover every route of the interface.
2. **Roles**, fixed in the code, each stand for a set of rights; a caller has one or more roles.
3. **Who a call of the integration is for** (a Home Assistant admin, a user, an automation, a voice turn, the
   integration itself) decides its roles, and that is **signed**, not a header the service has to believe.
4. The integration's static token is no longer enough on its own: a call carries a short-lived signed proof, made
   with a key only the integration has.

## The building blocks it hangs on

- **Access tokens** ([Access tokens](access-tokens.md)): named tokens, kept as a hash, the check before the handlers,
  the partner activity, the page section "Zugangs-Tokens". **Departure:** a token's kind goes; a token has roles
  (decisions 3 and 16), one or more, and a companion's token the link to its companion.
- **Companions** ([Companions](companions.md)): the pairing request (`POST /v1/companions/requests`), the owner
  allowing it, the companion token and its routes. They become the role `companion`; **New:** the companion's public
  key comes with its request and is pinned when the owner allows it (decision 17).
- **The setup and the pairing** ([Setup](setup.md)): `/v1/pair` with a code or a rejoin key, `/v1/prove`. **New:**
  the integration's public key is handed over and pinned there (decision 7).
- **Versions** ([Versions](versions.md)): `MinIntegration`, `MIN_SERVICE`, the repairs when a partner is too old;
  how the change is rolled out (Backwards compatibility).
- **The page's rights** ([Editing](editing.md), "only admins edit"; the integration's `panel._allowed`): what a
  user who is no admin may do on the page today becomes the role `user`'s page rights.
- **The inbox** ([Inbox](inbox.md), decision 16): its own `inbox_token`. **Departure:** it becomes a named token
  with the role `inbox` (decision 12).
- **Home Assistant's users**: the user of a call is in Home Assistant's `Context.user_id` for an action
  (`ServiceCall.context`), a turn (`ConversationInput.context`, beside `satellite_id` and `device_id`) and an AI task
  (the `context` given to the entity); whether a user is an admin is `User.is_admin` (read 2026-12-12 in Home
  Assistant 2026.12's `core.py`, `conversation/models.py`, `ai_task/entity.py`).
- **The description of the interface** ([OpenAPI](openapi.md)): generated from the routes' registrations.
  **Departure:** its decision 7 (one bearer scheme) gets the scheme `signedCall` beside it, and every operation its
  right and roles (decision 21).
- **Not chosen: trusting headers** (`X-Mira-HA-User`, `X-Mira-HA-Admin` as today): whoever has the token can claim
  anything in them, and the token is the same on both sides and valid forever.
- **Not chosen: a shared secret for the signature (HMAC)**: the service would hold the same key, so a leak on the
  service's side would still let anyone act as the integration.

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | Rights (2026-12-12, maintainer) | Named rights, not routes: a route belongs to exactly one right; the list is below |
| 2 | Roles (2026-12-12, maintainer) | Fixed in the code, each a set of rights; no role is made or changed in a setting |
| 3 | Roles of a caller (2026-12-12, maintainer) | A caller may have more than one role; it may do what any of them allows |
| 4 | Who a call is for (2026-12-12, maintainer) | The integration's calls say who they are for, so its token is no longer "everything"; signed, as a JWT the integration makes per call (below) |
| 5 | The key (proposed) | Ed25519 (`EdDSA` in the JWT). The integration makes the key pair at the pairing; the private key stays in its config entry, the service keeps only the public key |
| 6 | What a JWT binds (2026-12-12, maintainer) | One call: method, path, a hash of the body, a short life (60 s), an id seen once. The integration and the service talk plain HTTP in the house and stay so: a JWT read on the way is worth nothing for another call, and a body changed on the way does not pass. As DPoP (RFC 9449) binds method and address, HTTP Message Signatures (RFC 9421) the body |
| 7 | How the service knows the public key (proposed) | Handed over at the pairing (`/v1/pair`) and pinned; a new key means pairing again. An integration paired before gets its key pinned once, on its first call with a key (Backwards compatibility) |
| 8 | Admin or not (proposed) | Not claimed: the JWT names the Home Assistant user; whether that user is an admin the service asks Home Assistant itself, with its own connection |
| 9 | A call without a user (proposed) | An automation or a script it started: role `automation`. A turn at a satellite: role `voice`; who speaks Mira decides by the voice, as today |
| 10 | The integration's own calls (proposed) | The status, the setup, the backup, the cleanup, a mail from IMAP: role `integration`, with only these rights |
| 11 | Named tokens (proposed) | Made by Mira and kept as a hash, with their roles; a partner's and the inbox's are bearer tokens, a companion's token comes with a signed call (decision 17) |
| 12 | The inbox (2026-12-12, maintainer) | A named token with the role `inbox`, made in the section "Zugangs-Tokens" and entered in Paperless. The skill setting `inbox_token` goes at once: a `mira.yaml` that still has it gets a repair "Make a token for Paperless in Mira's access tokens and enter it there", and the inbox is off until then |
| 13 | Knowing who is admin (2026-12-12, tried) | Home Assistant reports a change of a user: `user_updated` with the `user_id` when a user is made admin (seen on the test HA 2026-12-12, compat check HC-12; also fired for any other change of the user, `auth/__init__.py`), `user_added`, `user_removed`. The service keeps the list and reads it again on these events: no polling, no asking per call |
| 14 | What `user` and `automation` may (2026-12-12, maintainer) | What an action or an `ai_task` entity offers them today: nothing is taken away. Home Assistant itself lets a user who is no admin call any action; being stricter than it gains little in a household. Urgent messages (a call) are the one case with real harm; narrowed later, by a decision of its own, if needed |
| 15 | Refused calls of the integration (2026-12-12, maintainer) | A log line each, and the repair after the second refusal in a row; not shown in the page's section "Zugangs-Tokens" (which shows a partner token's activity) |
| 16 | A token's kind (2026-12-12, maintainer; the column changed the same day) | Is no longer read; the column `kind` stays in this transition, written for every new token (its first role of partner, companion, inbox), so an older build on the same database keeps working (it refuses an inbox token's calls, which is fine), and goes in a later step. A named token has a name, its roles, its prefix and, for a companion's token, the companion it belongs to. What the kind did is done by: the roles (what it may; what the page shows), the role `partner` (`X-Partner-User` is believed only from a caller with it), the link to its companion (`companion.register` for that companion only; deleting the token ends its registration), one prefix for every named token |
| 17 | Companions sign too (2026-12-12, maintainer) | A companion (such as mira-pro) is a client like the integration and signs its calls the same way: its own Ed25519 key, the public key handed over with its pairing request and pinned when the owner allows it; `for` is the companion itself. No stages: no companion is sold yet, so the service and the companion change in the same step ([Companions](companions.md); a companion's side may break with the service's) |
| 18 | Who stays a bearer token | The inbox token (2026-12-12, maintainer): Paperless sends a fixed header and cannot sign. A partner token (only `status.read`): proposed |
| 19 | How the JWT travels (2026-12-12, maintainer) | Beside the token, not instead of it: `Authorization: Bearer <the token>` as today, the JWT in `X-Mira-Call`, as DPoP (RFC 9449) carries its proof beside the access token. An older service ignores the unknown header (stage 1), and the pairing, which proves with the token (`/v1/prove`, the rejoin key), stays as it is. Whether the token goes later, the JWT alone in `Authorization` and the pairing proving with the key, is a tidy-up of its own, decided then |
| 20 | Where a route's right stands (2026-12-13, maintainer) | At the route itself: `api.Route` gets a field `Right`, set in the route's registration beside its method and path, so whoever reads an endpoint sees its right there. The rights move from `internal/access` to `internal/api` (`access` imports `api`; a field of `access`'s type would make a cycle); the roles and what each may (`roleRights`, `Allows`) and the check stay in `access`. The separate table of patterns (`routeRights`) goes. A route is either `Open` or has a `Right`; one with neither or both stops the service at its start, naming the route, and fails PM-01 |
| 21 | The rights in the description (2026-12-13, maintainer) | `docs/openapi.yaml` names per operation its right (`x-mira-right`), the roles that have it (`x-mira-roles`, derived from `roleRights`, never written by hand) and, for people (tools such as Swagger UI do not show `x-` fields), a line "Right: … (roles: …)" at the end of its description. The signed call is a security scheme of its own, `signedCall` (`apiKey` in the header `X-Mira-Call`, its claims described), required together with `bearer` on every operation that is not open (`security: [{bearer: [], signedCall: []}]`); where a role that stays a bearer token has the operation's right (`partner`, `inbox`, decision 18), `{bearer: []}` alone is a second way, so `GET /v1/status` and `POST /v1/inbox/paperless` list both; an open operation needs neither, as before (`security: [{}]`). The text of `bearer` says that a token's roles say what it may |
| 22 | The health without a signature (2026-12-14, maintainer; issue #15) | `GET /v1/health` with only the integration's token is answered even once a key is pinned, with the role `integration`. The integration's setup of 0.51.0 asks it unsigned right after the pairing (which pins the key) to see whether the service has started, so every new pairing ended in "token rejected". The health says only whether the service runs, its version, id and model; the integration's setup signs its calls from 0.51.1 on (step 11) |

## The rights

Every route of the interface belongs to exactly one right. `.own` covers what is the caller's own (their memory,
voice, plans, messages), `.all` everyone's.

### The interface

| Right | Routes |
|---|---|
| `status.read` | `GET /v1/status`, `GET /v1/health`, `GET /v1/whoami` |
| `conversation` | `POST /v1/conversation`, `POST /v1/conversation/reset` |
| `messages.send` | `POST /v1/messages` |
| `quiet_mode.set` | `PUT /v1/quiet_mode` |
| `jobs.run` | `POST /v1/jobs/{skill}/{job}/run`: `mira.run_job` ([Starting a scheduled job from Home Assistant](run-job.md)) |
| `tasks.judge` | `POST /v1/assess`, `POST /v1/decide`, `POST /v1/check` |
| `agents.run` | `POST /v1/agent`, `/v1/agent/result`, `/v1/agent/cancel`, `/v1/agent/skill` |
| `models.evaluate` | `POST /v1/evaluate` |
| `models.generate` | `POST /v1/generate` |
| `models.complete` | `POST /v1/complete` |
| `mail.deliver` | `POST /v1/mail` |
| `inbox.deliver` | `POST /v1/inbox/paperless` |
| `ha.read` | `GET /v1/ha/states/{entity_id}` |
| `ha.act` | `POST /v1/ha/services/{domain}/{service}` |
| `skills.connect` | `GET /v1/oauth/{skill}`, `PUT /v1/oauth/{skill}/token` |
| `skills.reload` | `POST /v1/skills/reload` |
| `companion.register` | `PUT`, `DELETE /v1/companions/{name}`, the caller's own name only |
| `service.setup` | `POST /v1/setup`, `/v1/setup/probe`, `/v1/setup/models`, `GET /v1/setup/providers`, `POST /v1/unpair`, `POST /v1/cleanup` |
| `service.backup` | `GET /v1/backup`, `POST /v1/restore` |
| `diagnostics.read` | `GET /v1/diagnostics` |
| `eval.reset` | `POST /v1/eval/reset` (eval mode only) |

### The page (`/v1/ui/…`)

| Right | What |
|---|---|
| `page.view` | the catalog, agents, settings read, entities, schedules, tasks and their log, urgent calls, connections, companions |
| `me.read` | `GET /v1/ui/me` |
| `memory.own` | the caller's own facts: read, change, delete, export, import |
| `memory.all` | all memory, talking points, the learning log, compacting |
| `plans.own` | the caller's own plans: read, delete |
| `messages.own` | the caller's own messages: read, acknowledge |
| `voice.own` | the caller's own voice: read, enroll, assign, delete |
| `voice.all` | every person's voice |
| `tasks.manage` | tasks: activate, pause, delete, try |
| `skills.try` | try a tool, a skill's setup tool, run a schedule now, check an MCP server, check and list models |
| `config.edit` | models, agents, skills, settings, jobs and schedules, the remote address, Home Assistant's connection, restart |
| `access.manage` | access tokens: list, make, delete, activity; companions' requests: allow, decline; the companions' pages |
| `ha.config` | `PUT`, `DELETE /v1/ui/ha`: what Home Assistant manages (persons, rooms, exposure), the integration's own sync (found building step 2: a call of the integration itself, not an edit on the page) |
| `messages.ack` | `POST /v1/ui/messages/{id}/ack`: the action `mira.ack_message` and the page's acknowledging (found building step 2: an automation may ack today, decision 14) |
| `memory.compact` | `POST /v1/ui/memory/compact`: the button "Profil verdichten" (found building step 2: any user may press it today, decision 14) |

### Not rights

The pairing (`/v1/pair`, `/v1/prove`, a companion's request), a remote agent's push (its call's own token) and the
interface's description (`/v1/openapi.*`) secure one process each, not a caller; they stay as they are.

## The roles

| Role | Who has it | Rights |
|---|---|---|
| `admin` | a Home Assistant admin, through the integration | every right |
| `user` | a Home Assistant user who is no admin | `status.read`, `conversation`, `me.read`, `memory.own`, `plans.own`, `messages.own`, `messages.ack`, `voice.own`, `tasks.judge`, `agents.run`, `models.evaluate`, `models.generate`, `messages.send`, `quiet_mode.set`, `jobs.run`, `memory.compact` |
| `automation` | a call of the integration without a user: an automation, a script it started | `status.read`, `conversation`, `messages.send`, `messages.ack`, `quiet_mode.set`, `jobs.run`, `tasks.judge`, `agents.run`, `models.evaluate`, `models.generate`, `memory.compact` |
| `voice` | a turn at a satellite | `conversation` |
| `integration` | the integration's own calls | `status.read`, `service.setup`, `service.backup`, `diagnostics.read`, `mail.deliver`, `skills.connect`, `ha.config`; `page.view` and `config.edit` for the integration's options flow, which only an admin opens in Home Assistant (found building step 2) |
| `partner` | a partner token | `status.read` |
| `companion` | a companion token | `status.read`, `companion.register`, `skills.reload`, `models.complete` |
| `inbox` | an inbox token | `inbox.deliver` |

- The page rights of `user` are what `panel._allowed` lets a user who is no admin do today; nothing more.
- `user` and `automation` keep what an action or an `ai_task` entity offers in Home Assistant today
  (`tasks.judge`, `agents.run`, `models.*`, `messages.send`, `quiet_mode.set`; decision 14).
- Inside a conversation the person's rights stay as today: the agents' rights, the hooks, privacy.

## The signed call

### What the integration sends

Every call of the integration carries, beside the token (Backwards compatibility), a JWT in the header
`X-Mira-Call`:

```
header  {"alg": "EdDSA", "typ": "mira-call+jwt", "kid": "<the key's id>"}
payload {"iss": "<the config entry's id>", "iat": 1797108000, "exp": 1797108060, "jti": "<random>",
         "htm": "POST", "htu": "/v1/generate", "bh": "<base64url SHA-256 of the body>",
         "for": {"user": "<Home Assistant user id>"}                // or
         "for": {"satellite": "assist_satellite.x", "device": "<device id>"}   // or
         "for": {"automation": true}                                // or
         "for": {"integration": true}}
```

- `for` comes from the Home Assistant `Context` of what the integration is doing: an action's, a turn's, an AI
  task's. `user` when the context has a user; `satellite` (and `device`) for a turn at a satellite without a user;
  `automation` when there is neither; `integration` for the integration's own calls.
- The private key is in the config entry's data (Home Assistant's storage, as every integration's secrets). It is
  never sent and never logged.

### What the service checks

1. The signature against the pinned public key (`kid`); the `iss` is the paired integration.
2. `htm`, `htu`, `bh` against the request: a JWT is good for this one call.
3. `iat` and `exp`: at most 60 s apart, `exp` not passed, `iat` not more than 30 s ahead (two clocks on one network).
4. `jti` not seen before; seen ids are kept until their `exp` has passed, in memory: after a restart a JWT seen
   before it could be used again within its 60 s (named here, accepted: a restart is rare, the window short).
5. The roles from `for`: a `user` is looked up in Home Assistant's users: admin → `admin`, else `user`; an unknown
   user → refused. The service reads the users (`config/auth/list` over its connection) at its start and keeps them;
   it subscribes to `user_added`, `user_updated` and `user_removed` and reads the list again on each (decision 13).
   Admin is what Home Assistant counts as one: the owner, or active and in the group `system-admin`.
6. The call's right against the roles; then the handler.

**When it fails**: a missing or bad signature, a JWT for another call, a passed `exp`, a `jti` seen before → 401 with
what failed (never the token or the JWT); a right the roles do not have → 403 naming the right. Each writes a log
line with the route, the `for` and what failed (decision 15). The integration turns a 401 into a repair "Mira and Home Assistant must be paired again" after
the second refusal in a row (a single one may be a clock): counted on its status call, every 60 s, so a refused
service shows it within two minutes; any other answer of the status call does not count, a call taken removes the
repair (PM-13, built 2026-12-13 in the integration: `coordinator.py`, repair `pair_again`).

**What it costs**: per call one Ed25519 signature (integration) and one check (service), each well under a
millisecond; a SHA-256 of the body; a lookup in a map of seen ids. Home Assistant's user list is read at the start
and on each of the three user events, one call over the existing connection.

### Named tokens

The partner, companion and inbox tokens stay bearer tokens (decision 11): they are made by Mira and kept as a hash,
so a leak of the service's database gives no token. A token has (decision 16):

| Field | Meaning |
|---|---|
| `name` | as today, unique regardless of case |
| `roles` | one or more of the roles above; what it may is what any of them allows |
| `companion` | the companion it belongs to, for a token made at a companion's pairing; empty for one made on the page. `companion.register`, `models.complete` and `skills.reload` act for that companion only and need it; deleting the token ends its registration, as today. Kept where it is today: the registration's `token_id` (one truth, no second column) |
| `prefix` | its first characters, for recognising it; a new token starts with `mira_t_`, the old `mira_p_` and `mira_c_` stay recognised |

- **The column `kind` stays for now, no longer read**: a row of today gets its roles from it at the migration
  (`partner` → the role `partner`; `companion` → the role `companion` and the link to the companion of its name),
  and every new token still writes it (`partner`, `companion` or `inbox`), so an older build on the same database
  keeps working. It goes after the release that no longer reads it (step 8).
- **When the migration meets something odd**:
  - a companion token whose companion has no registration any more: it keeps the role `companion` without a link, so
    it may call nothing that is a companion's own (`companion.register`, `models.complete`, `skills.reload`); a log
    line at every start names the token until it is deleted; the page lists it as "Companion … (ohne Anmeldung, bitte
    löschen)";
  - a row with a kind other than `partner` and `companion` (none is known): it gets no role and may call nothing; a
    log line at every start names the token; the page lists it "ohne Rolle";
  - the migration itself fails (the database): the service does not start, and the error names the migration, as
    every migration of Mira's ([Database](../database.md)).
- **`X-Partner-User`** is believed only from a caller with the role `partner` (as today with a partner token).
- **What the page shows a named token** (today a partner and a companion see the house's memory only) comes from its
  rights: without `memory.all` it sees no person's memory.
- **The section "Zugangs-Tokens"** shows each token's roles instead of its kind; a token is made there with its
  roles (the inbox's: `inbox`); a companion's token is made only by its pairing.

### A companion's signed call

A companion signs as the integration does (decision 17), with its own key:

- **The key**: the companion makes an Ed25519 key pair once and keeps the private key in its own data; its
  `POST /v1/companions/requests` carries the public key (`public_key`, base64url) beside what it carries today.
  The owner allowing the request pins the key with the companion's token.
- **Every call** carries the companion token (as today) and `X-Mira-Call` with `"for": {"companion": "<its name>"}`;
  the service checks it as an integration's call, against the companion's pinned key.
- **A companion paired before this step** pins its key on its first signed call with its token (trust on first use,
  as the integration's); from then on its token alone is refused.
- **In the companion (mira-pro)**: its client to Mira (`internal/mira`, the one function that sends every call) signs
  each call; its pairing request sends the public key; its fake of Mira (`fakemira`) checks the signature as Mira
  does, so its tests fail when it signs wrongly.

**When it fails**: a request with a public key that is no Ed25519 key → 400 naming `public_key`, nothing pinned; a
signed call with a key other than the pinned one → 401 "another key is pinned for this companion: pair it again",
and a log line with the companion's name and the key's id; a call with only the token once a key is pinned → 401
"this service expects signed calls"; the companion shows its own error as today (its status page, its log).

## Backwards compatibility

The rule ([Versions](versions.md)): a new field is optional both ways, and each side names the oldest partner it
works with. The change rolls out in three stages; each is a release.

| Stage | Service | Integration | An older partner |
|---|---|---|---|
| **1. Both ways** | Takes a call with a JWT (checked, roles from `for`) and, as today, a call with only the token (role `admin`, as everything today), with a log line once per start "the integration does not sign its calls yet". Pins a public key at the pairing, or on the first call that carries one with the integration's token (trust on first use, while no key is pinned) | Makes its key, hands it over (pairing, or on its next call), signs every call, the page proxy's too (and still sends the headers) | An old integration keeps working as today; a new integration with an old service: the service ignores `X-Mira-Call` (an unknown header) and the token works as today |
| **2. Signed once pinned** | Once a key is pinned, a call with only the token is refused (401 "this service expects signed calls"): a token that turns up somewhere is no longer enough; only `GET /v1/health` is still answered (decision 22) | As stage 1 | An integration older than stage 1 after a key was pinned (it was downgraded): its calls are refused; the service raises `MinIntegration` to stage 1's version, so the integration's repair "update the integration" names it |
| **3. Headers go** | `X-Mira-HA-User` and `X-Mira-HA-Admin` are no longer read; the page's user comes from the JWT's `for` | The page proxy stops sending the headers | Only versions from stage 1 on are supported (`MinIntegration`) |

- **When handing the key over fails**: a pairing with a `public_key` that is no Ed25519 key → 400 naming the field,
  nothing pinned, the integration's setup shows the error; a key on first use while another is pinned → 401 "another
  key is pinned: pair again", a log line, and the integration's repair to pair again.
- **Stage 1 can be released alone**: it changes nothing for a household until the integration is updated, and then
  only that calls are signed.
- **Trust on first use** (stage 1, an integration paired before): the first call with a key and the integration's
  token pins the key. Whoever has the token at that moment could pin their own key, but could do everything anyway;
  afterwards the token alone is worth nothing (stage 2). A key once pinned changes only by pairing again.
- **Named tokens**: their roles and companion link come from their kind once, at the migration of step 1; a partner
  or a companion notices nothing; an old prefix stays valid.
- **The inbox** (decision 12): the old setting goes at once; the repair says what to do.

## Steps

1. **Rights and roles in the service**: the list of rights, the roles, every route mapped to one right (a test that
   no route is without one); the named tokens' roles and companion link instead of their kind (decision 16, a
   migration of the table `access_tokens`, with its odd rows); the check in front of the handlers. No behaviour
   changes: the integration's token is `admin`, every existing token keeps what it may. Touches the service only.
   Built 2026-12-12: `internal/access` (the rights, the roles, `RouteRights`), the migration `0046_access_token_roles`;
   a named token's call on an open route or a path no route serves is refused as well (403).
2. **The integration signs, stage 1**: the key at the pairing and on first use, `X-Mira-Call` made in the integration
   (the page proxy too, still with its headers) and checked in the service, roles from `for`, Home Assistant's users
   kept by their events; calls with only the integration's token still work. The service's side built 2026-12-12:
   `internal/access` (`signed.go`: the JWT checked with Go's `crypto/ed25519`, the key pinned at the pairing or on
   first use, as the JWT's header `jwk` carries it), `internal/ha/users` (read in the background, again on the three
   events and on every connection), the pairing's `public_key`, the keys in `kv` (docs/database.md). The integration's
   side built 2026-12-12: `signing.py` (the key in the config entry, made once for an entry from before;
   the JWT with `cryptography`, which Home Assistant ships), every call naming whom it is for (an action's and an
   entity's context, a turn's user or satellite, the integration's own calls), the page proxy signing for its user,
   the pairing handing over the public key. The JWT's body hash is over the bytes the session sends (Home
   Assistant's own JSON serialiser). Touches the service and the
   integration; the integration's minimum service is raised to this service (`MIN_SERVICE`) only if a signed call
   to an older service fails (it does not: the header is ignored there).
3. **Companions sign** (decision 17): the public key with the pairing request, pinned when allowed or on first use;
   companions' calls checked and required signed at once. Touches the service and mira-pro in the same step. The service's
   side built 2026-12-12: `public_key` in `POST /v1/companions/requests` (400 naming it when it does not read),
   pinned when the owner allows the request; every call of a companion token but `GET /v1/whoami` needs a JWT whose
   `for` names its companion. mira-pro's side not built yet: until it signs, its calls are refused (no companion
   is sold, decision 17).
4. **The inbox as a named token** (decision 12): making a token with the role `inbox` in the section
   "Zugangs-Tokens", the inbox taking only such a token, the skill setting `inbox_token` gone with its repair.
   Touches the service, the page and the skill `paperless`. Built 2026-12-12: `POST /v1/ui/tokens` (admins only, the
   role `inbox` only), the inbox asking the caller's right `inbox.deliver`, the repair (kind `inbox_token`). The
   setting stays declared in the skill as "no longer read": a skill with a setting it does not declare does not start,
   which would take the whole skill `paperless` away instead of only the inbox.
5. **Stage 2**: a pinned key requires signed calls of the integration; `MinIntegration` raised to step 2's
   integration. Touches the service. The check built 2026-12-12 (PM-32); `MinIntegration` not yet raised: the
   signing integration's version depends on how the releases are cut (0.51.0 on main is the decision models' without
   signing).
6. **Stage 3**: the service no longer reads `X-Mira-HA-User`, `X-Mira-HA-Admin`; the page's user comes from the
   JWT; the integration's page proxy stops sending them. Touches the service and the integration. The service's side
   built 2026-12-12: for a signed call the check sets both headers itself from the JWT's user and Home Assistant's
   admin flag, whatever the client sent (PM-60, PM-61). The integration still sends them, for a service of stage 1:
   dropping them needs `MIN_SERVICE` at this service, decided with the releases.
7. **The guide**: the section "Zugangs-Tokens" with the inbox token; what an update of the integration changes; in
   both languages. Built 2026-12-12: the section "Zugangs-Tokens" (roles, the token for Paperless), the inbox's step 5, the
   signed calls under Security; German and English.

8. **The column `kind` goes**, after the release that no longer reads it: a migration drops
   `access_tokens.kind`; the store stops writing it.
9. **The right at the route, and in the description** (decisions 20 and 21): `Right` in `api.Route` and set in every
   registration; the rights in `internal/api`; `routeRights` gone, `RouteRights` built from the routes' own fields;
   the generator writing `x-mira-right`, `x-mira-roles`, the line in the description and the schemes `bearer` and
   `signedCall`; `docs/openapi.yaml` written anew. No behaviour changes: every route keeps the right it has. When it
   fails: a route without a right, or open with one, stops the service at its start with an error naming the route
   (as `NewRouteRights` does today), and PM-01 fails naming it; a description that does not match the code fails the
   OpenAPI test, naming the route (its decision 9). Touches the service only.
   Built 2026-12-13: the rights in `internal/api/rights.go`, `Route.Right`, `access.RolesWith` for the description.
   It also mended a fault of step 4: the inbox's route was registered open, so the check refused every named token
   on it, the inbox token too (403, "it is for callers without a token"); with its right `inbox.deliver` at the route
   the inbox token passes (`TestPM51_TheServicesInboxRouteTakesAnInboxToken`, with the service's own routes; the
   test of step 4 had built its routes from the old table).
10. **The health without a signature** (decision 22, issue #15): the check takes `GET /v1/health` with only the
    integration's token while a key is pinned, with the role `integration`, and says so in a log line once per start
    ("the integration reads the health without signing"); every other call with only the token stays refused (PM-32).
    When it fails: nothing new fails here; a refused call is as in stage 2. Touches the service only. Built
    2026-12-14 (PM-36).
11. **The integration's setup signs** (issue #15): the setup dialog's client signs with the key the dialog makes and
    hands over at the pairing (the issuer is the dialog's flow, the entry does not exist yet), so its waiting for the
    start and its later calls pass a service of stage 2. When it fails: a call refused anyway shows "token rejected"
    as before. Touches the integration only; built 2026-12-14 (PM-37, pytest in miraassist/mira).
