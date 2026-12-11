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

Silkscreen comes from the Gerbers, so it cannot carry a per-unit value. The
first draft's principle "silkscreen holds production identity" fails on that.

## Design identity

What it has to pin down: one commit of one repo, and which board in that repo
(a repo can hold several). Fields:

- **Repo:** the forge path, owner and repository (`feastorg/Slice_RLAY`).
  This is the namespace and the product: no registry allocates names, and the
  printed text leads to the repo with no OpenHPID service at all. A renamed
  repo relies on the forge's redirect. A registry can be added if a project
  off GitHub joins.
- **Board:** only when a repo holds more than one board.
- **Revision:** the hardware revision people talk about (FEAST: generation
  and board rev).
- **Commit:** the source commit. Printed short; the resolver holds the full
  SHA, and CI lengthens the short form if it would collide within the repo,
  as `git` does for abbreviations.

The text block on the board (e.g. `feastorg/Slice_RLAY G3 3f9c2e1`) must be
enough to find the design with no resolver: the repo path is in it, and the
commit can be looked up there.

### Stamping

A board file cannot contain its own commit's SHA. CI injects it at export, so
the commit printed is the commit the Gerbers were made from. KiCad text
variables fit: the board's silkscreen carries `${OPENHPID}` and CI sets it.
bread-infra's KiBot templates set no text variables today
(`templates/config.kibot.2layer.yaml` has only `erc` and `drc` preflights), so
this is new work there, and bread-infra is ask-first.

Prototype, 2026-12-10, on a throwaway clone of Slice_RLAY at `3049e3c`, in
`ghcr.io/inti-cmnb/kicad10_auto:1.9.0-5_k10.0.4_d13.2` (bread-infra's pin):

- Board: a `gr_text "${OPENHPID}"` on F.SilkS, and the board's own
  `config.kibot.yaml` with its preflights replaced by
  `set_text_variables: [{name: OPENHPID, before: "feast/rlay G3 ",
  command: git -c safe.directory='*' rev-parse --short=7 HEAD}]`.
- Board run (`board_top_png jlc_panel`): exit 0. The render shows
  `feast/rlay G3 3049e3c`. KiBot writes the value into the `.kicad_pro`
  (`text_variables`) and leaves a `.kicad_pro-bak`.
- Panel run, as `hardware/Makefile` does it with `-s all`, which skips
  `set_text_variables`: exit 0, and the panel render shows the same text.
  KiKit wrote the resolved string into the panel board as literal text
  (`gr_text "feast/rlay G3 3049e3c"`) and copied the variable into the panel
  project.

Second round, same clone and image, through the board's own
`make pcb_fab BOARD=Slice_RLAY` (`jlc_align.py` from bread-infra `v1.15.3`
writes the panel run's config). The stamp was added to the board's
`config.kibot.yaml`; ERC and DRC were removed from it for the scratch run
because they need the libraries CI checks out.

- `pcb_fab`: exit 0, all seven JLC files written, stamp
  `feast/rlay G3 ba8f799` in the panel board.
- Gerbers: `gerberdiff geomdiff` of the JLC zip against an unstamped baseline
  (same commit, same steps): 1 of 13 layers changed, `panel-F_Silkscreen`,
  214 objects added, none removed or moved. `gerberdiff render` of that layer
  shows the text.
- Dirty tree: stamped with `git describe --always --abbrev=7 --dirty=+dirty`,
  a second run on an untouched tree printed `ba8f799+dirty`, because the
  first run's own `.kicad_pro` edit was still there. KiBot's
  `.kicad_pro-bak` equals the file before the run; moving it back after each
  run left `git status` clean, and the next run printed `ba8f799` again.
  So the build step must restore the project file after KiBot (or CI must
  run from a fresh checkout, which it does).

The board already carries a hand-written revision block
(`BREAD Slice / 4-Channel Relay / SLC_RLAY / G3 r1 11-2026`), so the design
ID can extend what FEAST boards print today rather than add a second block.

## Resolution

Following IEC 61406, the identifier on the board is itself a URL, carried in a
QR code or Data Matrix. Scanning it opens a page; typing the text block into
the resolver does the same.

- **Host.** `openhpid.org`, registered 2026-12-10 through Cloudflare. Printed
  links use a subdomain such as `id.openhpid.org`. Every printed board depends
  on the domain being renewed.
- **Static resolver.** One page per design ID plus a JSON manifest, generated
  by CI and served from GitHub Pages under that host. No database, no server
  code.
- **Manifest.** For each design ID: repo URL, full SHA, product, revision,
  links to the release's fabrication outputs, BOM and docs. bread-infra already
  deploys these to `feastorg.github.io/hardware/<repo>/`.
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
  character combinations) and 2D-1 to 2D-12 (symbology, module size, quiet
  zone, error correction, print quality for labels and direct part marking,
  durability, a frame around the symbol, positive image, location).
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
   every board, so it can be silkscreen; it needs about 8 to 10 mm square.
4. **Licence:** CC BY 4.0 for the spec text, MIT for tooling, replacing the
   GPL-3.0 now on the repo.
