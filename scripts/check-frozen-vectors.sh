#!/bin/sh
# Check the conformance vectors against every release tag merged into HEAD: every released vector keeps its meaning
# (docs/design-v1.md, "Stability"). A release tag is vMAJOR.MINOR.PATCH from v1.0.0 on; pre-release tags (with a
# "-") and v0 tags are not releases. Before the first release there is nothing to check, and it says so.
# Needs the full history with tags (CI checks out with fetch-depth 0). It refuses a shallow clone or a tree that is
# not a git work tree; a full clone made without tags (git clone --no-tags) reads as "no release" and passes.
set -eu
cd "$(dirname "$0")/.."
file=testdata/conformance/links.json
if ! git rev-parse --git-dir >/dev/null; then
  echo "check-frozen-vectors: not a git work tree, so the release tags cannot be read" >&2
  exit 2
fi
# A shallow clone may hold no tags, which would read as "no release yet" and pass.
if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
  echo "check-frozen-vectors: shallow clone, so release tags may be missing; fetch full history first" >&2
  exit 2
fi
listed=$(git tag --list --merged HEAD 'v[1-9]*')
tags=$(printf '%s\n' "$listed" | grep -E '^v[1-9][0-9]*\.[0-9]+\.[0-9]+$' || true)
if [ -z "$tags" ]; then
  echo "check-frozen-vectors: no release tag (v1.0.0 or later) yet, so no vector is frozen"
  exit 0
fi
released=$(mktemp)
trap 'rm -f "$released"' EXIT
status=0
for tag in $tags; do
  if ! git show "$tag:$file" >"$released"; then
    echo "check-frozen-vectors: $tag has no $file" >&2
    exit 2
  fi
  echo "check-frozen-vectors: against $tag"
  go run ./cmd/frozen-vectors "$released" "$file" || status=$?
done
exit "$status"
