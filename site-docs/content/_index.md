---
title: OpenHPID docs
---

# OpenHPID docs

OpenHPID, the Open Hardware Provenance Identifier, marks a hardware board with the repository and commit of the
design it was made from, and a link that opens them.

- **[The spec](/spec/)**: OpenHPID v1, released as v1.0.0 on 2026-12-28. It covers the design identity, how a
  build stamps it, how a link resolves, the QR mark, how it lines up with IEC 61406, and what is still open. The
  page follows the main branch, whose edits after a release keep what that release fixes ("Stability"); the
  released text is at the release's tag.
- **[The mark](/mark/)**: how to draw the QR mark for a link, and how its size is being measured.
- **[The resolver](https://id.openhpid.org/)**: reads a link or a typed stamp and opens the design.
- **[Search](/search/)** these pages.

The spec, the Go reference package, the resolver and these pages are in one repository:
[github.com/openhpid/openhpid](https://github.com/openhpid/openhpid).
