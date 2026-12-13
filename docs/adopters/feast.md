# Adopter notes: FEAST

How the FEAST project (feastorg) implements the OpenHPID design stamp, and what its prototype and pilot
showed. None of this is part of the spec (`../design-v1.md`). It is one project's implementation, built
with KiCad, KiBot and FEAST's shared CI repository, bread-infra. FEAST was OpenHPID's first user.

In FEAST's repos the feature is called "the source stamp". The KiCad text variable is `SOURCE_STAMP`; the
prototype called it `OPENHPID`.

## How FEAST fills the stamp

FEAST boards are KiCad projects. The board's silkscreen carries a text holding `${SOURCE_STAMP}`, and the
build fills it through KiBot's `set_text_variables` preflight.

- **Contents.** A stamp script composes the value from:
  - the repo path: from CI's repository, or locally from the `origin` remote, normalised from `https://`
    and `git@` forms;
  - the revision, from the board's KiCad title block (KiCad's built-in `${REVISION}` might make parsing
    it unnecessary);
  - the commit.
- **FEAST's revision format.** Revisions read like `G3 r1` (generation 3, board revision 1). That is
  FEAST's own scheme, not something the spec asks for.
- **Unstamped default.** The committed `.kicad_pro` sets `SOURCE_STAMP` to `UNSTAMPED`.
- **Forks.** A fork's build names the fork, so its stamp leads to the commit it was built from.
- **Example.** `github.com/feastorg/Slice_RLAY G3 r1 3049e3c` illustrates the format; no build printed
  that exact stamp.
- **Existing marking.** FEAST boards already carry a hand-written revision block (for Slice_RLAY:
  `BREAD Slice / 4-Channel Relay / SLC_RLAY / G3 r1 11-2026`). The stamp could extend that block instead
  of adding a second one; the pilot placed it as a separate line (see below).

## Why the stamp is computed outside KiBot

bread-infra's Fab job runs `make sch_fab` and then `make pcb_fab` on one checkout (`kibot-ci.yml`,
v1.15.3), and makes up to three attempts at `pcb_fab`. KiBot's `set_text_variables` writes the value into
the tracked `.kicad_pro`. So if KiBot computed the stamp, every run after the first would see a dirty
tree. This was derived from the workflow and from the round 2 attempt below, not run in CI.

So the stamp script runs once, before anything touches the tree:
- CI runs it as the first step after checkout and exports the value.
- The Makefile runs it when the value is not already set.
- bread-infra's ERC, DRC and Fab jobs each check out separately, so each needs the step.
- `make erc` and `make drc` run the stamp too, because `-s` skips only the check it names.

Implementation constraints, from reading KiBot 1.9.0 and modelling the Makefile:

- **Passing the value.** KiBot receives the value with `-E`, the mechanism the Makefile already uses for
  `-E BOARD=…`, which fills `@NAME@` in the config as text before the YAML is parsed.
  - The stamp contains spaces, so it must be passed quoted (`-E "SOURCE_STAMP=$(SOURCE_STAMP)"`).
    Unquoted, `make` splits it into separate arguments.
  - The config must quote it (`text: "@SOURCE_STAMP@"`), and the value must never contain `"`.
  - KiBot can also take defines from the environment, which avoids the quoting.
- **The dirty check.** KiBot writes `.kicad_pro` back with its own JSON formatting and no final newline.
  So the dirty check compares the parsed JSON with the `SOURCE_STAMP` entry removed, not the text.
- **What counts as dirty.** Only tracked files, and not the build's output folder (`hardware/Generated/`).
  Untracked files the build leaves must not mark it dirty: `.kicad_pro-bak`, and CI's `.master-lib/` and
  `_bread-infra/` checkouts, which `.gitignore` does not cover.

## Prototype, 2026-12-10

Run on a separate clone of Slice_RLAY at `3049e3c`, in `ghcr.io/inti-cmnb/kicad10_auto:1.9.0-5_k10.0.4_d13.2`.
That is the image of bread-infra's ERC and DRC jobs. Its Fab job, which runs `pcb_fab`, uses
`kicad10_auto_full:1.9.0-5_k10.0.4_d13.2_b4.2.4LTS`, which the prototype did not try. The prefix
`feast/rlay` below predates the decision to print the forge path.

**Round 1:**

- **Setup.** A `gr_text "${OPENHPID}"` on F.SilkS. The board's own `config.kibot.yaml` had its preflights
  replaced by:

  `set_text_variables: [{name: OPENHPID, before: "feast/rlay G3 ", command: git -c safe.directory='*' rev-parse --short=7 HEAD}]`
- **Board run** (`board_top_png jlc_panel`): exit 0. The render shows `feast/rlay G3 3049e3c`. KiBot
  writes the value into the `.kicad_pro` (`text_variables`) and leaves a `.kicad_pro-bak`.
- **Panel run,** as `hardware/Makefile` does it (`-s all`, which skips `set_text_variables`): exit 0, and the panel render shows the same
  text. KiKit wrote the resolved string into the panel board as literal text, and copied the variable
  into the panel project.

**Round 2,** through the board's own `make pcb_fab`:

- **Setup.** `jlc_align.py` from bread-infra `v1.15.3` wrote the panel run's config. The stamp came from
  `git describe --always --abbrev=7 --dirty=+dirty`. The commits `9b5e85a` and `ba8f799` exist only in
  the clone.
- **A first attempt** skipped ERC and DRC with an extra `-s erc,drc`. It stamped `9b5e85a` on its first
  run and `9b5e85a+dirty` on its second, because the first run's `.kicad_pro` edit was still in the tree.
  `pcb_fab` exited 2 on both, because the extra `-s` clashed with the panel run's own `-s all`. The board
  name was also unset, which only changed the output file names.
- **With ERC and DRC removed from the config** and `BOARD=Slice_RLAY`:
  - `pcb_fab` exited 0 on two runs, writing all seven JLC files, with `feast/rlay G3 ba8f799` in the
    panel board both times.
  - Moving `.kicad_pro-bak` back between runs kept the tree clean.
- **Gerbers.** `gerberdiff geomdiff` of the JLC zip against an unstamped baseline (`3049e3c` with the
  same config edit, same steps): 1 of 13 layers changed, `panel-F_Silkscreen`, with 214 objects
  added and none removed or moved. `gerberdiff render` of that layer shows the text.

ERC and DRC never ran in the prototype, so the stamp was not checked for silk clearance or schematic
parity; they were left out on the untested assumption that they need the libraries CI checks out. They
were covered later (see "End to end" and the pilot).

## Implementation in bread-infra v1.17.0

Released 2026-12-12.

- **Where.** bread-infra #142 (`6e03629`) added:
  - `scripts/source_stamp.py`;
  - a stamp step in the ERC, DRC and Fab jobs of `kibot-ci.yml`;
  - the Makefile and KiBot templates.

  Before v1.17.0, `templates/config.kibot.2layer.yaml` set no text variables.
- **Releases.** The release candidate `v1.17.0-rc.1` (`1dbe9b7`) was piloted on one board, and `v1.17.0`
  (`f95cc6b`) followed. The templates on `main` have pointed at `@v1.17.0` since #146 (`55598cf`). The
  templates inside the `v1.17.0` tag still pin `@v1.16.0`, as bread-infra's release steps leave them.
- **What builds stamp:**
  - a push to the default branch or a tag stamps the commit (no board workflow builds tags yet);
  - a pull request stamps `PR-<n> preview`;
  - any other branch stamps `<branch> preview`, with characters outside `[A-Za-z0-9._/-]` replaced by `-`;
  - a local build stamps the commit, with `+dirty` if a tracked file differs.

  A stamp holding `"`, `$`, a backtick or a backslash is refused.
- **Deviation from the spec.** Spec decision 7 stamps any build of an existing commit with that commit.
  FEAST's CI stamps a feature-branch build `<branch> preview` instead, although the commit exists; a
  local build of the same commit stamps the commit.
- **Not implemented: the board field.** `source_stamp.py` reads the revision from the one `.kicad_pcb` in
  `hardware/` and fails if there are several, whatever its `--board` option says. The template Makefile
  names one board file. So a repo with several boards cannot be stamped yet.
- **Ordering.** bread-infra's ordering guide (`docs/jlc-ordering.md`) takes files from a default-branch
  push or a tag. Before v1.17.0 it took them from any CI run of the commit.
  - Ordering only from tags still needs a tag trigger in the board workflows, `contents: write` for
    releases, and an ordering rule.
  - One board shows the pattern by hand: `Loaf_x008` release `g1-r1` (2026-11-28) carries
    `Loaf_x008-g1-r1-gerbers.zip`. That repo has no workflows, so the release was made outside
    bread-infra's CI.
- **Guards:**
  - `make pcb_fab` fails when the board has the text but the JLC panel does not.
  - `validate_board.py` reports a board with no `${SOURCE_STAMP}` text as an advisory line, with or
    without `--prefab`. A later release is planned to make `--prefab` fail on it, once the boards waiting
    to be ordered carry the text.
  - bread-infra issue #143 tracks stopping JLC order files being made from a placeholder, `UNSTAMPED` or
    `+dirty` stamp.
- **Found in testing.** KiKit dropped the stamp text when it crossed the board outline as it made the
  panel, and said nothing; KiCad's DRC did warn `silk_edge_clearance`.
  - A 50-character stamp vanished, as did `PR-12 preview`, while 44 characters fitted.
  - The `+` in `+dirty` looked like the cause at first, but `a+b` survived. Length was the cause.
  - Moving the text inside the outline fixed it, and the `pcb_fab` guard has caught it since.
- **End to end before release.** A copy of Slice_RLAY ran in the Fab job's
  `kicad10_auto_full:1.9.0-5_k10.0.4_d13.2_b4.2.4LTS` image, with KiCad-Master-Lib's libraries.
  - `erc`, `drc`, `sch_fab` and `pcb_fab` all exited 0 with the stamp.
  - That exit code does not judge silk clearance. Slice_RLAY rates `silk_overlap` and
    `silk_edge_clearance` as warnings, and this run's DRC report did warn that the stamp, then vertical at
    (140, 62), overlapped the title block.
  - The same run left a dirty tree. Recomputing after the build gave `… 3b5489d+dirty`, because the board
    file had been re-saved with the hand-inserted text moved into KiCad's own order. A board edited in
    KiCad is already in that order.
- **Reproducibility.** Two runs of the same commit in the same image gave different hashes. The board
  Gerbers and drill files differed only in their creation-date lines. The panelised JLC Gerbers also
  differed in object order, with identical geometry (`gerberdiff geomdiff`: 0 changes).
- **Pages.** bread-infra's Pages (`feastorg.github.io/<repo>/kibot/`) keep only the latest push, so they
  are not an archive of old outputs.

## Pilot: Slice_RLAY #18 (`23206aa`)

- **Placement.** The text is on F.SilkS at 1 mm, centred at (159, 42.5) mm, on one line along the top
  edge between the mounting holes. A vertical spot beside the title block overlapped the title block's
  silkscreen, at 44 characters as well as 51.
- **DRC.** The DRC reports of both CI builds have no finding on the stamp (81 warnings each, none naming
  it). That closes the prototype's ERC and DRC gap for this placement.
- **Stamps.**
  - The pull request build stamped `github.com/feastorg/Slice_RLAY G3 r1 PR-18 preview`.
  - The main build stamped `… G3 r1 23206aa`, with no `+dirty`. CI computes the stamp before anything
    writes to the tree, so this does not test the dirty check; bread-infra's unit test
    `test_kibots_own_write_is_not_dirty` covers that.
- **Coverage.** In both builds, the five KiBot runs of the ERC, DRC and Fab jobs received the stamp. The
  sixth, the case job's board STEP export, takes none. Both builds' panel front silkscreen Gerbers show
  the stamp.
- **Text size.** Measured from the Gerbers, 1 mm text takes about 0.83 mm per character, so a
  51-character stamp is about 42 mm long. Slice_RLAY (70 by 100 mm) fits it along its top edge; a
  narrower board may need a shorter stamp or a second line.

## Open for FEAST

- bread-infra #143, and when `--prefab` starts failing on a board with no stamp text.
- The board field for repos with several boards.
- Feature-branch CI builds: stamp the commit, as spec decision 7 says, instead of `<branch> preview`.
- Placing the text on each other board: room for the longest stamp, about 42 mm at 1 mm. A
  `<branch> preview` stamp has no length limit, so a long branch name can trip the `pcb_fab` guard.
- Moving the other boards onto v1.17.0. Slice_RLAY moved in its #19.
- Building the OpenHPID URL and the QR code in the stamp script.
