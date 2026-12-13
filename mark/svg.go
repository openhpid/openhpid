package mark

import (
	"fmt"
	"html"
	"strings"

	"rsc.io/qr/coding"
)

// SVG draws the mark for code as a standalone SVG in module units: a light field over the quiet zone and the
// 1-module light border, the bevelled frame, and the dark modules. Its colours are fixed dark on white, so it reads
// as a positive image on any page. title becomes the SVG's accessible name.
func SVG(code *coding.Code, title string) string {
	n := code.Size
	b := Margin
	var s strings.Builder
	fmt.Fprintf(&s, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="%d %d %d %d" role="img" aria-labelledby="mark-title">`,
		-b, -b, n+2*b, n+2*b)
	fmt.Fprintf(&s, `<title id="mark-title">%s</title>`, html.EscapeString(title))
	fmt.Fprintf(&s, `<rect x="%d" y="%d" width="%d" height="%d" fill="#fff"/>`, -b, -b, n+2*b, n+2*b)
	outer, inner := Frame(n)
	fmt.Fprintf(&s, `<path fill="#111" fill-rule="evenodd" d="%s%s"/>`, path(outer), path(inner))
	s.WriteString(`<path fill="#111" d="`)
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
			fmt.Fprintf(&s, "M%d %dh%dv1h-%dZ", x, y, run-x, run-x)
			x = run
		}
	}
	s.WriteString(`"/></svg>`)
	return s.String()
}

// path writes a closed outline, with coordinates to 3 decimals.
func path(p []Point) string {
	var s strings.Builder
	for i, v := range p {
		op := "L"
		if i == 0 {
			op = "M"
		}
		fmt.Fprintf(&s, "%s%.3f %.3f", op, v.X, v.Y)
	}
	s.WriteString("Z")
	return s.String()
}
