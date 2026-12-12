# Decision models – Spec

Status 2026-12-12: spec; step 1 tried at OpenRouter (2026-12-12), steps 2 to 4 to build, the local trial and the
first use later. Scenarios: [decision-models.feature](decision-models.feature).

## Goal

Mira asks models many small questions that are decisions, not texts: "is this unusual?", "does this answer bring the
talking point up?", "which of these fits?". Today a generation model answers them as structured JSON
(`tasks.assess`, `tasks.decide` on the small model). Dedicated **decision models** do exactly this: they take a
state and typed questions and give back probabilities, in one request, cheaper and without a text to parse.

A decision model becomes **a kind of model in Mira**, beside the generation models, so that Mira's decisions can use
one directly, in the cloud or in the house.

## The building blocks it hangs on

- **The models in `mira.yaml`** ([Models](models.md)): a named entry with endpoint, model, token, privacy, parallel,
  fallback; Mira's own agents name their model under `agents`. **Departure: a model's kind** (decision 3).
- **Context size** ([Models](models.md), Context size) and **the page's list of a server's models**
  (`llm.ListModels`, `POST /v1/setup/models`): the page asks the server once when the model is chosen. **Departure:**
  for decision models at OpenRouter the list is asked with `?output_modalities=decisions`, and its entries carry the
  context and the price (decision 9).
- **Home Assistant's decision tasks** (`ai_task`, the feature `EVALUATE` and the action `ai_task.evaluate`, Home
  Assistant 2026.11): the integration offers each of Mira's decision models as an `ai_task` entity, so the household
  can use them anywhere in Home Assistant (decision 11).
- **The integration's status** (`GET /v1/status`, read by the coordinator every 60 s): carries the decision models
  the integration offers. **New:** an optional field `decision_models`.
- **Structured answers** ([Models](models.md), steps 10 and 12; `internal/llm`): a generation model answers to a JSON
  schema. Used when a decision has no decision model (decision 7).
- **Retries** ([Retries](retry.md), `internal/retry`): retryable and fatal errors, bounds, waits.
- **Privacy as a rule** ([Models](models.md)): `local` or `cloud`, an agent that must stay in the house.
- **Departure: Mira does not ask her decisions through Home Assistant's decision tasks.** Home Assistant reaches a
  decision model only through an entity of an integration that implements it (checked 2026-12-12 in its source:
  OpenAI and LiteLLM do, OpenRouter does not); a household would have to set one up just for this, and a decision
  model reached through OpenRouter or run locally is out of reach. Mira reaches her models herself, and offers them
  to Home Assistant in turn (decision 11).
- **Not chosen: Jev Router** (`typesafe/jev-router` at OpenRouter): not a decision model but a router that picks a
  generation model per request, on `/v1/responses`; it does not take a state and questions.

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | Its own topic (2026-12-12, maintainer) | Decision models are specified and built apart from any feature that uses them. Getting to know (its own spec) decides with a generation model and structured JSON until this is built |
| 2 | Why in Mira (2026-12-12, maintainer) | Home Assistant's way needs an entity of an integration that routes to a decision model; then Mira can as well have the kind of model herself and use it directly |
| 3 | A model's kind (2026-12-12, maintainer) | A model entry gets a **kind**: `generation` (the default, every model so far) or `decision`. A decision model is never used for a conversation or a text |
| 4 | Which interface (2026-12-12, maintainer; tried the same day) | **System One** (`POST <endpoint>/systemone`): the same protocol reaches Jev at OpenRouter and, by the maintainer's research, runs in the house (Ollama from 0.35, Strands Decider 2B; not yet tried). Not OpenRouter's Decisions API (alpha, only there), not OpenAI's Decisions API (built differently; a second interface later if wanted) |
| 5 | The questions (2026-12-12, maintainer) | System One's three types for text: **yes/no** (`noul`, the probability of yes), **choice** (named options, a probability each), **score** (ordered levels, a probability each). A state as text or JSON. No reasoning comes back, only probabilities. The fourth type `box` (a place in a picture) is not taken: Mira asks about no pictures |
| 6 | Who uses it (2026-12-12, maintainer) | A use names its decision model under `agents`, the way Mira's own agents name their models today (`tasks.assess: { model: jev }`). A use of the wrong kind is a problem of that entry. Which use moves, and when, is decided per use, each in its own spec |
| 7 | Without a decision model (2026-12-12, maintainer) | A decision whose use names a generation model (or names none, so `main`) is answered by that model with structured JSON, as today. The block does that itself, so a use asks the same way in both cases |
| 8 | Trying (2026-12-12, maintainer) | First only Jev at OpenRouter; the local server (Ollama, Strands Decider) is tried later, before a use needs it in the house |
| 9 | Context and cost on the page (2026-12-12, maintainer) | The page shows a decision model's context and its price per million input tokens when the server names them. Output tokens cost nothing at Jev |
| 10 | Scope of the first build (2026-12-12, maintainer) | Steps 2 and 3: the kind, the block, the page. No use moves in it |
| 11 | Mira offers her decision models to Home Assistant (2026-12-12, maintainer) | The integration implements Home Assistant's interface for decision tasks (2026.11): each of Mira's decision models is an `ai_task` entity with the feature `EVALUATE`, so `ai_task.evaluate` in an automation, a script or as Home Assistant's default decision model uses it |
| 12 | Adding a decision model on the page (2026-12-12, maintainer) | As a generation model: new model → provider → kind → model (picked from the server's list) → its properties (context etc.). The model's name is whatever the server lists, a version or an alias; nothing is fixed by Mira |

## The protocol (tried 2026-12-12 at OpenRouter)

**Request** `POST https://openrouter.ai/api/v1/systemone`, `Authorization: Bearer <key>`,
`Content-Type: application/json`:

```json
{
  "model": "typesafe/jev-1.14",
  "state": "Talking point: holidays by the sea in summer. The person's answer: …",
  "questions": {
    "brought_up": {"type": "noul", "instructions": "Does the answer take up the talking point?"},
    "mood": {"type": "choice", "instructions": "What is the mood of the answer?",
             "criteria": {"positive": "glad, content", "neutral": "matter-of-fact", "negative": "annoyed, sad"}},
    "detail": {"type": "score", "instructions": "How detailed is the answer?",
               "criteria": ["one word", "a short sentence", "several details"]}
  }
}
```

- `state` is a string or a JSON object (both tried: an object answered as well).
- `noul` may carry `criteria: {"true": "…", "false": "…"}` (documented, not tried).

**Answer** (HTTP 200, 0.37 s):

```json
{
  "model": "typesafe/jev-1.14-20261014",
  "answers": {
    "brought_up": {"type": "noul", "noul": 0.98},
    "mood": {"type": "choice", "choice": "positive",
             "probabilities": {"positive": 1, "neutral": 0, "negative": 0}, "confidence": 1},
    "detail": {"type": "score", "score": 1.67, "legend": {"0": "one word", "1": "a short sentence", "2": "several details"},
               "probabilities": {"0": 0, "1": 0.33, "2": 0.67}, "confidence": 0.5}
  },
  "usage": {"input_tokens": 431, "output_tokens": 72, "cost": 0.000018102, "is_byok": false, "cost_details": {…}},
  "id": "gen-dec-…",
  "provider": "TypeSafe"
}
```

- `score` is continuous, the expected level (0 to N-1); `probabilities` are keyed by the level's index.
- `confidence` comes with choice and score, not with noul.

**Errors** (tried 2026-12-12):

| Case | Answer |
|---|---|
| Key refused | 401 `{"error":{"message":"User not found.","code":401}}` |
| No key | 401 `{"error":{"message":"No cookie auth credentials found","code":401}}` |
| Unknown model, or a generation model | 400 `{"error":{"message":"Model … does not exist","code":400}}` |
| Unknown question type | 400, the message a validation list naming the path (`questions.a.type`) and the four types |

**Other decision models** (tried 2026-12-12): `/systemone` at OpenRouter takes decision models of other providers
as well: `perplexity/pplx-decider-flash-v1.3:free` answered a yes/no question in the same form (0.33 s, 88 input
tokens, cost 0).

**The list of decision models**: OpenRouter's `GET /api/v1/models` without a filter lists no decision model but Jev
Router. `GET /api/v1/models?output_modalities=decisions` lists them (48 on 2026-12-12, `typesafe/jev-1.14`,
`~typesafe/jev-latest`, Perplexity's, Liquid's, Microsoft's, …), each with `context_length` (262 144 for Jev),
`pricing.prompt` (USD per input token: "0.000000042" for Jev, 0.042 per million; "0" for a free one),
`pricing.completion` "0", and `architecture.output_modalities` `["decisions"]`. No key is needed for the list.

## What it does

### The kind in `mira.yaml`

```yaml
models:
  jev:
    kind: decision               # generation (default) | decision
    endpoint: https://openrouter.ai/api/v1
    model: typesafe/jev-1.14
    token: ${OPENROUTER_TOKEN}
    privacy: cloud
agents:
  tasks.assess: { model: jev }   # a use, once its own spec moves it
```

- A decision model takes the fields `endpoint`, `model`, `token`, `privacy`, `parallel`, `timeout`, `fallback`,
  `context_tokens`. Any other field (`temperature`, `max_tokens`, `reasoning_effort`, `cache_prompt`, warming up,
  `pin_slots`, …) is a problem of that model: loading fails, and the error names the model and the field.
- An unknown kind fails loading; the error names the model and the two kinds.
- **`main` is always a generation model**: `main` with `kind: decision` fails loading, and the error says so.
- **Who may name a decision model**: Mira's own agents are marked in the code as a *decision* use or a *generation*
  use. A generation use (a conversation, `delegate`, `mail.read`, …) or a YAML agent of a skill that names a decision
  model does not start: a problem of that entry, shown in Home Assistant (Repairs), naming the agent and the model;
  Mira starts all the same (as [Models](models.md), Privacy as a rule). A decision use may name either kind
  (decision 7). In this build no decision use exists yet (decision 10); the rule and its problem are built and tested
  with a use the test sets up.
- **Fallback**: a decision model's `fallback` may name a model of either kind; the block asks each in its own way.
  Privacy holds as for every fallback.

### The building block: asking a decision

One call, `decide.Ask(ctx, model, state, questions)`, in a new package `internal/decide`:

1. **Takes** the model (as the use names it), the state (a string, or a value written as JSON), and the questions:
   each with a name and one of `YesNo{Instructions, True, False}`, `Choice{Instructions, Options (name → text)}`,
   `Score{Instructions, Levels []string}`.
2. **Decision model**: one `POST <endpoint>/systemone` with the questions as above, through the model's `parallel`
   (waits for a free request, as every model call). **Generation model**: one chat request with a strict JSON schema
   built from the questions (yes/no: a boolean; choice: one of the option names; score: one of the level indexes);
   the answer becomes probability 1 for what was chosen, 0 for the rest. Its log line says the decision was answered
   by a generation model.
3. **Gives back** per question: yes/no the probability of yes; choice the chosen name and a probability per option;
   score the expected level and a probability per level; the confidence where the model gives one. And the model
   that answered, the input tokens and the cost when the server names it.

**What it costs**: one HTTP request per call, whatever the number of questions; the caller waits for it (0.37 s for
three questions at OpenRouter, tried). The input tokens grow with the state and the number of questions (431 tokens
for a state of two sentences and three questions: 0.0000181 USD). Nothing runs after it.

**When it fails** (every row leaves a log line where it happens, naming the model, the endpoint and the start of the
state, never the token):

| Case | Kind | What happens |
|---|---|---|
| Connection lost, 5xx | retryable | as the model client ([Retries](retry.md), row 3): 3 attempts, 250 ms then 500 ms; after the last, the fallback if one is configured, else the caller's error |
| 429 | retryable | the same bound; a wait the server names is kept (at most 30 s, never past the caller's deadline), else 1 s then 2 s |
| The model's `timeout` fired | fatal | the fallback if one is configured, else the caller's error (the call already took its time) |
| 401, 403 | fatal | at once the caller's error "key refused", naming the model (as [Models](models.md), When a model fails) |
| 400 (unknown model, wrong request) | fatal | at once the caller's error with the server's message (cut to 300 characters) and the model |
| 200 but the body is not the answer above, a question has no answer, or an answer has another type than asked | fatal | the caller's error "answer not readable", naming the model, the question and the start of the body |
| A generation model's answer does not fit the schema | fatal | as [Models](models.md) step 12: the caller's error with the start of the answer |
| Every model failed (with fallbacks) | — | the caller's error names each model tried. What the user learns is decided by the use, in its own spec |

The block makes no repair itself; a use that keeps an important function from working makes one (in its spec).

### The page "Modelle"

Adding a model goes in the order of decision 12: new model → provider → kind → model → its properties.

1. **Provider**, as today (a known cloud provider, or an own server with its address), and the token.
2. **Kind** ("Art"): "Gespräch" (generation, the default) or "Entscheidung" (decision).
3. **Model**, picked from the server's list (`POST /v1/setup/models`, now with the kind): for a decision model at
   OpenRouter the list asked with `?output_modalities=decisions`; for a generation model the list as today. An own
   server gives its list unfiltered (Open 1). The text field stays when there is no list, as today.
4. **Its properties**: for a decision model only its fields (privacy, parallel, fallback, context, timeout). The
   context is filled from the list entry when it names one (`context_length`), else asked as today; the price is
   shown beside it, "0,042 $ pro Million Eingabe-Token" or "kostenlos", and not written into `mira.yaml` (no
   setting). When the entry names neither, nothing is shown.
5. **The check**: for a decision model, one small question (`state` "Test", one yes/no question) instead of the chat
   request; the same messages for a refused key and for no answer as for any model. A 400 shows the server's message.
6. **The list of models** shows the kind beside each model.

**When it fails**: the list cannot be fetched → the text field, as today, and the log names the URL and the error;
the check fails → its message under the model, as today; nothing is saved without the user's click.

### Mira's decision models in Home Assistant (decision 11)

**The service**:

1. `GET /v1/status` gets the optional field `decision_models`: a list of `{name, model, privacy}`, one per model of
   kind `decision` in `mira.yaml`. An older integration ignores it.
2. A new `POST /v1/decide` takes `{model, task_name, state, questions}` (the questions in Home Assistant's form:
   `noul`, `choice` with `criteria` as a map, `score` with `criteria` as a list), asks the building block, and answers
   `{answers}` in Home Assistant's form: `noul` the probability; `choice` the chosen name and the probabilities;
   `score` the expected level and the probabilities as a list by level. Confidence and cost are not passed on (Home
   Assistant has no field for them); the service's log line of the call names them, with the task name.
3. Errors of `POST /v1/decide`: an unknown model or one that is not a decision model → 404 naming it; questions that do
   not read → 400 naming the question; the block's error → 502 with its message (key refused, not reachable, answer
   not readable). Every one writes its log line in the service.

**The integration**:

1. A new platform `ai_task`: per entry of `decision_models` one entity "Mira <name>" (`ai_task.mira_<name>`) with the
   feature `EVALUATE` only. Its `_async_evaluate` sends the task to `POST /v1/decide` and returns Home Assistant's
   `EvaluationTaskResult`.
2. The entities follow the status: a decision model added to or removed from `mira.yaml` appears or goes with the
   coordinator's next update (at most 60 s). Removed, its entity is removed from the registry.
3. A service without `decision_models` (older than this step) gives no entities and no error.
4. **When it fails**: the service's error becomes Home Assistant's `HomeAssistantError` with its message (Home
   Assistant shows it to whoever called the action); the service not reachable → the entities are unavailable, as
   Mira's other entities.

**What it costs**: per `ai_task.evaluate` one request from Home Assistant to the service and one from the service to
the model; the caller waits for both. Nothing grows with the number of models but the entities.

## Open

1. The local server (Ollama from 0.35 with Strands Decider 2B): its endpoint, whether it answers `/systemone` in the
   same form, how its list tells a decision model, and its errors. Tried before a use needs a local decision model
   (decision 8). Ollama on this machine is 0.33.2.
2. Home Assistant's task may carry attachments (pictures, files); Mira's block takes only a state.
3. The integration needs Home Assistant 2026.10 today; the feature `EVALUATE` exists from 2026.11.

## Steps

1. **Trying** at OpenRouter: done 2026-12-12 (The protocol).
2. **The kind and the building block**: the kind in the configuration and its checks, `internal/decide` with both
   ways (decision model, generation model), the retries and the errors, unit tests against a fake server.
3. **The page**: provider → kind → model → properties, the filtered list, the check, context and price, the kind in
   the list.
4. **In Home Assistant**: `decision_models` in the status, `POST /v1/decide`, the integration's `ai_task` entities;
   a coded e2e test against the test HA (`ai_task.evaluate` on Mira's entity, answered by a fake decision server).
5. **Trying the local server** (Open 1), its formats into this spec.
6. **First use**: in the spec of the feature that uses it.
