# Schemas – spec

Status 2026-12-30: steps 1 to 3, 7 to 11 built. Scenarios: [schemas.feature](schemas.feature).

## Goal

Wherever a model answers in a form Mira reads (an agent's output schema, the parameters of a tool), the schema says
exactly what is valid: every key named, every value with its type, nothing left open that Mira knows. A schema that
cannot be described or is left too open is a problem in itself (the maintainer, 2026-12-06), not only because a
provider refuses it: what the schema leaves open, the model fills as it likes, and Mira learns of it only when
reading fails, after the work is lost. Seen 2026-12-06 in the eval runs:

- GPT-6 Luna wrote the inbox reading's `fields.proposals` as a list where Mira reads a text: the mail could not be
  read (`cannot unmarshal array into … fields.proposals of type string`), twice in one run.
- Anthropic refuses an object with open keys under `strict` ([Models](models.md), decision 12): with Claude Haiku
  5.5 every scenario of the inbox failed.

## Decided (2026-12-06, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | Open keys whose valid names Mira knows at run time | The schema is built at run time with exactly those keys: per kind, plan or blueprint its own fields, as alternatives with `anyOf` where the form depends on a kind. No list of name/value pairs |
| 2 | Mira's own check of an answer | Checks what the schemas say: also `additionalProperties`, `anyOf`, `const`, `minimum`/`maximum`, `minItems`/`maxItems`, `minLength`/`maxLength`. So a bound left out for Anthropic ([Models](models.md), decision 12) is checked by Mira again |
| 3 | The task draft | Gets a schema: exactly one of the forms draft, question, error, blueprint. The automation is a text in Home Assistant's YAML, which is what has to come out in the end; Mira reads it and has Home Assistant check it as today |
| 4 | The random pick's `fixed` | As the thread tools (decision 6): the same way, per random skill its own placeholders |
| 5 | An author's schema that leaves keys open (an agent in `mira.yaml`, a skill) | Said at the start: a log line and a repair naming the agent and the open place; the agent still runs |
| 6 | The thread tools | **One tool per target, with fixed types**: exactly that target's fields as its parameters; no generic `thread_start` and `thread_fill` any more. A target that belongs to a skill brings its tool when the skill is opened (`skill_open`), as every tool of a skill ([Skill MCP](skill-mcp.md), decisions 2 and 3). The prompt cache this costs on a local model is accepted, as today. Rejected: a union of every target's fields and one tool with `anyOf` over all targets (both leave the model to pick from everything), and one generic tool whose schema changes with the thread (one name, different meanings in the history). Its own spec, as it changes the threads and every skill with a target |
| 7 | The task draft's blueprints (decided 2026-12-06 after the eval run with Claude Haiku 5.5) | **Two steps**: the planner first chooses a form (draft, question, error, or one blueprint offered by its name), then fills only that blueprint's inputs with its own schema. All blueprints' inputs in one schema were 56 optional parameters; Anthropic takes at most 24 (`Schemas contains too many optional parameters (56) … (limit: 24)`, the eval service's log, every run of `aufgabe` with Haiku failed). One model round more for a blueprint draft |
| 8 | Room for a structured answer (2026-12-06) | An answer with an output schema gets at least **4096** tokens, whatever the model's `max_tokens` (default 1024): the inbox's reading of a mail with three appointments was cut at exactly 1024 (`agent done … inbox.read … status=failed … completion_tokens=1024`, eval run with Claude Haiku 5.5). A fixed value in the code (`agent.OutputMaxTokens`), no setting; a model with a higher `max_tokens` keeps it |
| 9 | A structured answer cut at the limit (2026-12-06) | Is the agent's error saying so ("the answer was cut at the limit of N tokens", with the answer's start), not "not JSON": the finish reason `length` tells it |
| 10 | A field that holds several values (2026-12-07, the maintainer) | **A list in the schema.** A target field may say `list: true` (today `proposals` of `termin`): the reading's schema has it as a list of texts, and Mira writes it into the thread one value per line, as the thread keeps it. Seen in the evals (2026-12-06/07): GPT-6 Luna wrote `proposals` as a list in 10 readings, which the text schema refused, and the mail stayed unread; the other four models wrote one text with a line per proposal. The target tools ([Target tools](target-tools.md), not built) take the same field as a list |
| 11 | What a reading must fill (2026-12-07, the maintainer) | **Per kind the field that makes the thing**: a target field may say `reading_required: true` (`proposals` of `termin`, `item` of `todo`); the reading's alternative for the kind requires it, every other field stays optional (decision 1's correction holds). Seen (2026-12-07, Claude Haiku 5.5, post-zwei-lesen, the kept database): an appointment read with only `title`, no `proposals`, so no time |
| 12 | The root of an output schema (2026-12-22, the maintainer; issue 21 of miraassist/mira-app) | **An object with `properties`, never `anyOf` (or `oneOf`, `allOf`, `enum`, `const`, `not`) at the root.** Alternatives stand one level down, under a key of the root. The task draft's forms come under `answer`. No provider takes both other roots: Anthropic refuses `type` beside a root `anyOf`, OpenAI refuses `anyOf` at the root with or without `type`, a strict OpenAI-compatible server refuses a root without `type: object` (see The root of an output schema, below) |
| 13 | The order of a schema's keys (2026-12-30, the maintainer; issue 29 of miraassist/mira-app) | **As they are written, in the order the instruction to the model names them**: what is short or settles the rest (`title`, `kind`) before what is long and builds on it (`automation`, `fields`). Not alphabetical, as Go writes a map, and not after `required`, which does not name the optional keys. It holds for every output schema Mira's own code builds, and for the strict form for Anthropic; an author's schema (an agent in `mira.yaml`, a skill) is still sorted when the configuration is read |

## Where Mira reads a form from a model

Searched 2026-12-06 (`response_format`, the `Ask` calls, tool schemas with `additionalProperties`).

| Where | Agent or tool | Form today | Open | This spec |
|---|---|---|---|---|
| Inbox reading (`internal/inbox`) | `inbox.read` | summary, items (kind, line, expires, **fields**) | `fields`: any key with a text | step 2 |
| Task draft (`internal/tasks`) | `tasks.plan` | **no schema**: JSON in the text, its form only in the instruction | everything | step 3 |
| Thread tools (`internal/threads`) | `thread_fill`, `thread_confirm` | **fields**: any key with a text; a value that is no text is turned into JSON text without a word | `fields` | step 4 |
| Random pick (`internal/skills`) | `random_pick` | **fixed**: any key with a text | `fixed` | step 5 |
| Agents in `mira.yaml` and skills | any | the author's schema | may be | step 6 |
| Mail calendar (`internal/mailcal`) | `mail.read`, `mail.match` | fixed keys | – | none |
| Task judgement (`internal/tasks`) | `tasks.assess`, `tasks.decide` | fixed keys; `importance` 0 to 3 | – | step 1 checks the bound |
| Profile (`internal/profile`) | `profile.compact` | fixed keys | – | none |
| Announcements (`internal/notifier`) | `notify.compose` | fixed keys | – | none |

## What it does

### Mira's own check (decision 2)

`internal/agent/schema.go` today reads `type`, `properties`, `required`, `enum`, `items` and ignores the rest
([Agents](agents.md), decided 15). It also checks:

- `additionalProperties: false`: a key the schema does not name is an error that names the key and the keys allowed;
  `additionalProperties` as a schema checks every further key's value;
- `anyOf`: the value follows at least one alternative; the error names the alternative that came closest (the one
  whose `const` matched, else the first);
- `const`; `minimum`, `maximum`; `minItems`, `maxItems`; `minLength`, `maxLength`.

A keyword it does not know stays ignored, as today, and is named in a log line once per schema at the agent's first
call (so an author's schema that relies on it is seen). The arguments of Mira's own tools are checked against the tool's schema the same way before the tool runs; an MCP server checks its own tools (today `tools.ParseArgs` only unmarshals): a wrong argument is the tool's error to the model,
naming the key and what was expected, so the model corrects it in the next round.

### The inbox reading (decision 1)

The schema of `inbox.read` is built per reading from the kinds the reading may give (`Kinds`, the switched-on skills
that take a kind): `items` holds, with `anyOf`, one alternative per kind:

```json
{"type":"object","additionalProperties":false,
 "properties":{"kind":{"const":"appointment"},"line":{"type":"string"},"expires":{"type":"string"},
  "fields":{"type":"object","additionalProperties":false,
   "properties":{"title":{"type":"string"},"proposals":{"type":"array","items":{"type":"string"}},
    "description":{"type":"string"}},
   "required":["proposals"]}},
 "required":["kind","line","expires","fields"]}
```

The fields are the target fields the taking skill names for the reading (`metadata.mira.inbox.fields`, [Inbox](inbox.md), decision 46): a field with `enum` gets it, only a
field marked `reading_required` is required (decision 11; the reading fills what the document says, the thread asks
for the rest; corrected 2026-12-06: the first build required every field the skill does not mark optional, so Claude
Haiku and Gemini invented a calendar and GPT-6 Luna's answers, leaving it out, were refused), every value is a text,
and a field marked `list` a list of texts, which Mira joins one per line (decision 10; `proposals`,
[Inbox](inbox.md)). With no kind switched on, `items` must stay empty (`maxItems` 0): the document is read as today,
its summary logged and nothing offered (corrected 2026-12-06 while building: an earlier version of this spec said the
reading is not asked, which is not what Mira does). The check after the answer stays (a kind no skill takes any more
between building and reading is dropped with its log line, [Inbox](inbox.md)).

**Told to the model:** the schema carries the reading's own descriptions of the fields, from the taking skill's
`inbox.fields`, not the target's, which are written for a conversation ([Inbox](inbox.md), decision 46; changed
2026-12-07); the schema has only those fields.

### The task draft (decision 3)

The schema of `tasks.plan` is one object with the one key `answer`, which holds `anyOf` over the forms (decision 12;
until 2026-12-22 the `anyOf` stood at the root, which OpenAI and strict OpenAI-compatible servers refused):

| Form | Keys |
|---|---|
| draft | `title`, `summary`, `automation`: the automation as Home Assistant YAML (alias, description, triggers, conditions, actions, mode) |
| question | `question` |
| error | `error` |
| blueprint | `blueprint`: the name of one of Mira's blueprints offered in this draft (`enum`); then a second step (decision 7) with that blueprint's own schema: `title`, `summary`, `inputs` with exactly its inputs, `exclude` for a group watch |

The second step's instruction is the first one's with the blueprint chosen named; an answer outside its schema is a
refused draft (below), and the next draft starts from the first step. A blueprint's `inputs` are built from the
blueprint's own input definitions, which the service holds ([Device watch](device-watch.md)): an input with a number
selector is a number, with an entity selector a text (an entity id) or a list of them when `multiple`, a boolean
selector a boolean, every other a text; an input without a default is required.

Mira reads `automation` with a YAML parser into the map she has today and goes on as today: Home Assistant checks the
draft, a refused one is made once more with the reason. A text that is no YAML, or YAML that is no mapping, counts as
such a refusal: the redraft gets the parser's error and the text's start. An answer outside the schema (an unknown
blueprint, an input the blueprint does not have, a mix of two forms) counts as a refusal too, not as the agent's error
of step 1: before the schema the code refused an unknown blueprint or input and had the planner draft once more with
the reason, and that stays (built 2026-12-06). The reason the planner gets is the check's error: for an alternative
chosen by a fixed value (`blueprint`) the values allowed, for a key no input has the inputs allowed. Mira reads the
YAML through its node tree: numbers become numbers as from JSON, a date stays the text it was written as, a key must
be a text, merge keys (`<<`) are refused.

**Told to the model:** the instruction's closing part ("answer only with a JSON object …") becomes the description
of the forms, with the automation written as YAML as in Home Assistant's editor.

### The root of an output schema (decision 12)

Tried 2026-12-22 (issue 21 of miraassist/mira-app): the task draft's schema with every blueprint, the planner's
system text and the task "Sag Bescheid, wenn die Nachttischlampe (light.bed_light) zwischen 1 und 4 Uhr nachts
angeht", sent once per provider and root through Mira's own model client (so Anthropic got the strict form of
[Models](models.md), decision 12, and the ChatGPT subscription the Responses API); every answer that came was checked
with Mira's own check against its schema and followed it.

| Provider | `anyOf` at the root | `type: object` and `anyOf` at the root | `anyOf` under the root's key `answer` |
|---|---|---|---|
| Anthropic, Claude Haiku 5.5 | answered | 400 "For 'anyOf', 'additionalProperties, type' is not supported" | answered |
| Google, Gemini Flash | answered | answered | answered |
| OpenRouter, Qwen4 35B A3B | answered | answered | answered |
| OpenRouter, DeepSeek V4 Flash | answered | answered | answered |
| OpenRouter, Mistral Small | answered | answered | answered |
| llama.cpp on this host, Qwen3 30B A3B | answered | answered | answered |
| ChatGPT subscription (codex endpoint), GPT-6 Luna | 400 "schema must be a JSON Schema of 'type: \"object\"', got 'type: \"None\"'" | 400 "schema must have type 'object' and not have 'oneOf'/'anyOf'/'allOf'/'enum'/'const'/'not' at the top level" | answered |

Issue 21 reports the same 400 as the first column's from a strict OpenAI-compatible server ("response_format schema
must have type object at its root"). Not tried: LM Studio, OpenAI's API itself, DeepSeek's and Mistral's own servers,
Ollama; OpenRouter's upstream was not pinned. So every output schema of Mira's own has an object with `properties` at
its root; Mira changes no schema on its way to a provider for this (the client's strict form for Anthropic stays as
it is). An author's schema (an agent in `mira.yaml`, a skill) is not checked for it: that is step 6.

**Told to the model:** the task draft's instruction shows each form inside `{"answer": …}`, in every language.

### The order of the keys (decision 13)

A server that holds the model to the schema while it writes may also hold it to the order of the keys. Until
2026-12-30 `properties` was a Go map, written sorted: the draft's form had `automation`, `summary`, `title`, the
instruction `title`, `summary`, `automation`. Issue 29 reports for DeepSeek V4.1 Flash on a self-hosted
OpenAI-compatible server that the draft then often came as `{"answer":{"error":"Kein Fehler – hier die
Automation."}}`: 9 of 22 tasks were set up, 20 of 20 with the keys in the instruction's order (the reporter's
numbers, not repeated here). That the order drives the model to `error` is an assumption these numbers support.

| Schema | Order | Comes from |
|---|---|---|
| task draft | `title`, `summary`, `automation` | the code, as the instruction |
| a blueprint's inputs | `title`, `summary`, `inputs`, `exclude`; the inputs as in the blueprint's file | the code; the blueprint |
| inbox reading | `summary`, `items`; an item's `kind`, `line`, `expires`, `fields`; the fields as the target's | the code, as the instruction; the skill |
| schemas written as text in the code | as written | unchanged |
| a decision's answer (`internal/decide`) | by the questions' names | unchanged: the questions do not build on each other |

`jsonschema.Props` is the object that keeps its order; the strict form for Anthropic ([Models](models.md), decision
12) reads the schema with `jsonschema.Ordered`, which keeps it too.

### The thread tools, the random pick, authors' schemas

Steps 4 to 6 (decisions 4 to 6).

## Steps

1. **Mira's own check** (decision 2), for answers and tool arguments. Fails: an answer that does not follow is the
   agent's error as today (`the answer does not follow the output schema`, with the answer's start), retried as the
   agent's limits say; a tool argument that does not follow is the tool's error to the model. [Models](models.md),
   decision 12 is corrected: the bounds left out for Anthropic are checked again. SH-01 to SH-05.
2. **The inbox reading's schema at run time** (decision 1). Fails: an answer that does not follow is the reading's
   error as today (`could not be read; it stays unread`, the mail's key, the answer's start). Then the eval run with
   Claude Haiku 5.5 again (the inbox scenarios). SH-06 to SH-08.
3. **The task draft's schema** (decision 3), the instruction changed in the same step. Fails: YAML that does not
   parse is a refused draft (above); the second refusal ends the draft as today ("Für die Aufgabe … habe ich keine
   brauchbare Automation gefunden", with the reason in the log). The evals of tasks (`aufgabe`) show what the model
   makes of it. SH-09 to SH-13.
4. **The thread tools** (decision 6): their own spec.
5. **The random pick** (decision 4, the way of decision 6).
6. **Authors' schemas** (decision 5): the check at the start, the log line and the repair.
7. **Room for a structured answer** (decision 8), also on a fallback model. Fails: nothing new; an answer cut all the
   same is step 8's error. SH-14.
8. **A cut answer named** (decision 9). Fails: it is the agent's error (`ErrOutput`), handled as before by its caller
   (the inbox: "could not be read; it stays unread"). SH-15.

9. **List fields and the field a reading must fill** (decisions 10 and 11): the field properties `list` and
   `reading_required` (skills), the reading's schema with them, the list joined one per line; `termin` and `todo`
   marked, `postfach`'s instruction says "as a list". Fails: nothing new; an answer that leaves the required field out
   is the reading's error as in step 2 (`could not be read; it stays unread`). Then one run of postfach-auswahl,
   postfach-teilweise and postfach-termin-frist with each of the five models of 2026-12-06. SH-16, SH-17. Built
   2026-12-07.
10. **The root of an output schema** (decision 12): the task draft's forms under `answer`, its instruction in every
    language with it; a check `jsonschema.RootObject`, and per package that builds an output schema a test that
    each of its schemas passes it. Fails: nothing new; an answer without `answer` does not follow the schema and is a
    refused draft as in step 3, made once more with the reason. SH-18, SH-19. Built 2026-12-22.
11. **The order of the keys** (decision 13): the task draft, the blueprint's inputs, the inbox reading and the strict
    form for Anthropic. Told to the model: nothing new, the schema now says what the instruction says. Fails: a
    response format that cannot be read for the strict form is the call's error with its start, as before. SH-20 to
    SH-22. Built 2026-12-30.

## The prompt cache when a skill's tools come in (measured 2026-12-06)

llama.cpp b11706 on this host (Radeon 890M), Qwen3-30B-A3B-Instruct-2507 Q4_K_M with LM Studio's chat template
(`--chat-template-file`), one slot, `cache_prompt`; a system text of about 17,000 tokens, 15 tools, then the history;
the new tool appended at the end of the list, as Mira appends a skill's tools (`internal/conversation/engine.go`).
The template puts the tools after the system text and before the history, so what is computed anew is the new tool
and the history after it, not the system text:

| Case | computed | from the cache | time |
|---|---|---|---|
| cold | 17,978 | 0 | 96.1 s |
| next turn, same tools | 25 | 17,978 | 0.3 s |
| a tool added at the end, short history | 202 | 17,920 | 1.2 s |
| a tool added at the end, history of about 2,800 tokens (12 turns) | 2,848 | 17,920 | 13.7 s |
| a tool added in the middle of the list | 1,281 | 16,858 | 5.8 s |

Where the tools stand is the chat template's, a property of the model (or of the template a server is given); a
model whose template puts them before the system text loses nearly everything. Not measured for other models.
