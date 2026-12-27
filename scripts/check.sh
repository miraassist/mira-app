#!/usr/bin/env bash
# Run the CI checks locally before a push: gofmt, go vet, golangci-lint, go test -race,
# ruff (lint and format) and pytest for the tests of the fake devices and of
# the page, and the syntax of the page's JavaScript (Node, from nvm when it is
# not on the PATH). The integration is in its own repository
# (miraassist/mira) with its own checks; with a checkout of it beside this one
# (or MIRA_INTEGRATION naming it), the Go tests also check the interface:
# neither side's minimum version is above the other's version.
#
#   scripts/check.sh              # everything
#   scripts/check.sh --release    # before a release: the version is in app/CHANGELOG.md and docs/release-notes.md, Go tests
#                                 # again, none from the cache, every test three times without -race on
#                                 # two cores as the release job, and the remote agents' tests under load
#                                 # when they changed
set -euo pipefail

repo=$(cd "$(dirname "$0")/.." && pwd)
cd "$repo"
# The integration's checkout, for the checks of the interface.
export MIRA_INTEGRATION="${MIRA_INTEGRATION:-$repo/../mira}"
if [[ ! -f "$MIRA_INTEGRATION/custom_components/mira/manifest.json" ]]; then
	echo "no integration at $MIRA_INTEGRATION: the interface is not checked (set MIRA_INTEGRATION)"
	unset MIRA_INTEGRATION # the test skips instead of failing on a missing file
fi
# golangci-lint with the linters of .golangci.yml, staticcheck among them
# (docs/spec/linting.md); installed by hand, the same version as in
# .github/workflows/ci.yml.
golangci_version=2.15.0
# ruff with its default rules; the same version as in .github/workflows/ci.yml.
ruff_version=0.17.3
# gremlins for mutation testing before a release (docs/spec/tests.md, rule 9);
# installed by hand, like golangci-lint.
gremlins_version=0.6.0
# Go keeps the result of a package that did not change; before a release
# every test runs again, so a test that fails only now and then shows.
count=()
for arg in "$@"; do
	case "$arg" in
	--release) count=(-count=1) ;;
	*)
		echo "unknown option: $arg"
		exit 1
		;;
	esac
done

step() { printf '\n== %s\n' "$*"; }

if [[ ${#count[@]} -gt 0 ]]; then
	# Before a release: Home Assistant shows app/CHANGELOG.md for the app's
	# update, so the version to release has a section with text there
	# (docs/spec/app.md, One release channel).
	step "changelog"
	version=$(sed -n 's/^var version = "\(.*\)"$/\1/p' cmd/mira/main.go)
	if [[ -z "$version" ]]; then
		echo "no version found in cmd/mira/main.go (var version = \"X.Y.Z\")"
		exit 1
	fi
	if ! awk -v head="## $version" '/^## /{on=($0==head);next} on&&/[^[:space:]]/{found=1} END{exit !found}' app/CHANGELOG.md; then
		echo "app/CHANGELOG.md has no text under \"## $version\": write what is new in this version"
		exit 1
	fi

	# The release workflow publishes the title and the notes from
	# docs/release-notes.md and ends without them (docs/releasing.md).
	step "title and notes of the release"
	scripts/release-notes.sh "$version"
fi

step gofmt
unformatted=$(gofmt -l .)
if [[ -n "$unformatted" ]]; then
	echo "$unformatted"
	exit 1
fi

step "tests without time"
# docs/spec/tests.md, rule 1: no test waits in real time. The Go tests are
# checked by the rule testsWithoutTime in golangci-lint (rules/rules.go);
# here the Python tests: no sleep but the one that yields to the loop.
waits=$(grep -rnE --include='*.py' 'time\.sleep\(|asyncio\.sleep\([^0)]' tests || true)
if [[ -n "$waits" ]]; then
	echo "$waits"
	echo "a test waits in real time: wait for a signal or move the clock (docs/spec/tests.md)"
	exit 1
fi

step "go vet"
go vet ./...

step golangci-lint
if ! golangci-lint --version 2>/dev/null | grep -q "version $golangci_version "; then
	echo "golangci-lint $golangci_version not found: GOBIN=\$HOME/.local/bin go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v$golangci_version"
	exit 1
fi
golangci-lint run ./...

step "go test -race"
# A small deadline: a hanging test must not cost Go's default of 10 minutes
# per package; the panic names the test that stands (CLAUDE.md, Releasing).
# On two cores like GitHub's runners: a test that waits for a signal too
# briefly, or a race between goroutines, shows here and not only in CI.
if command -v taskset >/dev/null; then
	taskset -c 0,1 go test -race ${count[@]+"${count[@]}"} -timeout 120s ./... | grep -v '^?'
else
	echo "taskset not found: the tests run on all cores, not on two like CI"
	go test -race ${count[@]+"${count[@]}"} -timeout 120s ./... | grep -v '^?'
fi

if [[ ${#count[@]} -gt 0 ]]; then
	# Before a release: every test as the release job runs it, without -race
	# (the race detector slows the code and hides an order it loses only at
	# full speed), three times on two cores (docs/spec/tests.md, rule 10).
	step "go test as the release job, 3 times on two cores"
	if command -v taskset >/dev/null; then
		taskset -c 0,1 go test -count=3 -timeout 180s ./... | grep -v '^?'
	else
		go test -count=3 -timeout 180s ./... | grep -v '^?'
	fi

	# Before a release: the tests of the remote agents and their fake under
	# load, when their code changed since the last release (docs/spec/tests.md,
	# rule 8): 200 runs on two cores, in blocks of 20 with a small deadline
	# each, stopping at the first failure.
	prev=$(git describe --tags --abbrev=0 --match 'v*' HEAD 2>/dev/null || true)
	if [[ -n "$prev" && $(git rev-parse "$prev^{commit}") == $(git rev-parse HEAD) ]]; then
		prev=$(git describe --tags --abbrev=0 --match 'v*' HEAD^ 2>/dev/null || true)
	fi
	stress=(internal/a2a testenv/a2a_fake cmd/mira/remote_call_test.go)
	if [[ -z "$prev" ]] || ! git diff --quiet "$prev" -- "${stress[@]}"; then
		step "remote agents under load (changed since ${prev:-the start})"
		bin=$(mktemp -d)
		trap 'rm -rf "$bin"' EXIT
		go test -c -o "$bin/mira.test" ./cmd/mira
		go test -c -o "$bin/a2a.test" ./internal/a2a
		go test -c -o "$bin/transport.test" ./internal/a2a/transport
		go test -c -o "$bin/fake.test" ./testenv/a2a_fake
		cores=()
		command -v taskset >/dev/null && cores=(taskset -c 0,1)
		for block in $(seq 1 10); do
			(cd cmd/mira && ${cores[@]+"${cores[@]}"} "$bin/mira.test" -test.run 'TestRM|TestRemote' -test.count=20 -test.failfast -test.timeout 60s) >"$bin/out" 2>&1 ||
				{ tail -40 "$bin/out"; echo "remote agents: block $block of 10 failed"; exit 1; }
			for pkg in internal/a2a:a2a internal/a2a/transport:transport testenv/a2a_fake:fake; do
				(cd "${pkg%%:*}" && ${cores[@]+"${cores[@]}"} "$bin/${pkg##*:}.test" -test.count=20 -test.failfast -test.timeout 60s) >"$bin/out" 2>&1 ||
					{ tail -40 "$bin/out"; echo "${pkg%%:*}: block $block of 10 failed"; exit 1; }
			done
			echo "block $block of 10: ok"
		done
	fi

	# Before a release: mutation testing of the Go files changed since the
	# last release (docs/spec/tests.md, rule 9), package by package, only
	# those files, in a clean worktree (gremlins copies the module per
	# worker: the test HA's data must not come along). It lists the mutants
	# that lived; each is looked at: a test, or a reason it is harmless. The
	# step has a hard budget of 3 minutes (the maintainer: long runs are not
	# acceptable); packages it does not reach are named and skipped.
	step "mutation testing (changed since ${prev:-the start}, 3 minutes at most)"
	if ! gremlins --version 2>/dev/null | grep -q "version $gremlins_version "; then
		echo "gremlins $gremlins_version not found: install it from https://github.com/go-gremlins/gremlins/releases"
		exit 1
	fi
	base=${prev:-$(git hash-object -t tree /dev/null)}
	mapfile -t changed < <(git diff --name-only "$base" HEAD -- \
		'cmd/mira/*.go' 'internal/*.go' ':(exclude)*_test.go' ':(exclude)internal/testsupport/*')
	wt=$(mktemp -d)
	git worktree add -q --detach "$wt" HEAD
	trap 'git worktree remove --force "$wt"; rm -rf "${bin:-}"' EXIT
	budget_end=$((SECONDS + 180))
	for dir in $(printf '%s\n' "${changed[@]}" | xargs -r -n1 dirname | sort -u); do
		[[ -d "$wt/$dir" ]] || continue
		left=$((budget_end - SECONDS))
		if ((left <= 10)); then
			echo "$dir: skipped, the 3 minutes are used up"
			continue
		fi
		excl=()
		for f in "$wt/$dir"/*.go; do
			b=$(basename "$f")
			[[ $b == *_test.go ]] && continue
			printf '%s\n' "${changed[@]}" | grep -qx "$dir/$b" || excl+=(-E "/$b\$")
		done
		if ! out=$(cd "$wt" && GOFLAGS=-count=1 timeout "$left" gremlins unleash --workers 4 --timeout-coefficient 20 \
			${excl[@]+"${excl[@]}"} "./$dir" 2>&1); then
			if ((SECONDS >= budget_end)); then
				echo "$dir: stopped, the 3 minutes are used up"
				continue
			fi
			echo "$out" | tail -20
			echo "gremlins failed in $dir"
			exit 1
		fi
		echo "$out" | grep -E 'LIVED|TIMED OUT' | sed "s|^ *|$dir: |" || true
		echo "$dir: $(echo "$out" | grep -E '^Killed:')"
	done
fi

step ruff
uvx "ruff@$ruff_version" check tests
uvx "ruff@$ruff_version" format --check tests

step pytest
if [[ -x .venv/bin/pytest ]]; then
	.venv/bin/pytest -q tests
else
	python3 -m pytest -q tests
fi

step "page scripts"
if ! command -v node >/dev/null && [[ -s "${NVM_DIR:-$HOME/.nvm}/nvm.sh" ]]; then
	set +u
	# shellcheck disable=SC1091
	. "${NVM_DIR:-$HOME/.nvm}/nvm.sh"
	set -u
fi
if ! command -v node >/dev/null; then
	echo "node not found: install it with nvm (nvm install --lts)"
	exit 1
fi
node scripts/check-js.mjs


printf '\nall checks passed\n'
