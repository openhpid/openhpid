# Releasing OpenHPID

How a release is tagged and published, and every place that names the version. Written for v1.0.0, 2026-12-28.

## What a tag versions

One tag, `vMAJOR.MINOR.PATCH`, versions three things at once:

- **The spec** (`docs/design-v1.md`). From `v1.0.0`, what a reader makes of a link with a `.1P`, and of a typed
  text block it accepts, is fixed ("Stability", decision 15). A later link format is a new parameter, so it
  arrives in a v1 release, not in v2.
- **The conformance vectors** (`testdata/conformance/links.json`). Every release tag merged into a commit freezes
  its vectors there: `scripts/check-frozen-vectors.sh` runs in CI and in `just test`.
- **The Go module** `github.com/openhpid/openhpid`, because `go.mod` is at the repository root. Within v1 the
  exported API of `link` stays compatible: a release may add a function, type or field, never remove one, change
  a signature, or change what a field means (error text and redirects follow "Stability"). A break would need
  the module path `/v2` and tag `v2.0.0`, which readers would take for spec v2. `internal/mark` is outside that
  promise, since Go refuses imports of it from outside `github.com/openhpid/openhpid/...`; it can be made public
  in a minor release.

Which number moves:

- **Patch:** wording, a vector that pins behaviour already there, a redirect following a forge's URLs, a tooling
  fix.
- **Minor:** a new parameter, a typed text the reader newly accepts, a new forge, new Go API.
- **Major:** none planned.

Pre-releases are `vX.Y.Z-rc.N`. The frozen check ignores them, and `go get` at `@latest` prefers any release to
them.

## Where the version appears

Updated in one pull request before the tag:

| File | What |
| --- | --- |
| `docs/design-v1.md` | The status line under the title: version and release date |
| `web/index.html` | The status callout on openhpid.org |
| `site-docs/content/_index.md` | The spec's bullet on docs.openhpid.org |
| `CITATION.cff` | `version` and `date-released`; Zenodo reads it for the DOI record |

Not edited per release, because they name `v1.0.0` as a fixed point or read the tags themselves:

- `docs/design-v1.md`: "Stability", decisions 15 and 16, and the SHA-256 item under "Still open";
- `docs/design-v1.md`, decision 3, which names v1.0.0 as the release that stamps only the text block; it is
  edited when boards get the QR mark;
- the comment on the frozen check in `.github/workflows/ci.yml`;
- `resolver/README.md`, on the vectors being append-only from `v1.0.0`;
- `scripts/check-frozen-vectors.sh`, which reads every tag matching `^v[1-9][0-9]*\.[0-9]+\.[0-9]+$`;
- `go.mod`, which holds no version: the tag is the module version.

`theme/security.txt` carries an `Expires` date that is renewed with the domain, not with a release
(`docs/sites.md`).

## Checklist

Before the tag:

1. Everything meant for the release is merged to `main`.
2. One pull request updates every row of "Where the version appears", with the release date. `just check` and
   `just test` pass.
3. After the merge, CI on `main` is green for the merge commit: the `headSha` of
   `gh run list --repo openhpid/openhpid --branch main --workflow CI --limit 1 --json headSha,conclusion` is
   the commit to be tagged, with conclusion `success`.
4. The `release tags` ruleset is in force. Find its id with
   `gh api repos/openhpid/openhpid/rulesets --jq '.[] | select(.name=="release tags") | .id'`, then
   `gh api repos/openhpid/openhpid/rulesets/<id> --jq '{target,enforcement,include:.conditions.ref_name.include,rules:[.rules[].type],bypass:.bypass_actors}'`
   prints `target` `tag`, `enforcement` `active`, `include` `["refs/tags/v*"]`, the rules `deletion`, `update`
   and `non_fast_forward`, and an empty `bypass`.
5. Zenodo's GitHub integration is on for `openhpid/openhpid`. Zenodo archives only releases published after it
   is switched on.

The tag, from an up-to-date `main`. The frozen check runs against the local tag before it is pushed, because a
pushed tag cannot be moved or deleted:

```sh
git switch main
git pull --ff-only
git log -1 --oneline   # the release-prep merge
git tag -a vX.Y.Z -m "OpenHPID vX.Y.Z"
sh scripts/check-frozen-vectors.sh   # reports "against vX.Y.Z"
git push origin vX.Y.Z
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
3. **Adopters:** I tell each project in `docs/adopters/` on its own tracker.

## Rules

- A release tag is never moved or deleted. The `release tags` ruleset on `refs/tags/v*` refuses both, with no
  bypass. The frozen check reads the tag, and the Go module proxy and checksum database keep the first content
  they see for a version: a moved tag is never served, and fails verification for anyone fetching it directly.
- Releases are tagged on `main` only ("Stability").
- A mistake in a release is fixed in the next patch release, never by retagging.
