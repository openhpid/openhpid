package main

import (
	"rsc.io/qr/coding"

	"github.com/openhpid/openhpid/internal/mark"
)

// drawMark draws a code with its frame on the silkscreen. (ox, oy) is the board position of the code's top-left
// corner, s the module size in mm. Ink is the dark layer of the Gerber file and prints light on dark mask.
//
// Positive form: ink everywhere within the light border, with the frame and the dark modules left as gaps, so on
// dark mask they read dark on a light field. Plain form: the frame and the dark modules in ink.
func drawMark(g *gerber, code *coding.Code, ox, oy, s float64, positive bool) {
	board := func(p []mark.Point) []pt {
		q := make([]pt, len(p))
		for i, v := range p {
			q[i] = pt{ox + v.X*s, oy - v.Y*s}
		}
		return q
	}
	n := code.Size
	outer, inner := mark.Frame(n)
	b := float64(mark.Margin)
	nb := float64(n) + b
	field := []mark.Point{{X: -b, Y: -b}, {X: nb, Y: -b}, {X: nb, Y: nb}, {X: -b, Y: nb}}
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
				g.region(board([]mark.Point{{X: fx, Y: fy}, {X: fx + fw, Y: fy}, {X: fx + fw, Y: fy + 1}, {X: fx, Y: fy + 1}}))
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
