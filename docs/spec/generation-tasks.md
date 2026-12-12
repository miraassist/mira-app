# Generation tasks in Home Assistant – Spec

Status 2026-12-12: draft; nothing built. Decision 1 by the maintainer, the rest proposed; the questions are under
Open. Scenarios: [generation-tasks.feature](generation-tasks.feature).

## Goal

Home Assistant's AI tasks (`ai_task.generate_data`) let an automation, a script or another
integration have a model write a text or fill a structure: "write a funny notice that the garage door is open",
"name the three things on this list as JSON". Home Assistant reaches a model only through an `ai_task` entity of an
integration that offers one.

Mira already offers her decision models that way ([Decision models](decision-models.md), decision 11). Her
generation models (`main`, `smart`, a local one, …) become such entities too, so a household that has set up its
models in Mira does not set them up a second time in another integration, and a local model Mira reaches is usable
anywhere in Home Assistant.

## The building blocks it hangs on

- **The models in `mira.yaml`** ([Models](models.md)): the named generation models with their endpoint, key,
  privacy, parallel places and fallback. Nothing new in the file (decision 3).
- **Mira's decision models in Home Assistant** ([Decision models](decision-models.md), step 4): the integration's
  platform `ai_task`, the entities following the status, `POST /v1/evaluate`. **Departure:** the status field
  `decision_models` becomes `ai_task_models`, each entry with its kind (decision 4); not yet released, so no older
  partner knows the old name.
- **An agent's run with an output schema** ([Agents](agents.md); structured answers, [Models](models.md) steps 10
  and 12): the model, its parallel places, retries, fallback, privacy, the run's log line and its record. A task is
  one isolated run without tools.
- **Retries** ([Retries](retry.md), rows 3 and 4): as every model call; nothing of its own.
- **Home Assistant's AI tasks** (`ai_task`, the feature `GENERATE_DATA`, the action `ai_task.generate_data`):
  instructions, an optional structure (Home Assistant's selectors), attachments; the answer `{conversation_id,
  data}`. The structure is turned into a JSON schema as Home Assistant's own integrations do it
  (`probatio.to_openapi` with `llm.selector_serializer`, read 2026-12-12 in `openai_conversation`).
- **Not chosen: `GENERATE_IMAGE`.** Mira has no model that draws; an entity offers it only when it can.
- **Not chosen: `mira.agent`.** It runs one of Mira's agents (with its instructions, tools and rights); a generation
  task is lower: a model, the household's instructions, no tools. Both stay.

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | What (2026-12-12, maintainer) | Mira's generation models become `ai_task` entities with `GENERATE_DATA`, as her decision models have `EVALUATE` |
| 2 | Which models (proposed) | Every generation model in `mira.yaml`, `main` too; no setting. A household that does not want one in Home Assistant hides or disables its entity there |
| 3 | What the model sees (proposed) | Home Assistant's instructions as the user message, a short fixed system message ("You do a task for Home Assistant: …"); no house prompt, no memory, no tools, no history. As Home Assistant's own integrations without an `llm_api` |
| 4 | The status (proposed) | `decision_models` becomes `ai_task_models: [{name, model, privacy, kind}]`, `kind` `generation` or `decision`; one list for both kinds, the integration gives each entity the features of its kind |
| 5 | Attachments (proposed) | Not now: the generation entity does not say `SUPPORT_ATTACHMENTS`, so Home Assistant refuses a task with attachments with its own message before Mira is asked. Mira's model client sends text only ([Decision models](decision-models.md), decision 17) |

## What it does

### The service

1. **`GET /v1/status`** gives `ai_task_models`: one entry per model in `mira.yaml`, `{name, model, privacy,
   kind}`, sorted by name. `decision_models` is no longer sent.
2. **`POST /v1/generate`** takes `{model, task_name, instructions, structure}`: `structure` an optional JSON
   schema (an object), as the integration made it from Home Assistant's selectors.
   - It runs one isolated agent run `ha.generate` on the model (`Spec{Model: name, Profile: Isolated, Output:
     structure}`), with the system message of decision 3 and the instructions as the input; one round, no tools.
   - It answers `{data}`: the text without a structure; the JSON value, as the run checked it against the schema,
     with one.
   - Errors: a model that does not exist or is a decision model → 404 naming it; instructions empty or a structure
     that is no JSON schema object → 400 naming what; the run failed (after its retries and fallback) → 502 with
     the cause first, as `POST /v1/evaluate` ("the model refuses Mira's key", "Mira cannot reach the model", "the
     model answers in a form Mira cannot read", "the answer does not follow the structure"). Every one writes its
     log line; the run writes its own as every run.
3. **What it costs**: one model call per task (one round, no tools); the caller waits for it. With a structure, the
   answer is held to the schema by the model's server where it can (strict, as for Mira's own structured answers).
   The cost is the model's, as for any of Mira's runs, and is in the run's record (page "Modelle", runs of the last
   hour).

### The integration

1. The platform `ai_task` makes one entity "Mira <name>" (`ai_task.mira_<name>`) per entry of `ai_task_models`:
   `GENERATE_DATA` for a generation model, `EVALUATE | SUPPORT_ATTACHMENTS` for a decision model (as now).
2. `_async_generate_data` turns `task.structure` into a JSON schema (`probatio.to_openapi`, `llm.selector_serializer`,
   OpenAPI 3.1) when there is one, sends `POST /v1/generate`, and returns `GenDataTaskResult(conversation_id=
   chat_log.conversation_id, data=…)`.
3. The entities follow the status as the decision models' do; a service that sends neither field gives no entity;
   a service that sends only `decision_models` (0.51.x, not released) is not supported (decision 4).
4. **When it fails**: the service's error becomes `HomeAssistantError` with its message; the service not reachable →
   the entities are unavailable.

## Example

```yaml
action: ai_task.generate_data
data:
  task_name: Garage
  entity_id: ai_task.mira_smart
  instructions: Schreib eine witzige Nachricht, dass das Garagentor seit einer Stunde offen ist.
response_variable: answer
# answer.data: "Das Garagentor lüftet seit einer Stunde die Fahrräder. Zu, bitte!"
```

With `structure: {title: {selector: {text:}, required: true}}`, `answer.data` is `{"title": "…"}`.

## Open

1. Which models (decision 2): A every generation model, B only those the household marks for Home Assistant.
2. What the model sees (decision 3): A only the task, B Mira's house context with it.
3. The status (decision 4): A one list with the kind, B a second list `generation_models` beside `decision_models`.
4. Attachments (decision 5): A not now, B pictures through Mira's model client (a building block of its own).

## Steps

1. **The service**: `ai_task_models` in the status, `POST /v1/generate` with its errors; Go tests.
2. **The integration**: the generation entities, the structure turned into a schema, version raised; pytest.
3. **The fake grows a chat answer**: `testenv/decision_fake` also answers `POST /api/v1/chat/completions`, by a fixed
   rule (the instructions back, or the structure filled with fixed values), and the test Mira gets it as a generation
   model `fake_generation` ([Fake devices](fake-devices.md), a step of its own), so the end-to-end test costs nothing
   and does not depend on a model's wording.
4. **End to end**: `ai_task.generate_data` on `ai_task.mira_fake_generation` on the test HA, with and without a
   structure (a coded test in `tests/testha`).
5. **The guide**: Mira's models in Home Assistant (both kinds), both languages.
