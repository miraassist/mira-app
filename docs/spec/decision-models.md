# Decision models – Spec

Status 2026-12-12: draft, an outline; nothing built. Decisions 1 and 2 by the maintainer, the rest proposed.

## Goal

Mira asks models many small questions that are decisions, not texts: "is this unusual?", "does this answer bring the
talking point up?", "which of these fits?". Today a generation model answers them as structured JSON
(`tasks.assess`, `tasks.decide` on the small model). Dedicated **decision models** do exactly this: they take a
state and typed questions and give back probabilities, in one request, cheaper and without a text to parse.

A decision model becomes **a kind of model in Mira**, beside the generation models, so that Mira's decisions can use
one directly, in the cloud or in the house.

## The building blocks it hangs on

| Building block | What it gives | Departure |
|---|---|---|
| **The models in `mira.yaml`** ([Models](models.md)) | A named entry with endpoint, model, token, privacy, parallel; the page that adds and checks a model | **New: a model's kind** (decision 3) |
| **Retries** ([Retries](retry.md)) | Retryable and fatal errors, bounds, waits | None |
| **Not chosen: Home Assistant's decision tasks** (`ai_task.evaluate`, Home Assistant 2026.11) | Decision questions through an `ai_task` entity and a default decision model set in Home Assistant | Home Assistant offers it only through an entity of an integration that implements it (checked 2026-12-12 in its source: OpenAI and LiteLLM do, OpenRouter does not). A household would have to set up such an integration just for this, and a decision model reached through OpenRouter or run locally is out of reach. Mira reaches her models herself (rule "Do not rebuild what Home Assistant offers": the reason for the departure) |

## Decisions

| # | Question | Decision |
|---|---|---|
| 1 | Its own topic (2026-12-12, maintainer) | Decision models are specified and built apart from any feature that uses them. Getting to know (its own spec) decides with a generation model and structured JSON until this is built |
| 2 | Why in Mira (2026-12-12, maintainer) | Home Assistant's way needs an entity of an integration that routes to a decision model; then Mira can as well have the kind of model herself and use it directly |
| 3 | A model's kind | A model entry gets a **kind**: `generation` (the default, every model so far) or `decision`. A decision model is never used for a conversation or a text; an agent that needs one names it |
| 4 | Which interface | **System One** (`/v1/systemone`): by the maintainer's research (2026-12-12, not yet tried) the same protocol reaches Jev at OpenRouter (only the base URL changes) and runs in the house (Ollama from 0.35, Strands Decider 2B). Not OpenRouter's Decisions API (alpha, only there), not OpenAI's Decisions API (built differently; a second interface later if wanted) |
| 5 | The questions | The three types: yes/no (`noul`, the probability of yes), choice (named options, a probability each), score (ordered levels, a probability each). A state as text or JSON. No reasoning comes back, only probabilities |
| 6 | Who uses it | An agent or a check names a decision model the way agents name their models today. First candidates: whether a talking point was brought up (getting to know), the tasks' assessment and decision. Which move, and when, is decided per use, each in its own spec |

## What it does (outline)

- **The building block**: one call, "these questions on this state", gives the answers with their probabilities; the
  errors classified as in [Retries](retry.md); an error names the model and the start of the state.
- **The page "Modelle"** adds a decision model like any other (endpoint, model, token, privacy) and checks it with
  one small question.
- **Privacy** holds as for every model: a decision model is `local` or `cloud`, and an agent that must stay in the
  house takes a local one.

## Open

1. The exact request and answer of System One, at OpenRouter (Jev) and in Ollama: tried before building (rule "Try
   before building"), written here with the date.
2. How a decision model's context and cost are given: input tokens only, by the research; whether the page shows
   more.
3. Whether a decision without a decision model configured falls back to a generation model with JSON, or the agent
   that needs it says so as a problem.

## Steps

1. **Trying**: one real call to Jev through OpenRouter and one to a local server; the formats into this spec.
2. **The kind and the building block**: the configuration, the client, the retries, the tests.
3. **The page**: adding and checking a decision model.
4. **First use**: in the spec of the feature that uses it.
