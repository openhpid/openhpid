// Package mark draws the OpenHPID QR mark (docs/design-v1.md, "The QR mark"): a QR code of the link, chosen by
// the ISO/IEC 18004 mask rules, inside the IEC 61406-2 bevelled frame. The test coupon (cmd/coupon) and the SVG
// writer (cmd/mark) both draw from it, so the geometry lives in one place.
package mark

import "math"

// The mark around a code of n modules, in modules from the code's top-left corner, y down (IEC 61406-2 clause 8.1,
// Figure 1; DIN SPEC 91406 Req. 9 and 15).
const (
	Quiet       = 4 // X: quiet zone, code to the frame's inner edge
	FrameLine   = 1 // Z: frame line width, the diagonal included
	Bevel       = 6 // Y: the inner edges stop this far short of their meeting point
	LightBorder = 1 // the light band outside the frame, for a dark background (DIN SPEC 91406 Req. 15)
	// Margin is the whole distance from the code's edge to the mark's outer edge: quiet zone, frame and light border.
	Margin = Quiet + FrameLine + LightBorder
)

// Point is a position in modules from the code's top-left corner, y down.
type Point struct{ X, Y float64 }

// Frame returns the frame's outer and inner outlines for a code of n modules. The frame is the outer outline minus
// the inner one. Both are squares with the lower-right corner cut by a diagonal: the inner edges run until Bevel
// modules short of where they would meet, and the outer diagonal lies FrameLine modules further out, measured
// across the line.
func Frame(n int) (outer, inner []Point) {
	lo, hi := float64(-Quiet), float64(n+Quiet) // inner edges
	in := 2*hi - Bevel                          // inner diagonal: x + y = in
	out := in + FrameLine*math.Sqrt2            // outer diagonal, FrameLine away across the line
	olo, ohi := lo-FrameLine, hi+FrameLine      // outer edges
	inner = []Point{{lo, lo}, {hi, lo}, {hi, in - hi}, {in - hi, hi}, {lo, hi}}
	outer = []Point{{olo, olo}, {ohi, olo}, {ohi, out - ohi}, {out - ohi, ohi}, {olo, ohi}}
	return outer, inner
}
