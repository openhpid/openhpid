// Command coupon writes Gerber files for an OpenHPID QR test coupon: the example link (docs/design-v1.md, "The QR
// mark") as a QR code at several module sizes, two error-correction levels and two silkscreen polarities, each in
// the IEC 61406-2 bevelled frame and labelled. A fab prints it; a phone scan of each code then says which module
// size and polarity its silkscreen holds.
//
// Usage:
//
//	go run ./cmd/coupon [-o out/coupon]
//
// Each label reads "<module mm> <level> <form>". Form P is positive: a filled ink field with the dark modules and
// the frame left as gaps, and a 1-module light border (DIN SPEC 91406 Req. 15). Form N is the plain form: modules
// and frame printed in ink, which on dark solder mask is light on dark (Req. 16). Both forms assume white
// silkscreen on a dark solder mask (green, black, blue or similar): order the board that way, since a Gerber file
// cannot say so.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"rsc.io/qr/coding"

	"github.com/openhpid/openhpid/internal/mark"
	"github.com/openhpid/openhpid/link"
)

// The example design from docs/design-v1.md, with the full commit the QR code carries (decision 12).
var example = link.Result{
	OK:       true,
	Host:     "github.com",
	Path:     "example/board",
	Revision: "B",
	Commit:   "1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d",
}

// The variations on the coupon: one row per module size, one column per level and form.
var (
	moduleSizes = []float64{0.20, 0.25, 0.30, 0.35} // mm
	columns     = []struct {
		level    coding.Level
		name     string
		positive bool
	}{
		{coding.Q, "Q", true},
		{coding.Q, "Q", false},
		{coding.M, "M", true},
		{coding.M, "M", false},
	}
)

const (
	gap        = 2.5 // mm between marks, and from the outermost marks to the board edge
	textHeight = 1.2 // mm, above the usual 0.8 mm silkscreen minimum
	textGap    = 0.8 // mm between a mark and its label
)

func main() {
	out := flag.String("o", filepath.Join("out", "coupon"), "directory for the Gerber files")
	flag.Parse()
	url := link.LinkFor(example)
	files, summary, err := build(url)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(*out, name), []byte(body), 0o644); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("%s (%d characters)\n%s", url, len(url), summary)
	fmt.Printf("wrote %d files to %s\n", len(files), *out)
}

// build lays out the coupon and returns its Gerber files by name, and a summary of what it holds.
func build(url string) (map[string]string, string, error) {
	codes := make([]*coding.Code, len(columns))
	most := 0
	summary := ""
	for i, c := range columns {
		code, err := mark.Encode(url, c.level)
		if err != nil {
			return nil, "", err
		}
		codes[i] = code
		most = max(most, code.Size)
		if i == 0 || columns[i-1].level != c.level {
			summary += fmt.Sprintf("level %s: version %d, %d modules a side\n", c.name, (code.Size-17)/4, code.Size)
		}
	}
	// Every cell is as wide as the largest mark, the code plus 6 modules a side, so columns line up within a row.
	span := func(s float64) float64 { return float64(most+2*mark.Margin) * s }
	width := gap
	for range columns {
		width += span(moduleSizes[len(moduleSizes)-1]) + gap
	}
	height := gap
	for _, s := range moduleSizes {
		height += span(s) + textGap + textHeight + gap
	}

	silk := newGerber("Legend,Top", "Positive")
	silk.aperture(10, strokeWidth)
	y := height - gap // top of the current row
	for _, s := range moduleSizes {
		x := gap
		cell := span(s)
		pitch := span(moduleSizes[len(moduleSizes)-1]) + gap
		for i, c := range columns {
			code := codes[i]
			// Centre the mark in its cell; the code's top-left module sits mark.Margin modules in from the mark's edge.
			pad := (cell - float64(code.Size+2*mark.Margin)*s) / 2
			ox, oy := x+pad+float64(mark.Margin)*s, y-pad-float64(mark.Margin)*s
			drawMark(silk, code, ox, oy, s, c.positive)
			form := "N"
			if c.positive {
				form = "P"
			}
			label := fmt.Sprintf("%.2f %s %s", s, c.name, form)
			silk.text(label, x+(cell-textWidth(label))/2, y-cell-textGap-textHeight, textHeight)
			x += pitch
		}
		y -= cell + textGap + textHeight + gap
	}

	edge := newGerber("Profile,NP", "Positive")
	edge.aperture(11, 0.1)
	edge.polyline(11, []pt{{0, 0}, {width, 0}, {width, height}, {0, height}, {0, 0}})

	files := map[string]string{
		"openhpid-coupon.GTO": silk.end(),
		"openhpid-coupon.GKO": edge.end(),
		// No copper and no mask openings: blank layers complete a two-layer board for a fab's upload.
		"openhpid-coupon.GTL": newGerber("Copper,L1,Top", "Positive").end(),
		"openhpid-coupon.GBL": newGerber("Copper,L2,Bot", "Positive").end(),
		"openhpid-coupon.GTS": newGerber("Soldermask,Top", "Negative").end(),
		"openhpid-coupon.GBS": newGerber("Soldermask,Bot", "Negative").end(),
	}
	summary += fmt.Sprintf("board %.2f x %.2f mm, %d marks\n", width, height, len(moduleSizes)*len(columns))
	return files, summary, nil
}
