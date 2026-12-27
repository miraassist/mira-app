# Model usage – spec

Status 2026-12-27: steps 1 and 2 built. Decision 1 by the maintainer (2026-12-18), 2 to 12 confirmed 2026-12-27.
Scenarios: [model-usage.feature](model-usage.feature).

## Goal

The maintainer wants to see how many tokens Mira's models use. Today each model call's tokens are only in the log
(the lines `model round` and `turn done`, a line per mail read) and, for the runs of agents, on the page for three
days; nothing adds them up. Mira keeps a **daily sum per model**, the **model usage**
([Glossary](../glossary.md), Model usage): per local day and model entry the calls, the input tokens, the part of
them that came from the provider's cache, and the output tokens. Mira's page shows it on the tab "Modelle".

It is a view for the owner, in the house. It goes nowhere: not into the usage reports, not into the diagnostics file.
It shows tokens, not money: what a token costs differs by provider and changes; the provider's account stays the
reference for the bill, and the page says so.

## The building blocks it hangs on

- **The model client** ([Models](models.md)): every call of a generation model goes through `llm.Client.chat`, which
  already reads the answer's usage (input, cached, output) for the log and OpenTelemetry. The counting hangs there,
  once, instead of at each caller.
- **The model entries in `mira.yaml`** ([Models](models.md), The models in mira.yaml): their names (`main`, `smart`,
  `lite`, …) are what the page shows the model usage by. `app.modelClient` builds the client of each entry; it hands
  the entry's name in.
- **The answer of a decision model** ([Decision models](decision-models.md), The protocol): it names `input_tokens`
  and `output_tokens` under `usage`, and `decide.ReadSystemOne` reads them already. Decision models are counted where
  that answer is read.
- **`internal/clock`** for the day of a call, in the service's local time zone, as the usage reports do
  ([Usage reports](usage-reports.md), decision 10).
- **The store** (`internal/store`), one new table.
- **Mira's page**, the tab "Modelle" ([Models](models.md)), one card more.
- Not chosen: **OpenTelemetry's token metric** (`gen_ai.client.token.usage`, `internal/telemetry`): it already counts
  the same, but only when an OpenTelemetry collector is set up, and it keeps nothing in the house.
- Not chosen: **the tally of agent runs** (`llm.Tally`, the table `agent_runs`): it covers the runs of agents only,
  not turns and not work in the background, and it is dropped after three days.

## Decided (2026-12-18)

| # | Question | Decision |
|---|---|---|
| 1 | What is shown (the maintainer) | A daily sum per model, input, cache and output apart, as a card on Mira's page. Not chosen: split by turn, agent and work in the background |
| 2 | What a "model" is | A model entry of `mira.yaml` by its name, with the model it named at the time (`main` with `gemini-3.5-flash`). An entry whose model changes gets a row of its own per model, so a day never mixes two models under one name |
| 3 | What is counted | Every model call through a model entry's client that came back with an answer: a turn's rounds, the runs of agents, work in the background (mails, the inbox, jobs, compacting, the decisions of a decision model). Per call: 1 call, the input tokens, the cached part of them, the output tokens, as the provider names them |
| 4 | An answer without usage | Some servers (a local server, a stream that does not send usage) give none. The call is counted as a call **without usage**, apart, with no tokens; the page names how many calls of a day had no usage. Not a quiet 0 |
| 5 | What is not counted | A call that ended without an answer (an error, broken off, a timeout): it has no usage to read. A retry's earlier attempts that failed: only the attempt that answered has usage. The page's own trials of a model: the check when a model is saved and `mira check` have clients of their own, which count nothing; "Jetzt prüfen" asks through the entry's client and marks its call as not counted (`llm.Uncounted`). Eval runs count in the eval service's own database. Companion services and remote agents: their models are theirs. The page's hint says that the provider's account can show more |
| 6 | Which day | The local day (`time.Local`, by the clock) at which the answer came; a call over midnight counts on the new day |
| 7 | How long it is kept | 90 days; older days are deleted |
| 8 | What the page shows | On the tab "Modelle", below the models, a card "Verbrauch": per model entry a small table with the rows "Heute", "Gestern", "Letzte 7 Tage", "Letzte 30 Tage" and the columns calls, input, of it from the cache, output. Numbers with a thousands separator, large ones short ("1,2 Mio."). An entry with no calls in 30 days is not shown; none at all: "Noch keine Modellaufrufe gezählt." |
| 9 | Who sees it | The page's users with the role `admin`, as the rest of the tab "Modelle" |
| 10 | Prices | None. Not chosen: a price per million tokens per entry (one more setting, out of date when the provider changes it) |
| 11 | When the counting starts | At the first call after the update; nothing is read back from the log |
| 12 | What the model is told | Nothing: the model usage is not the model's |

## What it does

### Counting

1. `llm.Options` has `Used func(ctx, CallUsage)`, where `CallUsage` holds the model name, `Prompt`, `Cached`,
   `Completion` and `NoUsage` (the answer named none: no token at all, since a call always has input). `app.modelClient` sets it for each model entry, with
   the entry's name bound in, to the counter of the new package `internal/modelusage`. Clients made elsewhere (the
   page's checks, `mira check`, evals) leave it nil and are not counted (decision 5).
2. `llm.Client.chat` calls it once per call that came back with an answer, after the answer is complete (after the
   last streamed piece), on the caller's goroutine; a call with an error calls nothing.
3. A decision model's answer: `agent/decide.go` calls the counter after `decide.ReadSystemOne` read the answer, with
   its `input_tokens`, `output_tokens` and the entry's name; an answer without `usage` is a call without usage.
4. The counter takes the day from the clock in `time.Local` and adds the call in one statement:
   `INSERT … ON CONFLICT(day, entry, model) DO UPDATE SET calls = calls + 1, prompt = prompt + ?, …` into the new
   table `model_usage(day, entry, model, calls, prompt, cached, completion, no_usage)`.
5. The first call of a new day (the counter remembers the last day it wrote) first deletes the days older than 90
   (decision 7); at the start the counter's last day is empty, so the first call after a start deletes too.

Failure:
- Writing fails (the database locked or full): a log line at `warn` with the entry, the model and the tokens that
  are lost, and the error; the call's answer goes on unchanged, the turn notices nothing. The next call tries again.
- Deleting old days fails: a log line at `warn`; the counter does not note the day, so the next call tries again.
- The counter is never a reason for a turn to fail or to wait longer than its write.

### The page

6. `GET /v1/ui/model-usage` (role `admin`) answers the sums per entry and model for today, yesterday, the last 7 and
   the last 30 days (each including today), each with `calls`, `prompt`, `cached`, `completion`, `no_usage`, the
   numbers summed in SQL over the days of each range. It names the model entries that are in `mira.yaml` now and
   marks an entry that no longer is (`gone: true`), so a removed entry's days stay readable.
7. The card "Verbrauch" on the tab "Modelle" shows it as decision 8 says, and below the tables the hint: "Gezählt
   wird, was die Anbieter bei jeder Antwort melden. Abgerechnet wird beim Anbieter; dort steht der genaue Betrag."
   Where a range has calls without usage: "davon N ohne Angaben vom Anbieter".

Failure:
- Reading fails: the route answers 500 with the error, logged; the card shows "Verbrauch gerade nicht lesbar: …"
  with the error, the rest of the tab stays.

### An example

```
Verbrauch

main · gemini-3.5-flash          Aufrufe   Eingabe   davon Cache   Ausgabe
  Heute                               42     310 400       251 900     6 100
  Gestern                            118     1,1 Mio.     0,9 Mio.    17 800
  Letzte 7 Tage                      604     5,6 Mio.     4,5 Mio.    91 200
  Letzte 30 Tage                   2 310    21,4 Mio.    17,0 Mio.   350 700

lite · gemini-3.5-flash-lite
  …

Gezählt wird, was die Anbieter bei jeder Antwort melden. Abgerechnet wird beim Anbieter; dort steht der genaue Betrag.
```

## What it costs

- Per model call: one `INSERT … ON CONFLICT` into SQLite after the answer, on the caller's goroutine. A turn with
  four rounds writes four times. Measured 2026-12-27 (`BenchmarkCount`, a desktop's SSD): 2.8 ms each, about 11 ms for
  such a turn; a slower disk takes longer (not measured).
- Once a day: one `DELETE` of the days older than 90.
- The table grows by one row per day and model entry in use (with 3 entries, about 270 rows at most).
- The page: one query with four sums per entry, when the tab "Modelle" is opened; no polling, the card is read again
  when the tab is opened again.

## Steps

1. **Counting**: the table `model_usage` (a migration), `internal/modelusage` with the counter, `llm.Options.Used`
   and its call in `chat`, the entry's name in `app.modelClient`, the decision models in `agent/decide.go`, the
   deleting after 90 days. A benchmark of a write. TU-01 to TU-07.
2. **The page**: the route `GET /v1/ui/model-usage` (`docs/openapi.yaml`), the card on the tab "Modelle" in the page's
   languages, the guide in both languages (a sentence on the tab "Modelle": where to see the tokens and that the
   provider's account is the reference). TU-08 and TU-09.

Nothing is told to the model (decision 12).
