# OpenHPID — Compact Provenance ID (spec)

> Superseded by [docs/design-v1.md](docs/design-v1.md). Kept as the record of the first idea.

## 1) Principle

Silkscreen holds **immutable design + production identity** (human-readable). Firmware is mutable metadata stored/served by the lookup service and recorded at ship time.

## 2) Human-readable silkscreen (two blocks)

- **Design:** `PRODUCT-HWREV-GIT5`
  - PRODUCT: 2–4 chars (board family)
  - HWREV: 1 char (A..Z or base36)
  - GIT5: first 5 hex chars of commit SHA referencing PCB + canonical firmware snapshot
  - Example: `MX-B-c3f4d`
- **Serial:** `YYMMDD-BB-UUUU-C`
  - YYMMDD = fab date; BB = batch (2 digits); UUUU = unit # (4 digits); C = checksum (1 digit)
  - Example: `240430-03-0127-5`

## 3) Canonical token (what QR / short URL encodes)

- Combine design + serial into a compact binary, append CRC8, encode with **Crockford Base32** (case-insensitive, no ambiguous chars).
- Short URL: `https://id.openhpid.org/<token>` (preferred for QR density, flexibility, analytics).
- Example QR target: `https://id.openhpid.org/XSJ4G9K2R` → decodes to design+serial+CRC8.

## 4) Checksum & validation

- Use **CRC8** over the decoded payload (detects common typing/scan errors). Server validates token before lookup.

## 5) Firmware handling

- **Do not** bake active firmware history into immutable silkscreen. Record **shipped firmware version and build** in production DB at assembly and display on lookup page.
- Optional tiny silkscreen tag: `FW@SHIP:1.10` (strictly informational — may change after updates).

## 6) QR / barcode & scannability rules

- Prefer **QR** (consumer phones) or **Data Matrix** for small/industrial labels. Encode short URL + token.
- Error correction: **M** or **Q** (15–25%).
- Quiet zone: ≥4 modules.
- Minimum printed size: test, but target **≥12 mm** square for standard QR; use Micro QR / Data Matrix for smaller with field testing.
- Print on contrasting patch (white soldermask or silkscreen block) to survive assembly; avoid vias and exposed SMD pads.

## 7) Silkscreen placement & redundancy

- Place human-readable blocks next to the QR. Provide both for OCR/manual entry fallback.
- Optionally include a small machine-readable 1D code for pick-and-place/ASE.

## 8) Automation / CI integration

- During PCB export/build (CI or KiCad plugin):
  1. Read product code, HW rev, current git SHA.
  2. Generate placeholder serial or token (fab can fill real serial if desired).
  3. Render vector QR/Data Matrix onto silkscreen/top overlay (SVG/GERBER injection).
  4. Produce `id` manifest file (token → design+serial map) for fab and DB ingestion.
- At assembly, stamp final serial or have assembler inject serial into token manifest and upload to production DB.

## 9) Lookup service behavior

- Input token (or short URL scanned) → validate CRC → return:
  - design links (KiCad repo @ full SHA, BOM, gerbers, build artifacts)
  - shipped firmware/build binary and release notes
  - production info (date, batch, unit, test/calibration records if available)
  - recommended firmware for current HW rev
- Offer registration flow (warranty, calibration files) to encourage users to upload board-specific calibration or photos.

## 10) Extensibility & safety

- Keep token format versioned (v1 header). If changes needed, bump token version to maintain backward compatibility.
- Reserve expansion fields (base36 fallback) for larger product families or longer lot counters.

---

### Examples

- Human silkscreen: `MX-B-c3f4d  240430-03-0127-5`
- QR → `https://id.openhpid.org/XSJ4G9K2R` (server decodes token → shows repo@c3f4d..., BOM, shipped FW 1.10, batch notes)
