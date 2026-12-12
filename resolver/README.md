# Resolver

The static page behind `id.openhpid.org` (`docs/design-v1.md`, decisions 10 and 13).

A link carries the design in two IEC 61406-2 parameters:

```
https://id.openhpid.org/?.1P=github.com/feastorg/Slice_RLAY&.2P=G3-r1!23206aad51dd68467d18d4918cc16e40a11d7dee
```

- `.1P` is the forge path, followed by `!<board>` when the repo holds several boards.
- `.2P` is the revision, followed by `!<commit>`.

The page reads these values, then:

- **Known forge** (GitHub, GitLab, Codeberg): it opens the commit there.
- **Any other host**: it shows the parsed fields and links, and never redirects.
- **Typed text block**: a form converts the line printed on a board into the same lookup.

## Files

- `index.html`: the page. It has no dependencies and writes every value as text.
- `resolve.mjs`: parsing and targets, as pure functions shared by the page and the tests.
- `resolve.test.mjs`: tests.

## Test

```sh
node --test resolver/resolve.test.mjs
```

## Hosting

Any static host that serves these three files with JavaScript modules works. The page needs no server code. A link stays valid as long as `id.openhpid.org` serves the page.
