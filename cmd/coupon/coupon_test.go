package main

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/openhpid/openhpid/link"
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
