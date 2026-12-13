# OpenHPID task runner. CI (.github/workflows/pages.yml) runs the same checks except golangci-lint.

default:
    @just --list

# Format check, vet (native and WebAssembly), and lint if golangci-lint is installed
check:
    test -z "$(gofmt -l .)" || (gofmt -l . && exit 1)
    go vet ./...
    GOOS=js GOARCH=wasm go vet ./cmd/resolver-wasm
    if command -v golangci-lint >/dev/null; then golangci-lint run ./...; fi

# Go tests, then the WebAssembly build against the shared conformance vectors
test: wasm
    go test ./...
    node cmd/resolver-wasm/conformance_test.mjs _site/resolver.wasm

# Build id.openhpid.org into _site/ without the checks, as the Pages deploy job does (just test runs them)
wasm:
    sh resolver/build.sh --no-test

# Write the QR test coupon's Gerber files to out/coupon/
coupon:
    go run ./cmd/coupon -o out/coupon

# Assemble openhpid.org into _out/, as the Cloudflare Pages build does
web:
    sh web/build.sh

# Build docs.openhpid.org into site-docs/public/, as the Cloudflare Pages build does
docs:
    sh site-docs/build.sh

# Format the Go code (mutates the tree)
fmt:
    gofmt -w .
