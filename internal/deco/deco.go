// Package deco adds depth and ornament to finished canvases: shadows, extruded
// sides, outlines, frames, reflections, flips, turns, ripples and glows.
package deco

import (
	"math"
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/raster"
)

// tone is the colour a cell reads as, for making darker copies of it.
func tone(c *grid.Cell) col.C {
	if c.FG.Ok() && c.R > ' ' {
		return c.FG
	}
	if c.BG.Ok() {
		return c.BG
	}
	return col.Hex(0xb0b0b0)
}

// Shadow drops a shadow dx columns and dy rows away. ch is the character to
// draw it with; 0 repeats the piece itself in a darker tone. An unset colour
// takes a dark version of whatever casts the shadow.
func Shadow(g *grid.Grid, dx, dy int, ch rune, c col.C) *grid.Grid {
	l, t := max(0, -dx), max(0, -dy)
	out := grid.New(g.W+abs(dx), g.H+abs(dy))
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			s := g.C[y*g.W+x]
			if s.Empty() {
				continue
			}
			v := c
			if !v.Ok() {
				v = tone(&s).Scale(0.32)
			}
			d := out.At(x+l+dx, y+t+dy)
			if ch != 0 {
				*d = grid.Cell{R: ch, FG: v}
			} else {
				s.FG = v
				if s.BG.Ok() {
					s.BG = v.Scale(0.7)
				}
				*d = s
			}
		}
	}
	over(out, g, l, t)
	return out
}

// over draws g on top of out, treating blank cells as see-through.
func over(out, g *grid.Grid, ox, oy int) {
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			if c := g.C[y*g.W+x]; !c.Empty() || c.R == grid.Wide {
				if d := out.At(x+ox, y+oy); d != nil {
					if !c.BG.Ok() && d.BG.Ok() {
						c.BG = d.BG
					}
					*d = c
				}
			}
		}
	}
}

// Extrude gives letters solid sides, depth steps deep in direction (dx, dy),
// fading from half brightness into the dark.
func Extrude(g *grid.Grid, depth, dx, dy int, c col.C) *grid.Grid {
	l, t := max(0, -dx)*depth, max(0, -dy)*depth
	out := grid.New(g.W+abs(dx)*depth, g.H+abs(dy)*depth)
	for k := depth; k >= 1; k-- {
		f := 0.62 - 0.42*float64(k)/float64(depth+1)
		for y := 0; y < g.H; y++ {
			for x := 0; x < g.W; x++ {
				s := g.C[y*g.W+x]
				if s.Empty() {
					continue
				}
				v := c
				if !v.Ok() {
					v = tone(&s)
				}
				r := s.R
				if s.BG.Ok() || strings.ContainsRune("▀▄▌▐", r) && k < depth {
					r = '█'
				}
				out.C[(y+t+dy*k)*out.W+x+l+dx*k] = grid.Cell{R: r, FG: v.Scale(f), L: s.L, W: s.W, N: s.N}
			}
		}
	}
	over(out, g, l, t)
	return out
}

// Outline draws a line around every shape. style is a set of box characters
// from Boxes, usually "single", "rounded", "heavy" or "double".
func Outline(g *grid.Grid, style string, c col.C) *grid.Grid { return outline(g, style, c, 0.6) }

// outline takes the colour of the line from the ink next to it, at a share of
// its brightness, unless there is a colour for all of it.
func outline(g *grid.Grid, style string, c col.C, share float64) *grid.Grid {
	in := g.Pad(1, 1, 1, 1)
	ink := func(x, y int) bool { return in.In(x, y) && !in.C[y*in.W+x].Empty() }
	near := func(x, y int) (o [8]bool, any bool) {
		for i, d := range around {
			o[i] = ink(x+d[0], y+d[1])
			any = any || o[i]
		}
		return
	}
	b := Boxes[style]
	if b.Name == "" {
		b = Boxes["rounded"]
	}
	line := func(x, y int) bool {
		if !in.In(x, y) || ink(x, y) {
			return false
		}
		_, any := near(x, y)
		return any
	}
	// Two outline cells join only when they run along the same piece of ink.
	joined := func(x, y, dx, dy int) bool {
		if !line(x+dx, y+dy) {
			return false
		}
		for s := -1; s <= 1; s += 2 {
			px, py := dy*s, dx*s
			if ink(x+px, y+py) || ink(x+dx+px, y+dy+py) {
				return true
			}
		}
		return false
	}
	out := in.Clone()
	for y := 0; y < in.H; y++ {
		for x := 0; x < in.W; x++ {
			if !line(x, y) {
				continue
			}
			v := 0
			for i, d := range [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
				if joined(x, y, d[0], d[1]) {
					v |= 1 << i
				}
			}
			if v == 0 {
				continue
			}
			var own *grid.Cell
			for _, d := range around {
				if ink(x+d[0], y+d[1]) {
					own = in.At(x+d[0], y+d[1])
					break
				}
			}
			cc := c
			if !cc.Ok() {
				cc = tone(own).Scale(share)
			}
			out.C[y*out.W+x] = grid.Cell{R: b.join(v), FG: cc, L: own.L, W: own.W, N: own.N}
		}
	}
	return out
}

// Hollow draws the line around every shape and takes the ink out of it.
func Hollow(g *grid.Grid, style string, c col.C) *grid.Grid {
	out := outline(g, style, c, 1)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			if s := &g.C[y*g.W+x]; !s.Empty() || s.R == grid.Wide {
				out.C[(y+1)*out.W+x+1] = grid.Cell{L: s.L, W: s.W, N: s.N}
			}
		}
	}
	return out
}

var around = [8][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}}

// Reflect adds a fading mirror image below. frac is how much of the height to
// mirror (0..1); gap rows separate the two.
func Reflect(g *grid.Grid, frac float64, gap int) *grid.Grid {
	n := max(1, int(math.Round(float64(g.H)*frac)))
	m := FlipV(g)
	out := grid.New(g.W, g.H+gap+n)
	over(out, g, 0, 0)
	for y := 0; y < n && y < m.H; y++ {
		f := 0.5 * (1 - float64(y)/float64(n+1))
		for x := 0; x < g.W; x++ {
			c := m.C[y*g.W+x]
			if c.Empty() {
				continue
			}
			c.FG = tone(&c).Scale(f)
			if c.BG.Ok() {
				c.BG = c.BG.Scale(f)
			}
			out.C[(g.H+gap+y)*g.W+x] = c
		}
	}
	return out
}

func pairs(s string) map[rune]rune {
	m := map[rune]rune{}
	r := []rune(s)
	for i := 0; i+1 < len(r); i += 2 {
		m[r[i]], m[r[i+1]] = r[i+1], r[i]
	}
	return m
}

var flipH = pairs(`/\()[]{}<>╱╲▌▐┌┐└┘├┤┏┓┗┛┣┫╔╗╚╝╠╣╭╮╰╯▖▗▘▝▙▟▛▜▚▞╒╕╘╛╓╖╙╜╞╡╟╢◀▶◢◣◥◤«»‹›dbqp`)
var flipV = pairs(`/\╱╲▀▄┌└┐┘┬┴┏┗┓┛┳┻╔╚╗╝╦╩╭╰╮╯▘▖▝▗▛▙▜▟▚▞╒╘╕╛╓╙╖╜╤╧╥╨▲▼^vMWbpdq'.` + "`,_‾")

// FlipH mirrors left to right, swapping slashes, brackets and corners to match.
func FlipH(g *grid.Grid) *grid.Grid {
	out := grid.New(g.W, g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := g.C[y*g.W+x]
			if c.R == grid.Wide {
				continue
			}
			nx := g.W - 1 - x
			if x+1 < g.W && g.C[y*g.W+x+1].R == grid.Wide {
				w := g.C[y*g.W+x+1]
				out.C[y*g.W+nx] = w
				nx--
			}
			c.R = mirror(c.R, flipH, 1)
			c.A &^= 0
			out.C[y*g.W+nx] = c
		}
	}
	return out
}

// FlipV turns the piece upside down.
func FlipV(g *grid.Grid) *grid.Grid {
	out := grid.New(g.W, g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := g.C[y*g.W+x]
			if (c.R == '▀' || c.R == '▄') && c.BG.Ok() {
				c.FG, c.BG = c.BG, c.FG // same picture, swapped halves
				if c.R == '▀' {
					c.R = '▀'
				}
			} else {
				c.R = mirror(c.R, flipV, 2)
			}
			out.C[(g.H-1-y)*g.W+x] = c
		}
	}
	return out
}

func mirror(r rune, m map[rune]rune, axis int) rune {
	if v, ok := m[r]; ok {
		return v
	}
	if r > 0x2800 && r <= 0x28ff { // braille: rearrange the dots
		v, o := int(r-0x2800), 0
		h := [8]int{3, 4, 5, 0, 1, 2, 7, 6}
		w := [8]int{6, 2, 1, 7, 5, 4, 0, 3}
		for i := 0; i < 8; i++ {
			if v>>i&1 != 0 {
				if axis == 1 {
					o |= 1 << h[i]
				} else {
					o |= 1 << w[i]
				}
			}
		}
		return rune(0x2800 + o)
	}
	return r
}

// Rotate turns the piece clockwise by 90, 180 or 270 degrees. Quarter turns are
// redrawn, because terminal cells are not square.
func Rotate(g *grid.Grid, deg int, mode raster.Mode) *grid.Grid {
	deg = (deg%360 + 360) % 360
	switch deg {
	case 180:
		return FlipH(FlipV(g))
	case 90, 270:
	default:
		return g
	}
	if g.W == 0 || g.H == 0 {
		return grid.New(g.H*2, (g.W+1)/2)
	}
	if mode == raster.Auto || mode == raster.Half {
		mode = raster.Half
		for i := range g.C {
			if g.C[i].BG.Ok() {
				return font.Turn(g, deg == 90)
			}
		}
	}
	cw, ch := mode.Cell()
	w, h := max(1, g.H*2), max(1, (g.W+1)/2)
	m := font.Sketch(g, h*ch, w*cw, true)
	r := raster.NewMask(m.H, m.W)
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			nx, ny := m.H-1-y, x
			if deg == 270 {
				nx, ny = y, m.W-1-x
			}
			r.A[ny*r.W+nx], r.O[ny*r.W+nx] = m.A[y*m.W+x], m.O[y*m.W+x]
		}
	}
	out := raster.Encode(r, mode, raster.Options{Threshold: 70})
	for i := range out.C {
		c := &out.C[i]
		if c.R <= ' ' {
			continue
		}
		// Take the colour of the closest cell that has one.
		x, y := (float64(i/out.W)+0.5)/float64(out.H)*float64(g.W), (1-(float64(i%out.W)+0.5)/float64(out.W))*float64(g.H)
		if deg == 270 {
			x, y = float64(g.W)-x, float64(g.H)-y
		}
		best := math.Inf(1)
		for j := int(y) - 2; j <= int(y)+2; j++ {
			for i := int(x) - 3; i <= int(x)+3; i++ {
				dx, dy := float64(i)+0.5-x, (float64(j)+0.5-y)*2
				if q := g.At(i, j); q != nil && q.R > ' ' && dx*dx+dy*dy < best {
					best = dx*dx + dy*dy
					c.FG, c.A, c.L, c.W, c.N = q.FG, q.A, q.L, q.W, q.N
				}
			}
		}
	}
	return out
}

// Ripple shifts columns up and down along a sine wave.
func Ripple(g *grid.Grid, amp, period, phase float64) *grid.Grid {
	a := int(math.Ceil(math.Abs(amp)))
	out := grid.New(g.W, g.H+2*a)
	for x := 0; x < g.W; x++ {
		dy := a + int(math.Round(amp*math.Sin(2*math.Pi*(float64(x)/math.Max(period, 1)+phase))))
		for y := 0; y < g.H; y++ {
			out.C[(y+dy)*g.W+x] = g.C[y*g.W+x]
		}
	}
	return out
}

// Glow lights the space around the ink with a soft halo, reach cells wide.
func Glow(g *grid.Grid, reach float64, power float64) *grid.Grid {
	n := int(math.Ceil(reach))
	out := g.Pad(n*2, n, n*2, n)
	src := out.Clone()
	for y := 0; y < out.H; y++ {
		for x := 0; x < out.W; x++ {
			d := &out.C[y*out.W+x]
			if d.BG.Ok() {
				continue
			}
			best, bc := reach+1, col.C(0)
			for j := -n; j <= n; j++ {
				for i := -2 * n; i <= 2*n; i++ {
					if !src.In(x+i, y+j) {
						continue
					}
					if s := &src.C[(y+j)*src.W+x+i]; !s.Empty() {
						if r := math.Hypot(float64(i)/2, float64(j)); r < best {
							best, bc = r, tone(s)
						}
					}
				}
			}
			if bc.Ok() && best <= reach {
				f := 0.48 * power * math.Pow(1-best/(reach+0.5), 1.4) // letters must stay clearly brighter
				if f > 0.02 {
					d.BG = bc.Scale(f)
				}
			}
		}
	}
	return out
}

// Fill replaces solid cells with the characters of s in reading order, so a
// word can be built out of other words.
func Fill(g *grid.Grid, s string) *grid.Grid {
	rs := []rune(s)
	if len(rs) == 0 {
		return g
	}
	out := g.Clone()
	k := 0
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := &out.C[y*g.W+x]
			if c.Empty() || c.R == grid.Wide {
				continue
			}
			r := rs[k%len(rs)]
			if grid.RuneWidth(r) != 1 {
				r = '█'
			}
			c.R, c.K1, c.K2 = r, 0, 0
			k++
		}
	}
	return out
}

// Wear removes a share of the ink at random spots, like chipped paint.
func Wear(g *grid.Grid, share float64, seed int) *grid.Grid {
	out := g.Clone()
	for i := range out.C {
		x, y := i%g.W, i/g.W
		h := uint32(x+seed*31)*374761393 + uint32(y+seed*17)*668265263
		h = (h ^ h>>13) * 1274126177
		v := float64((h^h>>16)&0xffff) / 65536
		if c := &out.C[i]; !c.Empty() && v < share {
			switch {
			case v < share*0.4:
				c.R, c.BG, c.K1, c.K2 = 0, 0, 0, 0
			case c.R == '█' && v < share*0.7:
				c.R = '▒'
			case c.R == '█':
				c.R = '▓'
			}
		}
	}
	return out
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
