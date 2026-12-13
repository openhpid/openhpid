# Resolver

The static page behind `id.openhpid.org` (`docs/design-v1.md`, decisions 10 and 13).

A link carries the design in two IEC 61406-2 parameters:

```
https://id.openhpid.org/?.1P=github.com/example/board&.2P=B!1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d
```

- `.1P` is the forge path, then `!<board>` when the repo has several boards.
- `.2P` is the revision, then `!<commit>`.

The page reads these values, then:

- **Known forge** (GitHub, GitLab, Codeberg): it opens the commit there. It never redirects a link with no commit, or a path that is not a repository on that forge.
- **Any other host**: it shows the parsed fields and links, and never redirects.
- **Typed text block**: a form turns the line printed on a board into the same lookup.

## How it is built

The rules live in one place: the Go package `link` at the repo root.

- The page runs that package compiled to WebAssembly (`cmd/resolver-wasm`). `app.mjs` only draws what the package returns.
- The page's Content-Security-Policy allows its own scripts and WebAssembly compilation (`'wasm-unsafe-eval'`), and nothing else.
- `testdata/conformance/links.json` holds the cases any implementation must reproduce:
  - the Go tests run them;
  - `cmd/resolver-wasm/conformance_test.mjs` runs them against the built WebAssembly file.

Files here:

- `index.html`: the page.
- `app.mjs`: loads the WebAssembly module and renders. If the module cannot load, it shows the link's raw values as unchecked text and opens nothing.

`wasm_exec.js` comes from the Go toolchain at build time.

## Build and test

```sh
just check   # gofmt, go vet (native and WebAssembly), golangci-lint
just test    # Go tests, then the WebAssembly build against the conformance vectors
just wasm    # assemble the page in _site/, as the Pages workflow does
```

## Hosting

`.github/workflows/pages.yml` runs the tests on pull requests and pushes to `main` that touch the Go code, the vectors, the page, the justfile or the workflow. On a push to `main`, or a manual run from it, it builds `resolver.wasm` and publishes it to GitHub Pages with `wasm_exec.js`, `index.html` and `app.mjs`.

- **Custom domain:** `id.openhpid.org` is set in the repository's Pages settings, with a DNS `CNAME` record pointing `id` at `openhpid.github.io`. A custom workflow ignores any `CNAME` file.
- **Download size:** the module is about 3 MB, or about 850 KB gzipped, fetched once per visitor before the redirect.
- **Other hosts:** any static host that serves those four files works.
