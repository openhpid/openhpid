# Resolver

The static page behind `id.openhpid.org` (`docs/design-v1.md`, decisions 10 and 13).

A link carries the design in two IEC 61406-2 parameters:

```
https://id.openhpid.org/?.1P=github.com/example/board&.2P=B!1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d
```

- `.1P` is the forge path, then `!` and the board's folder when the repo has several boards.
- `.2P` is the revision, then `!<commit>`.

The page reads these values, then:

- **Known forge** (GitHub, GitLab, Codeberg): it opens the commit there, or with a board the board's folder at the commit. It never redirects a link with no commit, or a path that is not a repository on that forge.
- **Any other host**: it shows the parsed fields and links, and never redirects.
- **Typed text block**: a form turns the line printed on a board into the same lookup.

## How it is built

The rules live in one place: the Go package `link` at the repo root.

- The page runs that package compiled to WebAssembly (`cmd/resolver-wasm`). `app.mjs` only draws what the package returns.
- The page's Content-Security-Policy allows its own scripts and WebAssembly compilation (`'wasm-unsafe-eval'`), and nothing else.
- `testdata/conformance/links.json` holds the cases any implementation must reproduce:
  - the Go tests run them;
  - `cmd/resolver-wasm/conformance_test.mjs` runs them against the built WebAssembly file;
  - from the `v1.0.0` release they are append-only, and `scripts/check-frozen-vectors.sh` checks every released vector keeps its meaning (`docs/design-v1.md`, "Stability").

Files here:

- `index.html`: the page, styled by the shared `theme/theme.css`.
- `app.mjs`: loads the WebAssembly module and renders. If the module cannot load, it shows the link's raw values as unchecked text and opens nothing.
- `404.html`: the page for any other path.
- `_headers`: the response headers on Cloudflare Pages: the page's CSP (with `frame-ancestors`, which a `<meta>` CSP cannot carry), HSTS, `nosniff`, `no-referrer` and a Permissions-Policy.
- `build.sh`: assembles the site in `_site/`. It builds the module, adds `wasm_exec.js` from the same Go toolchain, and copies the theme and icon from the same commit. By default it first runs gofmt, `go vet` and the Go tests, then runs the conformance vectors against the built module, and exits non-zero if any fail. `--no-test` builds only.

## Build and test

```sh
just check   # gofmt, go vet (native and WebAssembly), golangci-lint
just test    # Go tests, the WebAssembly build against the conformance vectors, and the released vectors
just wasm    # assemble the site in _site/ without the checks (sh resolver/build.sh --no-test)
```

## Hosting

`id.openhpid.org` is served by Cloudflare Pages: the `openhpid-id` project builds `main` with `sh resolver/build.sh`, which checks before it builds, so a failing test deploys nothing. It sends the headers in `_headers`. `.github/workflows/ci.yml` runs the same `sh resolver/build.sh` on pull requests and pushes to `main`.

- **Download size:** the module is about 3 MB, or about 850 KB gzipped, fetched once per visitor before the redirect.
- **Other hosts:** any static host that serves `_site/` works. `_headers` is Cloudflare's format; elsewhere the `<meta>` CSP still applies.
