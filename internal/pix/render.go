// Package pix moves between pictures and characters: it draws canvases as
// images and animations, and turns images into terminal art.
package pix

import (
	"image"
	"image/color"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// Look sets the appearance of an exported picture.
type Look struct {
	Scale  int   // pixels per font pixel
	Pad    int   // margin in font pixels
	FG, BG col.C // default text and background colours
	Clear  bool  // transparent background
	Round  int   // radius of the corners, where the format can
	Rough  int   // how far a blending colour may be off, 1-255; 0 is too little to see
}

// CellW and CellH are the size of one character in font pixels.
const (
	CellW = 8
	CellH = 16
)

// Size returns the pixel size of a w×h canvas.
func (k Look) Size(w, h int) (int, int) {
	s := max(1, k.Scale)
	return (w*CellW + 2*k.Pad) * s, (h*CellH + 2*k.Pad) * s
}

// Each calls set for every rectangle of solid colour the canvas is made of, in
// font pixels. Characters come from the bundled bitmap fonts, except for blocks
// and shades, which are exact.
func (k Look) Each(g *grid.Grid, set func(x, y, w, h int, c col.C)) {
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := &g.C[y*g.W+x]
			if c.R == grid.Wide {
				continue
			}
			fg, bg := c.FG, c.BG
			if !fg.Ok() {
				fg = k.FG
			}
			if c.A&grid.Reverse != 0 {
				if !bg.Ok() {
					bg = k.BG
				}
				fg, bg = bg, fg
			}
			if c.A&grid.Dim != 0 {
				fg = col.Lerp(k.BG, fg, 0.55)
			}
			w := CellW
			if x+1 < g.W && g.C[y*g.W+x+1].R == grid.Wide {
				w = 2 * CellW
			}
			px, py := x*CellW+k.Pad, y*CellH+k.Pad
			if bg.Ok() {
				set(px, py, w, CellH, bg)
			}
			if c.A&grid.Underline != 0 {
				set(px, py+14, w, 1, fg)
			}
			if c.A&grid.Strike != 0 {
				set(px, py+8, w, 1, fg)
			}
			if c.R <= ' ' {
				continue
			}
			if c.R >= '░' && c.R <= '▓' {
				under := bg
				if !under.Ok() {
					under = k.BG
				}
				set(px, py, w, CellH, col.Lerp(under, fg, float64(c.R-'░'+1)*0.25))
				continue
			}
			b, big := font.Bits(c.R)
			for j := 0; j < CellH; j++ {
				row := b[j]
				if big && w == CellW { // a wide picture for a narrow cell
					n := uint16(0)
					for i := 0; i < CellW; i++ {
						if row>>(14-2*i)&3 != 0 {
							n |= 1 << (15 - i)
						}
					}
					row = n
				}
				if c.A&grid.Bold != 0 && c.R < 0x2500 {
					row |= row >> 1 // the way hardware terminals embolden
				}
				dx := 0
				if c.A&grid.Italic != 0 {
					dx = (CellH-j)/5 - 1
				}
				for i := 0; i < w; i++ {
					if row>>(15-i)&1 == 0 {
						continue
					}
					n := i + 1
					for n < w && row>>(15-n)&1 != 0 {
						n++
					}
					set(px+i+dx, py+j, n-i, 1, fg)
					i = n
				}
			}
		}
	}
}

// Image draws the canvas.
func (k Look) Image(g *grid.Grid) *image.NRGBA {
	s := max(1, k.Scale)
	w, h := k.Size(g.W, g.H)
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	fill := func(x0, y0, x1, y1 int, c col.C) {
		x0, y0, x1, y1 = max(x0, 0), max(y0, 0), min(x1, w), min(y1, h)
		if x0 >= x1 {
			return
		}
		r, gg, b := c.RGB()
		for y := y0; y < y1; y++ {
			p := im.Pix[y*im.Stride+x0*4 : y*im.Stride+x1*4]
			for i := 0; i < len(p); i += 4 {
				p[i], p[i+1], p[i+2], p[i+3] = r, gg, b, 255
			}
		}
	}
	if !k.Clear {
		fill(0, 0, w, h, k.BG)
	}
	k.Each(g, func(x, y, w, h int, c col.C) { fill(x*s, y*s, (x+w)*s, (y+h)*s, c) })
	return im
}

func rgba(c col.C) color.NRGBA {
	r, g, b := c.RGB()
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}
