#!/usr/bin/env bash
# Sets the service's version for a release and regenerates what carries it:
# cmd/mira/main.go and docs/openapi.yaml (TestOA02 checks that they agree).
# app/config.yaml follows by itself in the release job (docs/spec/app.md).
#
#   scripts/version.sh 0.47.0
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo"

new="${1:-}"
if [[ ! "$new" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "usage: scripts/version.sh X.Y.Z (got \"$new\")" >&2
	exit 2
fi

main=cmd/mira/main.go
old="$(sed -n 's/^var version = "\(.*\)"$/\1/p' "$main")"
if [[ -z "$old" ]]; then
	echo "no line 'var version = \"…\"' in $main" >&2
	exit 1
fi
sed -i "s/^var version = \"$old\"$/var version = \"$new\"/" "$main"
go run ./cmd/openapi
echo "version $old -> $new: $main, docs/openapi.yaml"
