# Releasing OpenHPID

How a release is tagged and published, and every place that names the version. Written for v1.0.0, 2026-12-28.

## What a tag versions

One tag, `vMAJOR.MINOR.PATCH`, versions three things at once:

- **The spec** (`docs/design-v1.md`). From `v1.0.0`, what a link and a typed text block mean is fixed
  ("Stability", decision 15). A later link format is a new parameter, so it arrives in a v1 release, not in v2.
- **The conformance vectors** (`testdata/conformance/links.json`). Every release tag merged into a commit freezes
  its vectors there: `scripts/check-frozen-vectors.sh` runs in CI and in `just test`.
- **The Go module** `github.com/openhpid/openhpid`, because `go.mod` is at the repository root. Within v1 the
  exported API of `link` and `mark` stays compatible: a release may add a function, type or field, never remove
  one or change a signature or what a field holds. A break would need the module path `/v2` and tag `v2.0.0`,
  which readers would take for spec v2.

Which number moves:

- **Patch:** wording, a vector that pins behaviour already there, a redirect following a forge's URLs, a tooling
  fix.
- **Minor:** a new parameter, a typed text the reader newly accepts, a new forge, new Go API.
- **Major:** none planned.

Pre-releases are `vX.Y.Z-rc.N`. The frozen check ignores them, and `go get` at `@latest` prefers any release to them.

## Where the version appears

Updated in one pull request before the tag:

| File | What |
| --- | --- |
| `docs/design-v1.md` | The status line under the title: version and release date |
| `web/index.html` | The status callout on openhpid.org |
| `site-docs/content/_index.md` | The spec's bullet on docs.openhpid.org |
| `CITATION.cff` | `version` and `date-released`; Zenodo reads it for the DOI record |

Not edited per release:

- `docs/design-v1.md`, "Stability" and decision 15, which name `v1.0.0` as the release the freeze starts from;
- `scripts/check-frozen-vectors.sh`, which reads every tag matching `^v[1-9][0-9]*\.[0-9]+\.[0-9]+$`;
- `go.mod`, which holds no version: the tag is the module version.

`theme/security.txt` carries an `Expires` date that is renewed with the domain, not with a release
(`docs/sites.md`).

## Checklist

Before the tag:

1. Everything meant for the release is merged to `main`.
2. One pull request updates every row of "Where the version appears", with the release date. `just check` and
   `just test` pass.
3. After the merge, CI on `main` is green for the merge commit: the run's `headSha` is the commit to be tagged.

The tag, from an up-to-date `main`:

```sh
git switch main
git pull --ff-only
git log -1 --oneline   # the release-prep merge
git tag -a vX.Y.Z -m "OpenHPID vX.Y.Z"
git push origin vX.Y.Z
sh scripts/check-frozen-vectors.sh   # now reports "against vX.Y.Z"
```

The release:

```sh
gh release create vX.Y.Z --verify-tag --title "OpenHPID vX.Y.Z" --notes-file <notes>
```

The notes say what the release fixes or adds, what stays open, and the licences: CC BY 4.0 for the spec, MIT for
the code.

After the release:

1. **Zenodo** archives the release and mints a DOI for it. Check the record's authors, version and licences
   against `CITATION.cff`. On the first release, add the concept DOI (the one that names every version) to
   `CITATION.cff` and the README.
2. **Software Heritage:** ask it to save `https://github.com/openhpid/openhpid`
   (<https://archive.softwareheritage.org/save/>), then check that the tagged commit is archived.
3. **Adopters** listed in `docs/adopters/` hear of the release on their own trackers.

## Rules

- A release tag is never moved or deleted. A ruleset on `refs/tags/v*` refuses both. The frozen check reads the
  tag, and the Go checksum database keeps the first content it sees for a version, so a moved tag breaks
  `go get` for everyone.
- Releases are tagged on `main` only ("Stability").
- A mistake in a release is fixed in the next patch release, never by retagging.
