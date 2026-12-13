package mark

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"rsc.io/qr/coding"

	"github.com/openhpid/openhpid/link"
)

// TestFrame checks the bevelled frame against IEC 61406-2 Figure 1 for a version 8 code (49 modules): inner edges
// 4 modules out (X), outer edges 1 further (Z), inner edges stopping 6 short of their meeting point (Y), and the
// outer diagonal 1 module from the inner one, measured across the line.
func TestFrame(t *testing.T) {
	outer, inner := Frame(49)
	wantInner := []Point{{-4, -4}, {53, -4}, {53, 47}, {47, 53}, {-4, 53}}
	for i, p := range wantInner {
		if math.Abs(inner[i].X-p.X) > 1e-9 || math.Abs(inner[i].Y-p.Y) > 1e-9 {
			t.Errorf("inner[%d] = %v, want %v", i, inner[i], p)
		}
	}
	// Outer edges 1 module out; the outer diagonal x + y = 100 + sqrt2 meets them at 54 - (6.586...).
	d := 100 + math.Sqrt2 - 54
	wantOuter := []Point{{-5, -5}, {54, -5}, {54, d}, {d, 54}, {-5, 54}}
	for i, p := range wantOuter {
		if math.Abs(outer[i].X-p.X) > 1e-9 || math.Abs(outer[i].Y-p.Y) > 1e-9 {
			t.Errorf("outer[%d] = %v, want %v", i, outer[i], p)
		}
	}
	// The diagonals are the lines x + y = c; their distance apart across the line is the frame width.
	cIn, cOut := inner[2].X+inner[2].Y, outer[2].X+outer[2].Y
	if d := (cOut - cIn) / math.Sqrt2; math.Abs(d-1) > 1e-9 {
		t.Errorf("diagonal band %.6f modules wide, want 1", d)
	}
	if outer[2].X+outer[2].Y != outer[3].X+outer[3].Y {
		t.Errorf("outer diagonal ends %v and %v are not on one line", outer[2], outer[3])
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

// TestEncodeChoosesMask checks that Encode keeps the lowest-scoring of the 8 masks for the example link.
func TestEncodeChoosesMask(t *testing.T) {
	url := link.LinkFor(link.Result{OK: true, Host: "github.com", Path: "example/board", Revision: "B",
		Commit: "1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d"})
	for _, l := range []coding.Level{coding.Q, coding.M} {
		got, err := Encode(url, l)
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

// TestSVG checks the SVG mark: a viewBox of the code plus Margin modules a side, the frame outline from Frame, and
// module runs that cover exactly the dark modules.
func TestSVG(t *testing.T) {
	code, err := Encode("https://id.openhpid.org/?.1P=github.com/o/r&.2P=B!1a2b3c4", coding.Q)
	if err != nil {
		t.Fatal(err)
	}
	n := code.Size
	svg := SVG(code, `a <title> & "quote"`)
	if want := fmt.Sprintf(`viewBox="%d %d %d %d"`, -Margin, -Margin, n+2*Margin, n+2*Margin); !strings.Contains(svg, want) {
		t.Errorf("no %s", want)
	}
	if !strings.Contains(svg, "&lt;title&gt; &amp; &#34;quote&#34;") {
		t.Error("title not escaped")
	}
	// The white field covers the whole mark.
	if want := fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" fill="#fff"/>`, -Margin, -Margin, n+2*Margin, n+2*Margin); !strings.Contains(svg, want) {
		t.Errorf("no white field %s", want)
	}
	// Read the frame path as a renderer would, with the fill rule the SVG declares, and sample it.
	frameTag := svg[strings.Index(svg, `<path fill="#111"`):]
	frameTag = frameTag[:strings.Index(frameTag, "/>")]
	evenOdd := strings.Contains(frameTag, `fill-rule="evenodd"`)
	d := frameTag[strings.Index(frameTag, `d="`)+3:]
	d = d[:strings.Index(d, `"`)]
	var polys [][]Point
	for _, sub := range strings.Split(strings.TrimSuffix(d, "Z"), "Z") {
		var poly []Point
		for _, cmd := range strings.FieldsFunc(sub, func(r rune) bool { return r == 'M' || r == 'L' }) {
			var p Point
			if _, err := fmt.Sscanf(cmd, "%f %f", &p.X, &p.Y); err != nil {
				t.Fatalf("bad path command %q: %v", cmd, err)
			}
			poly = append(poly, p)
		}
		polys = append(polys, poly)
	}
	inFrame := func(p Point) bool {
		winding, crossings := 0, 0
		for _, poly := range polys {
			for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
				a, b := poly[j], poly[i]
				if (a.Y > p.Y) != (b.Y > p.Y) && p.X < (b.X-a.X)*(p.Y-a.Y)/(b.Y-a.Y)+a.X {
					crossings++
					if b.Y > a.Y {
						winding++
					} else {
						winding--
					}
				}
			}
		}
		if evenOdd {
			return crossings%2 == 1
		}
		return winding != 0
	}
	h := float64(n) / 2
	c := (2*float64(n) + 2 + math.Sqrt2/2) / 2 // a point on the bevel band's centre line
	for _, k := range []struct {
		what string
		p    Point
		dark bool
	}{
		{"code area", Point{h, h}, false},
		{"quiet zone", Point{h, -2}, false},
		{"frame line", Point{h, -4.5}, true},
		{"light border", Point{h, -5.5}, false},
		{"bevel band", Point{c, c}, true},
		{"open corner", Point{float64(n) + 4.6, float64(n) + 4.6}, false},
	} {
		if got := inFrame(k.p); got != k.dark {
			t.Errorf("%s at %v: frame %v, want %v", k.what, k.p, got, k.dark)
		}
	}
	// Replay the module runs "M<x> <y>h<w>v1h-<w>Z" and compare them with the bitmap.
	modules := svg[strings.LastIndex(svg, `d="`)+3:]
	modules = modules[:strings.Index(modules, `"`)]
	got := make([][]bool, n)
	for i := range got {
		got[i] = make([]bool, n)
	}
	for _, run := range strings.Split(strings.TrimSuffix(modules, "Z"), "Z") {
		var x, y, w, w2 int
		if _, err := fmt.Sscanf(run, "M%d %dh%dv1h-%d", &x, &y, &w, &w2); err != nil || w != w2 {
			t.Fatalf("bad run %q: %v", run, err)
		}
		for i := x; i < x+w; i++ {
			if got[y][i] {
				t.Fatalf("module %d,%d drawn twice", i, y)
			}
			got[y][i] = true
		}
	}
	for y := range n {
		for x := range n {
			if got[y][x] != code.Black(x, y) {
				t.Fatalf("module %d,%d: drawn %v, dark %v", x, y, got[y][x], code.Black(x, y))
			}
		}
	}
}
