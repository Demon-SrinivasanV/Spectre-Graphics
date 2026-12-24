// Package grid is the canvas everything in Spectre Graphics draws on: a
// rectangle of coloured character cells that remember which letter, word and
// line they belong to, so colour and motion can be applied after layout.
package grid

import (
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
)

// Attr is a set of text attributes.
type Attr uint8

// Text attributes.
const (
	Bold Attr = 1 << iota
	Dim
	Italic
	Underline
	Blink
	Reverse
	Strike
)

// Wide marks the right half of a two-column character.
const Wide rune = -1

// Cell is one character position. R == 0 means nothing is there, so whatever
// lies beneath shows through.
type Cell struct {
	R       rune
	FG, BG  col.C
	A       Attr
	K1, K2  uint8 // ink coverage of the upper and lower half (smooth mode); 0,0 = solid
	L, W, N int16 // 1-based letter, word and line that drew the cell; 0 = none
}

// Empty reports whether the cell shows nothing at all.
func (c *Cell) Empty() bool { return (c.R == 0 || c.R == ' ') && !c.BG.Ok() }

// Grid is a W×H canvas.
type Grid struct {
	W, H int
	C    []Cell
}

// New returns an empty canvas.
func New(w, h int) *Grid {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	return &Grid{W: w, H: h, C: make([]Cell, w*h)}
}

// In reports whether x,y is on the canvas.
func (g *Grid) In(x, y int) bool { return x >= 0 && y >= 0 && x < g.W && y < g.H }

// At returns the cell at x,y, or nil when off the canvas.
func (g *Grid) At(x, y int) *Cell {
	if x < 0 || y < 0 || x >= g.W || y >= g.H {
		return nil
	}
	return &g.C[y*g.W+x]
}

// Row returns row y.
func (g *Grid) Row(y int) []Cell { return g.C[y*g.W : (y+1)*g.W] }

// Set places a character.
func (g *Grid) Set(x, y int, r rune, fg col.C) {
	if x >= 0 && y >= 0 && x < g.W && y < g.H {
		c := &g.C[y*g.W+x]
		c.R, c.FG = r, fg
	}
}

// SetBG colours a cell's background.
func (g *Grid) SetBG(x, y int, bg col.C) {
	if x >= 0 && y >= 0 && x < g.W && y < g.H {
		g.C[y*g.W+x].BG = bg
	}
}

// Put writes a string on one row and returns the column after it.
func (g *Grid) Put(x, y int, s string, fg col.C, a ...Attr) int {
	var at Attr
	for _, v := range a {
		at |= v
	}
	for _, r := range s {
		w := RuneWidth(r)
		if w == 0 {
			continue
		}
		if c := g.At(x, y); c != nil {
			c.R, c.FG, c.A = r, fg, at
			if w == 2 {
				if d := g.At(x+1, y); d != nil {
					d.R, d.FG, d.BG = Wide, fg, c.BG
				} else {
					c.R = ' '
				}
			}
		}
		x += w
	}
	return x
}

// Clear empties the canvas.
func (g *Grid) Clear() {
	for i := range g.C {
		g.C[i] = Cell{}
	}
}

// Fill sets every cell's background.
func (g *Grid) Fill(bg col.C) {
	for i := range g.C {
		g.C[i].BG = bg
	}
}

// Clone copies the canvas.
func (g *Grid) Clone() *Grid {
	n := &Grid{W: g.W, H: g.H, C: make([]Cell, len(g.C))}
	copy(n.C, g.C)
	return n
}

// Blit draws src with its top-left corner at x,y. Empty source cells are
// transparent; a source cell without a background keeps the one below.
func (g *Grid) Blit(src *Grid, x, y int) {
	for sy := 0; sy < src.H; sy++ {
		dy := y + sy
		if dy < 0 || dy >= g.H {
			continue
		}
		row := src.Row(sy)
		for sx := range row {
			c := &row[sx]
			if c.R == 0 && !c.BG.Ok() && c.L == 0 {
				continue
			}
			d := g.At(x+sx, dy)
			if d == nil {
				continue
			}
			if c.R == 0 && !c.BG.Ok() {
				if d.R == 0 && !d.BG.Ok() {
					d.L, d.W, d.N = c.L, c.W, c.N
				}
				continue
			}
			bg := c.BG
			if !bg.Ok() {
				bg = d.BG
			}
			*d = *c
			d.BG = bg
		}
	}
}

// Sub copies a rectangle; parts outside the canvas come back empty.
func (g *Grid) Sub(x, y, w, h int) *Grid {
	n := New(w, h)
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			if c := g.At(x+i, y+j); c != nil {
				n.C[j*w+i] = *c
			}
		}
	}
	return n
}

// Pad adds empty space around the canvas.
func (g *Grid) Pad(l, t, r, b int) *Grid {
	return g.Sub(-l, -t, g.W+l+r, g.H+t+b)
}

// Bounds returns the smallest rectangle holding everything visible.
func (g *Grid) Bounds() (x, y, w, h int) {
	x0, y0, x1, y1 := g.W, g.H, -1, -1
	for j := 0; j < g.H; j++ {
		row := g.Row(j)
		for i := range row {
			if !row[i].Empty() {
				if i < x0 {
					x0 = i
				}
				if i > x1 {
					x1 = i
				}
				if j < y0 {
					y0 = j
				}
				y1 = j
			}
		}
	}
	if x1 < 0 {
		return 0, 0, 0, 0
	}
	return x0, y0, x1 - x0 + 1, y1 - y0 + 1
}

// Trim crops to Bounds.
func (g *Grid) Trim() *Grid {
	x, y, w, h := g.Bounds()
	return g.Sub(x, y, w, h)
}

// TrimV drops empty rows at the top and bottom and empty columns at the right.
func (g *Grid) TrimV() *Grid {
	x, y, w, h := g.Bounds()
	return g.Sub(0, y, x+w, h)
}

// FromText builds a canvas from plain text; tabs advance to multiples of 8.
func FromText(s string) *Grid {
	lines := strings.Split(strings.ReplaceAll(strings.TrimRight(s, "\n"), "\r", ""), "\n")
	w := 0
	for i, l := range lines {
		if strings.IndexByte(l, '\t') >= 0 {
			var b strings.Builder
			n := 0
			for _, r := range l {
				if r == '\t' {
					for {
						b.WriteByte(' ')
						n++
						if n%8 == 0 {
							break
						}
					}
					continue
				}
				b.WriteRune(r)
				n += RuneWidth(r)
			}
			l = b.String()
			lines[i] = l
		}
		if n := StringWidth(l); n > w {
			w = n
		}
	}
	g := New(w, len(lines))
	for y, l := range lines {
		x := 0
		for _, r := range l {
			n := RuneWidth(r)
			if n == 0 {
				continue
			}
			if r != ' ' {
				c := g.At(x, y)
				c.R = r
				if n == 2 && x+1 < w {
					g.At(x+1, y).R = Wide
				}
			}
			x += n
		}
	}
	return g
}

// Stack places canvases under one another. align is 0 left, 1 centre, 2 right.
func Stack(gs []*Grid, gap, align int) *Grid {
	w, h := 0, 0
	for i, g := range gs {
		w = max(w, g.W)
		h += g.H
		if i > 0 {
			h += gap
		}
	}
	if h < 0 {
		h = 0
	}
	out := New(w, h)
	y := 0
	for _, g := range gs {
		out.Blit(g, (w-g.W)*align/2, y)
		y += g.H + gap
	}
	return out
}

// Beside places canvases next to one another, bottom-aligned when bottom is set.
func Beside(gs []*Grid, gap int, bottom bool) *Grid {
	w, h := 0, 0
	for i, g := range gs {
		h = max(h, g.H)
		w += g.W
		if i > 0 {
			w += gap
		}
	}
	out := New(w, h)
	x := 0
	for _, g := range gs {
		y := (h - g.H) / 2
		if bottom {
			y = h - g.H
		}
		out.Blit(g, x, y)
		x += g.W + gap
	}
	return out
}

// String renders the canvas as plain text with trailing blanks removed.
func (g *Grid) String() string {
	return string(Enc{Depth: col.Mono, NoAttr: true}.Append(nil, g))
}
