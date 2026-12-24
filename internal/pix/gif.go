package pix

import (
	"bufio"
	"image"
	"image/color"
	"image/gif"
	"math"
	"sort"
)

// shade is a colour (15 bits when squeezed) with the number of pixels using it.
type shade struct {
	r, g, b uint8
	n       int
}

// palette picks up to n colours that represent the counted ones well, by median
// cut: split the busiest box of colours along its longest side, over and over.
func palette(count map[uint32]int, n int) []color.NRGBA {
	var all []shade
	for c, k := range count {
		all = append(all, shade{uint8(c >> 16), uint8(c >> 8), uint8(c), k})
	}
	sort.Slice(all, func(i, j int) bool { // map order is random; output should not be
		a, b := all[i], all[j]
		return uint32(a.r)<<16|uint32(a.g)<<8|uint32(a.b) < uint32(b.r)<<16|uint32(b.g)<<8|uint32(b.b)
	})
	if len(all) <= n {
		out := make([]color.NRGBA, len(all))
		for i, s := range all {
			out[i] = color.NRGBA{s.r, s.g, s.b, 255}
		}
		return out
	}
	type box struct {
		s     []shade
		axis  int
		score float64
	}
	pick := func(s shade, a int) int { return int([3]uint8{s.r, s.g, s.b}[a]) }
	measure := func(s []shade) box {
		b := box{s: s}
		n := 0
		for _, c := range s {
			n += c.n
		}
		best := -1.0
		for a := 0; a < 3; a++ {
			lo, hi := 255, 0
			for _, c := range s {
				lo, hi = min(lo, pick(c, a)), max(hi, pick(c, a))
			}
			if d := float64(hi-lo) * [3]float64{1, 1.3, 0.7}[a]; d > best {
				best, b.axis = d, a
			}
		}
		if b.score = best * math.Sqrt(float64(n)); len(s) < 2 {
			b.score = -1
		}
		return b
	}
	boxes := []box{measure(all)}
	for len(boxes) < n {
		at := 0
		for i := range boxes {
			if boxes[i].score > boxes[at].score {
				at = i
			}
		}
		b := boxes[at]
		if b.score <= 0 {
			break
		}
		sort.SliceStable(b.s, func(i, j int) bool { return pick(b.s[i], b.axis) < pick(b.s[j], b.axis) })
		half, sum := 0, 0
		for _, c := range b.s {
			half += c.n
		}
		cut := 0
		for cut < len(b.s)-1 && sum < half/2 {
			sum += b.s[cut].n
			cut++
		}
		cut = max(1, min(cut, len(b.s)-1))
		boxes[at] = measure(b.s[:cut])
		boxes = append(boxes, measure(b.s[cut:]))
	}
	var out []color.NRGBA
	for _, b := range boxes {
		var r, g, bl, n int
		for _, c := range b.s {
			r, g, bl, n = r+int(c.r)*c.n, g+int(c.g)*c.n, bl+int(c.b)*c.n, n+c.n
		}
		out = append(out, color.NRGBA{uint8(r / n), uint8(g / n), uint8(bl / n), 255})
	}
	return out
}

func writeGIF(w *bufio.Writer, s *Shot) error {
	// First pass: which colours are there? Second pass: draw. Frames are drawn
	// twice rather than kept, so long animations do not fill the memory.
	count := map[uint32]int{}
	step := max(1, len(s.Frames)/40)
	small := s.Look
	small.Scale = 1
	for i := 0; i < len(s.Frames); i += step {
		p := small.Image(s.Frames[i]).Pix
		for k := 0; k < len(p); k += 4 {
			if p[k+3] != 0 {
				count[uint32(p[k])<<16|uint32(p[k+1])<<8|uint32(p[k+2])]++
			}
		}
	}
	if len(count) > 255 { // merge near-identical shades first
		c2 := map[uint32]int{}
		for c, n := range count {
			if len(count) > 4096 {
				c &= 0xf8f8f8
			}
			c2[c] += n
		}
		count = c2
	}
	pal := palette(count, 255)
	cp := color.Palette{color.NRGBA{}}
	for _, c := range pal {
		cp = append(cp, c)
	}
	near := map[uint32]uint8{}
	index := func(p []uint8) uint8 {
		k := uint32(p[0])<<16 | uint32(p[1])<<8 | uint32(p[2])
		if v, ok := near[k]; ok {
			return v
		}
		best, at := math.MaxInt, 0
		for i, c := range pal {
			dr, dg, db := int(c.R)-int(p[0]), int(c.G)-int(p[1]), int(c.B)-int(p[2])
			if d := dr*dr*3 + dg*dg*5 + db*db*2; d < best {
				best, at = d, i
			}
		}
		near[k] = uint8(at + 1)
		return uint8(at + 1)
	}
	g := &gif.GIF{LoopCount: max(0, s.Loop-1)}
	if len(s.Frames) == 1 || s.Loop == 1 {
		g.LoopCount = -1
	}
	var prev *image.Paletted
	due, sent := 0.0, 0
	for i, f := range s.Frames {
		im := s.Look.Image(f)
		full := image.NewPaletted(im.Rect, cp)
		for k := range full.Pix {
			if im.Pix[k*4+3] != 0 {
				full.Pix[k] = index(im.Pix[k*4:])
			}
		}
		out, how := full, byte(gif.DisposalNone)
		switch {
		case s.Look.Clear && len(s.Frames) > 1:
			how = gif.DisposalBackground
		case prev != nil && prev.Rect == full.Rect:
			out = delta(prev, full)
		}
		due += s.Delay[i] * 100 // hundredths; carry the rounding over
		d := max(2, int(math.Round(due))-sent)
		sent += d
		g.Image, g.Delay, g.Disposal = append(g.Image, out), append(g.Delay, d), append(g.Disposal, how)
		prev = full
	}
	return gif.EncodeAll(w, g)
}

// delta keeps only the pixels that changed, in the smallest rectangle.
func delta(a, b *image.Paletted) *image.Paletted {
	w, h := b.Rect.Dx(), b.Rect.Dy()
	x0, y0, x1, y1 := w, h, 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if a.Pix[y*w+x] != b.Pix[y*w+x] {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x+1), max(y1, y+1)
			}
		}
	}
	if x1 <= x0 {
		x0, y0, x1, y1 = 0, 0, 1, 1
	}
	o := image.NewPaletted(image.Rect(x0, y0, x1, y1), b.Palette)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if v := b.Pix[y*w+x]; v != a.Pix[y*w+x] {
				o.Pix[(y-y0)*o.Stride+x-x0] = v
			}
		}
	}
	return o
}
