package font

import (
	"math"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/raster"
)

// finishMask applies slant, turns pixels into cells and labels their words.
func finishMask(m *raster.Mask, mode raster.Mode, ls []Letter, o *Opts) *grid.Grid {
	cw, ch := mode.Cell()
	if o.Slant != 0 && m.H > 0 {
		lean := o.Slant * float64(cw) / float64(ch) // pixels sideways per pixel up
		extra := int(math.Ceil(math.Abs(lean) * float64(m.H-1)))
		n := raster.NewMask(m.W+extra, m.H)
		for y := 0; y < m.H; y++ {
			dx := int(math.Round(lean * float64(m.H-1-y)))
			if lean < 0 {
				dx += extra
			}
			copy(n.A[y*n.W+dx:], m.A[y*m.W:(y+1)*m.W])
			copy(n.O[y*n.W+dx:], m.O[y*m.W:(y+1)*m.W])
		}
		m = n
	}
	th := uint8(0)
	if o.Weight > 0 && o.Weight != 1 && mode != raster.Smooth {
		th = uint8(math.Max(20, math.Min(230, 112/o.Weight)))
	}
	g := raster.Encode(m, mode, raster.Options{Ink: o.Ink, Threshold: th})
	word := map[int16]int16{}
	for _, l := range ls {
		word[l.L] = l.W
	}
	for i := range g.C {
		if c := &g.C[i]; c.L != 0 {
			c.W = word[c.L]
		}
	}
	return g
}

// finishText applies slant and size to character-drawn fonts.
func finishText(g *grid.Grid, o *Opts) *grid.Grid {
	if o.Slant != 0 && g.H > 0 {
		extra := int(math.Ceil(math.Abs(o.Slant) * float64(g.H-1)))
		n := grid.New(g.W+extra, g.H)
		for y := 0; y < g.H; y++ {
			dx := int(math.Round(o.Slant * float64(g.H-1-y)))
			if o.Slant < 0 {
				dx += extra
			}
			copy(n.Row(y)[dx:], g.Row(y))
		}
		g = n
	}
	s := o.Scale
	if o.Rows > 0 && g.H > 0 {
		s = float64(o.Rows) / float64(g.H)
	}
	if s != 1 && s > 0 {
		g = Resize(g, s, o.Mode)
	}
	return g
}
