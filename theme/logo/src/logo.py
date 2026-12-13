"""Write the OpenHPID logo as SVG with live text, for build.sh to convert to paths with Inkscape (theme/logo/).

The bytes are "Open Hardware Provenance Identifier" in ASCII, six to a row, which leaves the last cell of the
6 x 6 grid empty, where a cursor can sit. No variant uses the IEC 61406 bevelled frame, or any cut corner: on a board, that frame means "this code is
the identification link" (IEC 61406-2 clause 8).
"""

import pathlib
import sys

OUT = pathlib.Path(sys.argv[1])
TEXT = b"Open Hardware Provenance Identifier"
BYTES = [f"{b:02X}" for b in TEXT]
ACCENT = {0, 5, 14, 25, 26}  # O, H, P, I, d: "OHPId"

BG = "#0e1116"
GREY = "#8a919c"
INK = "#d4d8de"
COPPER = "#e0a458"
FONT = "IBM Plex Mono"


def svg(w, h, body, title):
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w} {h}" width="{w}" height="{h}">'
        f"<title>{title}</title>{body}</svg>\n"
    )


def grid(x0, y0, cell, size, accent=True, weight=500, cursor=False):
    out = []
    for i, b in enumerate(BYTES):
        r, c = divmod(i, 6)
        fill = COPPER if accent and i in ACCENT else GREY
        cx, cy = x0 + c * cell + cell / 2, y0 + r * cell + cell / 2 + size * 0.36
        out.append(
            f'<text x="{cx:.2f}" y="{cy:.2f}" font-family="{FONT}" font-weight="{weight}" font-size="{size}" '
            f'text-anchor="middle" fill="{fill}">{b}</text>'
        )
    if cursor:
        cx = x0 + 5 * cell + cell / 2
        out.append(
            f'<rect x="{cx - size * 0.6:.2f}" y="{y0 + 5 * cell + cell / 2 - size * 0.42:.2f}" '
            f'width="{size * 1.2:.2f}" height="{size * 0.84:.2f}" fill="{COPPER}"/>'
        )
    return "".join(out)


def bg(w, h, rx):
    return f'<rect width="{w}" height="{h}" rx="{rx}" fill="{BG}"/>'


# 512 px squares: 6 x 6 cells of 60, centred.
CELL, G0 = 60, (512 - 360) / 2
files = {}

files["ohpid-accent"] = svg(
    512, 512, bg(512, 512, 48) + grid(G0, G0, CELL, 30), "OpenHPID: hex dump with the OHPID bytes in copper"
)
files["ohpid-cursor"] = svg(
    512, 512, bg(512, 512, 48) + grid(G0, G0, CELL, 30, accent=False, cursor=True),
    "OpenHPID: hex dump with a copper cursor in the empty cell",
)

# Round 2: square icons with no frame. The IEC 61406 bevelled frame marks an identification link on a physical
# object, so the logo never uses it, and no corner is cut: the ground is a plain square with four equal radii.
R = 96  # ground corner radius at 512 (6 px at 32)


def cells(items, x0, y0, cw, ch, size, weight=600):
    """items: (row, col, text, fill). Text centred in a cw x ch cell; cap height ~0.7 em centred on the cell."""
    out = []
    for r, c, text, fill in items:
        cx, cy = x0 + c * cw + cw / 2, y0 + r * ch + ch / 2 + size * 0.35
        out.append(
            f'<text x="{cx:.2f}" y="{cy:.2f}" font-family="{FONT}" font-weight="{weight}" font-size="{size}" '
            f'text-anchor="middle" fill="{fill}">{text}</text>'
        )
    return "".join(out)


# A: a 3 x 3 crop of the dump, rows 3-5 and columns 1-3, which holds three of the copper bytes: P, I, d.
crop = []
for r in range(3):
    for c in range(3):
        i = (r + 2) * 6 + c
        crop.append((r, c, BYTES[i], COPPER if i in ACCENT else GREY))
files["icon-crop"] = svg(512, 512, bg(512, 512, R) + cells(crop, 40, 64, 144, 128, 76), "OpenHPID icon: a 3 x 3 crop of the dump")

# B: the five copper bytes alone, two to a row as in a dump, the sixth cell left empty.
ohpid = [(i // 2, i % 2, BYTES[j], COPPER) for i, j in enumerate(sorted(ACCENT))]
files["icon-bytes"] = svg(512, 512, bg(512, 512, R) + cells(ohpid, 46, 46, 210, 140, 128), "OpenHPID icon: the bytes O H P I d")

# C: the dump as dashes on a 32 px grid (s = 16 units per pixel), so every edge lands on a pixel at 32 px. One
# 6 x 2 px dash per byte pair: 3 dashes a row, 6 rows, a 22 px square block with 5 px margins. The last dash is
# half length, as the dump's last pair is one byte.
s = 16
DASH_ACCENT = {(0, 0), (0, 2), (2, 1), (4, 0), (4, 1)}  # where 4F, 48, 50, 49 and 64 fall


def dash_shapes(grey, accent):
    out = []
    for r in range(6):
        for c in range(3):
            w = 3 if (r, c) == (5, 2) else 6
            fill = accent if (r, c) in DASH_ACCENT else grey
            out.append(f'<rect x="{(5 + 8 * c) * s}" y="{(5 + 4 * r) * s}" width="{w * s}" height="{2 * s}" fill="{fill}"/>')
    return "".join(out)


files["icon-dash"] = svg(512, 512, bg(512, 512, R) + dash_shapes(GREY, COPPER), "OpenHPID icon: the dump as dashes")


def wordmark(dark):
    ink, sub, back, acc, ground = (
        (INK, GREY, "#ffffff00", COPPER, BG) if dark else ("#14181e", "#5b616b", "#ffffff00", "#8f4f12", BG)
    )
    back = BG if dark else "#ffffff"
    k = 0.56  # 512 -> about 287 units, centred in a 360 high canvas
    icon = bg(512, 512, R) + dash_shapes(GREY if dark else "#8a919c", COPPER)
    body = (
        f'<rect width="1480" height="360" fill="{back}"/>'
        f'<g transform="translate(36 {180 - 256 * k:.1f}) scale({k})">{icon}</g>'
        f'<text x="370" y="196" font-family="{FONT}" font-weight="600" font-size="124" fill="{ink}">Open'
        f'<tspan fill="{acc}">HPID</tspan></text>'
        f'<text x="374" y="262" font-family="{FONT}" font-weight="400" font-size="41" fill="{sub}">'
        "Open Hardware Provenance Identifier</text>"
    )
    return svg(1480, 360, body, "OpenHPID wordmark")


files["wordmark-dark"] = wordmark(True)
files["wordmark-light"] = wordmark(False)

OUT.mkdir(parents=True, exist_ok=True)
for name, text in files.items():
    (OUT / f"{name}.svg").write_text(text)
    print(name)
