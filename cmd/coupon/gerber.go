package main

import (
	"fmt"
	"math"
	"strings"
)

// pt is a point in mm on the board (y up) or in modules within a mark (y down), as the caller says.
type pt struct{ x, y float64 }

// gerber writes an RS-274X (Gerber X2) layer in mm, with the minimum this coupon needs: regions, strokes with round
// apertures, and dark and clear polarity.
type gerber struct {
	b    strings.Builder
	dark bool
}

func newGerber(function, polarity string) *gerber {
	g := &gerber{dark: true}
	fmt.Fprintf(&g.b, "%%TF.GenerationSoftware,OpenHPID,coupon*%%\n%%TF.FileFunction,%s*%%\n", function)
	fmt.Fprintf(&g.b, "%%TF.FilePolarity,%s*%%\n%%FSLAX46Y46*%%\n%%MOMM*%%\n%%LPD*%%\nG01*\n", polarity)
	return g
}

func coord(v float64) int64 { return int64(math.Round(v * 1e6)) }

func (g *gerber) move(p pt, op string) {
	fmt.Fprintf(&g.b, "X%dY%d%s*\n", coord(p.x), coord(p.y), op)
}

// aperture defines a round aperture of diameter d mm.
func (g *gerber) aperture(n int, d float64) { fmt.Fprintf(&g.b, "%%ADD%dC,%.6f*%%\n", n, d) }

// polarity switches between dark (adds) and clear (removes what is below it).
func (g *gerber) polarity(dark bool) {
	if dark == g.dark {
		return
	}
	g.dark = dark
	if dark {
		g.b.WriteString("%LPD*%\n")
	} else {
		g.b.WriteString("%LPC*%\n")
	}
}

// region fills a closed polygon.
func (g *gerber) region(p []pt) {
	g.b.WriteString("G36*\n")
	g.move(p[0], "D02")
	for _, v := range p[1:] {
		g.move(v, "D01")
	}
	g.move(p[0], "D01")
	g.b.WriteString("G37*\n")
}

// polyline strokes a path with aperture n.
func (g *gerber) polyline(n int, p []pt) {
	fmt.Fprintf(&g.b, "D%d*\n", n)
	g.move(p[0], "D02")
	for _, v := range p[1:] {
		g.move(v, "D01")
	}
}

func (g *gerber) end() string {
	g.b.WriteString("M02*\n")
	return g.b.String()
}
