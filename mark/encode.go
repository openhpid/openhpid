package mark

import (
	"errors"

	"rsc.io/qr/coding"
)

// Encode makes a QR code of text in byte mode at the smallest version that fits level l, choosing the mask with
// the lowest ISO/IEC 18004 penalty score as a conforming encoder does. rsc.io/qr's own Encode always uses mask 0,
// which would print module patterns a real mark would not.
func Encode(text string, l coding.Level) (*coding.Code, error) {
	enc := coding.String(text)
	v := coding.Version(coding.MinVersion)
	for ; enc.Bits(v) > v.DataBytes(l)*8; v++ {
		if v == coding.MaxVersion {
			return nil, errors.New("text too long to encode as QR")
		}
	}
	var best *coding.Code
	bestScore := 0
	for m := range coding.Mask(8) {
		p, err := coding.NewPlan(v, l, m)
		if err != nil {
			return nil, err
		}
		c, err := p.Encode(enc)
		if err != nil {
			return nil, err
		}
		if s := penalty(c.Size, c.Black); best == nil || s < bestScore {
			best, bestScore = c, s
		}
	}
	return best, nil
}

// penalty scores a symbol by the four mask-evaluation rules of ISO/IEC 18004: runs of five or more modules of one
// colour in a row or column (3 + the run beyond 5), 2x2 blocks of one colour (3 each), the 1:1:3:1:1 finder-like
// pattern with four light modules beside it (40 for each side that has them, modules beyond the symbol's edge
// counting as light), and the dark proportion's distance from 50% (10 per 5% step, none from 45% to 55%).
func penalty(n int, black func(x, y int) bool) int {
	score := 0
	line := func(at func(i int) bool) {
		run := 1
		for i := 1; i <= n; i++ {
			if i < n && at(i) == at(i-1) {
				run++
				continue
			}
			if run >= 5 {
				score += 3 + run - 5
			}
			run = 1
		}
		finder := []bool{true, false, true, true, true, false, true}
		for i := 0; i+7 <= n; i++ {
			match := true
			for k, d := range finder {
				if at(i+k) != d {
					match = false
					break
				}
			}
			if !match {
				continue
			}
			light := func(from, to int) bool {
				for k := from; k < to; k++ {
					if k >= 0 && k < n && at(k) {
						return false
					}
				}
				return true
			}
			if light(i-4, i) {
				score += 40
			}
			if light(i+7, i+11) {
				score += 40
			}
		}
	}
	dark := 0
	for y := range n {
		line(func(x int) bool { return black(x, y) })
		line(func(x int) bool { return black(y, x) })
		for x := range n {
			if black(x, y) {
				dark++
			}
			if x+1 < n && y+1 < n {
				c := black(x, y)
				if black(x+1, y) == c && black(x, y+1) == c && black(x+1, y+1) == c {
					score += 3
				}
			}
		}
	}
	// k is the number of 5% steps beyond the 45%-55% band, rounded up: |dark/total - 1/2| in units of 1/20.
	total := n * n
	dev := dark*20 - total*10
	if dev < 0 {
		dev = -dev
	}
	return score + max(0, (dev+total-1)/total-1)*10
}
