package main

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/openhpid/openhpid/link"
	"rsc.io/qr/coding"
)

// TestFrame checks the bevelled frame against IEC 61406-2 Figure 1 for a version 8 code (49 modules): inner edges
// 4 modules out (X), outer edges 1 further (Z), inner edges stopping 6 short of their meeting point (Y), and the
// outer diagonal 1 module from the inner one, measured across the line.
func TestFrame(t *testing.T) {
	outer, inner := frame(49)
	wantInner := []pt{{-4, -4}, {53, -4}, {53, 47}, {47, 53}, {-4, 53}}
	for i, p := range wantInner {
		if math.Abs(inner[i].x-p.x) > 1e-9 || math.Abs(inner[i].y-p.y) > 1e-9 {
			t.Errorf("inner[%d] = %v, want %v", i, inner[i], p)
		}
	}
	if outer[0] != (pt{-5, -5}) || outer[1].x != 54 || outer[4].y != 54 {
		t.Errorf("outer square %v, want edges at -5 and 54", outer)
	}
	// The diagonals are the lines x + y = c; their distance apart across the line is the frame width.
	cIn, cOut := inner[2].x+inner[2].y, outer[2].x+outer[2].y
	if d := (cOut - cIn) / math.Sqrt2; math.Abs(d-1) > 1e-9 {
		t.Errorf("diagonal band %.6f modules wide, want 1", d)
	}
	if outer[2].x+outer[2].y != outer[3].x+outer[3].y {
		t.Errorf("outer diagonal ends %v and %v are not on one line", outer[2], outer[3])
	}
}

// TestBuild checks the coupon as a whole: the example link at the versions docs/design-v1.md gives for it, a board
// within 100 by 100 mm, and Gerber files that are complete.
func TestBuild(t *testing.T) {
	files, summary, err := build(link.LinkFor(example))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"level Q: version 8, 49 modules", "level M: version 6, 41 modules", "16 marks"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary %q lacks %q", summary, want)
		}
	}
	var w, h float64
	board := summary[strings.Index(summary, "board "):]
	if _, err := fmt.Sscanf(board, "board %f x %f mm", &w, &h); err != nil || w > 100 || h > 100 {
		t.Errorf("board %v x %v mm (%v), want within 100 x 100", w, h, err)
	}
	if len(files) != 6 {
		t.Errorf("%d files, want 6", len(files))
	}
	for name, body := range files {
		if !strings.HasPrefix(body, "%TF.GenerationSoftware") || !strings.HasSuffix(body, "M02*\n") {
			t.Errorf("%s is not a complete Gerber file", name)
		}
		if strings.Count(body, "G36*") != strings.Count(body, "G37*") {
			t.Errorf("%s has unbalanced regions", name)
		}
	}
	silk := files["openhpid-coupon.GTO"]
	if !strings.Contains(silk, "%LPC*%") || strings.LastIndex(silk, "%LPC*%") > strings.LastIndex(silk, "%LPD*%") {
		t.Error("silkscreen does not return to dark polarity after its clear regions")
	}
}

// op is one drawing operation of a Gerber layer, as inkAt replays them in order.
type op struct {
	dark   bool
	region []pt // a filled polygon, or
	a, b   pt   // a stroke segment
	width  float64
}

// replay reads the subset of RS-274X that gerber writes: polarity, regions and strokes with round apertures.
func replay(t *testing.T, body string) []op {
	t.Helper()
	var ops []op
	dark, inRegion := true, false
	var region []pt
	widths := map[string]float64{}
	var width float64
	var cur pt
	for _, line := range strings.Split(body, "\n") {
		switch {
		case line == "%LPD*%":
			dark = true
		case line == "%LPC*%":
			dark = false
		case line == "G36*":
			inRegion, region = true, nil
		case line == "G37*":
			ops = append(ops, op{dark: dark, region: region})
			inRegion = false
		case strings.HasPrefix(line, "%ADD"):
			var n string
			var w float64
			if _, err := fmt.Sscanf(strings.NewReplacer("%ADD", "", "C,", " ", "*%", "").Replace(line), "%s %f", &n, &w); err != nil {
				t.Fatalf("bad aperture %q: %v", line, err)
			}
			widths["D"+n] = w
		case strings.HasPrefix(line, "D") && strings.HasSuffix(line, "*"):
			width = widths[strings.TrimSuffix(line, "*")]
		case strings.HasPrefix(line, "X"):
			var x, y int64
			var d string
			if _, err := fmt.Sscanf(line, "X%dY%d%s", &x, &y, &d); err != nil {
				t.Fatalf("bad line %q: %v", line, err)
			}
			p := pt{float64(x) / 1e6, float64(y) / 1e6}
			switch {
			case inRegion:
				region = append(region, p)
			case d == "D01*":
				ops = append(ops, op{dark: dark, a: cur, b: p, width: width})
			}
			cur = p
		}
	}
	return ops
}

// inkAt says whether the layer has ink at p: the last operation covering p decides.
func inkAt(ops []op, p pt) bool {
	ink := false
	for _, o := range ops {
		if o.region != nil {
			in := false
			for i, j := 0, len(o.region)-1; i < len(o.region); j, i = i, i+1 {
				a, b := o.region[i], o.region[j]
				if (a.y > p.y) != (b.y > p.y) && p.x < (b.x-a.x)*(p.y-a.y)/(b.y-a.y)+a.x {
					in = !in
				}
			}
			if in {
				ink = o.dark
			}
			continue
		}
		dx, dy := o.b.x-o.a.x, o.b.y-o.a.y
		u := 0.0
		if l := dx*dx + dy*dy; l > 0 {
			u = math.Max(0, math.Min(1, ((p.x-o.a.x)*dx+(p.y-o.a.y)*dy)/l))
		}
		if math.Hypot(p.x-o.a.x-u*dx, p.y-o.a.y-u*dy) <= o.width/2 {
			ink = o.dark
		}
	}
	return ink
}

// TestMarkForms draws one mark in each form, then a label, and checks the ink: every module, the quiet zone, the
// frame line, the light border (P only), outside the mark, the bevel band, the open corner, and that the label
// after the mark is still drawn in ink.
func TestMarkForms(t *testing.T) {
	code, err := encode(link.LinkFor(example), coding.M)
	if err != nil {
		t.Fatal(err)
	}
	n := float64(code.Size)
	const ox, oy, s = 10.0, 100.0, 0.25 // a real module size, so a missing scale shows
	at := func(mx, my float64) pt { return pt{ox + mx*s, oy - my*s} }
	c := 2*n + 2 + math.Sqrt2/2 // the bevel band's centre line, x + y = c
	for _, positive := range []bool{true, false} {
		g := newGerber("Legend,Top", "Positive")
		g.aperture(10, strokeWidth)
		mark(g, code, ox, oy, s, positive)
		g.text("0.25 Q P", 0, 0, textHeight)
		ops := replay(t, g.end())
		checks := []struct {
			what string
			p    pt
			ink  bool
		}{
			{"quiet zone", at(n/2, -2), positive},
			{"frame line", at(n/2, -4.5), !positive},
			{"light border", at(n/2, -5.5), positive},
			{"outside the mark", at(n/2, -6.5), false},
			{"bevel band", at(c/2, c/2), !positive},
			{"open corner", at(n+4.6, n+4.6), positive},
			{"label after the mark", pt{0.1, 0}, true},
		}
		for my := range code.Size {
			for mx := range code.Size {
				checks = append(checks, struct {
					what string
					p    pt
					ink  bool
				}{fmt.Sprintf("module %d,%d", mx, my), at(float64(mx)+0.5, float64(my)+0.5), code.Black(mx, my) != positive})
			}
		}
		for _, k := range checks {
			if got := inkAt(ops, k.p); got != k.ink {
				t.Errorf("positive=%v %s: ink %v, want %v", positive, k.what, got, k.ink)
			}
		}
	}
}

// TestPenalty checks the mask-evaluation score on symbols small enough to count by hand.
func TestPenalty(t *testing.T) {
	grid := func(rows ...string) func(x, y int) bool {
		return func(x, y int) bool { return rows[y][x] == '1' }
	}
	// 5x5 all light: rule 1 gives 3 per row and per column (30), rule 2 gives 3 per 2x2 block (48), and rule 4 gives
	// 10 per 5% step beyond 45%: 0% dark is 9 steps (90).
	if got := penalty(5, grid("00000", "00000", "00000", "00000", "00000")); got != 30+48+90 {
		t.Errorf("all light: %d, want 168", got)
	}
	// A checkerboard has no runs, no blocks, and 13 of 25 dark (52%, no full step).
	if got := penalty(5, grid("10101", "01010", "10101", "01010", "10101")); got != 0 {
		t.Errorf("checkerboard: %d, want 0", got)
	}
	// Rule 3, one side at a time: 11x11 symbols whose first row differs in one module. The other rows alternate so
	// no column has a run, block or pattern, and every dark proportion falls in the 45%-55% band.
	symbol := func(first string) func(x, y int) bool {
		rows := []string{first}
		for i := range 10 {
			rows = append(rows, []string{"01010101010", "10101010101"}[i%2])
		}
		return grid(rows...)
	}
	for _, c := range []struct{ side, with, without string }{
		// The pattern at the row's start: beyond the edge counts as light, so only the right side varies.
		{"right", "10111010000", "10111010100"},
		// The pattern at the row's end: only the left side varies.
		{"left", "00001011101", "01001011101"},
	} {
		if got := penalty(11, symbol(c.with)) - penalty(11, symbol(c.without)); got != 40 {
			t.Errorf("light run on the %s adds %d, want 40", c.side, got)
		}
	}
	// Beyond the edge counts as light: the pattern at the row's start with four light modules after it scores both
	// sides (80) against the same row with the pattern broken.
	if got := penalty(11, symbol("10111010000")) - penalty(11, symbol("10011010000")); got != 80 {
		t.Errorf("pattern at the edge adds %d, want 80", got)
	}
	// Rule 4 at the band's edges, on 20x20 checkerboards with isolated dark modules made light: rules 1 to 3 score
	// nothing, so the score is rule 4 alone. 45.0% and 45.5% dark are in the band; 44.75% is one step out.
	board := func(dark int) func(x, y int) bool {
		return func(x, y int) bool {
			if (x+y)%2 == 1 {
				return false
			}
			// 200 dark squares. Light the first 200-dark of the 25 on rows and columns divisible by 4: spaced so no
			// run of one colour passes 3 and no 2x2 block or 1:1:3:1:1 pattern forms.
			if x%4 == 0 && y%4 == 0 {
				return y/4*5+x/4 >= 200-dark
			}
			return true
		}
	}
	for _, c := range []struct {
		dark int
		want int
	}{{182, 0}, {180, 0}, {179, 10}, {200, 0}} {
		if got := penalty(20, board(c.dark)); got != c.want {
			t.Errorf("%d/400 dark: %d, want %d", c.dark, got, c.want)
		}
	}
}

// TestEncodeChoosesMask checks that encode keeps the lowest-scoring of the 8 masks for the example link.
func TestEncodeChoosesMask(t *testing.T) {
	url := link.LinkFor(example)
	for _, l := range []coding.Level{coding.Q, coding.M} {
		got, err := encode(url, l)
		if err != nil {
			t.Fatal(err)
		}
		v := coding.Version((got.Size - 17) / 4)
		least := -1
		for m := range coding.Mask(8) {
			p, err := coding.NewPlan(v, l, m)
			if err != nil {
				t.Fatal(err)
			}
			c, err := p.Encode(coding.String(url))
			if err != nil {
				t.Fatal(err)
			}
			if s := penalty(c.Size, c.Black); least < 0 || s < least {
				least = s
			}
		}
		if s := penalty(got.Size, got.Black); s != least {
			t.Errorf("level %v: chosen mask scores %d, the best of 8 scores %d", l, s, least)
		}
	}
}
