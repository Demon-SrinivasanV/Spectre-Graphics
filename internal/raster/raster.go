// Package raster turns pixel coverage into character cells. It knows every
// block-mosaic family Unicode offers, from half blocks to octants and braille,
// plus shape-matched ASCII and box-drawing contours.
package raster

import (
	"fmt"
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// Mode is a way of drawing pixels with characters.
type Mode uint8

// Drawing modes.
const (
	Auto Mode = iota
	Half
	Smooth
	Quad
	Sextant
	Octant
	Braille
	Full
	Shade
	ASCII
	Ink
	Contour
	Rounded
	Heavy
	Double
	nModes
)

type modeInfo struct {
	name, about string
	cw, ch      int // pixels per cell
}

var modes = [nModes]modeInfo{
	{"auto", "pick the best fit for the size", 1, 2},
	{"half", "half blocks ▀▄█, square pixels", 1, 2},
	{"smooth", "anti-aliased half blocks (needs colour)", 1, 2},
	{"quad", "quadrant blocks ▖▚▟, 2×2 per cell", 2, 2},
	{"sextant", "sextant blocks 🬓🬦, 2×3 per cell (Unicode 13)", 2, 3},
	{"octant", "octant blocks, 2×4 per cell (Unicode 16)", 2, 4},
	{"braille", "braille dots ⣿⡇, 2×4 per cell", 2, 4},
	{"full", "whole cells █", 1, 1},
	{"shade", "density shades ░▒▓█", 2, 4},
	{"ascii", "ASCII characters matched by shape", 4, 8},
	{"ink", "whole cells filled with your own characters", 1, 1},
	{"contour", "outlines ┌─┐│", 1, 1},
	{"rounded", "outlines with soft corners ╭─╮│", 1, 1},
	{"heavy", "thick outlines ┏━┓┃", 1, 1},
	{"double", "double outlines ╔═╗║", 1, 1},
}

func (m Mode) String() string { return modes[m].name }

// About describes the mode in a few words.
func (m Mode) About() string { return modes[m].about }

// Cell returns how many pixels one character cell covers.
func (m Mode) Cell() (w, h int) { return modes[m].cw, modes[m].ch }

// Modes lists every mode.
func Modes() []Mode {
	o := make([]Mode, nModes)
	for i := range o {
		o[i] = Mode(i)
	}
	return o
}

// ParseMode reads a mode name.
func ParseMode(s string) (Mode, error) {
	s = strings.ToLower(s)
	for i, m := range modes {
		if m.name == s {
			return Mode(i), nil
		}
	}
	switch s {
	case "block", "blocks", "halfblock":
		return Half, nil
	case "sextants":
		return Sextant, nil
	case "octants":
		return Octant, nil
	case "dots":
		return Braille, nil
	case "outline", "box":
		return Contour, nil
	case "aa", "antialias":
		return Smooth, nil
	}
	return 0, fmt.Errorf("unknown drawing mode %q (try half, smooth, quad, sextant, octant, braille, full, shade, ascii, ink, contour, rounded, heavy or double)", s)
}

// Mask is a field of ink coverage. O records which letter owns each pixel.
type Mask struct {
	W, H int
	A    []uint8
	O    []int16
}

// NewMask returns a blank mask.
func NewMask(w, h int) *Mask {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return &Mask{W: w, H: h, A: make([]uint8, w*h), O: make([]int16, w*h)}
}

// Plot adds coverage, keeping the strongest value.
func (m *Mask) Plot(x, y int, a uint8, owner int16) {
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return
	}
	i := y*m.W + x
	if a >= m.A[i] {
		m.A[i], m.O[i] = a, owner
	}
}

func (m *Mask) at(x, y int) uint8 {
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return 0
	}
	return m.A[y*m.W+x]
}

// Scale resamples to w×h by area averaging, so thin strokes survive.
func (m *Mask) Scale(w, h int) *Mask {
	if w == m.W && h == m.H {
		return m
	}
	n := NewMask(w, h)
	if m.W == 0 || m.H == 0 {
		return n
	}
	fx, fy := float64(m.W)/float64(w), float64(m.H)/float64(h)
	for y := 0; y < h; y++ {
		y0, y1 := float64(y)*fy, float64(y+1)*fy
		for x := 0; x < w; x++ {
			x0, x1 := float64(x)*fx, float64(x+1)*fx
			sum, area := 0.0, 0.0
			var own int16
			var best float64
			for sy := int(y0); sy < m.H && float64(sy) < y1-1e-9; sy++ {
				hy := min(y1, float64(sy+1)) - max(y0, float64(sy))
				for sx := int(x0); sx < m.W && float64(sx) < x1-1e-9; sx++ {
					hx := min(x1, float64(sx+1)) - max(x0, float64(sx))
					i := sy*m.W + sx
					v := float64(m.A[i]) * hx * hy
					sum += v
					area += hx * hy
					if v > best {
						best, own = v, m.O[i]
					}
				}
			}
			if area > 0 {
				n.A[y*w+x], n.O[y*w+x] = uint8(sum/area+0.5), own
			}
		}
	}
	return n
}

var quad = [16]rune{' ', '▘', '▝', '▀', '▖', '▌', '▞', '▛', '▗', '▚', '▐', '▜', '▄', '▙', '▟', '█'}

// SextantRune returns the character for a 6-bit pattern (bit n = sextant n+1).
func SextantRune(v int) rune {
	switch v {
	case 0:
		return ' '
	case 21:
		return '▌'
	case 42:
		return '▐'
	case 63:
		return '█'
	}
	r := 0x1FB00 + v - 1
	if v > 21 {
		r--
	}
	if v > 42 {
		r--
	}
	return rune(r)
}

var octants [256]rune

func init() {
	// Patterns that already had a character before Unicode 16 keep it.
	for v, r := range map[int]rune{
		0: ' ', 1: 0x1CEA8, 2: 0x1CEAB, 3: 0x1FB82, 5: '▘', 10: '▝', 15: '▀', 20: 0x1FBE6, 40: 0x1FBE7, 63: 0x1FB85,
		64: 0x1CEA3, 80: '▖', 85: '▌', 90: '▞', 95: '▛', 128: 0x1CEA0, 160: '▗', 165: '▚', 170: '▐', 175: '▜',
		192: '▂', 240: '▄', 245: '▙', 250: '▟', 252: '▆', 255: '█',
	} {
		octants[v] = r
	}
	n := rune(0x1CD00)
	for v := range octants {
		if octants[v] == 0 {
			octants[v] = n
			n++
		}
	}
}

// OctantRune returns the character for an 8-bit pattern (bit n = octant n+1).
func OctantRune(v int) rune { return octants[v&255] }

var brailleBit = [8]int{0, 3, 1, 4, 2, 5, 6, 7} // row-major 2×4 → braille dot bits

// BrailleRune converts the same row-major 8-bit pattern to braille.
func BrailleRune(v int) rune {
	if v == 0 {
		return ' '
	}
	b := 0
	for i := 0; i < 8; i++ {
		if v>>i&1 != 0 {
			b |= 1 << brailleBit[i]
		}
	}
	return rune(0x2800 + b)
}

// Shapes supplies the 4×8 coverage of each printable ASCII character for the
// ascii mode. The font package installs it.
var Shapes func() *[95][32]uint8

// Options tunes Encode.
type Options struct {
	Threshold uint8  // coverage that counts as ink; 0 = 112
	Ink       string // characters for the ink mode, used in turn
	Phase     int    // starting offset into Ink
}

// Encode draws the mask with characters.
func Encode(m *Mask, mode Mode, o Options) *grid.Grid {
	if mode == Auto {
		mode = Half
	}
	th := o.Threshold
	if th == 0 {
		th = 112
	}
	if mode >= Contour {
		return contour(m, mode, th)
	}
	cw, ch := mode.Cell()
	g := grid.New((m.W+cw-1)/cw, (m.H+ch-1)/ch)
	ink := []rune(o.Ink)
	if len(ink) == 0 {
		ink = []rune{'#'}
	}
	var sh *[95][32]uint8
	if mode == ASCII && Shapes != nil {
		sh = Shapes()
	}
	n := cw * ch
	var v [32]uint8
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			bits, sum := 0, 0
			var own int16
			var most uint8
			for i := 0; i < n; i++ {
				px, py := x*cw+i%cw, y*ch+i/cw
				a := m.at(px, py)
				v[i] = a
				sum += int(a)
				if a >= th {
					bits |= 1 << i
				}
				if a > most {
					most, own = a, m.O[py*m.W+px]
				}
			}
			c := &g.C[y*g.W+x]
			switch mode {
			case Half:
				c.R = [4]rune{' ', '▀', '▄', '█'}[bits]
			case Smooth:
				if v[0] > 20 || v[1] > 20 {
					c.R, c.K1, c.K2 = '▀', max(v[0], 1), v[1]
				}
			case Quad:
				c.R = quad[bits]
			case Sextant:
				c.R = SextantRune(bits)
			case Octant:
				c.R = octants[bits]
			case Braille:
				c.R = BrailleRune(bits)
			case Full:
				if bits != 0 {
					c.R = '█'
				}
			case Shade:
				c.R = []rune(" ░▒▓█")[min(4, (sum/n+32)/56)]
			case ASCII:
				c.R = match(sh, v[:n], sum)
			case Ink:
				if bits != 0 {
					c.R = ink[(o.Phase+y*g.W+x)%len(ink)]
				}
			}
			if c.R == ' ' {
				c.R = 0
			}
			if c.R != 0 {
				c.L = own
			}
		}
	}
	return g
}

// match finds the ASCII character whose shape is closest to v.
func match(sh *[95][32]uint8, v []uint8, sum int) rune {
	if sum < 32*14 {
		return ' '
	}
	if sum > 32*225 {
		return '#'
	}
	best, bd := ' ', 1<<30
	for i := range sh {
		s := &sh[i]
		d := 0
		for k, a := range v {
			e := int(a) - int(s[k])
			if e < 0 {
				e = -e
			}
			d += e
			if d >= bd {
				break
			}
		}
		if d < bd {
			best, bd = rune(32+i), d
		}
	}
	return best
}

// Line sets indexed by arms: 1 up, 2 down, 4 left, 8 right.
var lineSets = map[Mode]string{
	Contour: " ││││┘┐┤│└┌├─┴┬┼",
	Rounded: " ││││╯╮┤│╰╭├─┴┬┼",
	Heavy:   " ┃┃┃┃┛┓┫┃┗┏┣━┻┳╋",
	Double:  " ║║║║╝╗╣║╚╔╠═╩╦╬",
}

func contour(m *Mask, mode Mode, th uint8) *grid.Grid {
	set := []rune(lineSets[mode])
	horiz := set[12]
	g := grid.New(m.W+1, m.H+1)
	on := func(x, y int) bool { return m.at(x, y) >= th }
	for y := 0; y <= m.H; y++ {
		for x := 0; x <= m.W; x++ {
			a, b, c, d := on(x-1, y-1), on(x, y-1), on(x-1, y), on(x, y)
			v := 0
			if a != b {
				v |= 1
			}
			if c != d {
				v |= 2
			}
			if a != c {
				v |= 4
			}
			if b != d {
				v |= 8
			}
			if v == 0 {
				continue
			}
			r := set[v]
			if v == 4 || v == 8 {
				r = horiz
			}
			cell := &g.C[y*g.W+x]
			cell.R = r
			for _, p := range [4][2]int{{x, y}, {x - 1, y}, {x, y - 1}, {x - 1, y - 1}} {
				if on(p[0], p[1]) {
					cell.L = m.O[p[1]*m.W+p[0]]
					break
				}
			}
		}
	}
	return g
}
