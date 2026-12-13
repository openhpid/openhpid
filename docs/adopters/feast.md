# Adopter notes: FEAST

How the FEAST project (feastorg) implements the OpenHPID design stamp, and what its prototype and pilot
showed. None of this is part of the spec (`../design-v1.md`); it is one project's implementation, with
KiCad, KiBot and FEAST's shared CI repository, bread-infra.

In FEAST's repos the feature is called "the source stamp", and the KiCad text variable is `SOURCE_STAMP`.

## How FEAST fills the stamp

FEAST boards are KiCad projects. The board's silkscreen carries a text holding `${SOURCE_STAMP}`, and the
build fills it through KiBot's `set_text_variables` preflight.

- **Contents.** A stamp script composes the value:
  - the repo path, from CI's repository, or locally from the `origin` remote, normalised from `https://`
    and `git@` forms;
  - the revision, from the board's KiCad title block;
  - the commit.

  FEAST's revisions read like `G3 r1` (generation 3, board revision 1). That is FEAST's own scheme, not
  something the spec asks for.
- **Default.** The committed `.kicad_pro` sets `SOURCE_STAMP` to `UNSTAMPED`.
- **Forks.** A fork's build names the fork, so its stamp leads to the commit it was built from.
- **Example.** `github.com/feastorg/Slice_RLAY G3 r1 3049e3c`.

## Why the stamp is computed outside KiBot

bread-infra's Fab job runs `make sch_fab` and then `make pcb_fab` on one checkout (`kibot-ci.yml`,
v1.15.3), and makes up to three attempts at `pcb_fab`. KiBot's `set_text_variables` writes the value
into the tracked `.kicad_pro`. So if KiBot computed the stamp, every run after the first would see a
dirty tree.

The stamp script therefore runs once, before anything touches the tree:

- **CI** runs it as the first step after checkout and exports the value.
- **The Makefile** runs it when the value is not already set.
- **ERC, DRC and Fab jobs** each check out separately, so each needs the step. `make erc` and `make drc`
  run the stamp too, because `-s` skips only the check it names.

Implementation constraints, from reading KiBot 1.9.0 and modelling the Makefile:

- **Passing the value.** KiBot receives it with `-E`, which fills `@NAME@` in the config as text before
  the YAML is parsed.
  - The stamp contains spaces, so it must be passed quoted (`-E "SOURCE_STAMP=$(SOURCE_STAMP)"`).
    Unquoted, `make` splits it into separate arguments.
  - The config must quote it (`text: "@SOURCE_STAMP@"`), and the value must never contain `"`.
  - KiBot can also take defines from the environment.
- **Dirty check.** KiBot writes `.kicad_pro` back with its own JSON formatting and no final newline. So
  the check compares the parsed JSON with the `SOURCE_STAMP` entry removed, not the text.
- **Tracked files only.** Untracked files the build leaves must not mark it dirty: `.kicad_pro-bak`, and
  CI's `.master-lib/` and `_bread-infra/` checkouts, which `.gitignore` does not cover.

## Prototype, 2026-12-10

Run on a separate clone of Slice_RLAY at `3049e3c`, in `ghcr.io/inti-cmnb/kicad10_auto:1.9.0-5_k10.0.4_d13.2`
(the image of bread-infra's ERC and DRC jobs). The prefix `feast/rlay` below predates the decision to
print the forge path.

**Round 1:**

- **Setup.** A `gr_text "${OPENHPID}"` on F.SilkS. The board's own `config.kibot.yaml` had its preflights
  replaced by `set_text_variables` with
  `command: git -c safe.directory='*' rev-parse --short=7 HEAD`.
- **Board run:** exit 0. The render shows `feast/rlay G3 3049e3c`. KiBot writes the value into the
  `.kicad_pro` and leaves a `.kicad_pro-bak`.
- **Panel run** (`-s all`, which skips `set_text_variables`): exit 0, with the same text. KiKit wrote
  the resolved string into the panel board as literal text.

**Round 2,** through the board's own `make pcb_fab`, with the stamp from
`git describe --always --abbrev=7 --dirty=+dirty`. The commits `9b5e85a` and `ba8f799` exist in the
clone only.

- **First attempt:** stamped `9b5e85a`, then `9b5e85a+dirty`, because the first run's `.kicad_pro` edit
  was still in the tree. It exited 2, from an extra `-s` that clashed with the panel run's `-s all`.
- **With ERC and DRC removed from the config:** `pcb_fab` exited 0 on two runs, writing all seven JLC
  files, with `feast/rlay G3 ba8f799` in the panel board both times. Moving `.kicad_pro-bak` back between
  runs kept the tree clean.
- **Gerbers:** `gerberdiff geomdiff` of the JLC zip against an unstamped baseline changed 1 of 13
  layers: `panel-F_Silkscreen`, 214 objects added, none removed or moved.

ERC and DRC never ran in the prototype. They were covered later (see below).

## Implementation in bread-infra v1.17.0

Released 2026-12-12.

- **Where.** bread-infra #142 (`6e03629`) added:
  - `scripts/source_stamp.py`;
  - a stamp step in the ERC, DRC and Fab jobs of `kibot-ci.yml`;
  - the Makefile and KiBot templates.

  The release candidate `v1.17.0-rc.1` (`1dbe9b7`) was piloted on one board, and `v1.17.0` (`f95cc6b`)
  followed. The templates have pointed at `@v1.17.0` since #146 (`55598cf`).
- **What builds stamp:**
  - a push to the default branch or a tag stamps the commit (no board workflow builds tags yet);
  - a pull request stamps `PR-<n> preview`;
  - any other branch stamps `<branch> preview`, with characters outside `[A-Za-z0-9._/-]` replaced by `-`;
  - a local build stamps the commit, with `+dirty` if a tracked file differs.

  A stamp holding `"`, `$`, a backtick or a backslash is refused.
- **Not implemented.** The board field, so a repo with several boards cannot be stamped yet. The script
  reads the revision from the one `.kicad_pcb` in `hardware/`.
- **Ordering.** bread-infra's ordering guide takes files from a default-branch push or a tag. Ordering
  only from tags still needs a tag trigger and releases.
- **Guards:**
  - `make pcb_fab` fails when the board has the text but the JLC panel does not.
  - `validate_board.py` reports a board with no `${SOURCE_STAMP}` text as an advisory line. A later
    release is planned to make `--prefab` fail on it.
  - bread-infra issue #143 tracks stopping JLC order files being made from a placeholder, `UNSTAMPED` or
    `+dirty` stamp.
- **Found in testing.** KiKit dropped the stamp text when it crossed the board outline, and said nothing;
  KiCad's DRC did warn `silk_edge_clearance`.
  - A 50-character stamp vanished, as did `PR-12 preview`, while 44 characters fitted.
  - The `+` in `+dirty` looked like the cause at first, but `a+b` survived. Length was the cause.
- **End to end before release.** A copy of Slice_RLAY ran in the Fab job's `kicad10_auto_full` image
  with KiCad-Master-Lib's libraries.
  - `erc`, `drc`, `sch_fab` and `pcb_fab` all exited 0 with the stamp.
  - Slice_RLAY rates `silk_overlap` as a warning, so the exit code does not judge clearance. This run's
    DRC report did warn that the stamp, then vertical at (140, 62), overlapped the title block.
- **Reproducibility.** Two runs of the same commit in the same image gave different hashes:
  - the board Gerbers and drill files differed only in their creation-date lines;
  - the panelised JLC Gerbers also differed in object order, with identical geometry (`gerberdiff
    geomdiff`: 0 changes).
- **Pages.** bread-infra's Pages (`feastorg.github.io/<repo>/kibot/`) keep only the latest push, so they
  are not an archive of old outputs.

## Pilot: Slice_RLAY #18 (`23206aa`)

- **Placement.** The text is on F.SilkS at 1 mm, centred at (159, 42.5) mm, on one line along the top
  edge between the mounting holes. A vertical spot beside the title block overlapped the title block's
  silkscreen.
- **DRC.** Neither CI build's DRC report has a finding on the stamp (81 warnings each, none naming it).
- **Stamps.**
  - The pull request build stamped `github.com/feastorg/Slice_RLAY G3 r1 PR-18 preview`.
  - The main build stamped `… G3 r1 23206aa`, with no `+dirty`.
- **Coverage.** In both builds the five KiBot runs of the ERC, DRC and Fab jobs received the stamp, and
  both panels' front silkscreen Gerbers show it.
- **Character width.** Measured from the Gerbers, 1 mm text takes about 0.83 mm per character, so a
  51-character stamp is about 42 mm long.

## Open for FEAST

- bread-infra #143, and when `--prefab` starts failing on a board with no stamp text.
- The board field for repos with several boards.
- Placing the text on each other board: room for the longest stamp, about 42 mm at 1 mm. A
  `<branch> preview` stamp has no length limit, so a long branch name can trip the `pcb_fab` guard.
- Moving the other boards onto v1.17.0. Slice_RLAY moved in its #19.
- Building the OpenHPID URL and the QR code in the stamp script.
