# Subscription sign-in – spec

Status 2026-12-17: checks C1–C7 done (C4–C7 with a ChatGPT Plus account); steps 1 to 5 built, not released. Scenarios:
[subscription-sign-in.feature](subscription-sign-in.feature).

## Goal

A user with a ChatGPT or Claude subscription wants Mira to use it instead of paying for an API key. When a model is
added on the page "Modelle", **the access is a choice**: an API key as today, or the subscription. For OpenAI the
subscription is a **sign-in with a device code**: Mira shows a code, the user enters it at OpenAI, Mira gets tokens,
keeps them and renews them herself. For Anthropic it is a **token the user makes with `claude setup-token`** and enters
like a key; it holds a year and is not renewed.

The concept it hangs on: a **connection** ([Connections](oauth.md)): tokens kept in Mira's database, sealed like the
secrets file, renewed by Mira when they run out, a 401 renewed once and repeated once, an expired connection a repair.
Departures, each with its reason:

- **No login through Home Assistant.** A connection's login needs a redirect to Home Assistant and a client id and
  secret the user registers. Neither exists here: OpenAI's sign-in takes only the public client id of Codex, whose
  redirect goes to `localhost`; its device code needs no redirect at all. So the Mira service runs the sign-in itself,
  and it works on Mira's page outside Home Assistant too.
- **A model entry, not a skill**, holds it: `token: subscription` beside `token: ${…}`.
- **A second way to talk to the model** (OpenAI only): the subscription's tokens are taken only by
  `chatgpt.com/backend-api/codex`, which speaks the Responses API, not `/chat/completions` (C3, C4).

## Decided

1. **Both providers in one spec** (2026-12-17, the maintainer). Whether the providers allow it is not Mira's
   question (2026-12-17, the maintainer).
2. **Anthropic's token is not tried by us** (2026-12-17, the maintainer): a user tries it and reports or not. The
   guide does not describe either subscription access.
3. **The shortcut of an API key from the sign-in is not taken** (2026-12-17, checked, C3): OpenAI refuses the
   exchange for an account without an API organization.
4. **The sign-in runs in the Mira service** (2026-12-17): device code, no redirect, no integration involved (above).
5. **Asking OpenAI until the sign-in is done is polling**, and the spec says why: the device code flow has no other
   signal; OpenAI names the interval (5 s) and the bound (15 minutes).
6. **One renewal at a time per model** (2026-12-17): OpenAI replaces the refresh token at every renewal (C2), and a
   refresh token used twice is refused ("already used", Codex's own message). Two turns that find the token run out
   wait for the same renewal.
7. **Anthropic's token is told by its form** (2026-12-17): a token starting with `sk-ant-oat` goes as
   `Authorization: Bearer` with `anthropic-beta: oauth-2025-04-20` instead of `x-api-key`. No new field: the
   page's choice only changes the field's label and hint (convention over configuration). The header is an
   **assumption** from community sources (decision 2: not tried).

## On the page "Modelle"

Adding a model with the provider **OpenAI** or **Anthropic** shows **"Zugang"**:

- **OpenAI:** "API-Schlüssel" (as today) or **"Mit ChatGPT-Abo anmelden"**. The latter shows a button
  "Anmelden"; after the click the page shows the code and the link `https://auth.openai.com/codex/device`, and
  "Warte auf die Anmeldung …". When the sign-in is done the page shows "Angemeldet" and the model list of the
  subscription (C5); the user picks a model and saves. An entry already signed in shows "Angemeldet", "Neu anmelden"
  and "Abmelden".
- **Anthropic:** "API-Schlüssel" (as today) or **"Abo-Token"**: the same field, labelled "Token aus
  `claude setup-token`", with the hint "Im Terminal `claude setup-token` ausführen und das Token hier einfügen".

Other providers and servers of one's own show no choice.

## In mira.yaml

```yaml
models:
  chatgpt:
    endpoint: https://chatgpt.com/backend-api/codex
    model: gpt-6.3-astra        # one of the subscription's models (C5)
    token: subscription         # the sign-in's tokens, kept and renewed by Mira
    privacy: cloud
  claude:
    endpoint: https://api.anthropic.com/v1
    model: claude-sonnet-4-5
    token: ${MIRA_MODEL_CLAUDE_TOKEN}   # sk-ant-oat…, from claude setup-token
    privacy: cloud
```

- `token: subscription` is allowed only with the endpoint `https://chatgpt.com/backend-api/codex`; elsewhere it is a
  configuration error naming the model. That endpoint without `token: subscription` is one too.
- The tokens are not in mira.yaml nor the secrets file: they change with every renewal, so they are state (as
  [Connections](oauth.md), decision 2): table `model_sign_ins` (model name, access token, refresh token, account id,
  expiry), sealed with `MIRA_SECRET_KEY`.
- **Renaming** a model on the page moves its row; **deleting** it deletes the row. A sign-in made on the form of a
  new model that is then not saved stays as a row under that name, unused, until the name is signed out.
- **A model check that fails** (on the page or when saving) writes a log line with the model, the reason and the
  answer (2026-12-17, the maintainer: 2A): once, saving `gpt-6-luna` was refused and could not be repeated; without a
  line its cause was lost.
- **The model's check on the page** asks it once through the sign-in ("Antworte nur: ok"); the context size is not
  asked (the endpoint's list names none, C5): the form takes `main`'s, as for a server that does not say.
- **`mira check`** does not ask such a model: it names it as signed in with a subscription, to be seen on the page.

## The sign-in (OpenAI), step by step

1. **Page → service:** `POST /v1/ui/edit/models/<name>/sign-in` (the page's right to edit the configuration). The service asks
   `POST https://auth.openai.com/api/accounts/deviceauth/usercode` with the client id and answers the page with the
   code, the link and the interval. *Fails:* OpenAI does not answer or answers another status → the page shows
   "Anmeldung bei OpenAI nicht möglich" with the status; a log line with the status and the answer's start.
2. **Service, in the background:** asks `POST …/deviceauth/token` every interval (decision 5) until 200, at most
   15 minutes. 403 or 404 means "not yet", except 403 with the code `deviceauth_user_code_expired` (checked 2026-12-17), which ends at once. *Fails:* another status, or 15 minutes over → the sign-in ends, a log line
   with the status, the page shows "Anmeldung abgebrochen" on its next question. A second click on "Anmelden" ends the
   first sign-in and starts a new one.
3. **Service:** exchanges the code at `POST https://auth.openai.com/oauth/token` (`grant_type=authorization_code`,
   the code, the `code_verifier` the answer of step 2 brings, `redirect_uri https://auth.openai.com/deviceauth/callback`,
   the client id). Reads the account id from the access token (claim `https://api.openai.com/auth` →
   `chatgpt_account_id`). Stores the tokens (C1). *Fails:* status other than 200, or no refresh token, or no account
   id → nothing stored, log line with the status and the answer's start (no token), the page shows the error.
4. **Page:** asks `GET /v1/ui/edit/models/<name>/sign-in` when the form opens and every 3 seconds while it shows
   the code (the page's own waiting, ends with the sign-in): `none`, `waiting`, `signed_in`, `failed`, `expired` (with
   the text).
5. **Abmelden** (`DELETE` on the same address): deletes the row; the model then fails as "not signed in" (below). Revoking at OpenAI is left to the
   user.

The sign-in is kept in memory while it runs (one per model); a restart of the service ends it, the page then shows
"Anmeldung abgebrochen".

## The model list (OpenAI)

The page asks `GET https://chatgpt.com/backend-api/codex/models?client_version=<v>` after the sign-in and offers the
`slug`s, without those OpenAI marks `visibility: hide` (2026-12-17, the maintainer: 3A; among them `codex-auto-review`,
a model of Codex's own reviews, and older ones Codex does not offer either). Each entry also names its plans
(`available_in_plans`); the list a signed-in account gets holds only models of its plan (C5). The list depends on the
`client_version` (C5): Mira names a version of Codex as a constant in the code (0.178.0 when written) and raises it
with Codex. *Fails:* another status → the page shows the status and lets the model name be typed; a log line with
the status and the answer's start.

## Renewing and using (OpenAI)

- **Renewing:** before a call, when the access token runs out within 5 minutes (as Codex), Mira renews with
  `grant_type=refresh_token` at `auth.openai.com/oauth/token` and stores the new access and refresh token at once
  (C2). One renewal at a time per model (decision 6).
- **A 401 of the model** with a token that should be valid: renew once and repeat the call once (as
  [Connections](oauth.md)).
- **Errors of the renewal** ([Retries](retry.md)): a lost connection, a timeout, 429 or 5xx is retryable, the turn
  fails with "the model cannot be reached" and the tokens stay; 400 or 401 (refresh token expired, used, revoked) is
  fatal: the row is deleted, the model is "signed out" (below).
- **Not sent, not checked:** `temperature` and `max_tokens` are left out (the endpoint's models think; C4 called
  without them). A structured answer goes as `text.format` (`json_schema`, not strict); that form was not part of
  C4–C7 and is an assumption until an agent with an answer form runs on such a model.
- **The call:** `POST https://chatgpt.com/backend-api/codex/responses` with `Authorization: Bearer <access token>`,
  `store: false`, `stream: true` (C4: nothing else is required, a call without streaming is refused). With
  `store: false` every request carries the whole conversation, the earlier `function_call` items included (C7). The client translates Mira's chat request
  (messages, tools, tool results, `reasoning_effort`) into the Responses API's form and its streamed events back
  into Mira's answer: text, tool calls, usage. What Mira cannot read is an answer that cannot be read
  ([Models](models.md), decision 15).

## When it fails, and who learns of it

| What | Who learns it |
|---|---|
| Not signed in (`token: subscription`, no row) | the turn ends with the model's failure sentence; `/v1/status` problem source `model` "nicht angemeldet"; the page shows "Anmelden" |
| Signed out (refresh refused) | as above, text "Anmeldung abgelaufen, bitte neu anmelden"; a repair in Home Assistant (as an expired connection); log line with the status |
| Renewal not reachable | the turn's failure "not reachable"; log line; the tokens stay, the next call tries again |
| Anthropic's token refused (401, also after a year) | as every refused key today: the model's failure with the server's answer ([Models](models.md), When a model fails) |
| Subscription limit (429 of the codex endpoint) | as every 429 today: retried as [Retries](retry.md) says, then the model's failure; a fallback model takes over where configured |

## Safety

- **Tokens reach no model, no prompt, no log**; the page shows only whether a model is signed in and the account's
  e-mail address is not shown either.
- **Stored sealed** with `MIRA_SECRET_KEY`, as connections.
- **The tokens go only to** `auth.openai.com` (renewal) and `chatgpt.com/backend-api/codex` (calls).

## Costs

- **Sign-in** (once): 1 request for the code, one every 5 s while the user signs in (at most 180), 1 exchange,
  1 database write.
- **Using:** no extra call while the token is valid (C1: 10 days); then 1 renewal and 1 write before the call; the
  turn waits for it.
- **Anthropic:** none beyond today.
- Nothing grows with the number of items; one row per signed-in model.

## Checks before building

| # | Transition | Signal | How it arrives | Checked |
|---|---|---|---|---|
| C1 | Device code → tokens | 200 of the code exchange with access, refresh and id token | answers of `deviceauth/usercode`, `deviceauth/token`, `oauth/token` | 2026-12-17 with the maintainer's account (plan free): `expires_in` 864000 (10 days), refresh token there |
| C2 | Renewal | 200 with new access and refresh token | answer of `oauth/token` | 2026-12-17: new access token (10 days), a new refresh token |
| C3 | API key from the sign-in | — | `oauth/token` token exchange `openai-api-key` | 2026-12-17: refused, 401 `invalid_subject_token` "Invalid ID token: missing organization_id" (decision 3) |
| C4 | A call with the access token | streamed answer at `backend-api/codex/responses` | the answer's events | 2026-12-17, plan plus: 200, events `response.created`, `…in_progress`, `…output_item.added`, `…content_part.added`, `…output_text.delta`, `…metadata`, `…output_text.done`, `…content_part.done`, `…output_item.done`, `…completed` (with `usage`). Only `Authorization` is required: the answer is the same without `originator`, without `ChatGPT-Account-Id` and without `OpenAI-Beta`. `stream: false` is refused (400 "Stream must be set to true"). Plan free (earlier run, `client_version` 0.99.0): every model refused with 400 `model_not_in_accessible_catalog` |
| C5 | The subscription's models | a model list | `GET backend-api/codex/models?client_version=<v>` | 2026-12-17: without `client_version` 400 (field required); with it 200, `models[].slug`. Plan plus with 0.178.0 (Codex's version that day): 13 models (`gpt-6.3-astra` … `gpt-5.6-luna`, `codex-auto-review`); plan free with 0.99.0: only `codex-auto-review`. Whether the plan or the version made the difference is not known (both changed) |
| C6 | Old refresh token after a renewal | refused | answer of `oauth/token` | 2026-12-17: right after the renewal the old refresh token is still taken (200, new tokens): a grace time at least; decision 6 stays |
| C7 | Tool calls and their results through the Responses API | `function_call` events, `function_call_output` taken | the answer's events | 2026-12-17, plan plus: a strict function tool gives `response.function_call_arguments.delta`/`.done` and an `output_item.done` of type `function_call` with `name`, `call_id`, `arguments`; the next request with the `function_call` item and a `function_call_output` of the same `call_id` in `input` (`store: false`) answers with text; `reasoning: {effort: low}` taken |

C4–C7 are checked with a small program outside the repository, as C1–C3 were, against the maintainer's account.
Anthropic's token is not checked (decision 2). For the Go tests a **fake** of `auth.openai.com` (device code, exchange,
renewal with a new refresh token each time, a refused renewal, a code that expired) and of the codex endpoint (model
list, streamed events, tool calls, a 401 for a token run out) is `internal/testsupport/fakecodex`.

## Steps

1. **Anthropic's token** (decision 7): the client sends a `sk-ant-oat` token as Bearer with the beta header (the
   page's choice "Abo-Token" comes with step 5). Scenarios SG-01, SG-02. Built 2026-12-17.
2. **Checks C4–C7.** Done 2026-12-17.
3. **The Responses API in the model client** for the codex endpoint: request, streamed events, tool calls, usage,
   errors. Scenarios SG-03 to SG-05. Built 2026-12-17 (`internal/llm/responses.go`, the fake
   `internal/testsupport/fakecodex`).
4. **The sign-in, the stored tokens, renewing**: table, endpoints, `token: subscription`, problems and repair.
   Scenarios SG-06 to SG-11. Built 2026-12-17 (`internal/signin`, table `model_sign_ins`).
5. **The page:** the choice "Zugang", the sign-in's code and state, "Neu anmelden", "Abmelden". Scenario SG-12
   (the page's endpoints and the editor; the form itself is seen by hand). Built 2026-12-17.

## What is not part of it

- The guide (decision 2).
- A sign-in through Home Assistant.
- Other providers' subscriptions (Gemini, Mistral).
- Revoking at OpenAI on "Abmelden".
