// Package paint colours finished canvases: it lays gradients over text and art
// in many patterns, per piece, letter, word or line, still or moving.
package paint

import (
	"math"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// Region says how often a gradient starts over.
type Region uint8

// Regions.
const (
	All Region = iota
	Letter
	Word
	Line
)

// ParseRegion reads a region name.
func ParseRegion(s string) (Region, bool) {
	switch s {
	case "", "all", "piece", "text", "whole":
		return All, true
	case "letter", "letters", "char", "l":
		return Letter, true
	case "word", "words", "w":
		return Word, true
	case "line", "lines":
		return Line, true
	}
	return All, false
}

// Paint describes how to colour a canvas.
type Paint struct {
	Fill   *col.Gradient // nil leaves colours alone
	Map    *Map          // nil means horizontal
	Per    Region
	Repeat float64 // times the gradient repeats across the region; 0 = once
	Shift  float64 // fixed offset along the gradient, 0..1
	Angle  float64 // degrees, for the angle map
	Speed  float64 // gradient lengths per second; negative runs backwards
	Fine   bool    // colour the top and bottom halves of solid blocks separately
	Tint   bool    // recolour cells that already have colours, keeping their shading

	Back    *col.Gradient // background gradient, nil for none
	BackMap *Map
	BackAll bool  // fill gaps too, not just behind the ink
	Base    col.C // what soft edges fade into; unset = black
	Attr    grid.Attr

	Over map[int16]*Mark // overrides for single letters
}

// Mark overrides the look of one letter.
type Mark struct {
	Fill *col.Gradient
	Back col.C
	Attr grid.Attr
	Font font.Font
	A, B int16 // first and last letter of the marked stretch
}

type box struct{ x0, y0, x1, y1 int }

func (b *box) add(x, y int) {
	b.x0, b.y0, b.x1, b.y1 = min(b.x0, x), min(b.y0, y), max(b.x1, x), max(b.y1, y)
}

// Apply colours g in place for time t (seconds).
func (p *Paint) Apply(g *grid.Grid, t float64) {
	if p.Fill == nil && p.Back == nil && p.Attr == 0 && len(p.Over) == 0 {
		p.settle(g)
		return
	}
	var letters, words, lines, marks map[int16]*box
	whole := &box{g.W, g.H, -1, -1}
	grow := func(m map[int16]*box, k int16, x, y int) {
		b := m[k]
		if b == nil {
			b = &box{g.W, g.H, -1, -1}
			m[k] = b
		}
		b.add(x, y)
	}
	if p.Per == Letter {
		letters = map[int16]*box{}
	}
	if p.Per == Word {
		words = map[int16]*box{}
	}
	if p.Per == Line {
		lines = map[int16]*box{}
	}
	if len(p.Over) > 0 {
		marks = map[int16]*box{}
	}
	top := 0.0
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := &g.C[y*g.W+x]
			if c.Empty() {
				continue
			}
			whole.add(x, y)
			switch p.Per {
			case Letter:
				grow(letters, c.L, x, y)
			case Word:
				grow(words, c.W, x, y)
			case Line:
				grow(lines, c.N, x, y)
			}
			if m := p.Over[c.L]; m != nil {
				grow(marks, m.A, x, y)
			}
			if p.Tint {
				if c.FG.Ok() && c.R > ' ' {
					top = math.Max(top, c.FG.Lum())
				}
				if c.BG.Ok() {
					top = math.Max(top, c.BG.Lum())
				}
			}
		}
	}
	mp := p.Map
	if mp == nil {
		mp = &Maps[0]
	}
	bm := p.BackMap
	if bm == nil {
		bm = &Maps[0]
	}
	rep := p.Repeat
	if rep == 0 {
		rep = 1
	}
	var dist []uint8
	if mp.Name == "bevel" {
		dist = edges(g)
	}
	pt := Point{T: t, A: p.Angle * math.Pi / 180}
	place := func(b *box, x int, y float64) {
		if b == nil || b.x1 < b.x0 {
			b = &box{0, 0, g.W - 1, g.H - 1}
		}
		pt.W, pt.H = float64(b.x1-b.x0+1), float64(b.y1-b.y0+1)
		pt.X, pt.Y = (float64(x-b.x0)+0.5)/pt.W, (y-float64(b.y0))/pt.H
		if pt.W > 1 {
			pt.X = float64(x-b.x0) / (pt.W - 1)
		}
	}
	read := func(gr *col.Gradient, m *Map) col.C {
		u := m.F(&pt)
		if m.Steps {
			if n := len(gr.Stops); gr.Group != "custom" && !gr.Hard && n > 1 && (m.Name == "letter" || m.Name == "word" || m.Name == "line") {
				// A named blend spreads evenly over the letters it colours.
				return gr.At(u*0.618/float64(n)*1.7*rep + p.Shift - t*p.Speed)
			}
			return gr.Pick(int(math.Floor(u*rep + p.Shift*float64(len(gr.Stops)) - t*p.Speed*float64(len(gr.Stops)))))
		}
		u = u*rep + p.Shift - t*p.Speed
		return gr.At(u)
	}
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := &g.C[y*g.W+x]
			empty := c.Empty()
			if empty && !(p.Back != nil && p.BackAll) {
				continue
			}
			b := whole
			switch p.Per {
			case Letter:
				b = letters[c.L]
			case Word:
				b = words[c.W]
			case Line:
				b = lines[c.N]
			}
			fill, back := p.Fill, col.C(0)
			if m := p.Over[c.L]; m != nil && c.L != 0 {
				if m.Fill != nil {
					fill = m.Fill
					b = marks[m.A]
				}
				back = m.Back
				c.A |= m.Attr
			}
			pt.CX, pt.CY = x, y
			pt.L, pt.D, pt.N = max(0, int(c.L)-1), max(0, int(c.W)-1), max(0, int(c.N)-1)
			if dist != nil {
				pt.Edge = float64(dist[y*g.W+x])
			}
			if fill != nil && !empty {
				pt.Ink = Density(c.R)
				own := c.FG.Ok() || c.BG.Ok()
				switch {
				case own && !p.Tint && fill == p.Fill:
				case own:
					place(b, x, float64(y)+0.5)
					v := read(fill, mp)
					if c.FG.Ok() {
						c.FG = shade(v, c.FG, top)
					}
					if c.BG.Ok() {
						c.BG = shade(v, c.BG, top)
					}
				case c.K1|c.K2 != 0:
				case p.Fine && c.R == '█':
					place(b, x, float64(y)+0.25)
					u := read(fill, mp)
					place(b, x, float64(y)+0.75)
					if d := read(fill, mp); d != u {
						c.R, c.FG, c.BG = '▀', u, d
					} else {
						c.FG = u
					}
				case p.Fine && (c.R == '▀' || c.R == '▄'):
					q := 0.25
					if c.R == '▄' {
						q = 0.75
					}
					place(b, x, float64(y)+q)
					c.FG = read(fill, mp)
				default:
					place(b, x, float64(y)+0.5)
					c.FG = read(fill, mp)
				}
				if c.K1|c.K2 != 0 {
					place(b, x, float64(y)+0.25)
					u := read(fill, mp)
					place(b, x, float64(y)+0.75)
					p.soft(c, u, read(fill, mp))
				}
			}
			if !empty {
				c.A |= p.Attr
			}
			if back.Ok() {
				c.BG = back
			} else if p.Back != nil && !c.BG.Ok() {
				place(whole, x, float64(y)+0.5)
				if p.BackAll {
					place(&box{0, 0, g.W - 1, g.H - 1}, x, float64(y)+0.5)
				}
				c.BG = read(p.Back, bm)
			}
		}
	}
	p.settle(g)
}

// soft turns the coverage of a smooth-edged cell into two blended half blocks.
func (p *Paint) soft(c *grid.Cell, u, d col.C) {
	base := p.Base
	if c.BG.Ok() {
		base = c.BG
	} else if !base.Ok() {
		base = col.RGB(0, 0, 0)
	}
	a, b := float64(c.K1)/255, float64(c.K2)/255
	c.K1, c.K2 = 0, 0
	switch {
	case a > 0.97 && b > 0.97 && u == d:
		c.R, c.FG = '█', u
	case b < 0.02:
		c.R, c.FG = '▀', col.Lerp(base, u, a)
	case a < 0.02:
		c.R, c.FG = '▄', col.Lerp(base, d, b)
	default:
		c.R, c.FG, c.BG = '▀', col.Lerp(base, u, a), col.Lerp(base, d, b)
	}
}

// settle resolves smooth-edged cells nobody painted, in plain light grey.
func (p *Paint) settle(g *grid.Grid) {
	for i := range g.C {
		if c := &g.C[i]; c.K1|c.K2 != 0 {
			v := c.FG
			if !v.Ok() {
				v = col.Hex(0xe6e6e6)
			}
			p.soft(c, v, v)
		}
	}
}

// shade recolours old with v but keeps how light it was relative to the
// brightest colour of the piece.
func shade(v, old col.C, top float64) col.C {
	if top <= 0 {
		return v
	}
	l := old.Lum() / top
	if l > 0.93 {
		return v
	}
	return v.WithLum(v.Lum() * l)
}

// edges measures how many steps each inked cell is from the nearest gap.
func edges(g *grid.Grid) []uint8 {
	d := make([]uint8, len(g.C))
	at := func(x, y int) uint8 {
		if x < 0 || y < 0 || x >= g.W || y >= g.H {
			return 0
		}
		return d[y*g.W+x]
	}
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			if c := &g.C[y*g.W+x]; !c.Empty() {
				d[y*g.W+x] = min(min(at(x-1, y), at(x, y-1)), 250) + 1
			}
		}
	}
	for y := g.H - 1; y >= 0; y-- {
		for x := g.W - 1; x >= 0; x-- {
			if i := y*g.W + x; d[i] > 0 {
				d[i] = min(d[i], min(at(x+1, y), at(x, y+1))+1)
			}
		}
	}
	return d
}

// Density estimates how much of its cell a character fills, 0..1.
func Density(r rune) float64 {
	switch {
	case r <= ' ':
		return 0
	case r < 127:
		return float64(asciiInk[r-32]) / 99
	case r == '█':
		return 1
	case r >= 0x2581 && r <= 0x2587:
		return float64(r-0x2580) / 8
	case r >= '░' && r <= '▓':
		return float64(r-'░'+1) / 4
	case r > 0x2800 && r <= 0x28ff:
		n := 0
		for v := r - 0x2800; v != 0; v &= v - 1 {
			n++
		}
		return float64(n) / 8
	}
	return 0.5
}

// asciiInk is the share of lit pixels in each printable ASCII character,
// scaled so the densest is 99.
var asciiInk = func() (o [95]uint8) {
	order := " `.'-,_:^\";~!/\\()|<>+=r*{}?Lcv[]JTtYi1jlxz7sfCuFVn3a5IeokhS2ypbdqgEZXPUKGRDOA4H0m6w9N#%8$&BWQM@"
	for i, r := range order {
		o[r-32] = uint8(i * 99 / (len(order) - 1))
	}
	return
}()
