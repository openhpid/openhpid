#!/bin/sh
# Build id.openhpid.org into _site/: the resolver page, its WebAssembly module and wasm_exec.js from the same Go
# toolchain, its headers and 404 page, and the shared theme and icon from the same commit.
#
#   sh resolver/build.sh             check, then build: gofmt, go vet and the Go tests first, then the conformance
#                                    vectors against the built module. Any failure exits non-zero, so a failing
#                                    test leaves nothing to deploy. Cloudflare Pages runs this.
#   sh resolver/build.sh --no-test   build only, for a job that has already run the checks (the GitHub Pages
#                                    deploy, `just wasm`).
#
# Testing is the default, so a build command that forgets an option still tests.
set -eu
cd "$(dirname "$0")/.."
if [ $# -gt 1 ]; then
  echo "build.sh: one argument at most (none, or --no-test)" >&2
  exit 2
fi
case "${1:-}" in
"") test_too=true ;;
--no-test) test_too=false ;;
*) echo "build.sh: unknown argument '$1' (give none to check and build, or --no-test to build only)" >&2; exit 2 ;;
esac
if $test_too; then
  # gofmt from the same toolchain as go: a GOTOOLCHAIN switch re-executes go, not a gofmt found on PATH. GOROOT is
  # read on its own line so that set -e stops the build if go cannot report it.
  goroot=$(go env GOROOT)
  unformatted=$("$goroot/bin/gofmt" -l .)
  if [ -n "$unformatted" ]; then
    echo "build.sh: not gofmt-formatted: $unformatted" >&2
    exit 1
  fi
  go vet ./...
  GOOS=js GOARCH=wasm go vet ./cmd/resolver-wasm
  go test ./...
fi
mkdir -p _site
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o _site/resolver.wasm ./cmd/resolver-wasm
if $test_too; then
  node cmd/resolver-wasm/conformance_test.mjs _site/resolver.wasm
fi
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" _site/
cp resolver/index.html resolver/404.html resolver/app.mjs resolver/_headers _site/
cp theme/theme.css _site/theme.css
cp theme/logo/icon-dash.svg _site/icon.svg
mkdir -p _site/.well-known
cp theme/security.txt _site/.well-known/security.txt
