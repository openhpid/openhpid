package main

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/openhpid/openhpid/internal/mark"
	"github.com/openhpid/openhpid/link"
	"rsc.io/qr/coding"
)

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
	code, err := mark.Encode(link.LinkFor(example), coding.M)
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
		drawMark(g, code, ox, oy, s, positive)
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
