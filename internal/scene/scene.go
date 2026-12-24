// Package scene holds the moving pictures: demoscene effects, simulations,
// weather, space, toys and terminal classics. Every scene draws one frame at a
// time onto a canvas of any size.
package scene

import (
	"math"
	"math/rand"
	"runtime"
	"sync"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/paint"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/raster"
)

// Opts tunes a scene.
type Opts struct {
	Grad    *col.Gradient // replaces the scene's own colours
	Density float64       // how busy it is, 1 = normal
	Seed    int64
	Text    string     // for scenes that show words
	Piece   *grid.Grid // a finished drawing for scenes that move one around
	Chars   bool       // draw pictures with characters instead of blocks
}

// Scene draws frames. t is seconds since the start, dt since the last frame.
type Scene interface {
	Frame(g *grid.Grid, t, dt float64)
}

// Def describes a scene in the catalogue.
type Def struct {
	Name, Group, About string
	New                func(e *Env) Scene
}

// Env is what a scene is born with.
type Env struct {
	W, H int
	R    *rand.Rand
	Opts
}

// F adapts a plain function to Scene.
type F func(g *grid.Grid, t, dt float64)

// Frame calls f.
func (f F) Frame(g *grid.Grid, t, dt float64) { f(g, t, dt) }

var defs []Def

func add(name, group, about string, f func(e *Env) Scene) {
	defs = append(defs, Def{name, group, about, f})
}

// All lists the scenes in display order.
func All() []Def { return defs }

// Find returns a scene by name.
func Find(name string) *Def {
	for i := range defs {
		if defs[i].Name == name {
			return &defs[i]
		}
	}
	return nil
}

// Start creates a scene for a canvas of w×h cells.
func Start(d *Def, w, h int, o Opts) Scene {
	if o.Density <= 0 {
		o.Density = 1
	}
	return d.New(&Env{W: max(w, 1), H: max(h, 1), R: rand.New(rand.NewSource(o.Seed)), Opts: o})
}

// grad is the user's gradient if there is one, otherwise the named default.
func (e *Env) grad(name string) *col.Gradient {
	if e.Grad != nil {
		return e.Grad
	}
	if g := col.Get(name); g != nil {
		g.At(0) // build the lookup table before any goroutines share it
		return g
	}
	g, _ := col.ParseGradient(name)
	g.At(0)
	return g
}

func (e *Env) n(base float64) int { return max(1, int(base*e.Density)) }

// ---- pixel canvas -----------------------------------------------------------------

// Buf is a picture two pixels to the cell, one above the other.
type Buf struct {
	W, H  int
	P     []col.C
	chars bool
}

func (e *Env) buf() *Buf {
	return &Buf{W: e.W, H: e.H * 2, P: make([]col.C, e.W*e.H*2), chars: e.Chars}
}

// Set colours a pixel if it is on the canvas.
func (b *Buf) Set(x, y int, c col.C) {
	if x >= 0 && y >= 0 && x < b.W && y < b.H {
		b.P[y*b.W+x] = c
	}
}

// Glow adds light to a pixel.
func (b *Buf) Glow(x, y int, c col.C, f float64) {
	if x >= 0 && y >= 0 && x < b.W && y < b.H {
		p := &b.P[y*b.W+x]
		if !p.Ok() {
			*p = col.RGB(0, 0, 0)
		}
		*p = p.Add(c.Scale(f))
	}
}

// Fade darkens the whole picture, leaving trails behind moving things.
func (b *Buf) Fade(f float64) {
	for i, c := range b.P {
		if c.Ok() {
			c = c.Scale(f)
			if r, g, bl := c.RGB(); int(r)+int(g)+int(bl) < 12 {
				c = 0
			}
			b.P[i] = c
		}
	}
}

// Clear empties the picture.
func (b *Buf) Clear() {
	for i := range b.P {
		b.P[i] = 0
	}
}

const ramp = " .'`,:;-~=+*xoXO#%&@$"

// Blit draws the picture into g, or as shaded characters when blocks are off.
func (b *Buf) Blit(g *grid.Grid) {
	for y := 0; y < g.H && 2*y+1 < b.H; y++ {
		for x := 0; x < g.W && x < b.W; x++ {
			u, d := b.P[2*y*b.W+x], b.P[(2*y+1)*b.W+x]
			c := &g.C[y*g.W+x]
			if b.chars {
				v := u
				if !v.Ok() || d.Ok() && d.Lum() > v.Lum() {
					v = d
				}
				if v.Ok() {
					l := v.Lum()
					r := ramp[min(len(ramp)-1, int(l*float64(len(ramp))))]
					if r != ' ' {
						*c = grid.Cell{R: rune(r), FG: v.WithLum(math.Max(l, 0.45))}
					}
				}
				continue
			}
			switch {
			case u.Ok() && d.Ok():
				*c = grid.Cell{R: '▀', FG: u, BG: d}
			case u.Ok():
				*c = grid.Cell{R: '▀', FG: u}
			case d.Ok():
				*c = grid.Cell{R: '▄', FG: d}
			}
		}
	}
}

// each runs f for every row, spread over the processors.
func each(h int, f func(y int)) {
	n := min(runtime.NumCPU(), 8)
	if h < 16 || n < 2 {
		for y := 0; y < h; y++ {
			f(y)
		}
		return
	}
	var wg sync.WaitGroup
	for k := 0; k < n; k++ {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			for y := k; y < h; y += n {
				f(y)
			}
		}(k)
	}
	wg.Wait()
}

// shader builds a scene from a colour function. u and v run about -1..1 on the
// shorter side, so shapes keep their proportions.
func shader(e *Env, f func(u, v, t float64) col.C) Scene {
	b := e.buf()
	s := 2 / float64(max(1, min(b.W, b.H)))
	return F(func(g *grid.Grid, t, dt float64) {
		each(b.H, func(y int) {
			v := (float64(y) + 0.5 - float64(b.H)/2) * s
			for x := 0; x < b.W; x++ {
				b.P[y*b.W+x] = f((float64(x)+0.5-float64(b.W)/2)*s, v, t)
			}
		})
		b.Blit(g)
	})
}

// ---- dot canvas -------------------------------------------------------------------

// Dots is a braille canvas, 2×4 dots per cell, for fine lines.
type Dots struct {
	W, H  int // in dots
	cw    int
	bit   []uint8
	c     []col.C
	z     []float64
	chars bool
}

func (e *Env) dots() *Dots {
	n := e.W * e.H
	return &Dots{W: e.W * 2, H: e.H * 4, cw: e.W, bit: make([]uint8, n), c: make([]col.C, n), z: make([]float64, n), chars: e.Chars}
}

// Clear empties the canvas.
func (d *Dots) Clear() {
	for i := range d.bit {
		d.bit[i], d.c[i], d.z[i] = 0, 0, math.Inf(-1)
	}
}

// Plot lights a dot. Of the dots in one cell the nearest (largest z) sets the colour.
func (d *Dots) Plot(x, y int, z float64, c col.C) {
	if x < 0 || y < 0 || x >= d.W || y >= d.H {
		return
	}
	i := y/4*d.cw + x/2
	d.bit[i] |= 1 << (y%4*2 + x%2)
	if z >= d.z[i] {
		d.z[i], d.c[i] = z, c
	}
}

// Line draws a straight line, blending from c0 to c1.
func (d *Dots) Line(x0, y0, z0, x1, y1, z1 float64, c0, c1 col.C) {
	n := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	if n > 4*(d.W+d.H) {
		return
	}
	for i := 0; i <= n; i++ {
		f := float64(i) / float64(n)
		c := c0
		if c0 != c1 {
			c = col.Lerp(c0, c1, f)
		}
		d.Plot(int(math.Round(x0+(x1-x0)*f)), int(math.Round(y0+(y1-y0)*f)), z0+(z1-z0)*f, c)
	}
}

// Blit draws the dots into g.
func (d *Dots) Blit(g *grid.Grid) {
	for i, b := range d.bit {
		if b != 0 && i < len(g.C) {
			r := raster.BrailleRune(int(b))
			if d.chars {
				n := 0
				for v := b; v != 0; v &= v - 1 {
					n++
				}
				r = rune(".:-=+*#@"[n-1])
			}
			g.C[i] = grid.Cell{R: r, FG: d.c[i], BG: g.C[i].BG}
		}
	}
}

// ---- little maths helpers ------------------------------------------------------------

func sin(v float64) float64 { return math.Sin(v) }
func cos(v float64) float64 { return math.Cos(v) }
func clamp(v float64) float64 {
	if !(v > 0) { // also true for NaN
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
func step(a, b, v float64) float64 { v = clamp((v - a) / (b - a)); return v * v * (3 - 2*v) }
func frac(v float64) float64       { return v - math.Floor(v) }
func noise(x, y, z float64) float64 {
	return paint.Noise(x, y, z)
}
func fbm(x, y, z float64) float64 { return paint.FBM(x, y, z) }
func hash(a, b int) float64 {
	h := uint32(a)*374761393 + uint32(b)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64((h^h>>16)&0xffffff) / 0x1000000
}

// wrap folds v into 0..m-1, however far outside it is.
func wrap(v, m int) int {
	if v %= m; v < 0 {
		v += m
	}
	return v
}

type vec struct{ x, y, z float64 }

func (a vec) add(b vec) vec     { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) sub(b vec) vec     { return vec{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec) mul(f float64) vec { return vec{a.x * f, a.y * f, a.z * f} }
func (a vec) dot(b vec) float64 { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec) cross(b vec) vec   { return vec{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x} }
func (a vec) len() float64      { return math.Sqrt(a.dot(a)) }
func (a vec) unit() vec         { return a.mul(1 / math.Max(a.len(), 1e-9)) }
func (a vec) rotX(r float64) vec {
	s, c := math.Sincos(r)
	return vec{a.x, a.y*c - a.z*s, a.y*s + a.z*c}
}
func (a vec) rotY(r float64) vec {
	s, c := math.Sincos(r)
	return vec{a.x*c + a.z*s, a.y, a.z*c - a.x*s}
}
func (a vec) rotZ(r float64) vec {
	s, c := math.Sincos(r)
	return vec{a.x*c - a.y*s, a.x*s + a.y*c, a.z}
}
func (a vec) turn(t float64) vec             { return a.rotX(t * 0.7).rotY(t * 0.9).rotZ(t * 0.3) }
func rnd(r *rand.Rand, a, b float64) float64 { return a + r.Float64()*(b-a) }
