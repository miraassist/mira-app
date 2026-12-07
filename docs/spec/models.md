# Models

Status: steps 1 to 13 built (step 13, room for a model that thinks: 2026-12-07) (step 12, a content that is a list and an answer that cannot be read: 2026-12-07) (step 11, reasoning_effort none on Anthropic: 2026-12-06; step 10, structured answers from Anthropic: 2026-12-06) (step 9, when a local model comes back: 2026-12-05) (step 6, a failing model said and shown: 2026-11-07; step 7, warming up on the page: 2026-11-08; both released). Scenarios:
[models.feature](models.feature).

## Goal

Today three names are special: the model under `llm` is `main`, `routing` sends roles (voice, telegram, background,
delegate, tasks, mail) to models under `models`, and whether a model is local is guessed from its address in one
place, from the setup form's kind in another, and from "main is the local one" in a third. Instead:

- **A model is a named entry** with an endpoint, a model, a token and a **privacy** qualifier (`local` or `cloud`).
  How many requests it takes at once is its own setting.
- **`main` always exists.** An agent without a model takes `main`. It is in mira.yaml or comes from the integration's setup; a file with other models but no `main` takes it from the setup, and without that Mira waits for the setup (MO-02, changed 2026-10-24 for the page's editing). Whether the file names `main` is read with its variables put in: a flow mapping with a variable (`{token: ${KEY}}`) is no YAML before that (MO-69, 2026-12-06: such a file left Mira waiting for the setup without a word). Since 2026-11-24 the setup writes it into mira.yaml ([The main model in mira.yaml](main-in-file.md)).
- **Every agent names its model**, Mira's own ones too; `routing` goes.
- **A fallback** is configured by name, never implied.
- **Privacy is a rule:** an agent or a skill can require a local model.

## The models in mira.yaml

```yaml
models:
  main:                          # must exist
    endpoint: http://lmstudio:1234/v1
    model: qwen/qwen3-30b-a3b-2507
    privacy: local               # local | cloud, required
    parallel: 1                  # requests at once; default local 1, cloud 4
    cache_prompt: true
    context_tokens: 16384
  smart:
    endpoint: https://generativelanguage.googleapis.com/v1beta/openai
    model: gemini-flash-latest
    token: ${GEMINI_API_TOKEN}   # secrets from the environment, as everywhere
    privacy: cloud
    reasoning_effort: low
    context_tokens: 200000
    fallback: main               # only when configured
```

| Field | Meaning | Default |
|---|---|---|
| `endpoint` | the OpenAI-compatible address | required |
| `model` | the model's name at that address | required |
| `token` | the API key, usually `${…}` from the environment | none |
| `privacy` | `local`: the data stays in the own network; `cloud`: it leaves it | required |
| `parallel` | how many requests the model takes at once (Mira waits for a free one) | local 1, cloud 4 |
| `fallback` | another model's name, taken when this one fails | none |
| `max_tool_rounds`, `temperature`, `max_tokens`, `timeout`, `context_tokens`, `compact_at_fraction`, `reasoning_effort` | as today | taken from `main` when left out |
| `cache_prompt`, `warmup_on_start`, `warmup_on_prefix_change` | llama.cpp's prompt cache and warming it up | off |
| `pin_slots` | llama.cpp only: the slot per conversation channel (`voice`, `telegram`, `background`) | none |

- **`llm:` and `routing:` are gone.** A `mira.yaml` that still has them does not load; the error says what to write
  instead (`llm` → `models.main`; `routing` → `agents.<name>.model`). There are no users to migrate yet.
- **`parallel`** replaces the fixed "local 1, cloud 4" (agents.md, Decided 26) and the guess from the address.
- **Warming up** happens for the models with `warmup_on_start` / `warmup_on_prefix_change`, for the conversation
  channels whose agent takes that model. A cloud model is never warmed (it costs money and buys nothing).
  On the page "Models" one switch **"Vorwärmen"** sets both for a local model (step 7).
- **`pin_slots`** is the old `llm.slots` with `slot_pinning`, now per model; without it no `id_slot` is sent.

## Context size

How much context a model has depends on the model and, for a local server, on how it was loaded. Mira does not keep a
list of models; she asks the model's server once, when the model is set up, and the answer is written where one sees
it (decided 2026-10-25):

- **When:** at setup in Home Assistant (the integration's model, kept for `main`), and on Mira's page as soon as a
  model is chosen and has answered a trial request (the check of server, model and key). The field "Context (tokens)"
  then gets the size; there is no button and no hint. Never on her own afterwards: what is written holds, and can be
  changed.
- **How:** `GET <endpoint>/models` with the key as `Authorization: Bearer`; only Anthropic's own server also gets
  `x-api-key` and `anthropic-version` (OpenRouter, given `anthropic-version`, answers in Anthropic's form: a page of
  20 models). The model's entry is read for `context_length` (OpenRouter), `max_context_length` (Mistral),
  `max_input_tokens` (Anthropic) or `max_model_len` (vLLM). Two servers say it elsewhere: Google Gemini on its own
  model endpoint (`inputTokenLimit`, same key), LM Studio on `/api/v0/models` (`loaded_context_length`, the size the
  model was loaded with, which is what holds).
- **The value as said:** compaction already starts at 0.9 of it (`compact_at_fraction`), so no margin is taken off.
- **When nothing says it** (OpenAI): the field gets the size that holds without an entry (main's).
- Tried 2026-10-25: Gemini 1 048 576, Anthropic 1 000 000, OpenRouter's Gemini 1 048 576, a model loaded in LM Studio
  with 8192; OpenAI nothing.

## Which agent takes which model

Every agent names its model; without one it takes `main`.

- **A YAML agent** names it in its description (`model:`), as today. Instead of a model it may name one of Mira's own
  agents (`model: delegate`): it then takes that agent's model, whatever `mira.yaml` names for it when it runs, so a
  skill can ask for "the stronger model" without a setting (since 2026-10-28, the skill `regel`; since 2026-11-15 the
  skill `nachdenken`, which took the place of the conversation's tool `delegate`, [Agents](agents.md), decision 44).
- **Mira's own agents** get it in `mira.yaml` under `agents`, by their name, with only `model` and `privacy`:

  ```yaml
  agents:
    conversation.voice:    { model: main }
    conversation.telegram: { model: smart }
    delegate:              { model: smart }
    mail.read:             { model: main, privacy: local }
    mail.match:            { model: main }
    tasks.plan:            { model: smart }
  ```

  Any other field for one of Mira's own agents is a problem of that entry (it does not start, Mira does).
- What used to be a role is now each agent on its own. The roles of today and their agents:

  | Role (`routing`) | Agents |
  |---|---|
  | `voice` | `conversation.voice` |
  | `telegram` | `conversation.telegram` |
  | `background` | `skill.task`, `notify.compose`, `tasks.assess`, `tasks.decide`, `profile.compact` |
  | `delegate` | `delegate` |
  | `tasks` | `tasks.plan` |
  | `mail` | `mail.read`, `mail.match` |

## Privacy as a rule

- **An agent** may say `privacy: local` (YAML agents in their description, Mira's own under `agents`): it runs only
  on a model with `privacy: local`.
- **A skill** may say `privacy: local` under `metadata.mira`: every agent it uses must run locally: its own agents,
  the agents its target names, and for a mail skill `mail.read` and `mail.match`.
- **When the model does not fit:** an agent whose model is `cloud` although it must be local does not start; a skill
  whose agents do not fit does not start. Both are problems shown in Home Assistant (Repairs), with the model and
  the rule named. Mira starts all the same.
- **Fallback:** an agent that must run locally never falls back to a `cloud` model; such a fallback is skipped (and
  the call fails as without a fallback).

## Fallback

- A model's `fallback` names another model. It is taken when the model **fails**: after its retries an error, or its
  time is up. A model that is only busy (all `parallel` requests taken) is waited for, not passed by.
- **Chains** are allowed (`smart` → `lite` → `main`); a **circle** is an error when loading the config.
- The call takes the fallback's own settings (`max_tokens`, `timeout`, …). The log line of the run names the model
  that answered and that it was a fallback (`model=main fallback_from=smart`).
- Conversations take fallbacks too, as every agent.

## When a model fails (decided 2026-11-07)

Before, a voice turn whose model failed ended in Home Assistant's fixed sentence "Ich kann gerade nicht antworten. Bitte
versuch es gleich noch einmal." (the integration's, after the service's 502), whatever the reason. A model without its
key ran for hours like that (seen 2026-11-05); "try again" never helps there.

**Two causes are named**, from the model server's answer after the retries and the fallbacks:

| Cause | Recognised by | Mira says (DE / EN) |
|---|---|---|
| Key missing or refused | HTTP 401 or 403; or 400 whose body names the authorization or the API key (Gemini answers a missing key with 400 "Missing or invalid Authorization header") | „Mein KI-Modell lehnt meinen Schlüssel ab. Das muss auf meiner Seite unter Modelle behoben werden.“ / "My AI model refuses my key. It has to be fixed on my page under Models." |
| Not reachable | no HTTP answer: the address does not answer, the name does not resolve, the connection breaks off, the time is up | „Ich erreiche mein KI-Modell gerade nicht.“ / "I can't reach my AI model right now." |
| Answer not readable (decision 15) | an answer with status 2xx whose body or a stream event does not read as the chat answer Mira knows | „Mein KI-Modell antwortet in einer Form, die ich nicht lesen kann. In Home Assistant unter Reparaturen steht mehr.“ / "My AI model answers in a form I cannot read. Repairs in Home Assistant say more." |
| Anything else | | as before: the service's error, Home Assistant's fixed sentence |

1. **The turn ends with the sentence**: the engine returns the failure with the sentence to say; the conversation API
   answers it as the turn's text (200, also on the stream), so Home Assistant speaks it, and Telegram shows it. Not
   kept in the session's history: it is not the model's answer. When part of the answer was said already, it ends
   with "Da ist etwas schiefgegangen." as before ([Streaming](streaming.md), decision 5).
2. **A problem in `/v1/status`**: source `model`, name the model's name, text the cause with the server's answer
   ("Der Server lehnt den Schlüssel ab (401: …)." / "Der Server antwortet nicht: …" / "Die Antwort des Servers lässt
   sich nicht lesen: …"). Set on every failure of that model with one of the three causes, in a turn of any channel, also when its fallback then answered; gone with the
   model's next successful call. The integration shows it as a repair ("Miras KI-Modell {name} hat ein Problem" /
   "Mira's AI model {name} has a problem" since 2026-12-07, before "antwortet nicht", which an answer that cannot be
   read made wrong; the text, and: check the model on Mira's page under Models) and removes
   it with the problem.
3. **The log** keeps its line "model round failed" (model, time, error) as before.

**Not here:** checking a model's key at the start (the start warning "not healthy" stays as it is); agents outside a
conversation (they leave their error in their run, as before).

**Interface:** the source `model` is new. An older integration shows it with a skill's text and does not remove it
(as with the source `ha`, [Context](context.md)); service and integration come in the same release.

**Cost:** nothing on the green path; on a failure a look at the error, and a map of the models' problems in memory.

| Step | Fails | Who learns of it |
|---|---|---|
| 1 | The answer to Home Assistant breaks off | As today: the integration's fixed sentence, the service's log line "conversation failed" |
| 2 | — (in memory) | |

## When a local model comes back (decided 2026-12-05)

Seen at a user: a local model on a computer that goes to sleep or offline now and then. Mira does not notice; the
first turn after the model is back finds its prompt cold, reads it itself and runs into the integration's timeout.
The turn after it works. Today a warmup runs only at the start, after a change of the prompt and (with warm slots)
after a turn; one that fails is logged (`warmup failed`, `could not read the prompt`) and not tried again, and a
time offline without a turn leaves no trace at all.

**Decided (the maintainer, 2026-12-05, "1a, 2b"):** Mira asks a warmed local model whether it answers, and warms it
again when it comes back. The user's server is llama.cpp. A model swapped on the server while it stays reachable is
not caught: whoever does that knows it.

**Why asking (polling):** an OpenAI-compatible server reports nothing: no event, no stream of its state. Asking is
the last resort the design rules allow, and it is the smallest question the server answers.

What it does:

1. **Which models:** every model with `privacy: local` that is warmed (`warmup_on_start`, `warmup_on_prefix_change`
   or `warm_slots`). Cloud models and local models without warming are never asked.
2. **The question:** `GET <endpoint>/models` with its token, every 30 seconds, bounded by 5 seconds (real time: the
   model server's answer, not Mira's clock of the house). The answer's content is not read: an HTTP answer of 200
   is "up"; no answer, or an answer other than 200, is "down".
3. **Down:** on the change from up (or from the start) to down, one log line `model not reachable` with the model,
   the address and the error. Not repeated while it stays down.
4. **Up again:** on the change from down to up, one log line `model reachable again` (model, how long it was down),
   then the prompt is read in as at the start:
   - with `warm_slots`: no slot counts as warm any more; the prompt is read into a slot, and until it is read a turn
     waits, as at the start ([Warm slot](warm-slot.md), "Mira starts");
   - else: the warmup of the channels whose agent takes the model, as at the start.
5. **A warmup that fails after the return** is logged as every warmup (`warmup failed`, `could not read the prompt`).
   A retryable error ([Retries](retry.md): no connection, a timeout, 429, 5xx) keeps the model "to be warmed": the
   next question that is answered with 200 starts the warmup again. A fatal error (another 4xx) ends it until the
   model goes down and comes back.
6. **A turn that finds the model unreachable** (the cause "not reachable" above) sets it down at once, so its return
   is caught by the next question, without waiting for one to fail.

Not here: the start warning "not healthy", the model's problem and repair (When a model fails), both unchanged.

| Transition | Trigger | Signal | How Mira learns of it | Checked |
|---|---|---|---|---|
| up → down | the server stops (computer asleep, process ended) | `GET /models` gets no answer (no connection) | the question every 30 s, or a turn's "not reachable" | llama.cpp (b11706) on the test machine, 2026-12-05 |
| down → up, model loading | the server starts and loads the model | `GET /models` answers 503 while loading (as `/health` does): still down | the question | 2026-12-05: 503 from 0.5 s after the start until the model was loaded (17 s for qwen3-30b) |
| down → up, model loaded | the model is loaded | `GET /models` answers 200; the cache is empty | the question | 2026-12-05: 200 at once after llama.cpp's "model loaded" |
| warmed after the return | the warmup's request ends | the warmup request returns | the request itself | the warmup of today (Steps 1 and 7, [Warm slot](warm-slot.md)) |

`/health` (llama.cpp, vLLM) answers the same on llama.cpp (2026-12-05); `/models` is asked because every
OpenAI-compatible server has it.

Interrupt and cancel: a turn stops a running reading with warm slots as before; Mira's end cancels the questions.

**Cost:** one small GET per such model every 30 seconds (a list of the loaded models, under a kilobyte); after a
return one warmup (qwen on llama.cpp: about 40 s of the server's time, while no turn needs it). Nothing for cloud
models; nothing grows with the user's data.

| Step | Fails | Who learns of it |
|---|---|---|
| 2 | no answer, another status | it is the signal: the log line of 3, once per change |
| 4 | the warmup fails | the log (`warmup failed` / `could not read the prompt`); retried as in 5; the first turn reads the prompt itself |

## Providers

Mira knows the common cloud providers with an OpenAI-compatible API, each with its address: OpenAI, Google Gemini,
OpenRouter, Mistral, Anthropic. The list lives only in the service (`internal/llm/providers.go`). The integration's setup
takes it from the service (`GET /v1/setup/providers`, open like `/v1/setup/models` until the first pairing), and so does
the model form on Mira's page. A new provider is one line there; no integration release is needed.

## What the integration sets

The integration's setup is unchanged: it picks one model (a provider or an own server; "from Home Assistant" went in
0.18, [HACS default catalog](hacs-default.md)) and
sends it to the service. The service keeps it as **`main`**, the setup form's kind giving `privacy` (provider → `cloud`,
own server → `local`). Since 2026-11-24 the service writes it into `mira.yaml` as `main` (its key in the secrets
file), where the page edits it; before, it was kept in the database and won over `mira.yaml`
([The main model in mira.yaml](main-in-file.md)). Further models come from `mira.yaml`.

## Documentation

The guide gets a section "Models" (both languages): the YAML above, what `privacy` and `parallel` do, how an agent
names its model, fallback, and a section "Commands" with Mira's command line (`run`, `pair`, `check`, `skill`,
`chat`, `profile`), how to call them in the container (`docker exec mira /app/mira …`).

## Steps

1. **Models:** `models` with `main`, `endpoint`, `token`, `privacy`, `parallel`, `pin_slots`, the per-model settings;
   `llm` and `routing` refused with a clear error; the integration's model as `main`; warming up per model.
2. **Agents name their model:** YAML agents as today, Mira's own under `agents`; the runtime and the conversation
   take the agent's model; `parallel` instead of the address guess.
3. **Privacy:** `privacy: local` for agents and skills; problems when it does not fit.
4. **Fallback.**
5. **Documentation:** guide sections "Models" and "Commands"; example config, test config, eval setups.
6. **A failing model said and shown** (When a model fails): the two causes, the sentence as the turn's answer, the
   problem with source `model` and the integration's repair. Scenarios MO-50 to MO-55: the service's in Go, the
   integration's (MO-55) in pytest.
7. **Warming up on the page** (decided and built 2026-11-08): a local model added on the page was never warmed up,
   because only the integration's setup sets `warmup_on_start` and `warmup_on_prefix_change`, and only for `main`.
   The model's editor gets a switch "Vorwärmen" ("Warm up"):
   - shown for a local model only, and not while "always keep a warm slot" is on (such a model is warmed anyway,
     [Warm slot](warm-slot.md));
   - on writes `warmup_on_start: true` and `warmup_on_prefix_change: true` into the model in `mira.yaml`, off removes
     both; it shows on when either is set;
   - for a cloud model a saved "on" writes nothing, as for `warm_slots`;
   - it applies after Mira's restart, as every change on the page. A failed warmup is logged as before
     (`warmup failed`); the turn then reads the prompt itself.
   MO-60 to MO-62.
8. **No `temperature` for Claude 4.7 and later** (decision 10): in the model client, for every request. MO-63.
   Built 2026-12-03.
9. **When a local model comes back** (decided and built 2026-12-05, `internal/modelwatch`): the question every 30 s, down and up, the warmup after
   the return. MO-64 to MO-68.
10. **Structured answers from Anthropic's own server** (decision 12, 2026-12-06): in the model client, for every
    request to `api.anthropic.com` with a JSON schema. MO-70, MO-71.
11. **`reasoning_effort: none` as Anthropic's switch** (decision 13, 2026-12-06): in the model client. MO-72.
12. **A content that is a list, and an answer that cannot be read** (decisions 14 and 15, 2026-12-07): the model
    client reads a string or a list of parts, with and without a stream; a body or an event it cannot read is the
    cause *answer not readable*, not tried again, with its sentence and its problem. MO-73 to MO-78, with Mistral's
    answers recorded from its own server. Built 2026-12-07. Recorded there the same day (`testdata/mistral`):
    `mistral-small-latest` with `high` streams an empty string, then lists of `thinking` parts (with and without
    `closed`), one list `[thinking, text]`, then strings; with a tool, the thinking lists and then the call without
    content; without a stream `[thinking, text]`; with `none` or nothing, strings only. `mistral-large-latest` thinks
    with `high` when nothing is sent, and with `max_tokens` 400 spent all of it on thinking (`finish_reason` `length`,
    no word of an answer); with `low` 344 of 371 tokens of a one-sentence answer were thinking. It refuses `none`
    with 400 "reasoning_effort none is not supported for this model, supported values: high, low, medium", which is
    the request's error as any other refused request. Medium 3.5 needed a paid plan and was not tried.
13. **Room for a model that thinks** (decision 16, 2026-12-07): the default `max_tokens` 8192
    (`config.DefaultMaxTokens`), the setup's probe with it. MO-79. Built 2026-12-07.

## Decided

1. A model has a name, an endpoint, a token (from the environment) and a privacy qualifier; `main` must exist, in the file or from the integration's setup.
2. An agent without a model takes `main`; a fallback is configured by name.
3. `routing` goes; every agent names its model, Mira's own under `agents` in `mira.yaml`.
4. `llm:` is a hard switch: an old config is refused with what to write instead.
5. Privacy is a rule: agents and skills can require a local model; a local requirement never falls back to the cloud.
6. A fallback is taken when the model fails (error, time up), not when it is busy; chains yes, circles no.
7. The integration's model becomes `main` (written into mira.yaml since 2026-11-24, [The main model in mira.yaml](main-in-file.md)).
8. A model that fails for its key or its address is said in the turn and shown as a repair (2026-11-07).
9. A local model is warmed up by a switch on the page "Models", not by itself (2026-11-08).
10. **No `temperature` for Claude 4.7 and later** (2026-12-03, the maintainer): Mira leaves `temperature` out of every
    request to a Claude model of version 4.7 or later, and to Claude Mythos Preview, whatever `mira.yaml` says. The
    source: Anthropic's OpenAI SDK compatibility (platform.claude.com/docs/en/api/openai-sdk.md): "On Claude 4.7 and
    later models and Claude Mythos Preview, any value below 1 returns a 400 error, so omit it"; the same for the
    Messages API ("Sampling parameters", build-with-claude/thinking.md). The version comes from the model's id
    (`claude-<family>-<major>[-<minor>]`, a date suffix is no minor: `claude-haiku-4-5-20251001` is 4.5,
    `claude-opus-4-20250514` is 4.0), so a later Claude model is covered without a list. Older Claude models
    (Sonnet 4.6, Opus 4.6, Haiku 4.5) and every other model get it as before. Seen 2026-12-03 at a user with Claude
    Haiku 5.5: every turn failed with "`temperature` is deprecated for this model". A log line at the client's start
    names the model whose temperature is left out.
11. **A warmed local model is asked whether it answers** (2026-12-05, the maintainer): every 30 s `GET /models`; on
    its return it is warmed again as at the start. A model swapped on a reachable server is not caught.
12. **Structured answers from Anthropic's own server** (2026-12-06, the maintainer): Anthropic's OpenAI SDK
    compatibility accepts `response_format` only as `json_schema` with `strict: true`, under the structured outputs'
    limits for a schema (platform.claude.com/docs/en/api/openai-sdk.md: "Only `json_schema` with `strict: true` is
    accepted, and the structured outputs JSON Schema limitations apply"). Without `strict` every agent with an output
    schema failed there with a 400 (`response_format.json_schema.strict: Field required`): the eval run with Claude
    Haiku 5.5 on 2026-12-06 lost every scenario of the inbox to it. For a request to `api.anthropic.com` (only there,
    as for the context size) the model client therefore:
    - sends `strict: true` in `json_schema`;
    - gives every object of the schema that says nothing about further keys `additionalProperties: false`;
    - leaves out the keywords the limits do not take: `minimum`, `maximum`, `exclusiveMinimum`, `exclusiveMaximum`,
      `multipleOf`, `minLength`, `maxLength`, `maxItems`, and `minItems` above 1. Mira's own check of the answer
      checks them after the answer ([Schemas](schemas.md), decision 2, since 2026-12-06; until then it read none of
      them, and such a bound was not checked at all).
    An object whose `additionalProperties` is a schema (keys left open) stays as it is: Anthropic refuses it with a
    400 that names it, and the agent's call fails with that error. Such a schema is an open question of its own (the
    maintainer, 2026-12-06: a schema that cannot be described or is too open is a problem in itself). Every other
    server gets the schema unchanged. A log line at the client's start says that the structured answers are sent
    strict.
13. **`reasoning_effort` on Anthropic's own server** (2026-12-06, the maintainer): Anthropic's OpenAI SDK
    compatibility ignores `reasoning_effort` (platform.claude.com/docs/en/api/openai-sdk.md: "`reasoning_effort` |
    Ignored"); a Claude 5 model thinks adaptively by default (build-with-claude/thinking.md: Claude Haiku 5.5, "No
    `thinking` field: Adaptive thinking"; "`disabled`: Thinking off at `high` effort or below"). Tried on 2026-12-06
    with Claude Haiku 5.5 through the compatibility layer, a planning question twice each: nothing sent 854 and 1058
    tokens (4.4 and 4.9 s), `thinking: {"type": "disabled"}` 62 and 265 (0.9 and 1.5 s), `output_config.effort: low`
    857 and 940, `reasoning_effort: low` 1007 and 1186: only the switch works there. So for `api.anthropic.com` the
    model client sends `reasoning_effort: none` as `thinking: {"type": "disabled"}` and every other value as it is
    (ignored there: adaptive thinking, as Claude Haiku 5.5 was measured in the evals). The client's start log says so.
14. **An answer whose content is a list of parts** (2026-12-07, the maintainer: 2A; issue 8 of miraassist/mira-app):
    Mistral's own server sends a thinking model's content as a list (docs.mistral.ai/capabilities/reasoning: without
    a stream `message.content` is a list of `thinking` and `text` chunks; in a stream `delta.content` is first a list
    with a `thinking` chunk, then one list with the closing `thinking` chunk and the first `text` chunk, then a string).
    Mistral Large 4 (`mistral-large-latest` since then) always thinks, only `low`, `medium` and `high`, `high` when
    nothing is sent; Medium 3.5 and Small 4 take `none` and then answer a string. Mira read only a string and failed at
    the first chunk ("cannot unmarshal array into … delta.content of type string"). So the model client reads a
    content that is a string or a list: the `text` parts are the answer, in order; the `thinking` parts are left out,
    also from the history (Mistral recommends sending them back; left out as with every other server, which costs some
    quality); a part of another type is left out with one log line naming its type. `reasoning_effort` goes as the
    model's setting says (Models, "Nachdenken"), unchanged; the setup writes none for Mistral (the setting per model is
    the one place: `main` with `low` for the voice, a second entry of the same model with `high` for an agent that
    thinks). Through OpenRouter Mistral's thinking comes as `reasoning` beside a string content (tried 2026-12-07 with
    `mistralai/mistral-large-4-0`), which Mira reads already.
15. **An answer Mira cannot read is no failed connection** (2026-12-07, the maintainer: 2A): it was counted as a
    connection failure, tried three times (three paid calls for the same answer) and shown as "Der Server antwortet
    nicht", whose advice (check the key and the address) was wrong. Now a third cause, *answer not readable*: no retry;
    the turn's sentence and a problem of its own with the server's answer (its start), so the repair says what is wrong.
16. **Room for a model that thinks** (2026-12-07, the maintainer: A): `max_tokens` is only a bound of the answer; Mira
    keeps no room of the context for it. A model that thinks counts its thinking against it: Mistral Large 4 with
    `high` (what it does when nothing is sent) spent 400 of 400 on thinking and gave no word (2026-12-07). The default
    was 1024 for every model; a turn of Mistral Large with tools and a long context could end at the bound without an
    answer. Now the default is 8192 for every model, so Mira needs not know which model thinks; a model with
    `max_tokens` in `mira.yaml` keeps its value, and a model without it takes `main`'s as before. The setup's probe of a
    model asks with the same 8192, so a thinking model is not refused as "without tools" for an answer cut in its
    thinking. Not chosen: more room only for a model that thinks (Mira would have to guess it by its name or its
    setting, and every new model would break it).
