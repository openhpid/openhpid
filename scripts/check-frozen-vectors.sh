#!/bin/sh
# Check the conformance vectors against the latest release tag reachable from HEAD (v*): every released vector keeps
# its meaning (docs/design-v1.md, "Stability"). Before the first release there is nothing to check, and it says so.
# Needs the tags in the clone (CI checks out with fetch-depth 0).
set -eu
cd "$(dirname "$0")/.."
file=testdata/conformance/links.json
# A shallow clone may hold no tags, which would read as "no release yet" and pass.
if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
  echo "check-frozen-vectors: shallow clone, so release tags may be missing; fetch full history first" >&2
  exit 2
fi
if ! tag=$(git describe --tags --abbrev=0 --match 'v*' 2>/dev/null); then
  echo "check-frozen-vectors: no v* release tag yet, so no vector is frozen"
  exit 0
fi
released=$(mktemp)
trap 'rm -f "$released"' EXIT
git show "$tag:$file" >"$released"
echo "check-frozen-vectors: against $tag"
go run ./cmd/frozen-vectors "$released" "$file"
