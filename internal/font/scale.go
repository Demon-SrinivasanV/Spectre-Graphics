package font

import (
	"math"
	"strings"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
)

// Resize scales a character drawing. Whole-number enlargements redraw each
// character as a larger version of itself: diagonals stay diagonal, rules stay
// thin, blocks stay solid. Everything else goes through pixels.
func Resize(g *grid.Grid, s float64, mode raster.Mode) *grid.Grid {
	if s <= 0 || g.W == 0 || g.H == 0 {
		return g
	}
	k := math.Round(s)
	if mode == raster.Auto && s >= 1 && math.Abs(s-k) < 0.01 {
		if k == 1 {
			return g
		}
		return enlarge(g, int(k))
	}
	coloured := false
	for i := range g.C {
		if g.C[i].FG.Ok() || g.C[i].BG.Ok() {
			coloured = true
			break
		}
	}
	if coloured && (mode == raster.Auto || mode == raster.Half || mode == raster.Smooth) {
		return shrinkColour(g, s)
	}
	if mode == raster.Auto {
		mode = raster.Quad
		if s < 1 {
			mode = raster.Braille
		}
	}
	cw, ch := mode.Cell()
	m := Sketch(g, max(1, int(math.Round(float64(g.W)*s*float64(cw)))), max(1, int(math.Round(float64(g.H)*s*float64(ch)))), true)
	th := math.Max(0.10, math.Min(0.42, 0.11+0.22*(s-0.5)))
	top := uint8(0) // thin characters leave little ink per pixel
	for _, a := range m.A {
		top = max(top, a)
	}
	th = math.Max(0.004, math.Min(th, float64(top)/510))
	n := raster.Encode(m, mode, raster.Options{Threshold: uint8(th * 255)})
	word := map[int16][2]int16{}
	fg := map[int16]col.C{}
	for i := range g.C {
		if c := &g.C[i]; c.L != 0 {
			word[c.L] = [2]int16{c.W, c.N}
			if c.FG.Ok() {
				fg[c.L] = c.FG
			}
		}
	}
	for i := range n.C {
		if c := &n.C[i]; c.L != 0 {
			w := word[c.L]
			c.W, c.N, c.FG = w[0], w[1], fg[c.L]
		}
	}
	return n
}

// keepLines saves thin strokes in m, a smaller copy of from. They cover so little
// of a large pixel that they would vanish, so whatever runs through a pixel from
// one side to the other fills it.
func keepLines(from, m *raster.Mask) {
	for y := 0; y < m.H; y++ {
		y0 := y * from.H / m.H
		y1 := max(y0+1, (y+1)*from.H/m.H)
		for x := 0; x < m.W; x++ {
			x0 := x * from.W / m.W
			x1 := max(x0+1, (x+1)*from.W/m.W)
			through := false
			for v := y0; v < y1 && !through; v++ {
				u := x0
				for u < x1 && from.A[v*from.W+u] > 127 {
					u++
				}
				through = u == x1
			}
			for u := x0; u < x1 && !through; u++ {
				v := y0
				for v < y1 && from.A[v*from.W+u] > 127 {
					v++
				}
				through = v == y1
			}
			if through {
				m.A[y*m.W+x] = 255
			}
		}
	}
}

// strokes are the characters that line letters are made of, as lines from point
// to point in a cell 8 wide and 16 high. They reach the edges, so that neighbours
// join as they do in a terminal.
var strokes = map[rune][][4]float64{
	'_':  {{0, 14.5, 8, 14.5}},
	'|':  {{3.5, 0, 3.5, 16}},
	'/':  {{8, 0, 0, 16}},
	'\\': {{0, 0, 8, 16}},
	'(':  {{6, 0, 3, 5}, {3, 5, 3, 11}, {3, 11, 6, 16}},
	')':  {{2, 0, 5, 5}, {5, 5, 5, 11}, {5, 11, 2, 16}},
	'<':  {{7, 2, 1, 8}, {1, 8, 7, 14}},
	'>':  {{1, 2, 7, 8}, {7, 8, 1, 14}},
	'[':  {{6, 0.5, 3, 0.5}, {3, 0, 3, 16}, {3, 15.5, 6, 15.5}},
	']':  {{2, 0.5, 5, 0.5}, {5, 0, 5, 16}, {5, 15.5, 2, 15.5}},
	'-':  {{0, 8, 8, 8}},
	'~':  {{0, 7, 8, 7}},
	'=':  {{0, 5, 8, 5}, {0, 11, 8, 11}},
	'+':  {{0, 8, 8, 8}, {3.5, 4, 3.5, 12}},
	'\'': {{4, 0, 3.5, 5}},
	'`':  {{2, 0, 4, 5}},
	'"':  {{2, 0, 2, 5}, {5, 0, 5, 5}},
	'.':  {{3.5, 13, 3.5, 15}},
	',':  {{4, 13, 3, 16}},
	':':  {{3.5, 6, 3.5, 8}, {3.5, 13, 3.5, 15}},
	';':  {{3.5, 6, 3.5, 8}, {4, 13, 3, 16}},
	'^':  {{1, 6, 3.5, 1}, {3.5, 1, 6, 6}},
	'V':  {{0, 2, 3.5, 15}, {3.5, 15, 7, 2}},
	'v':  {{0, 7, 3.5, 15}, {3.5, 15, 7, 7}},
	'X':  {{0, 2, 7, 15}, {7, 2, 0, 15}},
	'x':  {{0, 7, 7, 15}, {7, 7, 0, 15}},
}

// solid are the characters that fonts fill areas with.
const solid = "#$@%&08BHMNQW"

// Sketch draws the canvas w×h pixels large. Lines are one pixel thick at any size.
// Everything else comes from the bundled bitmap font; with fill, characters that
// fonts use to fill areas become solid.
func Sketch(g *grid.Grid, w, h int, fill bool) *raster.Mask {
	if g.W == 0 || g.H == 0 {
		return raster.NewMask(w, h)
	}
	from := raster.NewMask(g.W*8, g.H*16)
	for i := range g.C {
		c := &g.C[i]
		if c.R <= ' ' || strokes[c.R] != nil {
			continue
		}
		b, _ := Bits(c.R)
		if fill && strings.ContainsRune(solid, c.R) {
			for j := range b {
				b[j] = 0xff00
			}
		}
		for j := 0; j < 16; j++ {
			for n := 0; n < 16; n++ {
				if b[j]>>(15-n)&1 != 0 {
					from.Plot(i%g.W*8+n, i/g.W*16+j, 255, c.L)
				}
			}
		}
	}
	m := from.Scale(w, h)
	keepLines(from, m)
	kx, ky := float64(m.W)/float64(g.W*8), float64(m.H)/float64(g.H*16)
	for i := range g.C {
		c := &g.C[i]
		for _, l := range strokes[c.R] {
			x, y := (float64(i%g.W*8)+l[0])*kx, (float64(i/g.W*16)+l[1])*ky
			dx, dy := (l[2]-l[0])*kx, (l[3]-l[1])*ky
			n := math.Max(1, math.Ceil(math.Max(math.Abs(dx), math.Abs(dy))-1e-9))
			for t := 0.5; t < n; t++ {
				m.Plot(int(x+dx*t/n), int(y+dy*t/n), 255, c.L)
			}
		}
	}
	return m
}

// shrinkColour resamples coloured cells into half blocks.
func shrinkColour(g *grid.Grid, s float64) *grid.Grid {
	return sample(g).blocks(max(1, int(math.Round(float64(g.W)*s))), max(1, int(math.Round(float64(g.H)*s))))
}

// Turn rotates coloured cells by a quarter and draws them with half blocks.
func Turn(g *grid.Grid, clockwise bool) *grid.Grid {
	s := sample(g)
	t := &shades{w: s.h, h: s.w, p: make([]px, len(s.p))}
	for y := 0; y < s.h; y++ {
		for x := 0; x < s.w; x++ {
			if clockwise {
				t.p[x*t.w+s.h-1-y] = s.p[y*s.w+x]
			} else {
				t.p[(s.w-1-x)*t.w+y] = s.p[y*s.w+x]
			}
		}
	}
	return t.blocks(max(1, g.H*2), max(1, (g.W+1)/2))
}

type px struct {
	r, g, b, a float32
	l, w, n    int16
}

// shades are the colours of a canvas, four across and eight down in every cell.
type shades struct {
	w, h int
	p    []px
}

func sample(g *grid.Grid) *shades {
	sw, sh := g.W*4, g.H*8
	ps := make([]px, sw*sh)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := &g.C[y*g.W+x]
			if c.Empty() {
				continue
			}
			var b [16]uint16
			if c.R > ' ' {
				b, _ = Bits(c.R)
			}
			for j := 0; j < 8; j++ {
				for i := 0; i < 4; i++ {
					n := 0
					for q := 0; q < 4; q++ {
						n += int(b[j*2+q/2] >> (15 - (i*2 + q%2)) & 1)
					}
					v, a := col.C(0), float32(1)
					fg := c.FG
					if !fg.Ok() {
						fg = col.Hex(0xc0c0c0)
					}
					if c.BG.Ok() {
						v = col.Lerp(c.BG, fg, float64(n)/4)
					} else {
						v, a = fg, float32(n)/4
					}
					r8, g8, b8 := v.RGB()
					ps[(y*8+j)*sw+x*4+i] = px{float32(r8) * a, float32(g8) * a, float32(b8) * a, a, c.L, c.W, c.N}
				}
			}
		}
	}
	return &shades{sw, sh, ps}
}

// blocks averages the samples into w×h cells with two pixels each.
func (s *shades) blocks(w, h int) *grid.Grid {
	sw, sh, ps := s.w, s.h, s.p
	out := grid.New(w, h)
	fx, fy := float64(sw)/float64(w), float64(sh)/float64(2*h)
	need, most := float32(0.33), float32(0)
	avg := func(x, y int) (col.C, px) {
		var t px
		n := float32(0)
		for sy := int(float64(y) * fy); sy < max(int(float64(y+1)*fy), int(float64(y)*fy)+1) && sy < sh; sy++ {
			for sx := int(float64(x) * fx); sx < max(int(float64(x+1)*fx), int(float64(x)*fx)+1) && sx < sw; sx++ {
				p := ps[sy*sw+sx]
				t.r, t.g, t.b, t.a = t.r+p.r, t.g+p.g, t.b+p.b, t.a+p.a
				if p.l != 0 {
					t.l, t.w, t.n = p.l, p.w, p.n
				}
				n++
			}
		}
		if n > 0 {
			most = max(most, t.a/n)
		}
		if n == 0 || t.a == 0 || t.a/n < need {
			return 0, t
		}
		return col.RGB(uint8(t.r/t.a), uint8(t.g/t.a), uint8(t.b/t.a)), t
	}
	for y := 0; y < 2*h; y++ { // art made of thin characters needs a lower bar
		for x := 0; x < w; x++ {
			avg(x, y)
		}
	}
	need = min(need, most/2)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			u, a := avg(x, 2*y)
			d, b := avg(x, 2*y+1)
			c := &out.C[y*w+x]
			switch {
			case u.Ok() && d.Ok():
				c.R, c.FG, c.BG = '▀', u, d
			case u.Ok():
				c.R, c.FG = '▀', u
			case d.Ok():
				c.R, c.FG = '▄', d
			default:
				continue
			}
			c.L, c.W, c.N = a.l, a.w, a.n
			if c.L == 0 {
				c.L, c.W, c.N = b.l, b.w, b.n
			}
		}
	}
	return out
}

func enlarge(g *grid.Grid, k int) *grid.Grid {
	out := grid.New(g.W*k, g.H*k)
	pats := map[rune][]rune{}
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := g.C[y*g.W+x]
			if c.R == 0 && !c.BG.Ok() && c.L == 0 {
				continue
			}
			p, ok := pats[c.R]
			if !ok {
				p = pattern(c.R, k)
				pats[c.R] = p
			}
			for j := 0; j < k; j++ {
				for i := 0; i < k; i++ {
					d := c
					d.R = p[j*k+i]
					out.C[(y*k+j)*out.W+x*k+i] = d
				}
			}
		}
	}
	return out
}

// Box-drawing characters as arms: up, down, left, right with weight 1 light,
// 2 heavy, 3 double. Order matches boxRunes.
const boxRunes = "─│┌┐└┘├┤┬┴┼━┃┏┓┗┛┣┫┳┻╋═║╔╗╚╝╠╣╦╩╬╒╓╕╖╘╙╛╜╞╟╡╢╤╥╧╨╪╫╭╮╯╰╴╵╶╷╸╹╺╻"

var boxArms = strings.Fields("0011 1100 0101 0110 1001 1010 1101 1110 0111 1011 1111 " +
	"0022 2200 0202 0220 2002 2020 2202 2220 0222 2022 2222 " +
	"0033 3300 0303 0330 3003 3030 3303 3330 0333 3033 3333 " +
	"0103 0301 0130 0310 1003 3001 1030 3010 1103 3301 1130 3310 0133 0311 1033 3011 1133 3311 " +
	"0101 0110 1010 1001 0010 1000 0001 0100 0020 2000 0002 0200")

// pattern gives the k×k block of characters that stands for r at k times its size.
func pattern(r rune, k int) []rune {
	p := make([]rune, k*k)
	set := func(x, y int, r rune) {
		if x >= 0 && y >= 0 && x < k && y < k {
			p[y*k+x] = r
		}
	}
	fill := func(r rune) {
		for i := range p {
			p[i] = r
		}
	}
	c := (k - 1) / 2
	h := k / 2
	switch {
	case r <= ' ':
		return p
	case r >= 0x2581 && r <= 0x2588: // lower n eighths
		n := int(r-0x2580) * k
		for y := k - 1; y >= 0; y-- {
			if v := min(8, n-8*(k-1-y)); v > 0 {
				for x := 0; x < k; x++ {
					set(x, y, rune(0x2580+v))
				}
			}
		}
		return p
	case r >= 0x2589 && r <= 0x258f: // left n eighths
		n := int(0x2590-r) * k
		for x := 0; x < k; x++ {
			if v := min(8, n-8*x); v > 0 {
				for y := 0; y < k; y++ {
					set(x, y, rune(0x2590-v))
				}
			}
		}
		return p
	case r >= 0x2591 && r <= 0x2593:
		fill(r)
		return p
	case r == '▔':
		for x := 0; x < k; x++ {
			set(x, 0, r)
		}
		return p
	case r == '▕':
		for y := 0; y < k; y++ {
			set(k-1, y, r)
		}
		return p
	case r == '▀' || r == '▐' || r >= 0x2596 && r <= 0x259f:
		q := strings.IndexRune(quadOrder, r)
		q = len([]rune(quadOrder[:max(q, 0)]))
		for y := 0; y < k; y++ {
			for x := 0; x < k; x++ {
				v := 0
				for b := 0; b < 4; b++ { // which source quadrant does each quarter fall in?
					sx, sy := (x*2+b%2)/k, (y*2+b/2)/k
					if q>>(sy*2+sx)&1 != 0 {
						v |= 1 << b
					}
				}
				if v != 0 {
					set(x, y, []rune(quadOrder)[v])
				}
			}
		}
		return p
	}
	if i := strings.IndexRune(boxRunes, r); i >= 0 {
		a := boxArms[len([]rune(boxRunes[:i]))]
		v, hz := " │┃║", " ─━═"
		for t := 0; t < k; t++ {
			if t < c && a[0] > '0' || t > c && a[1] > '0' {
				w := a[0]
				if t > c {
					w = a[1]
				}
				set(c, t, []rune(v)[w-'0'])
			}
			if t < c && a[2] > '0' || t > c && a[3] > '0' {
				w := a[2]
				if t > c {
					w = a[3]
				}
				set(t, c, []rune(hz)[w-'0'])
			}
		}
		set(c, c, r)
		return p
	}
	switch r {
	case '/', '╱':
		for i := 0; i < k; i++ {
			set(k-1-i, i, r)
		}
	case '\\', '╲':
		for i := 0; i < k; i++ {
			set(i, i, r)
		}
	case 'X', 'x', '╳':
		a, b := '\\', '/'
		if r == '╳' {
			a, b = '╲', '╱'
		}
		for i := 0; i < k; i++ {
			set(i, i, a)
			set(k-1-i, i, b)
		}
		if k%2 == 1 {
			set(c, c, r)
		}
	case '|', '!', '¦', '[', ']', 'I', 'l':
		x := c
		if r == ']' {
			x = k - 1 - c
		}
		for y := 0; y < k; y++ {
			set(x, y, r)
		}
	case '_':
		for x := 0; x < k; x++ {
			set(x, k-1, r)
		}
	case '-', '–', '—':
		for x := 0; x < k; x++ {
			if k%2 == 0 {
				set(x, h-1, '_') // the foot of the upper half is the exact middle
			} else {
				set(x, c, r)
			}
		}
	case '=', '~', '≈':
		for x := 0; x < k; x++ {
			set(x, c, r)
		}
	case '\'', '`', '´', '"', '°', '’', '‘':
		set(c, 0, r)
	case '.', ',':
		set(c, k-1, r)
	case ':', ';':
		set(c, max(0, k*2/5-(k+1)%2*0), '.')
		if k == 2 {
			p = make([]rune, 4)
			p[0] = '.'
		}
		if r == ';' {
			set(c, k-1, ',')
		} else {
			set(c, k-1, '.')
		}
	case '^':
		for y := 0; y < max(h, 1); y++ {
			set(h-1-y, y, '/')
			set((k+1)/2+y, y, '\\')
		}
		if k%2 == 1 {
			set(c, 0, '^')
			for y := 0; y < h; y++ {
				set(c-1-y, y+1, '/')
				set(c+1+y, y+1, '\\')
			}
		}
	case '(', '{', '<', ')', '}', '>':
		open := strings.ContainsRune("({<", r)
		a, b := '/', '\\'
		if !open {
			a, b = b, a
		}
		for y := 0; y < k; y++ {
			d := 0 // distance from the bulge
			if y < h {
				d = h - 1 - y + k%2
			} else if y >= k-h {
				d = y - (k - h) + k%2
			}
			if r != '<' && r != '>' && d > 1 {
				d = 1
			}
			ch := r
			if y < h {
				ch = a
			} else if y >= k-h {
				ch = b
			} else if r == '(' || r == ')' {
				ch = '|'
			}
			if open {
				set(d, y, ch)
			} else {
				set(k-1-d, y, ch)
			}
		}
	case 'V', 'v':
		for y := 0; y < max(h, 1); y++ {
			set(y, y, '\\')
			set(k-1-y, y, '/')
		}
		if k%2 == 1 {
			set(c, h, r)
		}
	case 'Y':
		for y := 0; y < h; y++ {
			set(y, y, '\\')
			set(k-1-y, y, '/')
		}
		for y := h; y < k; y++ {
			set(c, y, '|')
		}
	case '+':
		for i := 0; i < k; i++ {
			set(i, c, '-')
			set(c, i, '|')
		}
		set(c, c, '+')
	default:
		if grid.RuneWidth(r) == 2 {
			set(c, c, r)
			if c+1 < k {
				set(c+1, c, grid.Wide)
			}
			return p
		}
		fill(r)
	}
	return p
}

const quadOrder = " ▘▝▀▖▌▞▛▗▚▐▜▄▙▟█"
