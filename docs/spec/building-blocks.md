# Building blocks – Spec

Status 2026-12-12: steps 1 and 2 built. Decisions 1 to 3 by the maintainer.

## Goal

Mira has many building blocks: a thread started by code with an entry of a message, a task saved through the
integration's check, a scheduled job with its own model, the drafting of a task, a skill's Starlark tools. A new
feature must use them instead of building a second way beside them. For that there is one overview of them, always up
to date, the reference before every spec and every build.

## Decisions

| # | Topic | Decision |
|---|---|---|
| 1 | Made how (2026-12-12) | **Generated** by `go run ./cmd/blocks` into `docs/building-blocks.md`, from the code, the skills and the specs, as `cmd/openapi` writes `docs/openapi.yaml`; a test fails when the file does not match, naming the command. Its head, what the overview is for and the rule, is written by hand in the generator's folder (`cmd/blocks/head.md`) |
| 2 | What is in it (2026-12-12) | The blocks the specs name (each spec's section on the building blocks or concepts it hangs on: a bullet or a table row that begins with a bold name), with the spec the name links to first and the specs that hang on it; the packages under `internal/` with the first sentence of their comment; the finishers and checks of threads and Mira's internal tools, from the code; the skills with their category, target, jobs, agents and Starlark tools. Not: the routes (they are `docs/openapi.yaml`, linked), the integration's actions (another repository) |
| 3 | Code map (2026-12-12) | The code itself is indexed by `codebase-memory` for questions of who calls what; the overview stays abstract |

## Scenarios

`BB-01` and `BB-02` in [building-blocks.feature](building-blocks.feature).

## Steps

1. **The generator** (decisions 1, 2): `cmd/blocks` and `docs/building-blocks.md`. BB-01 (built 2026-12-12).
2. **The test** (decision 1): a stale file fails, naming the command. BB-02 (built 2026-12-12).
