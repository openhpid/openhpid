# OpenHPID v1: design notes

Status: working draft, 2026-12-12. Supersedes the token design in
`spec-notes.md`, which stays as the record of the first idea.

## Goal

A mark on an open-hardware board that leads anyone holding it to the exact
design it was made from: the repository, the commit, the fabrication outputs
and the BOM. The mark must still be useful if every server named in it is gone.

Decided:

- **Audience.** FEAST boards are the first user, through bread-infra's
  `kibot-ci`. The spec is written as a general open standard; a short paper
  may follow if it works.
- **v1 scope.** The design identity and its resolution. Unit identity is a
  named layer, sketched and reserved, not specified.
- **Standards.** v1 aligns with IEC 61406 (Identification Link) from public
  sources. It claims no conformance until someone has read the full text.

## Three layers

The first draft packed all three into one token. They change at different
rates and are marked by different processes, so v1 separates them.

| Layer | Identifies | Same on every board of a run? | Marked by | v1 |
|---|---|---|---|---|
| Design | The source: repo + commit that produced the fabrication files | Yes | Silkscreen, stamped at export | Specified |
| Unit | One physical board | No | Fab serialization, laser, label, or the MCU's factory unique ID | Reserved |
| Resolution | Where a scan or a typed ID leads | n/a | A URL and a resolver | Specified |

Silkscreen drawn in the Gerbers is the same on every board, so it cannot carry
a per-unit value; a per-board code needs a fab marking service, a laser or a
label. The first draft's principle "silkscreen holds production identity"
fails on that.

## Design identity

What it has to pin down: one commit of one repo, and which board in that repo
(a repo can hold several). Fields:

- **Repo:** the full forge path, host included
  (`github.com/feastorg/Slice_RLAY`, `codeberg.org/owner/repo`,
  `gitlab.com/group/sub/repo`). No forge is the default and no registry
  allocates names. Renames are covered under Resolution.
- **Board:** only when a repo holds more than one board; then it is part of
  the stamp and of the URL's `.1P` (decision 13).
- **Revision:** the hardware revision people talk about (FEAST: generation
  and board rev).
- **Commit:** the source commit. The text block prints 7 hex characters; the
  QR code, when added, carries the full SHA (decision 12). A project's
  manifest, if it publishes one, also lists full SHAs.

The text block on the board (e.g. `github.com/feastorg/Slice_RLAY G3 r1 3049e3c`)
must be enough to find the design with no resolver: the repo path is in it,
and the commit can be looked up there. A git commit SHA is the same in every
copy of a repo, so the full SHA finds the source in any mirror or archive.
Software Heritage names a commit `swh:1:rev:<sha>` with its git SHA, though
its documentation says that compatibility is "incidental and is not
guaranteed"; it needs the full 40 characters (a 7-character query returns
HTTP 400), and a repo is only there once it has been archived.

### Stamp contents

- The silkscreen holds one variable, `${OPENHPID}` in this design and
  `${SOURCE_STAMP}` in FEAST's public repos (see Implementation). A stamp
  script composes
  its value: the repo path (from the CI's repository, or the `origin` remote
  locally, normalised from `https://` and `git@` forms), the board when the
  repo has several, the revision from the board's title block (KiCad's
  built-in `${REVISION}` may make parsing unnecessary), and the SHA.
- The committed `.kicad_pro` sets `OPENHPID` to `UNSTAMPED`, so a plot made
  outside the build says it is unstamped.
- A fork's build names the fork, so its stamp leads to the commit it was built
  from.

### Which builds stamp

- In CI, only pushes to the default branch and tags stamp a commit. A pull request
  build checks out a merge commit that never lands on a branch, so it stamps
  a visible placeholder such as `PR-<n> preview`.
- The SHA is printed at 7 hex characters. CI checks out one commit and cannot
  test uniqueness; whatever builds the manifest, with full history, has to
  check for collisions (still open).
- Policy: boards are ordered from tags. Nothing supports this yet: the board
  workflows have no tag trigger, and bread-infra's ordering guide
  (`docs/jlc-ordering.md`) takes files from a default-branch push or a tag
  (any CI run of the commit before v1.17.0). One board shows the pattern by
  hand: `Loaf_x008`
  release `g1-r1` (2026-11-28) carries `Loaf_x008-g1-r1-gerbers.zip`; that
  repo has no workflows, so it was made outside bread-infra's CI. Making
  it the rule needs a tag trigger in the board workflows, `contents: write`
  for releases, and an ordering rule.

### Stamping

A board file cannot contain its own commit's SHA, so it is injected at export.
KiCad text variables fit: the board's silkscreen carries `${OPENHPID}` and the
build sets it. Before v1.17.0, bread-infra's KiBot templates set no text
variables (`templates/config.kibot.2layer.yaml` had only `erc` and `drc`
preflights); see Implementation for what was added.

Prototype, 2026-12-10, on a separate clone of Slice_RLAY at `3049e3c`, in
`ghcr.io/inti-cmnb/kicad10_auto:1.9.0-5_k10.0.4_d13.2`. That is the image
bread-infra's ERC and DRC jobs use; its Fab job, which runs `pcb_fab`, uses
`kicad10_auto_full:1.9.0-5_k10.0.4_d13.2_b4.2.4LTS`, which was not tried. The
prefix `feast/rlay` in the runs below predates the naming decision; v1 prints
the forge path.

Round 1:

- Board: a `gr_text "${OPENHPID}"` on F.SilkS, and the board's own
  `config.kibot.yaml` with its preflights replaced by
  `set_text_variables: [{name: OPENHPID, before: "feast/rlay G3 ",
  command: git -c safe.directory='*' rev-parse --short=7 HEAD}]`.
- Board run (`board_top_png jlc_panel`): exit 0. The render shows
  `feast/rlay G3 3049e3c`. KiBot writes the value into the `.kicad_pro`
  (`text_variables`) and leaves a `.kicad_pro-bak`.
- Panel run, as `hardware/Makefile` does it with `-s all`, which skips
  `set_text_variables`: exit 0, and the panel render shows the same text.
  KiKit wrote the resolved string into the panel board as literal text and
  copied the variable into the panel project.

Round 2, through the board's own `make pcb_fab` (`jlc_align.py` from
bread-infra `v1.15.3` writes the panel run's config). The stamp command became
`git describe --always --abbrev=7 --dirty=+dirty`. The stamp changes were
committed in the clone only, so `9b5e85a` and `ba8f799` are not on GitHub.

- A first attempt skipped ERC and DRC with an extra `-s erc,drc`. It stamped
  `9b5e85a` on its first run and `9b5e85a+dirty` on its second, because the
  first run's `.kicad_pro` edit was still in the tree. `pcb_fab` exited 2 on
  both, because the extra `-s` clashed with the panel run's own `-s all`.
  The board name was also unset, which only changed the output file names.
- With ERC and DRC removed from the config and `BOARD=Slice_RLAY`: `pcb_fab`
  exit 0 on two runs, all seven JLC files written, stamp
  `feast/rlay G3 ba8f799` in the panel board both times. Between runs
  `.kicad_pro-bak` was moved back over `.kicad_pro`; it matched the committed
  file, and `git status` was clean after each restore.
- Gerbers: `gerberdiff geomdiff` of the JLC zip against an unstamped baseline
  (`3049e3c` with the same config edit, same steps): 1 of 13 layers changed,
  `panel-F_Silkscreen`, 214 objects added, none removed or moved.
  `gerberdiff render` of that layer shows the text.

Not shown by the prototype: ERC and DRC never ran, so the stamp text has not
been through silk clearance or schematic parity. They were left out on the
assumption that they need the libraries CI checks out; that was not tested.
(Since closed: see Implementation.)

**Why the stamp is computed outside KiBot.** bread-infra's Fab job runs
`make sch_fab` and then `make pcb_fab` on one checkout (`kibot-ci.yml`,
v1.15.3), and makes up to three attempts at `pcb_fab`. With KiBot computing the
stamp, `sch_fab` would write it into the tracked `.kicad_pro` and every later
run would see a dirty tree. (Derived from the workflow and the round 2
attempt above; not run in CI.)

So the stamp script runs once, before anything touches the tree: CI runs it
as the first step after checkout and exports the value, and the Makefile runs
it when the value is not already set. bread-infra's ERC, DRC and Fab jobs each
check out separately, so each needs the step; `make erc` and `make drc` run
the stamp too, because `-s` skips only the check it names.

Implementation constraints, from reading KiBot 1.9.0 and modelling the
Makefile:

- KiBot receives the value with `-E`, the mechanism the Makefile uses for
  `-E BOARD=…`, which fills `@NAME@` in the config as text before the YAML
  is parsed. The stamp contains spaces, so it must be passed quoted
  (`-E "OPENHPID=$(OPENHPID)"`; unquoted, `make` splits it into separate
  arguments), the config must quote it (`text: "@OPENHPID@"`), and the value
  must never contain `"`. KiBot can also take defines from the environment,
  which avoids the quoting.
- KiBot writes `.kicad_pro` back with its own JSON formatting and no final
  newline, so the dirty check compares the parsed JSON with the `OPENHPID`
  entry removed, not the text.
- Only tracked files count. Untracked files the build leaves (`.kicad_pro-bak`,
  and CI's `.master-lib/` and `_bread-infra/` checkouts, which `.gitignore`
  does not cover) must not mark the build dirty.

The board already carries a hand-written revision block
(`BREAD Slice / 4-Channel Relay / SLC_RLAY / G3 r1 11-2026`), so the design
ID can extend what FEAST boards print today rather than add a second block.

## Implementation: FEAST, bread-infra v1.17.0

Released 2026-12-12. The public repos name the feature only "the source stamp";
they do not mention this design.

- **Where:** bread-infra #142 (`6e03629`): `scripts/source_stamp.py`, a stamp
  step in the ERC, DRC and Fab jobs of `kibot-ci.yml`, and the Makefile and
  KiBot templates. The release candidate `v1.17.0-rc.1` (`1dbe9b7`) was
  piloted on one board; `v1.17.0` (`f95cc6b`) followed. Templates have pointed
  at `@v1.17.0` since #146 (`55598cf`).
- **Variable:** `SOURCE_STAMP`, default `UNSTAMPED` in the board's
  `.kicad_pro`. KiBot takes it from the config's `set_text_variables`
  preflight (`text: "@SOURCE_STAMP@"`), filled by
  `-E "SOURCE_STAMP=…"`.
- **What builds stamp:**
  - a push to the default branch or a tag stamps the commit (no board
    workflow builds tags yet);
  - a pull request stamps `PR-<n> preview`;
  - any other branch stamps `<branch> preview`, with each character outside
    `[A-Za-z0-9._/-]` replaced by `-`;
  - a local build stamps the commit, with `+dirty` if a tracked file differs.

  A stamp holding `"`, `$`, a backtick or a backslash is refused.
- **Not implemented:** the board field. `source_stamp.py` reads the revision
  from the one `.kicad_pcb` in `hardware/` and fails if there are several,
  whatever its `--board` option says, and the template Makefile names one
  board file, so a repo with several boards cannot be stamped yet.
- **Ordering:** bread-infra's ordering guide takes files from a default-branch
  push or a tag. Ordering only from tags (decision 7) still needs a tag
  trigger and releases.
- **Guards:**
  - `make pcb_fab` fails when the board has the text but the JLC panel does
    not.
  - `validate_board.py` reports a board with no `${SOURCE_STAMP}` text as an
    advisory line, with or without `--prefab`. The plan is for a later
    release to make `--prefab` fail on it, once the boards waiting to be
    ordered carry the text.
  - bread-infra issue #143 tracks stopping JLC order files being made from a
    placeholder, `UNSTAMPED` or `+dirty` stamp.
- **Found in testing:** KiKit dropped the stamp text when it crossed the
  board outline as KiKit made the panel, and KiKit said nothing (KiCad's DRC
  did warn `silk_edge_clearance`). A 50-character stamp vanished, as
  did `PR-12 preview`, while 44 characters fitted. The `+` in `+dirty` looked
  like the cause at first, but `a+b` survived; length was the cause. Moving
  the text inside the outline fixed it, and the `pcb_fab` guard catches it
  since.
- **End to end before release:** a copy of Slice_RLAY ran in the Fab job's
  `kicad10_auto_full` image with KiCad-Master-Lib's libraries. `erc`, `drc`,
  `sch_fab` and `pcb_fab` all exited 0 with the stamp. That exit code does not
  judge silk clearance: Slice_RLAY rates `silk_overlap` and
  `silk_edge_clearance` as warnings, and this run's DRC report did warn that
  the stamp, then vertical at (140, 62), overlapped the title block.
  - The same run showed a stamp left in a dirty tree. After the build,
    recomputing gave `… 3b5489d+dirty`, because the board file had been
    re-saved with the hand-inserted text moved into KiCad's own order. A
    board edited in KiCad is already in that order.
- **Pilot, Slice_RLAY #18 (`23206aa`):**
  - The board text is on F.SilkS at 1 mm, centred at (159, 42.5) mm, on one
    line along the top edge between the mounting holes. The vertical spot
    beside the title block overlapped the title block's silkscreen (DRC
    `silk_overlap`), at 44 characters as well as 51.
  - The DRC reports of both CI builds below have no finding on the stamp
    (81 warnings each, none naming it), which closes the prototype's ERC and
    DRC gap for this placement.
  - The pull request build stamped `github.com/feastorg/Slice_RLAY G3 r1
    PR-18 preview`.
  - The main build stamped `… G3 r1 23206aa`: the real commit, with no
    `+dirty`. CI computes the stamp before anything writes to the tree, so
    this does not test the dirty check; bread-infra's unit test
    `test_kibots_own_write_is_not_dirty` covers that.
  - In both builds the five KiBot runs of the ERC, DRC and Fab jobs received
    the stamp; the sixth, the case job's board STEP export, takes none. Both
    builds' panel front silkscreen Gerbers show the stamp.

## Resolution

Following IEC 61406, the identifier becomes a URL in a QR code or Data Matrix
once v1 adds one (decision 3); until then the text block is typed into the
resolver.

- **Host.** `openhpid.org`, registered 2026-12-10 through Cloudflare. Printed
  links will use a subdomain such as `id.openhpid.org`.
- **URL (decision 13).** Everything a scanner needs is in IEC 61406-2
  parameters, named by ANSI MH10.8.2 data identifiers, one value and one
  meaning each, and the path is empty:

  `https://id.openhpid.org/?.1P=github.com/feastorg/Slice_RLAY&.2P=G3-r1!23206aad51dd68467d18d4918cc16e40a11d7dee`

  - `.1P`: the repo's full forge path; for a repo with several boards,
    `!<board>` follows it (`.1P=gitlab.com/group/sub/repo!Relay`). MH10.8.2
    calls 1P the "Item Identification Code assigned by Supplier"; the forge
    path names the supplier (the repo's owner) as well as the item, which
    matters because the host is OpenHPID's resolver, not the manufacturer's
    own domain as in Part 2's example.
  - `.2P`: the revision, then `!`, then the commit. MH10.8.2 defines 2P as the
    "Code Assigned to Specify the Revision Level for an Item (e.g.,
    engineering change level, edition, or revision)", with the short name
    "EC #"; a commit identifies an engineering change. Part 2 allows several
    pieces of information in one value (5.4.2: "Multiple pieces of
    information can be combined in the data element value"). The QR code
    carries the full 40-character commit; a typed text block gives 7.
  - Why `!`: it is legal unencoded in a URL query, cannot appear in a hex
    commit, and GitLab paths allow only letters, digits, `_`, `-` and `.`
    (GitLab's docs); GitHub repo names are reported to allow the same set
    (community testing; no GitHub page states it). A self-hosted forge may
    allow more, so the stamp script must refuse a repo path containing `!`.
    A reader splits each value at its last `!`; a `.2P` with no `!` holds a
    revision and no commit.
  - The board and revision are written in the URL with each character
    outside `[A-Za-z0-9._-]` replaced by `-`, as the branch preview already
    is (`G3-r1` for the title block's `G3 r1`). MH10.8.2 allows any UTF-8
    after an identifier, but in a query a `+` decodes to a space, `&` ends
    the value, `#` ends the query and `%` starts an escape, and Part 1's
    character rules (ILS-7, Annex A) are not in the preview. The mapping
    also removes any `!`.
  - The URL is written as a literal string. A stock URL encoder would
    escape `/` and `!` (`%2F`, `%21`), which decode to the same values but
    make the URL 116 characters instead of 110.
  - None of this is implemented: bread-infra v1.17.0's stamp script prints
    only the text block.
- **Static resolver, no sign-up.** A static page reads the parameters and
  sends the browser to that forge's page for the commit. It
  needs only static hosting, so it can move off GitHub Pages. It works on
  forges whose commit-URL pattern it knows; for an unknown host (a
  self-hosted Forgejo or cgit gives no sign of which software it runs) it
  shows the parsed repo and commit and an archive lookup instead. It reads
  only the parameters, so a printed link keeps working if the hosting behind
  `id.openhpid.org` changes.
- **QR size.** Encoded with the QR generator KiBot bundles (`qrcodegen`), the
  example URL (110 characters) needs version 7, 45 by 45 modules, at error
  correction M or better, and version 9, 53 by 53, at Q. With a 7-character
  commit (77 characters) it is version 5, 37 by 37, at M, and version 7 at
  Q. (`qrcodegen` may raise the level when the version has room, so "at M"
  means at least M.)
  The printed size follows from the module size the silkscreen can hold,
  which needs a test print.
- **Manifest, optional and in the project's repo.** A project that publishes an
  OpenHPID manifest file in its own repo gets a richer page: for each stamped
  commit, the revision, links to its fabrication outputs, BOM and docs, and
  the sha256 of each output file.
- **Old outputs.** Each tag's fabrication outputs are attached to a release on
  whichever forge hosts the repo, and the manifest's sha256 lets anyone verify
  a copy of those files from anywhere (a mirror, a maintainer's disk, a fab)
  against that manifest. The manifest is trusted only as far as whoever holds
  the path (see Renames).
  bread-infra's Pages (`feastorg.github.io/<repo>/kibot/`) keep only the
  latest push and are not the archive. Rebuilding from the commit is not a
  substitute: two prototype runs of the same commit in the same image gave
  different hashes. The board Gerbers and drill files differed only in their
  creation-date lines. The panelised JLC Gerbers, which are what gets ordered,
  also differed in object order, as did the panel board KiKit writes; their
  geometry was identical (`gerberdiff geomdiff`: 0 changes).
- **Renames.** Whoever holds a printed path controls what it serves, and a
  commit check cannot tell the original from a fork: a fork contains the
  original's commits, and GitHub serves them through the fork's URL, by
  7-character prefix too. So the board is the trust anchor. The QR code
  carries the full SHA. With it, the source shown is the right source
  wherever it comes from: the forge at the path (an unrelated repo cannot hold
  that SHA, and a fork shows the same tree) or, if the path no longer
  resolves, an archive. The path's manifest and outputs are labelled as
  published by its current owner; nothing on the board anchors the outputs
  yet (still open). A v1 text-only board prints 7 characters, which an archive
  will not take, so it has a git mirror or the manifest's full SHA, and the
  rule below; the spec says so. The rule: an org or user with printed boards
  is not renamed or deleted, and a renamed repo's old name is not reused for a
  different project. It matters because a forge redirect is temporary: on
  GitHub a renamed
  repo's old name can be taken by anyone who can create repos under that
  owner, a renamed org's name is free at once and a deleted org's after 90
  days; on GitLab a redirect lasts until the old path is claimed.
- **Link rot.** The URL's host is the weak point. The text block, which names
  the repo, is the fallback that does not depend on it.

## Alignment with IEC 61406 (from public previews)

Read from free previews of IEC 61406-1:2022 and IEC 61406-2:2024. Part 1's
preview stops before its requirement text; Part 2's longer sample includes
clauses 1 to 5, quoted below.

- **Part 1** is for individual items: "physical objects that are provided by
  the manufacturer as an individual unit, and that have already been given a
  unique identity". Its requirements are named ILS-1 to ILS-9 (global
  uniqueness, link to information, no reuse, no altering, string length, URL
  syntax per RFC 3986, allowed characters (Annex A), case, no special
  character combinations), 2D-1 to 2D-12 (when marking with a 2D symbol, its
  content, symbology, module size, quiet zone, error correction, print quality
  for labels and direct part marking, durability, a frame around the symbol,
  positive image, location) and NFC-1 to NFC-13 for NFC tags.
- **Part 2** covers what v1 needs: links whose uniqueness is at "product
  types/models or lots/batches". It gives type, model and lot-level links a
  modified frame with a bevelled corner. Informative annexes cover digital
  signatures (ISO/IEC 20248), digital product passports and a default hostname
  derived from the IL string. A longer free sample (standards.iteh.ai, 14
  pages) includes clauses 1 to 5:
  - 5.1.1: "All data elements for product types or lot or batch
    identification, or characteristics, shall be encoded as parameters in the
    query string according to IETF RFC 3986." and "The manufacturer may
    include additional data elements elsewhere in the URL, for example in the
    path or further parameters without the SIDI syntax. Such data elements
    are not expected to be relevant for users other than the manufacturer."
    5.6.2 adds that such parameters are "for example for internal data of the
    manufacturer that is not expected to be processed and interpreted by
    others". So data every scanner needs belongs in SIDI parameters.
  - 5.3: a parameter name is a SIDI, a dot then an ISO/IEC 15418 data
    identifier ("a dot followed by zero to three digits and one uppercase
    alphabetic character"); only those names start with a dot, and others
    "can be ignored when parsing".
  - 5.4 and 5.5: one data element per parameter, and no meaning in their
    order. 5.6: values follow the ISO/IEC 15418 and ANSI MH10.8.2 definitions.
  - Example, clause 4: `https://www.bestmanufacturer.com/asdf?.1P=A1B2C3&.S=123X45`,
    where the domain identifies the manufacturer.
  - The sample ends at 5.6.2. Clause 4 promises instructions on encoding the
    level of uniqueness and on the frame, which are in the unread clauses, so
    the design follows clauses 1 to 5 and claims no more.

Consequence for v1: a design-level mark is a **Part 2 type/lot-level link**,
not a Part 1 item link, and would use the bevelled frame. A unit-level link
(the reserved layer) is the Part 1 case.

ANSI MH10.8.2-2021 (updated 2025-09-09) defines the identifiers; MHI's
standards page (`og.mhi.org/standards/di`) links a download from its store.
Its clause 5 allows any UTF-8 characters after an identifier. It has no
identifier named for a source commit: `2P` (revision level, "e.g.,
engineering change level") is the closest and is used; `16S` ("Version
Number, e.g., Software Version") sits in "Category 19: Traceability Number
for an Entity" and was not used.

## Prior art

- **IEC 61406-1/-2:** above.
- **GS1 Digital Link:** URL qualifiers (`/01/<GTIN>/10/<lot>/21/<serial>`)
  and a conformant-resolver standard. A serial must be paired with a GTIN,
  which needs paid GS1 membership, so it does not suit open hardware.
- **PCBID** (`akornsys-rdi/pcbid-specifications`, CC BY-SA 4.0): a
  design-level PCB code (author, project, module, release, week, year) with
  no link to a repo or URL; it leaves units to stickers. Little uptake.
- **Fab serialization:** JLCPCB marks each board with its own QR or Data
  Matrix code (5, 8 or 10 mm; prefix, random part, counter; free). Its help
  page does not say the code can hold a URL or that a list of issued serials
  is provided. PCBWay offers serial numbers too.

## Decisions

Recorded 2026-12-10 (1 to 4) and 2026-12-11 (5 to 12).

1. **Host:** `openhpid.org`, with printed links on a subdomain such as
   `id.openhpid.org`.
2. **Naming:** the forge path, with no registry. Refined by 9.
3. **QR code:** v1 stamps the text block only. The QR code, an IEC 61406-2
   type-level link with the bevelled frame, follows once the resolver serves
   pages, so no board carries a link that leads nowhere. It is the same on
   every board, so it can be silkscreen; its size is to be measured. It also
   carries the full SHA (decision 12), in the URL of decision 13.
4. **Licence:** CC BY 4.0 for the spec text, MIT for code and configuration,
   including the snippets quoted here.
5. **Independent of any one forge.** Nothing in the standard depends on a
   single forge or company: the host is always printed, the resolver is
   static and movable, and a copy of the outputs is checked by hash against
   the manifest, not trusted for where it came from.
6. **Stamp once, outside KiBot.** A stamp script runs before anything touches
   the tree; KiBot receives the value with `-E`. Dirty detection ignores
   KiBot's own `OPENHPID` entry in `.kicad_pro` (and, as built, the build's
   output folder).
7. **Which builds stamp:** the default branch and tags, at 7 hex characters.
   Pull request builds stamp a placeholder. Boards are ordered from tags,
   which needs bread-infra work first (see "Which builds stamp").
8. **Stamp contents:** one `${OPENHPID}` variable composed by the script from
   repo path, board (when a repo has several), title-block revision and SHA;
   committed default `UNSTAMPED`.
9. **Host always printed:** `github.com/owner/repo`, `codeberg.org/…`,
   `gitlab.com/group/sub/repo`.
10. **Resolver:** redirect with no sign-up on forges whose commit-URL
    pattern it knows, a fallback page for unknown hosts, and a richer page
    from an optional manifest in the project's own repo. URL shape:
    decision 13.
11. **Old outputs:** release assets per tag on the hosting forge, sha256 in the
    manifest to verify copies; source recoverable by full SHA from any mirror
    or archive (by the 7-character prefix only from a git mirror). A rebuild
    does not reproduce the same bytes.
12. **Renames:** the board is the trust anchor. The QR code carries the full
    SHA, so the source shown is right whether it comes from the forge at the
    path or, failing that, an archive; the path's manifest and outputs are
    labelled as published by its current owner.
    Text-only v1 boards rely on the rule: no renaming or deleting an owner
    with printed boards, no reusing a renamed repo's old name. (Revised twice
    on 2026-12-11: a repo ID pinned in the manifest is unreachable after a
    rename, and a commit check passes for a fork.)
13. **URL shape (2026-12-12):** all identity in IEC 61406-2 parameters with
    an empty path: `.1P` = the forge path, with `!<board>` for a repo with
    several boards; `.2P` = the revision, `!`, then the commit. Board and
    revision map characters outside `[A-Za-z0-9._-]` to `-`; a repo path
    containing `!` is refused. Replaces the path
    form of decision 10, since clause 5.1.1 puts a type-level link's data
    elements in the query string and leaves the path and non-SIDI parameters
    to data "not expected to be relevant for users other than the
    manufacturer".

## Still open

- Each supported forge's commit URL pattern.
- Anchoring the outputs to the board or the commit (for example a manifest
  committed in the source tree), so their hashes do not depend on who holds
  the path.
- How the printed text block separates the board from the revision when a
  repo has several boards (the URL uses `!`).
- Building the URL in the stamp script: the character mapping, the `!`
  refusal and the QR code itself (not implemented).
- Letter case in `.1P`: forge paths mix case (`feastorg/Slice_RLAY`), GitHub
  ignores it but other forges may not, and Part 1's case rule (ILS-8) is not
  in the preview.
- The QR code's module size on silkscreen, its error-correction level, and
  the bevelled frame Part 2 asks for, from a test print.
- Whether to apply to the MH10 Data Identifier Maintenance Committee for a
  new data identifier for a source revision (a VCS commit), so the commit
  need not share `2P` with the revision.
- The manifest's file name and format, and what builds it with full
  history so it can check short-SHA collisions.
- Refusing to make order files from an `UNSTAMPED`, placeholder or `+dirty`
  stamp (bread-infra issue #143), and when `--prefab` starts failing on a
  board with no stamp text.
- The board field for repos with several boards (not implemented).
- A placement rule for other boards. Measured from the pilot's Gerbers, 1 mm
  text takes about 0.83 mm per character, so a 51-character stamp is about
  42 mm long and needs that inside the outline, clear of other silkscreen.
  A `<branch> preview` stamp has no length limit, so a long branch name can
  still trip the `pcb_fab` guard. Slice_RLAY (70 by 100 mm) fits it along
  its top edge; a narrower board may need a shorter stamp or a second line.
- Moving FEAST's other boards onto v1.17.0 and placing the text on each.
  Slice_RLAY is on v1.17.0 since its #19. The templates inside the `v1.17.0`
  tag still pin `@v1.16.0`, as bread-infra's release steps leave them;
  `main` pins `@v1.17.0`.
