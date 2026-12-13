# Resolver

The static page behind `id.openhpid.org` (`docs/design-v1.md`, decisions 10 and 13).

A link carries the design in two IEC 61406-2 parameters:

```
https://id.openhpid.org/?.1P=github.com/feastorg/Slice_RLAY&.2P=G3-r1!23206aad51dd68467d18d4918cc16e40a11d7dee
```

- `.1P` is the forge path, followed by `!<board>` when the repo holds several boards.
- `.2P` is the revision, followed by `!<commit>`.

The page reads these values, then:

- **Known forge** (GitHub, GitLab, Codeberg): it opens the commit there. A link with no commit, or a path that is not a repository on that forge, is never redirected.
- **Any other host**: it shows the parsed fields and links, and never redirects.
- **Typed text block**: a form converts the line printed on a board into the same lookup.

## Files

- `index.html`: the page. It has no dependencies, and its Content-Security-Policy allows only its own scripts.
- `app.mjs`: the page's script. It writes every value as text.
- `resolve.mjs`: parsing and targets, as pure functions shared by the page and the tests.
- `resolve.test.mjs`: tests.

## Test

```sh
node --test resolver/resolve.test.mjs
```

## Hosting

`.github/workflows/pages.yml` runs the tests on every pull request and push. On `main` it publishes `index.html`, `app.mjs` and `resolve.mjs` to GitHub Pages. The custom domain `id.openhpid.org` is set in the repository's Pages settings, with a DNS `CNAME` record pointing `id` at `openhpid.github.io`. A custom workflow ignores any `CNAME` file.

Any static host that serves those three files with JavaScript modules would also work, since the page needs no server code. A printed link stays valid as long as `id.openhpid.org` serves the page.
