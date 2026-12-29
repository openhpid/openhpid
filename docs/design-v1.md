# OpenHPID v1: design notes

Status: v1.0.0, released 2026-12-28. From this release, what a reader makes of a link with a `.1P`, and of a
typed text block it accepts, is fixed ("Stability", decision 15). The QR mark's module size, error correction
and polarity are still to be measured on a fabricated test coupon ("The QR mark"), and the items under "Still
open" may add to v1 without changing what a link means. It supersedes the token design in `spec-notes.md` at
the repo root, which stays as the record of the first idea. How individual projects implement it is in
`docs/adopters/` in the repository.

## Goal

A mark on an open-hardware board that leads anyone holding it to the exact design it was made from: the
repository, the commit, the fabrication outputs and the BOM. The mark must still be useful if every server
named in it is gone.

Decided:

- **Audience.** Any open-hardware project, whatever its EDA tool, forge or build system. The spec is
  written as a general open standard; a short paper may follow if it works.
- **v1 scope.** The design identity and its resolution. Unit identity is a named layer, sketched and
  reserved, not specified.
- **Standards.** v1 aligns with IEC 61406 (Identification Link) from public sources. It claims no
  conformance until someone has read the full text.
- **Version control.** v1 assumes the design lives in a git repository: commits, tags, and "tracked"
  files are git's. Commits are SHA-1 object IDs (40 hex characters); git's SHA-256 object format
  (64 hex) is not covered yet (still open).

## Three layers

The first draft packed all three into one token. They change at different rates and are marked by
different processes, so v1 separates them.

| Layer | Identifies | Same on every board of a run? | Marked by | v1 |
|---|---|---|---|---|
| Design | The source: repo + commit that produced the fabrication files | Yes | Usually silkscreen, stamped at export | Specified |
| Unit | One physical board | No | Fab serialization, laser, label, or the MCU's factory unique ID | Reserved |
| Resolution | Where a scan or a typed ID leads | n/a | A URL and a resolver | Specified |

Silkscreen drawn in the Gerbers is the same on every board, so it cannot carry a per-unit value. A
per-board code needs a fab marking service, a laser or a label. The first draft's principle "silkscreen
holds production identity" fails on that.

## Design identity

What it has to pin down: one commit of one repo, and which board in that repo (a repo can hold several).
Fields:

- **Repo:** the full forge path, host included (`github.com/example/board`,
  `codeberg.org/owner/repo`, `gitlab.com/group/sub/repo`). No forge is the default, and no registry
  allocates names. Renames are covered under Resolution.
  - **Characters.** Each name in the path uses `[A-Za-z0-9._-]` and is not `.` or `..`. It may start
    with `~` and a letter, digit or `_` (sourcehut's `git.sr.ht/~user/repo`). On GitHub, GitLab and
    Codeberg no name starts with `-` or `~` or ends in `.git` (in any case); on GitLab none ends in `.atom`,
    and on Codeberg none in `.atom`, `.rss` or `.wiki`. The forges serve those names as feeds or as
    aliases of the repository without the suffix. A stamping build refuses
    any other path before printing. `+` (Launchpad's `~user/+git/repo`) is refused: in a query a `+`
    reads as a space.
  - **Host.** A domain name, lowercase, with an optional port from 1 to 65535 written with no leading
    zero. Its last label is not a
    number: a browser reads a host such as `0x7f.1` as an IP address, so the page would show one host and
    open another.
  - **Case.** A reader lowercases the host and keeps the path as printed. GitHub and GitLab ignore case
    in a path (checked 2026-12-15); a case-sensitive host needs it as printed.
- **Board:** given only when a repo holds more than one board: the board's folder in the repo, from its
  root, with `/` between folders (`boards/controller`). Each folder name uses only `[A-Za-z0-9._-]`, and
  none is `.` or `..`. It is part of the stamp and of the URL's `.1P` (decision 13), and the resolver
  opens that folder at the commit.
- **Revision:** the hardware revision in the project's own scheme, whatever that is: `B`, `1.2`,
  `rev3`. OpenHPID gives it no structure.
- **Commit:** the source commit. The text block prints 7 hex characters; the QR code, when added,
  carries the full SHA (decision 12). A project's manifest, if it publishes one, also lists full SHAs.

The text block printed on the board, e.g. `github.com/example/board B 1a2b3c4`, must be enough to find
the design with no resolver: the repo path is in it, and the commit can be looked up there.

- A git commit SHA is the same in every copy of a repo, so the full SHA finds the source in any mirror or
  archive.
- Software Heritage names a commit `swh:1:rev:<sha>` with its git SHA, though its documentation says
  that compatibility is "incidental and is not guaranteed".
- Software Heritage needs the full 40 characters (a 7-character query returns HTTP 400), and a repo is
  only there once it has been archived.

## Stamping

A board file cannot contain its own commit's SHA, so the build injects the stamp when it exports the
fabrication files. Most EDA tools can do this with a text variable or field on the marking layer. These are
the requirements on any build that stamps:

- **Text.** `<forge path>[!<board>] <revision> <commit>`, usually on silkscreen, on one line where the
  board allows it (decision 14). The board follows the forge path with `!`, as in `.1P`:
  `github.com/example/hw!boards/controller B 1a2b3c4`. A word after a space is never a board: a reader
  takes it as part of the revision, or refuses it if it holds `!` (decision 16).
  - A board too narrow for one line splits it into two runs, only between the forge path (with `!` and
    the board, if any) and the revision: `github.com/example/board` and `B 1a2b3c4`. Each run is whole on
    one line. The runs need not be next to each other or on the same side, and are read path run first.
  - A board with no room for one of the runs makes room or prints smaller text; the stamp is not split
    anywhere else and the host is not dropped.
  - Example, not a requirement (issue #40): on a Nano-format board, 43.2 × 18 mm, the longest strip
    along the board clear of other silk, mask openings and courtyards (their real outlines) is 19.8 mm
    on the bottom and 11.0 mm on top. The board's 40-character one-line stamp is 27.6 mm at 0.8 mm text.
    Its path run is 19.9 mm at 0.8 mm, just over the bottom strip, and 18.7 mm at 0.75 mm. The second
    run is 6.9 mm with a commit, 10.5 mm with `+dirty` and 7.3 mm with the placeholder `PR-123`, at
    0.8 mm; `PR-123 preview` does not fit, so this board needs a short placeholder.
- **What the commit field holds:**
  - for a build of a commit that exists at build time (a branch, a tag, or a local checkout): the first
    7 hex characters of that commit, with `+dirty` after it when a tracked source file differs from it.
    The stamp resolves only once that commit is pushed to the repository it names;
  - for a build of a commit that never lands in the repository, such as the merge preview a forge builds
    for a pull or merge request: a visible placeholder instead of a commit, such as `PR-<n> preview`. A
    placeholder's last word must not read as a commit: 7 to 40 hex characters, in either case.
- **Unstamped files.** Files plotted outside the build say so, for example `UNSTAMPED`.
- **How a reader takes these.** A placeholder, `UNSTAMPED`, or a commit mistyped so it is not hex
  (`la2b3c4`) is read as part of the revision, with no commit: the resolver says no commit was given.
  The words are each project's own, so a reader cannot tell them apart from a revision (decision 16).
  A reader of a typed text block also drops a leading `https://` or `http://` and a trailing `/` or
  `.git` (in any case) from the repo path, and reads the commit in either case. It refuses a revision
  word that holds `!` or `+dirty`, starts with `+`, or is a commit followed by `+` (`1a2b3c4+dirt`), which
  the mapping to `-` would lose: a board
  printed after a space (`!b`), a commit written the link's way (`B!1a2b3c4`), or `+dirty` away from the
  commit. A `+` inside a revision (`B+`, `1.0.0+hw2`) maps to `-` like any other character.
- **QR mark** (decision 3: specified, and on boards once its open items are settled). The build generates
  it at export from the same commit as the text, and it is never committed to the board file. A board file
  cannot hold its own commit, so a mark committed with it names an earlier one, and every board ordered from
  it scans to a commit other than the one ordered.
  - Only a build whose stamp has a commit with no `+dirty` gets a mark. The link has no field for
    `+dirty`, so a changed tree would read as the clean commit; a link with no commit reads as a
    revision, so a placeholder would read as one.
  - A build with `+dirty` or a placeholder, and files plotted outside the build, print no mark. Their
    printed text (`+dirty`, the placeholder or `UNSTAMPED`) shows why.
- **Computed once, early.** The stamp is computed once per build, before the build writes anything to
  the source tree. A tool that writes the value back into a tracked project file must not count that
  write as a change, or every later step marks the build dirty.
- **Placement.** The whole stamp, at its longest (a placeholder or `+dirty`), sits inside the board
  outline, clear of other marks; a split stamp, each run. Panelization tools can drop text that crosses
  the outline without a warning, so the build checks that the stamp, every run of it, reached the
  fabrication files. It finds each run as a whole text, equal to that run. Each run is part of the
  one-line stamp, so a check that accepts part of the stamp, or the run inside a longer text, can pass
  with a run missing. The board file keeps the mark's area clear; a build that prints no mark leaves it
  empty.
- **Forks.** A fork's build names the fork, so its stamp leads to the commit it was built from.
- **Short SHA.** The SHA is printed at 7 hex characters. A build that checks out one commit cannot test
  uniqueness, so whatever builds the manifest, with full history, checks for collisions (still open).
- **Ordering.** Policy: boards are ordered from tagged builds, whose outputs are kept (see Old outputs).
  A build of the default branch still stamps its commit, but it is not a release.

## Resolution

Following IEC 61406, the identifier becomes a URL in a QR code or Data Matrix (decision 3). Until boards carry
the QR mark, the text block is typed into the resolver.

- **Host.** `openhpid.org`, registered 2026-12-10 through Cloudflare. Printed links will use a
  subdomain such as `id.openhpid.org`.
- **URL (decision 13).** Everything a scanner needs is in IEC 61406-2 parameters, named by ANSI MH10.8.2
  data identifiers, one value and one meaning each. The path is empty:

  `https://id.openhpid.org/?.1P=github.com/example/board&.2P=B!1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d`

  - **`.1P`:** the repo's full forge path. For a repo with several boards, `!` and the board's folder
    follow it (`.1P=gitlab.com/group/sub/repo!boards/controller`).
    - MH10.8.2 calls 1P the "Item Identification Code assigned by Supplier".
    - The forge path names the supplier (the repo's owner) as well as the item. That matters because the
      host is OpenHPID's resolver, not the manufacturer's own domain as in Part 2's example.
  - **`.2P`:** the revision, then `!`, then the commit.
    - MH10.8.2 defines 2P as the "Code Assigned to Specify the Revision Level for an Item (e.g.,
      engineering change level, edition, or revision)", with the short name "EC #". A commit identifies
      an engineering change.
    - Part 2 allows several pieces of information in one value (5.4.2: "Multiple pieces of information
      can be combined in the data element value").
    - The QR code carries the full 40-character commit; a typed text block gives 7.
  - **Why `!`.** It is legal unencoded in a URL query and cannot appear in a hex commit.
    - GitLab paths allow only letters, digits, `_`, `-` and `.` (GitLab's docs). GitHub repo names are
      reported to allow the same set (community testing; no GitHub page states it).
    - A self-hosted forge may allow more, so a stamping build must refuse a repo path containing `!`.
    - A reader splits each value at its last `!`. A `.2P` with no `!` holds a revision and no commit.
  - **Safe characters.** The revision is written in the URL with each Unicode code point outside
    `[A-Za-z0-9._-]` replaced by `-`, so a revision `rev 3` becomes `rev-3`. The board is a folder, so it
    is not mapped: a mapped name would open another folder or none. A reader refuses a board that is not
    one (an empty, `.` or `..` name, or a `/` at either end), and a stamping build refuses a board folder
    whose names use other characters.
    - MH10.8.2 allows any UTF-8 after an identifier. But in a query a `+` decodes to a space, `&` ends
      the value, `#` ends the query and `%` starts an escape.
    - Part 1's character rules (ILS-7, Annex A) are not in the preview.
    - The mapping also removes any `!`.
  - **Literal string.** The URL is written as a literal string. A stock URL encoder would escape `/` and
    `!` (`%2F`, `%21`), which decode to the same values but lengthen the URL: 106 characters instead of
    100 for the example. DIN SPEC 91406 Req. 5.2 also forbids %-encoding a reserved character.
- **Static resolver, no sign-up** (`../resolver/`).
  - It reads the parameters and sends the browser to the forge's page for the commit, or with a board
    to the board's folder at the commit.
  - It needs only static hosting, so it can move between hosts.
  - It redirects only to the commit page, or the board's folder at the commit, of a repository path on
    a forge whose URL pattern it knows. Any other host (a self-hosted Forgejo or cgit gives no sign of
    which software it runs), and any link without a commit, gets a page showing the parsed fields and
    links instead.
  - Because it reads only the parameters, a printed link keeps working if the hosting behind
    `id.openhpid.org` changes.
- **Stability (decision 15).** The link carries no version, so its meaning is fixed from the release
  tagged `v1.0.0` (2026-12-28) on. Before it, the format changed, as decision 13 and the board's folder
  did.
  - A link with an empty path and a `.1P`, or a typed text block, that a v1.0.0 reader accepts gives the
    same host, repo path, board, revision, commit and dirty mark in every later reader. A link it refuses
    stays refused; a link with no `.1P` has no v1 meaning, so a later format may give it one. A typed text
    block it refuses may be accepted by a later reader, which can grow more lenient about what is typed.
  - Where a link leads may follow a forge: if a forge changes its commit or folder URLs, the redirect
    changes with it. Error wording may change too, and a reader may add a warning (such as "this
    commit looks mistyped") without changing what the link means.
  - A later format is told apart by a new data identifier or parameter, never by reading `.1P` or `.2P`
    differently. A v1.0.0 reader ignores parameters it does not know, so a new one only adds to what a
    link means: it never changes the fields above. A SHA-256 commit (still open) is such a case; its
    typed text block still prints 7 hex characters, which read as a v1 commit.
  - The conformance vectors (`testdata/conformance/links.json`) are append-only from that release: no
    vector is removed or reordered, and none changes its kind, input, result or parsed fields, or gains
    a field with a value other than a warning. A refused text block and a query with no `.1P` keep only
    their kind and input. New vectors go at the end. CI checks this against every
    release tag (v1.0.0 and later) merged into the commit (`scripts/check-frozen-vectors.sh`). Releases
    are tagged on one line, the default branch.
- **QR size.** It grows with the repo path and the board. The example URL is 100 characters: QR version 6
  (41 by 41 modules) at error correction M, and version 8 (49 by 49) at Q. For comparison, a 7-character
  commit, which the QR code does not use (decision 12), would give 67 characters: version 5 at M and
  version 6 at Q. (These figures are from the ISO/IEC 18004 byte-mode capacities. An encoder may raise
  the error-correction level when the version has room, so "at M" means at least M.) The marked size,
  with quiet zone and frame, is in "The QR mark"; it follows from the module size the marking can hold,
  which needs a test print.
- **Manifest, optional, in the project's repo.** A project that publishes an OpenHPID manifest file in
  its own repo gets a richer page. For each stamped commit the manifest lists the revision, links to its
  fabrication outputs, BOM and docs, and the sha256 of each output file.
- **Old outputs.** Each tag's fabrication outputs are attached to a release on whichever forge hosts the
  repo.
  - The manifest's sha256 lets anyone verify a copy of those files from anywhere (a mirror, a
    maintainer's disk, a fab) against that manifest.
  - The manifest is trusted only as far as whoever holds the path (see Renames).
  - Rebuilding from the commit is not a substitute. Gerber files record their creation date, and
    panelizers may reorder objects, so a rebuild matches in geometry but not in bytes (measured in an
    adopter's builds; see `docs/adopters/` in the repository).
- **Renames.** Whoever holds a printed path controls what it serves, and a commit check cannot tell the
  original from a fork: a fork contains the original's commits, and GitHub serves them through the
  fork's URL, by 7-character prefix too.
  - **The board is the trust anchor.** The QR code carries the full SHA. With it, the source shown is the
    right source wherever it comes from: the forge at the path (an unrelated repo cannot hold that SHA,
    and a fork shows the same tree) or, if the path no longer resolves, an archive.
  - **Outputs are not anchored yet.** The path's manifest and outputs are labelled as published by the
    path's current owner; nothing on the board anchors the outputs yet (still open).
  - **Text-only v1 boards** print 7 characters, which an archive will not take. They have a git mirror or
    the manifest's full SHA, and the rule below; the spec says so.
  - **The rule:** an org or user with printed boards is not renamed or deleted, and a renamed repo's old
    name is not reused for a different project.
  - **Why the rule matters:** a forge redirect is temporary. On GitHub, a renamed repo's old name can be
    taken by anyone who can create repos under that owner; a renamed org's name is free at once, and a
    deleted org's after 90 days. On GitLab, a redirect lasts until the old path is claimed.
- **Link rot.** The URL's host is the weak point. The text block, which names the repo, is the fallback
  that does not depend on it.
  - **A hostile holder.** If the host lapses or its registrar or DNS account is lost, whoever holds it
    next serves every printed link, and the resolver redirects without stopping, so every scan goes where
    they choose. The text block still names the repo and commit, and the address bar shows where a scan
    landed: a reader who checks it against the text block sees the mismatch.
  - **Keeping the host.** How `openhpid.org` is registered and who can act on it is in `docs/sites.md`
    ("The domain"); `SECURITY.md` is the reporting route.

## Alignment with IEC 61406

Read from free previews of IEC 61406-1:2022 and IEC 61406-2:2024, then from a translation of Part 2's
final draft for clause 8. Part 1's preview stops before its requirement text; Part 2's longer sample
includes clauses 1 to 5, quoted below.

- **Part 1** is for individual items: "physical objects that are provided by the manufacturer as an
  individual unit, and that have already been given a unique identity". Its requirements are named:
  - ILS-1 to ILS-9: global uniqueness, link to information, no reuse, no altering, string length, URL
    syntax per RFC 3986, allowed characters (Annex A), case, no special character combinations;
  - 2D-1 to 2D-12, for a 2D symbol: when marking with one, its content, symbology, module size, quiet
    zone, error correction, print quality for labels and direct part marking, durability, a frame around
    the symbol, positive image, location;
  - NFC-1 to NFC-13, for NFC tags.
- **Part 2** covers what v1 needs: links whose uniqueness is at "product types/models or lots/batches".
  It gives type, model and lot-level links a modified frame with a bevelled corner. Informative annexes
  cover digital signatures (ISO/IEC 20248), digital product passports and a default hostname derived from
  the IL string. A longer free sample (standards.iteh.ai, 14 pages) includes clauses 1 to 5:
  - **5.1.1:** "All data elements for product types or lot or batch identification, or characteristics,
    shall be encoded as parameters in the query string according to IETF RFC 3986." and "The
    manufacturer may include additional data elements elsewhere in the URL, for example in the path or
    further parameters without the SIDI syntax. Such data elements are not expected to be relevant for
    users other than the manufacturer."
  - **5.6.2** adds that such parameters are "for example for internal data of the manufacturer that is
    not expected to be processed and interpreted by others". So data every scanner needs belongs in SIDI
    parameters.
  - **5.3:** a parameter name is a SIDI, a dot then an ISO/IEC 15418 data identifier ("a dot followed by
    zero to three digits and one uppercase alphabetic character"). Only those names start with a dot,
    and others "can be ignored when parsing".
  - **5.4 and 5.5:** one data element per parameter, and no meaning in their order. **5.6:** values follow
    the ISO/IEC 15418 and ANSI MH10.8.2 definitions.
  - **Example, clause 4:** `https://www.bestmanufacturer.com/asdf?.1P=A1B2C3&.S=123X45`, where the domain
    identifies the manufacturer.
  - **Clause 8.1**, read later in a translation of the final draft (FDIS): when a link's uniqueness is at
    type, model, lot or batch level rather than item level, one corner of the frame is bevelled (Figure
    1). Its rationale is that the bevel tells a type-level link from the item-level frame at a glance
    while still reading as an identification-link frame. **Clause 8.2:** the frame marks physical objects
    only. **Annex B** (informative) illustrates the same split: serialized items with the full-corner
    frame of IEC 60417-6452, non-serialized items with the bevelled frame of clause 8.

**Consequence for v1:** a design-level mark is a Part 2 type/lot-level link, not a Part 1 item link, and
uses the bevelled frame. A unit-level link (the reserved layer) is the Part 1 case, with the full corner.

### The QR mark

Two sources give the marking rules. IEC 61406-2 clause 8.1 gives the frame. DIN SPEC 91406:2019-12, a
German specification covering the same ground as IEC 61406-1, gives the string and the code: clause 4
(Requirements 4 and 5.1 to 5.4), clause 5.2 (Req. 6), clause 5.3 (Req. 7 to 14) and clause 5.4 (Req. 15
and 16). Both were read in full; neither is reproduced here.

- **The string (DIN Req. 4 and 5.1 to 5.4):** a URL under RFC 3986, with upper case only in the path,
  query and fragment. Its characters are only RFC 3986's reserved and unreserved ones. A reserved
  character is used only for the purpose RFC 3986 reserves it for, and never %-encoded. The URL should be
  at most 100 characters unless the maker judges more absolutely necessary, and must not exceed 255. The
  example URL, with the full commit and a 24-character forge path, is exactly 100. A longer forge path,
  or a board (`!` and its folder), takes it past 100, an exception the project has to justify: the path,
  the board and the full commit are the identity. A board folder is not shortened to stay under 100, since
  the resolver opens it as written; the maker keeps the URL within 255.
- **Content (Req. 6):** the code holds the URL as plain text and nothing else.
- **Symbology (Req. 7):** only 2D codes standardized by ISO/IEC for at least 4 years, which include QR
  (ISO/IEC 18004) and Data Matrix (ISO/IEC 16022). v1 uses QR.
- **Module size (Req. 8):** at least 0.35 mm. Smaller only when the object needs it and the code can still
  be made in good quality.
- **Quiet zone (Req. 9):** at least 4 modules, less only when the object needs it.
- **Error correction (Req. 10):** Q, and lower only when the object's size needs it, never below M.
- **Print quality (Req. 11):** at least grade C under ISO/IEC 15415 when printed.
- **Visibility (Req. 14):** the framed code stays clearly visible once the object is installed or in use,
  so not under a connector, shield or enclosure wall.
- **Frame (IEC 61406-2 Figure 1; DIN Req. 13 and Figure 6 for the item-level form):**
  - a line 1 module wide (Z), the diagonal included, measured across the line;
  - at least 4 modules (X) between the code and the straight sides of the frame;
  - the lower-right corner cut by a diagonal, open at the corner. Y = 6 modules is measured on the inner
    edges: the inner edge of each side runs on until 6 modules short of where the inner edge of the
    other side would meet it. At X = 4 the diagonal cuts into the quiet zone, as IEC Figure 1 draws it
    (DIN Req. 13 allows the same for the item-level triangle).
  - The item-level frame fills that corner with a solid triangle instead. An OpenHPID mark never uses
    it: that frame claims each board carries a unique identifier.
- **Polarity (Req. 15 and 16):** dark modules on a light field. On a dark background, a light border 1
  module wide goes outside the frame. A light-on-dark code must be tested for readability once marked.
  - White silkscreen on dark solder mask is that light-on-dark case if the modules are printed in ink. The
    positive form is a filled silkscreen field with the dark modules left as gaps in the ink, which puts
    the light border in the same layer.

**Printed size** of the example URL with the full commit (decision 12). The marked size is the code plus,
on each side, 4 modules of quiet zone, 1 of frame and, on a dark background, 1 of light border:

| Error correction | QR version | Code (modules) | Marked, light background | Marked, dark background | At 0.35 mm (dark) | At 0.25 mm (dark) |
| --- | --- | --- | --- | --- | --- | --- |
| Q | 8 | 49 | 59 | 61 | 21.35 mm | 15.25 mm |
| M (only if Q does not fit) | 6 | 41 | 51 | 53 | 18.55 mm | 13.25 mm |

Which module size and polarity a fab's silkscreen can hold is measured on a test coupon (Still open).

**The identifiers** are defined by ANSI MH10.8.2-2021 (updated 2025-09-09). MHI's standards page
(`og.mhi.org/standards/di`) links a download from its store.
- Its clause 5 allows any UTF-8 characters after an identifier.
- It has no identifier named for a source commit. `2P` (revision level, "e.g., engineering change
  level") is the closest and is used.
- `16S` ("Version Number, e.g., Software Version") sits in "Category 19: Traceability Number for an
  Entity" and was not used.

## Prior art

- **IEC 61406-1/-2:** above.
- **GS1 Digital Link:** URL qualifiers (`/01/<GTIN>/10/<lot>/21/<serial>`) and a conformant-resolver
  standard. A serial must be paired with a GTIN, which needs paid GS1 membership, so it does not suit
  open hardware.
- **PCBID** (`akornsys-rdi/pcbid-specifications`, CC BY-SA 4.0): a design-level PCB code (author,
  project, module, release, week, year) with no link to a repo or URL. It leaves units to stickers, and
  has had little uptake.
- **Fab serialization:** JLCPCB marks each board with its own QR or Data Matrix code (5, 8 or 10 mm;
  prefix, random part, counter; free). Its help page does not say the code can hold a URL or that a list
  of issued serials is provided. PCBWay offers serial numbers too.

## Decisions

Recorded 2026-12-10 (1 to 4), 2026-12-11 (5 to 12), 2026-12-12 (13), 2026-12-14 (14) and 2026-12-15
(15, 16). Restated without project-specific terms 2026-12-13.

1. **Host:** `openhpid.org`, with printed links on a subdomain such as `id.openhpid.org`.
2. **Naming:** the forge path, with no registry. Refined by 9.
3. **QR code:** v1.0.0 stamps the text block. The QR mark is specified ("The QR mark"), and boards carry it
   once its items under "Still open" are settled, starting with the module size, error correction and polarity
   a test coupon measures (changed 2026-12-28). It first waited for the resolver to serve pages, so no board
   carries a link that leads nowhere; the resolver serves them by v1.0.0.
   - It is an IEC 61406-2 type-level link with the bevelled frame ("The QR mark").
   - It is the same on every board, so it can be silkscreen. Its size follows from the module size a fab
     holds, which is to be measured.
   - It carries the full SHA (decision 12), in the URL of decision 13.
   - It is generated at export with the text stamp and never committed to the board file; a build with
     `+dirty` or a placeholder prints none, nor does a file plotted outside the build (added 2026-12-13).
4. **Licence:** CC BY 4.0 for the spec text, MIT for code and configuration, including the snippets
   quoted here.
5. **Independent of any one forge, tool or company.** Nothing in the standard depends on a single forge,
   EDA tool, build system or company:
   - the host is always printed;
   - the resolver is static and movable;
   - a copy of the outputs is checked by hash against the manifest, not trusted for where it came from.
6. **Stamp once, early:** computed once per build, before the build writes to the source tree; a tool's
   own write of the stamp into a tracked file is not counted as a change, and neither are the files the
   build generates.
7. **Which builds stamp a commit:** any build of a commit that exists at build time, local ones
   included, stamps that commit at 7 hex characters, with `+dirty` if tracked files differ from it. A
   build of a commit that never lands in the repository, such as a pull or merge request's merge preview,
   prints a placeholder. Policy: boards are ordered from tagged builds.
8. **Stamp contents:** repo path, board (when a repo has several), revision in the project's own scheme,
   and commit. Unstamped files say so.
9. **Host always printed:** `github.com/owner/repo`, `codeberg.org/…`, `gitlab.com/group/sub/repo`.
10. **Resolver:** redirects with no sign-up to the commit page of a repository on forges whose URL
    pattern it knows, or with a board to the board's folder at that commit (added 2026-12-15). Other
    hosts get a page instead, and so do links without a commit (clarified 2026-12-13, when the resolver
    was built). An optional manifest
    in the project's own repo gives a richer page. URL shape: decision 13.
11. **Old outputs:** release assets per tag on the hosting forge, with sha256 in the manifest to verify
    copies. Source is recoverable by full SHA from any mirror or archive (by the 7-character prefix only
    from a git mirror). A rebuild does not reproduce the same bytes.
12. **Renames:** the board is the trust anchor.
    - The QR code carries the full SHA, so the source shown is right whether it comes from the forge at
      the path or, failing that, an archive.
    - The path's manifest and outputs are labelled as published by its current owner.
    - Text-only v1 boards rely on the rule: no renaming or deleting an owner with printed boards, and no
      reusing a renamed repo's old name.
    - Revised twice on 2026-12-11: a repo ID pinned in the manifest is unreachable after a rename, and a
      commit check passes for a fork.
13. **URL shape:** all identity in IEC 61406-2 parameters with an empty path.
    - `.1P` is the forge path, with `!` and the board's folder for a repo with several boards.
    - `.2P` is the revision, `!`, then the commit.
    - The revision maps characters outside `[A-Za-z0-9._-]` to `-`. The board is a folder and is not
      mapped; one that is not a clean relative folder is refused (changed 2026-12-15). A repo path
      containing `!` is refused.
    - This replaces the path form of decision 10, since clause 5.1.1 puts a type-level link's data
      elements in the query string. It leaves the path and non-SIDI parameters to data "not expected to
      be relevant for users other than the manufacturer".
14. **Narrow boards:** the text is one line where the board allows it, and otherwise two runs split only
    between the forge path (with `!` and the board, if any) and the revision ("Stamping"). The host stays
    printed (decision 9), so neither a forge alias nor a resolver is needed to read it.
15. **Stability:** from the release tagged `v1.0.0`, what a link with a `.1P` means (accepted or refused,
    and its parsed fields), and what an accepted typed text block means, is fixed; the redirect may follow
    a forge's URL changes. A later format uses a new identifier or parameter. Conformance vectors are
    append-only from then, checked in CI ("Stability").
16. **Reading before v1.0.0** (#46): the text block prints the board with `!`, as in `.1P`; a word after a
    space is never a board. The host is lowercased and the path keeps its case. A path name may start
    with `~` and a letter, digit or `_`. A host is a domain name whose last label is not a number, with a
    port from 1 to 65535 and no leading zero; on a known forge no name ends in a suffix the forge reserves
    (`.git`; GitLab `.atom`; Codeberg `.atom`, `.rss`, `.wiki`). A typed revision word that holds `!` or
    `+dirty`, starts with `+`, or is a commit followed by `+` is refused. A placeholder, `UNSTAMPED` or a
    mistyped commit reads as part of the revision, with no commit; reversed split runs are refused. A
    reader may add warnings without changing meaning, and may accept typed text it refused before.

## Still open

- **Anchoring the outputs** to the board or the commit (for example a manifest committed in the source
  tree), so their hashes do not depend on who holds the path.
- **The QR mark on a board:** the module size, error-correction level and polarity a fab's silkscreen
  holds, measured on a test coupon against the rules in "The QR mark". Below 0.35 mm departs from DIN
  SPEC 91406 Req. 8, which allows it only when the board has no room and the code can still be made in
  good quality.
- **The mark's area in the board file:** how a design reserves it (size, anchor, layer) so the build
  can place the mark at export, and whether Placement's outline and presence checks cover the mark as
  they cover the text.
- **Reserved characters as data (DIN Req. 5.2 and 5.4):**
  - Req. 5.2 limits a reserved character to the purpose RFC 3986 reserves it for. The URL puts `/`
    inside `.1P` and `!` inside both values. RFC 3986 lets a query hold `/` as data (3.4), and reserves
    sub-delimiters such as `!` for delimiting data within a component (2.2). Read that way, both are
    within their purpose; DIN gives no ruling.
  - Req. 5.4 forbids character combinations given a special meaning by another RFC. Its example is
    punycode, whose special meaning attaches to `xn--` at the start of a host label. Mapping a
    revision's other characters to `-` can produce `--` in `.2P`, which is not in a host. The reading
    that 5.4 does not reach it is likely but unconfirmed.
- **The published Part 2 text:** clause 8 was read from a translation of the final draft. Its Figure 1
  uses the same X, Y and Z as DIN SPEC 91406 Figure 6, apart from the corner (and X ≥ 4 where DIN
  gives 4). Confirm against IEC 61406-2:2024 when a copy is at hand.
- **A data identifier for the commit:** whether to apply to the MH10 Data Identifier Maintenance
  Committee for a new identifier for a source revision (a VCS commit), so the commit need not share `2P`
  with the revision.
- **The manifest:** its file name and format, and what builds it with full history so it can check
  short-SHA collisions. It also has to list assembly variants: one bare board from one commit can be
  assembled several ways (parts not fitted, a different part fitted), each with its own BOM and position
  files. Silkscreen is the same on each, so the variant is not part of the stamp.
- **More forges for the resolver:** the commit URL pattern of each forge it should know beyond GitHub,
  GitLab and Codeberg.
- **SHA-256 git:** commits in git's SHA-256 object format are 64 hex characters; the URL, the resolver
  and the 7-character text block assume SHA-1. After v1.0.0 such a commit needs a new parameter
  (decision 15).
