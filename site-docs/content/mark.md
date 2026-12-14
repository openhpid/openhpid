---
title: The mark
---

The QR mark is a QR code of the link, inside the bevelled frame IEC 61406-2 gives a type-level identification link.
The spec's section "The QR mark" has the rules; this page is how to draw one.

## When it is drawn

The build draws the mark when it exports the fabrication files, from the commit it is exporting, as it does the
text stamp. Never place a mark in the board file and commit it: that commit cannot contain its own SHA, so the mark
names an earlier commit and every board ordered from it scans to a commit other than the one ordered. Keep the
mark's area clear in the board file instead.

Only a build whose stamp has a commit with no `+dirty` gets a mark. The link has no field for `+dirty`, and a
link with no commit reads as a revision, so a build stamped `+dirty` or with a placeholder such as `PR-12 preview`,
and files plotted outside the build, print no mark. Their printed text shows why.

## Draw it

`cmd/mark` in the repository writes the mark for a link as SVG, in module units. A build that prints the mark runs
it at export; run it by hand only to try a link.

```
go run ./cmd/mark -o mark.svg 'https://id.openhpid.org/?.1P=github.com/example/board&.2P=B!1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d'
```

- It draws only a link the resolver accepts, with the full 40-character commit, written exactly as the reference
  package writes it: no %-encoding, no other parameters, `.1P` before `.2P`.
- It uses error correction Q unless `-level M` is given. The spec allows M only where Q does not fit.
- The SVG includes the 4-module quiet zone, the 1-module frame and the 1-module light border, so the code plus 6
  modules a side. Scale it so one unit is the module size.
- QR encoding picks the mask by the ISO/IEC 18004 penalty rules, as a conforming encoder does.

For the example link above the code is QR version 8 at Q: 49 modules, 61 with the mark around it, so 21.35 mm
square at 0.35 mm per module.

## On a board

`cmd/mark` draws the positive image, dark on white, as for a label or a screen. White silkscreen on dark solder
mask inverts that: ink is the light colour. The spec prefers a positive image there too, which on a board means a
filled silkscreen field with the dark modules and the frame left as gaps in the ink, inside a 1-module ink border.

What module size, error correction and polarity a fab's silkscreen can hold is still open. `cmd/coupon` writes
Gerber files for a test coupon with the example link at 0.20, 0.25, 0.30 and 0.35 mm modules, at Q and M, in both
forms, for a phone to scan once it is made.
