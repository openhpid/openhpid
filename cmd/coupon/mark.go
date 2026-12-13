package main

import (
	"math"

	"rsc.io/qr/coding"
)

// The mark around a code of n modules, in modules from the code's top-left corner, y down (IEC 61406-2 clause 8.1,
// Figure 1; DIN SPEC 91406 Req. 9 and 15).
const (
	quiet     = 4 // X: quiet zone, code to the frame's inner edge
	frameLine = 1 // Z: frame line width, the diagonal included
	bevel     = 6 // Y: the inner edges stop this far short of their meeting point
	borderOut = quiet + frameLine + 1
)

// frame returns the frame's outer and inner outlines for a code of n modules. The frame is the outer outline minus
// the inner one. Both are squares with the lower-right corner cut by a diagonal: the inner edges run until bevel
// modules short of where they would meet, and the outer diagonal lies frameLine modules further out, measured
// across the line.
func frame(n int) (outer, inner []pt) {
	lo, hi := float64(-quiet), float64(n+quiet) // inner edges
	in := 2*hi - bevel                          // inner diagonal: x + y = in
	out := in + frameLine*math.Sqrt2            // outer diagonal, frameLine away across the line
	olo, ohi := lo-frameLine, hi+frameLine      // outer edges
	inner = []pt{{lo, lo}, {hi, lo}, {hi, in - hi}, {in - hi, hi}, {lo, hi}}
	outer = []pt{{olo, olo}, {ohi, olo}, {ohi, out - ohi}, {out - ohi, ohi}, {olo, ohi}}
	return outer, inner
}

// mark draws a code with its frame on the silkscreen. (ox, oy) is the board position of the code's top-left
// corner, s the module size in mm. Ink is the dark layer of the Gerber file and prints light on dark mask.
//
// Positive form: ink everywhere within the light border, with the frame and the dark modules left as gaps, so on
// dark mask they read dark on a light field. Plain form: the frame and the dark modules in ink.
func mark(g *gerber, code *coding.Code, ox, oy, s float64, positive bool) {
	board := func(p []pt) []pt {
		q := make([]pt, len(p))
		for i, v := range p {
			q[i] = pt{ox + v.x*s, oy - v.y*s}
		}
		return q
	}
	n := code.Size
	outer, inner := frame(n)
	b := float64(borderOut)
	field := []pt{{-b, -b}, {float64(n) + b, -b}, {float64(n) + b, float64(n) + b}, {-b, float64(n) + b}}
	modules := func(dark bool) {
		g.polarity(dark)
		for y := range n {
			for x := 0; x < n; {
				if !code.Black(x, y) {
					x++
					continue
				}
				run := x
				for run < n && code.Black(run, y) {
					run++
				}
				fx, fy, fw := float64(x), float64(y), float64(run-x)
				g.region(board([]pt{{fx, fy}, {fx + fw, fy}, {fx + fw, fy + 1}, {fx, fy + 1}}))
				x = run
			}
		}
	}
	if positive {
		g.polarity(true)
		g.region(board(field))
		g.polarity(false)
		g.region(board(outer))
		g.polarity(true)
		g.region(board(inner))
		modules(false)
	} else {
		g.polarity(true)
		g.region(board(outer))
		g.polarity(false)
		g.region(board(inner))
		modules(true)
	}
	g.polarity(true)
}
