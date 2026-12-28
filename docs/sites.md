# The OpenHPID sites

How the three sites are built and served, and the decisions behind them. Decided 2026-12-13.

| Site | Source | Cloudflare Pages project | Build command | Output |
| --- | --- | --- | --- | --- |
| openhpid.org | `web/` | `openhpid-web` | `sh web/build.sh` | `_out` |
| docs.openhpid.org | `site-docs/`, with the spec from `docs/` | `openhpid-docs` | `sh site-docs/build.sh` | `site-docs/public` |
| id.openhpid.org | `resolver/`, with `link/` and `cmd/resolver-wasm/` | `openhpid-id` | `sh resolver/build.sh` | `_site` |

## Hosting

- **One repository.** Each project builds this repository's `main` with its root directory blank. Each has watch
  paths, so it rebuilds only when its own files change. Pull requests get preview deployments.
- **Static only.** No Workers and no Pages Functions. Response headers come from each site's `_headers` file, which
  Cloudflare applies as static configuration.
- **Build environment.** `openhpid-docs` sets `HUGO_VERSION=0.172.2`, and `site-docs/build.sh` refuses any other Hugo.
  `openhpid-id` sets `GO_VERSION` to a Go 1.27 release.
- **The resolver checks before it builds.** `sh resolver/build.sh` runs gofmt, `go vet`, the Go tests, and the
  conformance vectors against the built module, then assembles the site. A failing test deploys nothing. CI
  (`.github/workflows/ci.yml`) runs the same command.
- **History.** id.openhpid.org was served by GitHub Pages until 2026-12-13, then moved to Cloudflare Pages. The
  repository's GitHub Pages site is turned off. `openhpid.org` stays verified on the GitHub org, so nobody else can
  claim one of its subdomains there.
- **The verification record stays.** GitHub keeps the domain verified only while the TXT record
  `_github-pages-challenge-openhpid` is in DNS, and checks it again from time to time. The record went missing after
  the move: GitHub warned on 2026-12-21, and I added it back and re-verified on 2026-12-28. No record points at GitHub
  today; if one ever does, verification is what stops a stranger's Pages site from serving it.

## The domain

- **Registration.** `openhpid.org` was registered on 2026-12-10 (2026-12-11 UTC) through Cloudflare Registrar, for
  one year: it expires on 2027-12-11. Auto-renewal and the registrar lock are on. The lock shows in the registry as
  `client transfer prohibited` (RDAP, checked 2026-12-15); auto-renewal is an account setting, not public.
- **DNS.** Cloudflare, in the same account as the registration and the three Pages projects.
- **Who can act.** One person holds the Cloudflare account and the GitHub org today. Nobody else can renew the
  domain, change its DNS or recover the account (still open).
- **Still open.** A registration for several years, and a second person who can act on the Cloudflare account.
- **Security contact.** `SECURITY.md` names GitHub's private vulnerability reporting. Each site serves
  `/.well-known/security.txt` from `theme/security.txt`; its `Expires` is renewed with the domain.

## Security headers

Every site sends:

- a Content-Security-Policy that allows only its own origin;
- `frame-ancestors 'none'`;
- HSTS, starting at one day;
- `nosniff`, `no-referrer` and a Permissions-Policy.

Each page also carries the same CSP in a `<meta>` tag, which still applies on any other host.

Scripts run on two pages only:

- **The resolver.** It needs `'wasm-unsafe-eval'` and `connect-src 'self'` for its WebAssembly module.
- **The docs search page** (`/search/`). Its `_headers` rule replaces the site-wide CSP. Pagefind runs in the page,
  not in a worker: a worker takes its CSP from its own response, which allows no script.

No page uses inline styles.

## The shared theme

- **One stylesheet.** `theme/theme.css` styles all three sites: light and dark schemes with WCAG AA text contrast,
  system fonts, and no `url()` or `@import`.
- **Copied at build time.** Each build copies the theme and icon from the commit being built, so a change to the
  theme is tested with every site in the same pull request.
- **Never loaded from another origin.** That includes the resolver: a printed link must resolve even if every other
  OpenHPID host is down. A cross-origin stylesheet would also widen the resolver's CSP.

## The logo

- **The design.** The logo is a hex dump of "Open Hardware Provenance Identifier", in copper on the O, H, P, I and d
  bytes. `theme/logo/icon-dash.svg` is the small form: one dash per byte pair, sharp at 32 px. It is the favicon and
  the org avatar. The wordmarks use it.
- **No logo uses the IEC 61406 frame, or any cut corner.** On a board, that frame means "this code is the
  identification link" (IEC 61406-2 clause 8). A framed logo printed near a real mark would blur that.
- **Sources.** `theme/logo/src/logo.py` writes the logo with live text, and `theme/logo/src/build.sh` converts it to
  paths with Inkscape and IBM Plex Mono. The SVGs in `theme/logo/` are its output.

## Adopter neutrality

The sites name no adopter project, person or institution. `docs/adopters/` is not published on the docs site.
