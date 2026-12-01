# Linting and mutation testing – Spec

Status 2026-11-30: built, Mira's own rules (decision 7) too. golangci-lint runs in `scripts/check.sh` and in the CI instead of staticcheck alone;
gremlins runs before a release, within a budget.

## Goal

Find faults a test does not show: an error that ends in nothing, a wrapped error compared with `==`, rows not
checked, a request without the caller's context. And find tests that would not notice a change of the code
(mutation testing). Both found real faults on 2026-11-30 (the maintainer's trial at noon, the run in the evening).

## Decided (2026-11-30, the maintainer)

| # | Question | Decision |
|---|---|---|
| 1 | golangci-lint where | In `scripts/check.sh` and in the CI, replacing the step of staticcheck (its checks are in golangci-lint; `staticcheck.conf` is gone, its exception ST1005 is in `.golangci.yml`). Switched on once the code had no finding: every one fixed, or an exception with its reason |
| 2 | Which linters | Those that find faults, not style (`.golangci.yml`): the standard set (errcheck, govet, ineffassign, staticcheck, unused) and bodyclose, durationcheck, errorlint, nilerr, noctx, nolintlint, rowserrcheck, sqlclosecheck, unconvert, usestdlibvars, wastedassign. Not misspell: the repository mixes British and American English and uses terms (`Unauthorized`, `artifact`) it would flag |
| 3 | An exception | In the code, beside it: `//nolint:<linter> // <reason>`; nolintlint refuses one without the linter or the reason. In tests errcheck, noctx and bodyclose are off (a test's own errors fail the test; a request or a body of an httptest server ends with the test) |
| 4 | The version | One version (2.15.0), named in `scripts/check.sh` and in the CI's step; the CI takes it with the action `golangci/golangci-lint-action` (pinned by its commit); on a developer's machine it is installed by hand (`GOBIN=$HOME/.local/bin go install …@v2.15.0`), and `check.sh` refuses another version |
| 5 | gremlins when | Before a release (`check.sh --release`), only on the Go files changed since the last release, package by package, within 3 minutes for the whole step; packages it does not reach are named and skipped (the maintainer: long runs are not acceptable). While building, on the files a change touched |
| 6 | gremlins how | In a clean worktree (gremlins copies the module per worker; the work dir with the test HA's data filled the disk), without the test cache (`GOFLAGS=-count=1`; else every mutant times out at once), 4 workers, timeout coefficient 20. Its `--diff` is not used: it skipped every mutant here. It does not fail the check: it lists the mutants that lived, and each is looked at (a test, or a reason it is harmless) |
| 7 | Mira's own rules | ruleguard, run by golangci-lint (gocritic with only its check `ruleguard`), rules in `rules/rules.go` (the maintainer, 2026-11-30; not semgrep, which would be a tool more). A rule checks a house rule of a spec that a pattern can see; each has a case in `rules/example` (built only with the tag `rulesexample`) and the test `rules/rules_test.go` lints it and expects each finding. The first two: `testsWithoutTime` (tests.md, rule 1; it replaces the Go part of the grep in `check.sh`) and `parseErrorNamesItsInput` (fallbacks.md, decision 5: a JSON error returned bare; a tool's arguments go through `tools.ParseArgs`, which names the tool and their start). The checks that need a comment ("real time:", TS-01 and TS-02 in `docs/clocks_test.go`) stay Go tests: ruleguard does not see comments |

## What it does

`scripts/check.sh`: the step `golangci-lint` checks the version, then runs `golangci-lint run ./...`; a finding ends
the check. With `--release`, after the tests: the step `mutation testing` takes the Go files of `cmd/mira` and
`internal` changed since the last tag (without tests and `internal/testsupport`), and per package runs gremlins on
those files only, printing each mutant that lived or timed out and the package's counts.

## Its errors

golangci-lint or gremlins missing or of another version: the check ends naming the version and how to install it. A
package whose tests fail under gremlins ends the check with gremlins' output, unless the budget ran out meanwhile
(then that package is named as stopped). The worktree is removed when the check ends, also on an error.

## Its costs

golangci-lint: about a minute for the module, less from its cache. gremlins: at most 3 minutes, before a release
only; a copy of the tracked files per worker in `/tmp` (about 25 MB each), removed when it ends.
