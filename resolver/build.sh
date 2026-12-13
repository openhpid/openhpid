#!/bin/sh
# Build id.openhpid.org into _site/: the resolver page, its WebAssembly module and wasm_exec.js from the same Go
# toolchain, its headers and 404 page, and the shared theme and icon from the same commit. With "test" it first runs
# the Go checks and, after building, the conformance vectors against the built module, so a failing test builds
# nothing to deploy. Cloudflare Pages runs `sh resolver/build.sh test`; the GitHub Pages workflow and `just wasm`
# run it too.
set -eu
cd "$(dirname "$0")/.."
test_too=false
if [ "${1:-}" = test ]; then
  test_too=true
  unformatted=$(gofmt -l .)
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
