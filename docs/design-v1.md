# OpenHPID v1: design notes

Status: working draft, 2026-12-10. Supersedes the token design in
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

- **Repo:** the forge path, owner and repository (`feastorg/Slice_RLAY`).
  The repo names the project and the board; no registry allocates names. How
  a repo off GitHub is written is open (see open questions), as is what
  happens when a repo is renamed.
- **Board:** only when a repo holds more than one board.
- **Revision:** the hardware revision people talk about (FEAST: generation
  and board rev).
- **Commit:** the source commit, printed short; the resolver holds the full
  SHA.

The text block on the board (e.g. `feastorg/Slice_RLAY G3 3f9c2e1`) must be
enough to find the design with no resolver: the repo path is in it, and the
commit can be looked up there.

### Stamping

A board file cannot contain its own commit's SHA, so it is injected at export.
KiCad text variables fit: the board's silkscreen carries `${OPENHPID}` and the
build sets it. bread-infra's KiBot templates set no text variables today
(`templates/config.kibot.2layer.yaml` has only `erc` and `drc` preflights), so
this is new work there.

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

**CI would stamp `+dirty` as configured.** bread-infra's Fab job runs
`make sch_fab` and then `make pcb_fab` on one checkout (`kibot-ci.yml`, v1.15.3).
`sch_fab` runs the preflights too, so its stamp edits `.kicad_pro`, and
`pcb_fab`'s `git describe --dirty` then sees a dirty tree. `make erc` and
`make drc` also run the stamp, because `-s` skips only the check it names.
Not run in CI; derived from the workflow and the round 2 attempt above. The
fix is open (below).

The board already carries a hand-written revision block
(`BREAD Slice / 4-Channel Relay / SLC_RLAY / G3 r1 11-2026`), so the design
ID can extend what FEAST boards print today rather than add a second block.

## Resolution

Following IEC 61406, the identifier becomes a URL in a QR code or Data Matrix
once v1 adds one (decision 3); until then the text block is typed into the
resolver.

- **Host.** `openhpid.org`, registered 2026-12-10 through Cloudflare. Printed
  links will use a subdomain such as `id.openhpid.org`.
- **Static resolver.** One page per design ID plus a JSON manifest, generated
  by CI and served from GitHub Pages under that host. No database, no server
  code.
- **Manifest.** For each design ID: repo URL, full SHA, product, revision,
  links to that commit's fabrication outputs, BOM and docs. bread-infra
  deploys a board's KiBot and JLC outputs to its own Pages site
  (`feastorg.github.io/<repo>/kibot/`), but only for the latest push, so older
  commits' outputs need a home of their own.
- **Link rot.** The URL's host is the weak point. The text block, which names
  the repo, is the fallback that does not depend on it.

## Alignment with IEC 61406 (from public previews)

Read from the publishers' free previews (contents pages, scope, introduction)
of IEC 61406-1:2022 and IEC 61406-2:2024. Requirement text is not in them.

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
  types/models or lots/batches". It encodes data elements as URL parameters
  named by data identifiers (ISO/IEC 15418, ANSI MH10.8.2), one element per
  parameter, order irrelevant, and gives type, model and lot-level links a
  modified frame with a bevelled corner. Informative annexes cover digital
  signatures (ISO/IEC 20248), digital product passports and a default hostname
  derived from the IL string.

Consequence for v1: a design-level mark is a **Part 2 type/lot-level link**,
not a Part 1 item link, and would use the bevelled frame. A unit-level link
(the reserved layer) is the Part 1 case.

Open: the exact Part 2 parameter syntax and which data identifiers apply.
ANSI MH10.8.2, which defines the identifiers, may be freely available; check
before deciding whether to buy the standard.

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

## Decisions, 2026-12-10

1. **Host:** `openhpid.org`, with printed links on a subdomain such as
   `id.openhpid.org`.
2. **Naming:** the forge path (`owner/repo`), with no registry.
3. **QR code:** v1 stamps the text block only. The QR code, an IEC 61406-2
   type-level link with the bevelled frame, follows once the resolver serves
   pages, so no board carries a link that leads nowhere. It is the same on
   every board, so it can be silkscreen; its size is to be measured.
4. **Licence:** CC BY 4.0 for the spec text, MIT for code and configuration,
   including the snippets quoted here.

## Open design questions

1. **Stamp once per build.** CI's `sch_fab` then `pcb_fab` would mark every
   CI build `+dirty`. Candidates: compute the stamp once in a CI step before
   any KiBot run and pass it in (KiBot's `-E` substitutions), or restore
   `.kicad_pro` after every KiBot invocation. Restoring is fragile: a failed
   run leaves the stamped value in `.kicad_pro`, where it can be committed,
   and a stale `-bak` can overwrite a later edit.
2. **Dirty detection.** `rev-parse --short` cannot mark a dirty tree;
   `describe --dirty` sees KiBot's own edit. Pick one and say how the build's
   own edits are excluded.
3. **Which commit.** `actions/checkout` is shallow by default, so CI cannot
   check that a short SHA is unique, and a prefix unique today can collide
   later; a pull request build checks out a merge commit that never lands on a
   branch. Decide the printed length and which builds may stamp at all.
4. **Unstamped default.** A plot made outside CI shows a literal
   `${OPENHPID}`. A committed default (e.g. `UNSTAMPED`) would say so.
5. **Revision field.** The prototype hard-codes `G3`; the title block says
   `G3 r1`. The stamp could take the revision from the title block instead.
6. **Renamed repos.** A forge redirect lasts only until someone takes the old
   name; after that, printed boards lead to a stranger's repo. The resolver can
   pin the repo's stable ID, but the text block cannot.
7. **Whose manifests.** With no registry, how does another project's design
   ID reach `id.openhpid.org`: by PR to this org, or a per-project resolver
   the text block points to?
8. **Repos off GitHub.** A bare `owner/repo` assumes github.com. Options:
   prefix the host for other forges (`codeberg.org/owner/repo`), or always
   print it. Either way the format must allow nested groups (GitLab's
   `group/sub/repo`).
9. **Old outputs.** bread-infra's Pages hold only the latest outputs. Where do
   a printed commit's Gerbers and BOM live: release assets per tag, or a kept
   archive?
