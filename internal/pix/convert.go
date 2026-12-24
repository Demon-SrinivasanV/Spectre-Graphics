package pix

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
)

// Picture is a colour raster. Unset colours are see-through.
type Picture struct {
	W, H int
	P    []col.C
}

// NewPicture returns an empty picture.
func NewPicture(w, h int) *Picture { return &Picture{w, h, make([]col.C, w*h)} }

// Set colours a pixel if it exists.
func (p *Picture) Set(x, y int, c col.C) {
	if x >= 0 && y >= 0 && x < p.W && y < p.H {
		p.P[y*p.W+x] = c
	}
}

// At returns a pixel, unset when outside.
func (p *Picture) At(x, y int) col.C {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return 0
	}
	return p.P[y*p.W+x]
}

// FromImage copies an image. Pixels less than half opaque become see-through.
func FromImage(im image.Image) *Picture {
	r := im.Bounds()
	p := NewPicture(r.Dx(), r.Dy())
	if n, ok := im.(*image.NRGBA); ok {
		for y := 0; y < p.H; y++ {
			s := n.Pix[y*n.Stride:]
			for x := 0; x < p.W; x++ {
				if s[x*4+3] >= 128 {
					p.P[y*p.W+x] = col.RGB(s[x*4], s[x*4+1], s[x*4+2])
				}
			}
		}
		return p
	}
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			R, G, B, A := im.At(r.Min.X+x, r.Min.Y+y).RGBA()
			if A >= 0x8000 {
				p.P[y*p.W+x] = col.RGB(uint8(R*255/A), uint8(G*255/A), uint8(B*255/A))
			}
		}
	}
	return p
}

// Scale resamples by area, averaging light rather than numbers so that fine
// detail keeps its brightness. Enlarging repeats pixels.
func (p *Picture) Scale(w, h int) *Picture {
	w, h = max(w, 1), max(h, 1)
	if w == p.W && h == p.H {
		return p
	}
	q := NewPicture(w, h)
	if p.W == 0 || p.H == 0 {
		return q
	}
	span := func(n, of, size int) (a, b int) {
		a = n * size / of
		return a, max(a+1, ((n+1)*size+of-1)/of)
	}
	for y := 0; y < h; y++ {
		y0, y1 := span(y, h, p.H)
		for x := 0; x < w; x++ {
			x0, x1 := span(x, w, p.W)
			if w >= p.W {
				x1 = x0 + 1
			}
			if h >= p.H {
				y1 = y0 + 1
			}
			var r, g, b, n, all int
			for j := y0; j < y1 && j < p.H; j++ {
				for _, c := range p.P[j*p.W+x0 : j*p.W+min(x1, p.W)] {
					all++
					if c.Ok() {
						cr, cg, cb := c.RGB()
						r += int(cr) * int(cr)
						g += int(cg) * int(cg)
						b += int(cb) * int(cb)
						n++
					}
				}
			}
			if n*2 >= all && n > 0 {
				q.P[y*w+x] = col.RGB(root(r/n), root(g/n), root(b/n))
			}
		}
	}
	return q
}

func root(v int) uint8 { return uint8(math.Sqrt(float64(v)) + 0.5) }

// Style says how a picture becomes characters.
type Style struct {
	W, H     int // columns and rows; 0 follows from the other, or the picture
	Mode     raster.Mode
	Bright   float64 // added to every channel, -1..1
	Contrast float64 // 0 = unchanged, 1 = double, -1 = flat grey
	Gamma    float64 // 0 or 1 = unchanged
	Sat      float64 // 0 = unchanged, -1 = grey
	Invert   bool
	Tint     *col.Gradient // recolour by brightness
	Palette  []col.C       // limit to these colours
	Dither   string        // none, floyd, atkinson, sierra, bayer or noise
	Ramp     string        // characters from dark to bright, for the ascii mode
	Edges    bool          // follow outlines with / \ | - in the ascii mode
	Aspect   float64       // height of a character cell over its width; 0 = 2
	Plain    bool          // no background colours
	Solid    bool          // braille: a dot for every coloured pixel, however dark
}

// Size works out the columns and rows a w×h picture will take.
func (s *Style) Size(w, h int) (int, int) {
	a := s.Aspect
	if a <= 0 {
		a = 2
	}
	c, r := s.W, s.H
	k := float64(max(h, 1)) / float64(max(w, 1)) / a
	switch {
	case c <= 0 && r <= 0:
		c = w
		r = int(float64(c)*k + 0.5)
	case r <= 0:
		r = int(float64(c)*k + 0.5)
	case c <= 0:
		c = int(float64(r)/k + 0.5)
	default: // fit inside both
		if n := int(float64(c)*k + 0.5); n <= r {
			r = n
		} else {
			c = int(float64(r)/k + 0.5)
		}
	}
	return max(c, 1), max(r, 1)
}

// Convert draws the picture with characters.
func Convert(p *Picture, s Style) *grid.Grid {
	c, r := s.Size(p.W, p.H)
	mode := s.Mode
	if mode == raster.Auto {
		mode = raster.Half
	}
	cw, ch := 1, 2
	switch mode {
	case raster.Full, raster.Shade, raster.Ink:
		ch = 1
	case raster.Quad:
		cw = 2
	case raster.Sextant:
		cw, ch = 2, 3
	case raster.Octant, raster.Braille:
		cw, ch = 2, 4
	case raster.ASCII:
		cw, ch = 4, 8
	case raster.Contour, raster.Rounded, raster.Heavy, raster.Double:
		cw, ch = mode.Cell()
	}
	q := p.Scale(c*cw, r*ch)
	if q == p {
		q = &Picture{p.W, p.H, append([]col.C(nil), p.P...)}
	}
	s.adjust(q)
	if mode == raster.Braille && s.Dither == "" {
		s.Dither = "floyd"
	}
	if len(s.Palette) > 0 {
		dither(q, s.Palette, s.Dither)
	}
	g := grid.New(c, r)
	switch mode {
	case raster.Full:
		for i, v := range q.P {
			if v.Ok() {
				if s.Plain {
					g.C[i] = grid.Cell{R: '█', FG: v}
				} else {
					g.C[i] = grid.Cell{R: ' ', BG: v}
				}
			}
		}
	case raster.Shade, raster.Ink:
		ramp := []rune(s.Ramp)
		if len(ramp) == 0 {
			ramp = []rune(" ░▒▓█")
		}
		for i, v := range q.P {
			if !v.Ok() {
				continue
			}
			if mode == raster.Ink {
				g.C[i] = grid.Cell{R: ramp[i%len(ramp)], FG: v}
				continue
			}
			l := v.Lum()
			if k := min(len(ramp)-1, int(l*float64(len(ramp)))); ramp[k] != ' ' {
				g.C[i] = grid.Cell{R: ramp[k], FG: v.WithLum(math.Min(1, l*0.5+0.5))}
			}
		}
	case raster.Half:
		for y := 0; y < r; y++ {
			for x := 0; x < c; x++ {
				u, d := q.P[2*y*c+x], q.P[(2*y+1)*c+x]
				g.C[y*c+x] = halves(u, d, s.Plain)
			}
		}
	case raster.Braille:
		braille(q, g, &s)
	case raster.ASCII:
		letters(q, g, &s)
	case raster.Contour, raster.Rounded, raster.Heavy, raster.Double:
		m := raster.NewMask(q.W, q.H)
		for i, v := range q.P {
			if v.Ok() {
				m.A[i] = uint8(255 * v.Lum())
			}
		}
		g = raster.Encode(m, mode, raster.Options{Threshold: 128})
		for y := 0; y < g.H; y++ {
			for x := 0; x < g.W; x++ {
				if k := &g.C[y*g.W+x]; k.R != 0 {
					k.FG = average(q, x*cw, y*ch, cw, ch)
				}
			}
		}
	default:
		mosaic(q, g, cw, ch, s.Plain)
	}
	return g
}

// halves draws two pixels, one above the other.
func halves(u, d col.C, plain bool) grid.Cell {
	switch {
	case u.Ok() && d.Ok():
		if u == d {
			return grid.Cell{R: '█', FG: u, BG: ifc(plain, 0, u)}
		}
		if plain {
			return grid.Cell{R: '█', FG: col.Lerp(u, d, 0.5)}
		}
		return grid.Cell{R: '▀', FG: u, BG: d}
	case u.Ok():
		return grid.Cell{R: '▀', FG: u}
	case d.Ok():
		return grid.Cell{R: '▄', FG: d}
	}
	return grid.Cell{}
}

func ifc(b bool, x, y col.C) col.C {
	if b {
		return x
	}
	return y
}

func average(q *Picture, x, y, w, h int) col.C {
	var r, g, b, n int
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if c := q.At(i, j); c.Ok() {
				cr, cg, cb := c.RGB()
				r, g, b, n = r+int(cr), g+int(cg), b+int(cb), n+1
			}
		}
	}
	if n == 0 {
		return 0
	}
	return col.RGB(uint8(r/n), uint8(g/n), uint8(b/n))
}

// mosaic picks, for every cell, the two colours and the block pattern that come
// closest to the pixels.
func mosaic(q *Picture, g *grid.Grid, cw, ch int, plain bool) {
	n := cw * ch
	var px [8][3]int
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			mask, full := 0, 1<<n-1
			for i := 0; i < n; i++ {
				if c := q.P[(y*ch+i/cw)*q.W+x*cw+i%cw]; c.Ok() {
					r, gr, b := c.RGB()
					px[i] = [3]int{int(r), int(gr), int(b)}
					mask |= 1 << i
				}
			}
			if mask == 0 {
				continue
			}
			mean := func(m int) (o [3]int) {
				k := 0
				for i := 0; i < n; i++ {
					if m>>i&1 != 0 {
						for j := range o {
							o[j] += px[i][j]
						}
						k++
					}
				}
				for j := range o {
					o[j] /= max(k, 1)
				}
				return o
			}
			pack := func(v [3]int) col.C { return col.RGB(uint8(v[0]), uint8(v[1]), uint8(v[2])) }
			cell := &g.C[y*g.W+x]
			if mask != full || plain {
				*cell = grid.Cell{R: block(mask, cw, ch), FG: pack(mean(mask))}
				continue
			}
			// Split along the channel that varies most, then let every pixel
			// move to the nearer of the two averages.
			lo, hi := px[0], px[0]
			for i := 1; i < n; i++ {
				for j := range lo {
					lo[j], hi[j] = min(lo[j], px[i][j]), max(hi[j], px[i][j])
				}
			}
			ax := 0
			for j := range lo {
				if hi[j]-lo[j] > hi[ax]-lo[ax] {
					ax = j
				}
			}
			all := mean(full)
			if hi[ax]-lo[ax] < 6 {
				*cell = grid.Cell{R: ' ', BG: pack(all)}
				continue
			}
			m := 0
			for i := 0; i < n; i++ {
				if px[i][ax] > (lo[ax]+hi[ax])/2 {
					m |= 1 << i
				}
			}
			for round := 0; round < 3; round++ {
				a, b := mean(m), mean(full&^m)
				k := 0
				for i := 0; i < n; i++ {
					da, db := 0, 0
					for j := range a {
						da += (px[i][j] - a[j]) * (px[i][j] - a[j])
						db += (px[i][j] - b[j]) * (px[i][j] - b[j])
					}
					if da < db {
						k |= 1 << i
					}
				}
				if k == m || k == 0 || k == full {
					break
				}
				m = k
			}
			*cell = grid.Cell{R: block(m, cw, ch), FG: pack(mean(m)), BG: pack(mean(full &^ m))}
		}
	}
}

func block(m, cw, ch int) rune {
	switch ch {
	case 3:
		return raster.SextantRune(m)
	case 4:
		return raster.OctantRune(m)
	}
	return []rune(" ▘▝▀▖▌▞▛▗▚▐▜▄▙▟█")[m&15]
}

func braille(q *Picture, g *grid.Grid, s *Style) {
	// Error diffusion on brightness alone; each cell then takes the average
	// colour of its pixels.
	l := make([]float64, len(q.P))
	for i, c := range q.P {
		if c.Ok() {
			l[i] = c.Lum()
		}
	}
	on := make([]bool, len(l))
	if s.Solid {
		for i, c := range q.P {
			on[i] = c.Ok()
		}
	} else {
		spread(l, q.W, q.H, s.Dither, func(i int, v float64) float64 {
			if on[i] = v >= 0.5 && q.P[i].Ok(); on[i] {
				return v - 1
			}
			return v
		})
	}
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			m := 0
			for i := 0; i < 8; i++ {
				if on[(y*4+i/2)*q.W+x*2+i%2] {
					m |= 1 << i
				}
			}
			if m != 0 {
				c := average(q, x*2, y*4, 2, 4)
				g.C[y*g.W+x] = grid.Cell{R: raster.BrailleRune(m), FG: c.WithLum(math.Min(1, c.Lum()*0.6+0.45))}
			}
		}
	}
}

// Ramps are ready-made character scales for the ascii mode.
var Ramps = map[string]string{
	"short":    " .:-=+*#%@",
	"long":     " .'`^\",:;Il!i><~+_-?][}{1)(|\\/tfjrxnuvczXYUJCLQ0OZmwqpdbkhao*#MW&8%B@$",
	"blocks":   " ░▒▓█",
	"dots":     " ·∙•●",
	"digits":   " 1732456908",
	"letters":  " irsXA253hMHGS#9B&@",
	"binary":   " 01",
	"classic":  " .-:=+xX#",
	"stars":    " .+*✦★",
	"katakana": " ･ｰﾆﾊﾐﾋﾘｱｵｶｷｹﾎﾏﾔﾑｦ",
}

func letters(q *Picture, g *grid.Grid, s *Style) {
	ramp := []rune(s.Ramp)
	if r, ok := Ramps[s.Ramp]; ok {
		ramp = []rune(r)
	}
	var shapes *[95][32]uint8
	if raster.Shapes != nil {
		shapes = raster.Shapes()
	}
	var sum [95]float64
	if shapes != nil {
		for i := range shapes {
			for _, v := range shapes[i] {
				sum[i] += float64(v)
			}
		}
	}
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			var l [32]float64
			total, some := 0.0, false
			for i := range l {
				if c := q.P[(y*8+i/4)*q.W+x*4+i%4]; c.Ok() {
					v := c.Lum()
					l[i] = v * v // characters add up as light
					total += l[i]
					some = true
				}
			}
			if !some {
				continue
			}
			c := average(q, x*4, y*8, 4, 8)
			r := ' '
			mean := total / 32
			switch {
			case s.Edges && edge(l, &r):
			case len(ramp) > 0 || shapes == nil:
				if len(ramp) == 0 {
					ramp = []rune(Ramps["short"])
				}
				r = ramp[min(len(ramp)-1, int(math.Sqrt(mean)*float64(len(ramp))))]
			default:
				best := math.Inf(1)
				for k := range shapes {
					e := 0.0
					for i, v := range shapes[k] {
						d := l[i] - float64(v)/255*0.95
						e += d * d
					}
					// Overall brightness matters more than exact shape.
					d := total - sum[k]/255*0.95
					if e += d * d * 0.12; e < best {
						best, r = e, rune(32+k)
					}
				}
			}
			if r != ' ' && r != 0 {
				g.C[y*g.W+x] = grid.Cell{R: r, FG: c.WithLum(math.Min(1, c.Lum()*0.55+0.45))}
			}
		}
	}
}

// edge finds a dominant outline through a 4×8 patch and picks the stroke that
// runs along it.
func edge(l [32]float64, r *rune) bool {
	gx, gy := 0.0, 0.0
	for y := 1; y < 7; y++ {
		for x := 1; x < 3; x++ {
			at := func(x, y int) float64 { return math.Sqrt(l[y*4+x]) }
			gx += at(x+1, y) - at(x-1, y)
			gy += at(x, y+1) - at(x, y-1)
		}
	}
	m := math.Hypot(gx, gy)
	if m < 1.6 {
		return false
	}
	a := math.Mod(math.Atan2(gy, gx)+2*math.Pi, math.Pi) / math.Pi * 8
	switch {
	case a < 1 || a >= 7:
		*r = '|'
	case a < 3:
		*r = '/'
	case a < 5:
		*r = '-'
		if gy > 0 {
			*r = '_'
		}
	default:
		*r = '\\'
	}
	return true
}

func (s *Style) adjust(p *Picture) {
	if s.Bright == 0 && s.Contrast == 0 && (s.Gamma == 0 || s.Gamma == 1) && s.Sat == 0 && !s.Invert && s.Tint == nil {
		return
	}
	var lut [256]uint8
	for i := range lut {
		v := float64(i) / 255
		if s.Invert {
			v = 1 - v
		}
		if s.Gamma > 0 {
			v = math.Pow(v, 1/s.Gamma)
		}
		v = (v-0.5)*(1+s.Contrast) + 0.5 + s.Bright
		lut[i] = uint8(math.Max(0, math.Min(1, v))*255 + 0.5)
	}
	for i, c := range p.P {
		if !c.Ok() {
			continue
		}
		r, g, b := c.RGB()
		r, g, b = lut[r], lut[g], lut[b]
		if s.Sat != 0 {
			l := 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
			f := func(v uint8) uint8 {
				return uint8(math.Max(0, math.Min(255, l+(float64(v)-l)*(1+s.Sat))))
			}
			r, g, b = f(r), f(g), f(b)
		}
		c = col.RGB(r, g, b)
		if s.Tint != nil {
			c = s.Tint.Clamp(c.Lum())
		}
		p.P[i] = c
	}
}

// ---- palettes and dithering --------------------------------------------------------

func hexes(s string) (o []col.C) {
	for _, f := range strings.Fields(s) {
		c, _ := col.Parse("#" + f)
		o = append(o, c)
	}
	return o
}

// Palettes are the colour sets of old machines, for the retro look.
var Palettes = map[string][]col.C{
	"mono":     hexes("000000 ffffff"),
	"grey":     hexes("000000 555555 aaaaaa ffffff"),
	"cga":      hexes("000000 55ffff ff55ff ffffff"),
	"cga-warm": hexes("000000 55ff55 ff5555 ffff55"),
	"ega":      col.ANSI16[:],
	"gameboy":  hexes("0f380f 306230 8bac0f 9bbc0f"),
	"pocket":   hexes("1f1f1f 4d533c 8b956d c4cfa1"),
	"c64":      hexes("000000 ffffff 813338 75cec8 8e3c97 56ac4d 2e2c9b edf171 8e5029 553800 c46c71 4a4a4a 7b7b7b a9ff9f 706deb b2b2b2"),
	"spectrum": hexes("000000 0000d7 d70000 d700d7 00d700 00d7d7 d7d700 d7d7d7 0000ff ff0000 ff00ff 00ff00 00ffff ffff00 ffffff"),
	"pico8":    hexes("000000 1d2b53 7e2553 008751 ab5236 5f574f c2c3c7 fff1e8 ff004d ffa300 ffec27 00e436 29adff 83769c ff77a8 ffccaa"),
	"nes":      hexes("000000 fcfcfc f8f8f8 bcbcbc 7c7c7c a4e4fc 3cbcfc 0078f8 0000fc b8b8f8 6888fc 0058f8 0000bc d8b8f8 9878f8 6844fc 4428bc f8b8f8 f878f8 d800cc 940084 f8a4c0 f85898 e40058 a80020 f0d0b0 f87858 f83800 a81000 fce0a8 fca044 e45c10 881400 f8d878 f8b800 ac7c00 503000 d8f878 b8f818 00b800 007800 b8f8b8 58d854 00a800 006800 b8f8d8 58f898 00a844 005800 00fcfc 00e8d8 008888 004058"),
	"teletext": hexes("000000 ff0000 00ff00 ffff00 0000ff ff00ff 00ffff ffffff"),
	"apple2":   hexes("000000 6c2940 403578 d93cf0 135740 808080 2697f0 bfb4f8 404b07 d9680f 808080 eca8bf 26c30f bfca87 93d6bf ffffff"),
	"amber":    hexes("1a0d00 663d00 b36b00 ff9900 ffcc66"),
	"phosphor": hexes("001a00 006600 00b300 33ff33 99ff99"),
	"nord":     hexes("2e3440 3b4252 434c5e 4c566a d8dee9 e5e9f0 eceff4 8fbcbb 88c0d0 81a1c1 5e81ac bf616a d08770 ebcb8b a3be8c b48ead"),
	"dracula":  hexes("282a36 44475a f8f8f2 6272a4 8be9fd 50fa7b ffb86c ff79c6 bd93f9 ff5555 f1fa8c"),
	"gruvbox":  hexes("282828 cc241d 98971a d79921 458588 b16286 689d6a a89984 928374 fb4934 b8bb26 fabd2f 83a598 d3869b 8ec07c ebdbb2"),
}

// ParsePalette reads a palette name, a gradient, or a list of colours.
func ParsePalette(s string) ([]col.C, error) {
	if p, ok := Palettes[strings.ToLower(s)]; ok {
		return p, nil
	}
	g, err := col.ParseGradient(s)
	if err != nil {
		return nil, fmt.Errorf("unknown palette %q", s)
	}
	return g.Stops, nil
}

// Dithers lists the ways to hide a small palette.
var Dithers = []string{"none", "floyd", "atkinson", "sierra", "bayer", "noise"}

var kernels = map[string][][3]float64{ // dx, dy, share
	"floyd":    {{1, 0, 7. / 16}, {-1, 1, 3. / 16}, {0, 1, 5. / 16}, {1, 1, 1. / 16}},
	"atkinson": {{1, 0, 1. / 8}, {2, 0, 1. / 8}, {-1, 1, 1. / 8}, {0, 1, 1. / 8}, {1, 1, 1. / 8}, {0, 2, 1. / 8}},
	"sierra":   {{1, 0, 4. / 16}, {2, 0, 3. / 16}, {-2, 1, 1. / 16}, {-1, 1, 2. / 16}, {0, 1, 3. / 16}, {1, 1, 2. / 16}, {2, 1, 1. / 16}},
}

var bayer = [64]float64{0, 32, 8, 40, 2, 34, 10, 42, 48, 16, 56, 24, 50, 18, 58, 26, 12, 44, 4, 36, 14, 46, 6, 38, 60, 28, 52, 20, 62, 30, 54, 22,
	3, 35, 11, 43, 1, 33, 9, 41, 51, 19, 59, 27, 49, 17, 57, 25, 15, 47, 7, 39, 13, 45, 5, 37, 63, 31, 55, 23, 61, 29, 53, 21}

// pattern is the threshold offset (-0.5..0.5) of ordered dithering at a pixel.
func pattern(how string, x, y int) float64 {
	if how == "bayer" {
		return (bayer[y&7*8+x&7]+0.5)/64 - 0.5
	}
	v := 52.9829189 * math.Mod(0.06711056*float64(x)+0.00583715*float64(y), 1) // interleaved gradient noise
	return v - math.Floor(v) - 0.5
}

// spread walks the values in reading order, handing each to pick, which returns
// the error to pass on to the neighbours.
func spread(l []float64, w, h int, how string, pick func(i int, v float64) float64) {
	k := kernels[how]
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			v := l[i]
			if how == "bayer" || how == "noise" {
				v += pattern(how, x, y) * 0.9
			}
			e := pick(i, v)
			for _, n := range k {
				if nx, ny := x+int(n[0]), y+int(n[1]); nx >= 0 && nx < w && ny < h {
					l[ny*w+nx] += e * n[2]
				}
			}
		}
	}
}

// dither maps the picture onto a palette.
func dither(p *Picture, pal []col.C, how string) {
	type rgb [3]float64
	ps := make([]rgb, len(pal))
	for i, c := range pal {
		r, g, b := c.RGB()
		ps[i] = rgb{float64(r), float64(g), float64(b)}
	}
	v := make([]rgb, len(p.P))
	for i, c := range p.P {
		r, g, b := c.RGB()
		v[i] = rgb{float64(r), float64(g), float64(b)}
	}
	k := kernels[how]
	amp := 0.0
	if how == "bayer" || how == "noise" {
		amp = 220 / math.Cbrt(float64(len(pal)))
	}
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			i := y*p.W + x
			if !p.P[i].Ok() {
				continue
			}
			c := v[i]
			if amp > 0 {
				o := pattern(how, x, y) * amp
				c = rgb{c[0] + o, c[1] + o, c[2] + o}
			}
			best, at := math.Inf(1), 0
			for j, q := range ps {
				dr, dg, db := c[0]-q[0], c[1]-q[1], c[2]-q[2]
				if d := dr*dr*0.3 + dg*dg*0.59 + db*db*0.11; d < best {
					best, at = d, j
				}
			}
			p.P[i] = pal[at]
			for _, n := range k {
				if nx, ny := x+int(n[0]), y+int(n[1]); nx >= 0 && nx < p.W && ny < p.H {
					for j := range c {
						v[ny*p.W+nx][j] += (c[j] - ps[at][j]) * n[2]
					}
				}
			}
		}
	}
}
