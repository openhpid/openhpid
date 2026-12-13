package main

// A stroke font for the labels: only the characters they use. Each glyph is a set of polylines on a grid 4 units
// wide and 6 high, y up; the advance is 6 units.
var glyphs = map[rune][][]pt{
	'0': {{{0, 0}, {4, 0}, {4, 6}, {0, 6}, {0, 0}}},
	'1': {{{2, 0}, {2, 6}, {1, 5}}},
	'2': {{{0, 6}, {4, 6}, {4, 3}, {0, 3}, {0, 0}, {4, 0}}},
	'3': {{{0, 6}, {4, 6}, {4, 0}, {0, 0}}, {{0, 3}, {4, 3}}},
	'4': {{{0, 6}, {0, 3}, {4, 3}}, {{4, 6}, {4, 0}}},
	'5': {{{4, 6}, {0, 6}, {0, 3}, {4, 3}, {4, 0}, {0, 0}}},
	'6': {{{4, 6}, {0, 6}, {0, 0}, {4, 0}, {4, 3}, {0, 3}}},
	'7': {{{0, 6}, {4, 6}, {4, 0}}},
	'8': {{{0, 0}, {4, 0}, {4, 6}, {0, 6}, {0, 0}}, {{0, 3}, {4, 3}}},
	'9': {{{4, 3}, {0, 3}, {0, 6}, {4, 6}, {4, 0}, {0, 0}}},
	'.': {{{2, 0}, {2, 0.6}}},
	'M': {{{0, 0}, {0, 6}, {2, 3}, {4, 6}, {4, 0}}},
	'N': {{{0, 0}, {0, 6}, {4, 0}, {4, 6}}},
	'P': {{{0, 0}, {0, 6}, {4, 6}, {4, 3}, {0, 3}}},
	'Q': {{{0, 0}, {4, 0}, {4, 6}, {0, 6}, {0, 0}}, {{2.5, 1.5}, {4.5, -0.5}}},
	' ': nil,
}

const (
	glyphHeight  = 6
	glyphAdvance = 6
	strokeWidth  = 0.16 // mm, just above the usual 0.15 mm silkscreen minimum line width
)

// textWidth is the width in mm of a label drawn at textHeight.
func textWidth(s string) float64 {
	unit := textHeight / glyphHeight
	n := len([]rune(s))
	return (float64(n*glyphAdvance) - 2) * unit
}

// text strokes s with its lower-left corner at (x, y), h mm high, with aperture 10. It panics on a character the
// font lacks, which only a change to the labels can cause.
func (g *gerber) text(s string, x, y, h float64) {
	unit := h / glyphHeight
	for i, r := range s {
		strokes, ok := glyphs[r]
		if !ok {
			panic("coupon: no glyph for " + string(r))
		}
		for _, line := range strokes {
			p := make([]pt, len(line))
			for j, v := range line {
				p[j] = pt{x + (float64(i*glyphAdvance)+v.x)*unit, y + v.y*unit}
			}
			g.polyline(10, p)
		}
	}
}
