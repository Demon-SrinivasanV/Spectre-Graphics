package scene

import (
	"math"
	"sort"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

const lum = ".,-~:;=!*#$@"

func init() {
	add("donut", "3d", "the famous spinning ASCII donut, in colour", func(e *Env) Scene {
		gr := e.grad("#3a1260,#a02a8a,#ff5a7a,#ffb05a,#fff3b0")
		// Sample the surface just finely enough for the canvas.
		k := math.Min(float64(e.W), float64(e.H)*2.1) * 0.82
		ring := make([][2]float64, int(math.Max(60, math.Min(k*6.5, 900))))
		tube := make([][2]float64, int(math.Max(24, math.Min(k*2.6, 340))))
		for _, c := range [][][2]float64{ring, tube} {
			for i := range c {
				c[i][0], c[i][1] = math.Sincos(float64(i) / float64(len(c)) * 2 * math.Pi)
			}
		}
		var ink [65]col.C
		for i := range ink {
			ink[i] = gr.At(0.12 + 0.88*float64(i)/64)
		}
		z := make([]float64, e.W*e.H)
		return F(func(g *grid.Grid, t, dt float64) {
			for i := range z {
				z[i] = 0
			}
			sa, ca := math.Sincos(t * 1.1)
			sb, cb := math.Sincos(t * 0.5)
			for _, a := range tube {
				st, ct := a[0], a[1]
				h := ct + 2
				for _, b := range ring {
					sp, cp := b[0], b[1]
					d := 1 / (sp*h*sa + st*ca + 5)
					q := sp*h*ca - st*sa
					x := int(float64(g.W)/2 + k*d*(cp*h*cb-q*sb)*0.98)
					y := int(float64(g.H)/2 + k*0.5*d*(cp*h*sb+q*cb))
					if x < 0 || y < 0 || x >= g.W || y >= g.H || d <= z[y*g.W+x] {
						continue
					}
					z[y*g.W+x] = d
					l := (st*sa-sp*ct*ca)*cb - sp*ct*sa - st*ca - cp*ct*sb
					n := clamp(l / 1.42)
					g.C[y*g.W+x] = grid.Cell{R: rune(lum[int(n*11.99)]), FG: ink[int(n*64)]}
				}
			}
		})
	})
	add("torus-knot", "3d", "a knotted tube, lit from two sides", func(e *Env) Scene {
		gr := e.grad("rainbow")
		return F(func(g *grid.Grid, t, dt float64) {
			b := e.buf()
			zb := make([]float64, len(b.P))
			s := math.Min(float64(b.W), float64(b.H)*1.1) * 0.95
			at := func(a float64) vec {
				r := 2 + cos(3*a)
				return vec{r * cos(2*a), r * sin(2*a), -sin(3*a) * 1.2}
			}
			for a := 0.0; a < 6.2832; a += 0.008 {
				p := at(a)
				d := at(a + 0.01).sub(p).unit()
				n := d.cross(vec{0, 0, 1}).unit()
				m := d.cross(n)
				for f := 0.0; f < 6.2832; f += 0.12 {
					nn := n.mul(cos(f)).add(m.mul(sin(f)))
					q := p.add(nn.mul(0.52)).turn(t * 0.8)
					nr := nn.turn(t * 0.8)
					w := 1 / (q.z + 7)
					x, y := int(float64(b.W)/2+q.x*w*s), int(float64(b.H)/2+q.y*w*s)
					if x < 0 || y < 0 || x >= b.W || y >= b.H || w <= zb[y*b.W+x] {
						continue
					}
					zb[y*b.W+x] = w
					l := math.Max(0, nr.dot(vec{-0.5, -0.6, -0.62}))
					r := math.Max(0, nr.dot(vec{0.8, 0.4, -0.3}))
					b.P[y*b.W+x] = gr.At(frac(a/6.2832 + t*0.05)).Scale(0.16 + l*0.95 + r*0.25).Add(col.Hex(0xffffff).Scale(math.Pow(l, 14) * 0.7))
				}
			}
			b.Blit(g)
		})
	})
	solids := []struct {
		name, about string
		v           []vec
		f           [][]int
	}{
		{"cube", "a solid cube tumbling through space", cubeV, cubeF},
		{"pyramid", "a four-sided pyramid", []vec{{0, -1.2, 0}, {-1, 0.8, -1}, {1, 0.8, -1}, {1, 0.8, 1}, {-1, 0.8, 1}}, [][]int{{0, 1, 2}, {0, 2, 3}, {0, 3, 4}, {0, 4, 1}, {4, 3, 2, 1}}},
		{"octahedron", "eight glassy triangles", []vec{{0, -1.5, 0}, {1.3, 0, 0}, {0, 0, 1.3}, {-1.3, 0, 0}, {0, 0, -1.3}, {0, 1.5, 0}}, [][]int{{0, 1, 2}, {0, 2, 3}, {0, 3, 4}, {0, 4, 1}, {5, 2, 1}, {5, 3, 2}, {5, 4, 3}, {5, 1, 4}}},
		{"icosahedron", "a twenty-sided die that never lands", icoV(), icoF},
	}
	for _, s := range solids {
		s := s
		add(s.name, "3d", s.about, func(e *Env) Scene { return solid(e, s.v, s.f) })
	}
	add("wireframe", "3d", "nested wire cubes turning against each other", func(e *Env) Scene {
		gr := e.grad("neon")
		d := e.dots()
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			s := math.Min(float64(d.W), float64(d.H)) * 1.15
			for k := 0; k < 3; k++ {
				sz := []float64{1.05, 0.7, 0.36}[k]
				dir := float64(1 - 2*(k%2))
				var p [8]vec
				for i, v := range cubeV {
					q := v.mul(sz).turn(t * dir * (0.7 + 0.3*float64(k)))
					w := 1 / (q.z + 4)
					p[i] = vec{float64(d.W)/2 + q.x*w*s, float64(d.H)/2 + q.y*w*s, -q.z}
				}
				for i := 0; i < 8; i++ {
					for _, j := range []int{i ^ 1, i ^ 2, i ^ 4} {
						if j > i {
							c := func(z float64) col.C { return gr.At(frac(float64(k)*0.3 + t*0.05)).Scale(clamp(0.65 + z*0.3)) }
							d.Line(p[i].x, p[i].y, p[i].z, p[j].x, p[j].y, p[j].z, c(p[i].z), c(p[j].z))
						}
					}
				}
			}
			d.Blit(g)
		})
	})
	add("tesseract", "3d", "the shadow of a four-dimensional cube", func(e *Env) Scene {
		gr := e.grad("vaporwave")
		d := e.dots()
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			s := math.Min(float64(d.W), float64(d.H)) * 1.5
			var p [16]vec
			for i := range p {
				f := func(b int) float64 { return float64(i>>b&1)*2 - 1 }
				x, y, z, w := f(0), f(1), f(2), f(3)
				sn, cs := math.Sincos(t * 0.6)
				x, w = x*cs-w*sn, x*sn+w*cs
				sn, cs = math.Sincos(t * 0.35)
				y, z = y*cs-z*sn, y*sn+z*cs
				k := 1 / (2.6 - w)
				q := vec{x * k, y * k, z * k}.rotY(t * 0.3).rotX(0.4)
				m := 1 / (q.z + 2.8)
				p[i] = vec{float64(d.W)/2 + q.x*m*s, float64(d.H)/2 + q.y*m*s, w}
			}
			for i := 0; i < 16; i++ {
				for b := 0; b < 4; b++ {
					if j := i ^ 1<<b; j > i {
						d.Line(p[i].x, p[i].y, p[i].z, p[j].x, p[j].y, p[j].z, gr.At(clamp(p[i].z*0.4+0.5)), gr.At(clamp(p[j].z*0.4+0.5)))
					}
				}
			}
			d.Blit(g)
		})
	})
	add("dna", "3d", "a double helix with glowing rungs", func(e *Env) Scene {
		gr := e.grad("#2af6ff,#ff3fd0")
		d := e.dots()
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			long := float64(d.W) > float64(d.H)*1.2
			n, r := d.H, float64(d.W)*0.32
			if long {
				n, r = d.W, float64(d.H)*0.36
			}
			put := func(i int, off, z float64, c col.C) {
				if long {
					d.Plot(i, int(float64(d.H)/2+off), z, c)
				} else {
					d.Plot(int(float64(d.W)/2+off), i, z, c)
				}
			}
			r = math.Min(r, float64(n)*0.3)
			for i := 0; i < n; i++ {
				a := float64(i)*0.055 + t*1.6
				s, c := math.Sincos(a)
				for k := -1; k <= 1; k++ {
					put(i, s*r+float64(k), c, gr.At(0).Scale(0.62+0.38*c))
					put(i, -s*r+float64(k), -c, gr.At(1).Scale(0.62-0.38*c))
				}
				if i%9 == 0 {
					for o := -math.Abs(s) * r; o < math.Abs(s)*r; o++ {
						f := (o/(s*r) + 1) / 2
						put(i, o, c*(f*2-1)-0.5, gr.At(1-f).Scale(0.55))
					}
				}
			}
			d.Blit(g)
		})
	})
	add("globe", "3d", "a turning wire globe", func(e *Env) Scene {
		gr := e.grad("#1f6aff,#2af6d0,#eaffff")
		d := e.dots()
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			r := math.Min(float64(d.W), float64(d.H)) * 0.46
			pt := func(la, lo float64) {
				p := vec{cos(la) * cos(lo), sin(la), cos(la) * sin(lo)}.rotY(t * 0.6).rotX(0.4).rotZ(0.2)
				if p.z > -0.15 {
					d.Plot(int(float64(d.W)/2+p.x*r), int(float64(d.H)/2-p.y*r), p.z, gr.At(clamp(p.z)).Scale(0.35+0.65*clamp(p.z+0.15)))
				}
			}
			for a := -75; a <= 75; a += 15 {
				for o := 0.0; o < 6.283; o += 0.012 {
					pt(float64(a)*math.Pi/180, o)
				}
			}
			for o := 0; o < 24; o++ {
				for a := -1.57; a < 1.57; a += 0.012 {
					pt(a, float64(o)*math.Pi/12)
				}
			}
			d.Blit(g)
		})
	})
	add("terrain", "3d", "low flight over ridges and valleys", func(e *Env) Scene {
		gr := e.grad("#0a2a5a,#1f7ac8,#e8d79c,#4a9a4a,#2f6a34,#8a7a5a,#ffffff")
		b := e.buf()
		return F(func(g *grid.Grid, t, dt float64) {
			h := func(x, z float64) float64 {
				v := fbm(x*0.045+9, z*0.045, 0)*0.75 + fbm(x*0.14, z*0.14, 5)*0.25
				return math.Max(0.36, v)
			}
			each(b.W, func(x int) {
				for y := 0; y < b.H; y++ {
					b.P[y*b.W+x] = col.Lerp(col.Hex(0x274a8a), col.Hex(0xffc79a), clamp(float64(y)/float64(b.H)*2))
				}
				top := b.H
				cam := 1.15
				for z := 1.5; z < 95; z *= 1.022 {
					wx := (float64(x)/float64(b.W) - 0.5) * z * 1.5
					hh := h(wx+sin(t*0.2)*14, z+t*9)
					y := int(float64(b.H)*0.40 + (cam-hh)*float64(b.H)*13/z)
					if y < top {
						sl := h(wx+sin(t*0.2)*14+0.8, z+t*9) - hh
						c := gr.At(clamp((hh - 0.36) * 2.6)).Scale(clamp(0.8 - sl*7))
						c = col.Lerp(c, col.Hex(0xf0b89a), clamp(z/95-0.12))
						for yy := max(y, 0); yy < top; yy++ {
							b.P[yy*b.W+x] = c
						}
						top = max(y, 0)
					}
				}
			})
			b.Blit(g)
		})
	})
	add("helix-ribbon", "3d", "a silk ribbon in the wind", func(e *Env) Scene {
		gr := e.grad("sunset")
		d := e.dots()
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			for i := 0.0; i < 1; i += 0.0022 {
				for k := -1.0; k <= 1; k += 0.08 {
					a := i*9 + t*1.2
					p := vec{(i - 0.5) * 5.4, 0.8*sin(i*5+t) + k*0.55*cos(a), k * 0.55 * sin(a)}.rotY(sin(t*0.3) * 0.5)
					w := 1 / (p.z + 4.4)
					l := 0.35 + 0.65*math.Abs(cos(a+0.6))
					d.Plot(int(float64(d.W)/2+p.x*w*float64(d.W)*0.82), int(float64(d.H)/2+p.y*w*float64(d.H)*1.6), w, gr.At(frac(i+t*0.04)).Scale(l))
				}
			}
			d.Blit(g)
		})
	})
}

var cubeV = []vec{{-1, -1, -1}, {1, -1, -1}, {-1, 1, -1}, {1, 1, -1}, {-1, -1, 1}, {1, -1, 1}, {-1, 1, 1}, {1, 1, 1}}
var cubeF = [][]int{{0, 1, 3, 2}, {5, 4, 6, 7}, {4, 0, 2, 6}, {1, 5, 7, 3}, {4, 5, 1, 0}, {2, 3, 7, 6}}

func icoV() []vec {
	p := (1 + math.Sqrt(5)) / 2
	v := []vec{{-1, p, 0}, {1, p, 0}, {-1, -p, 0}, {1, -p, 0}, {0, -1, p}, {0, 1, p}, {0, -1, -p}, {0, 1, -p}, {p, 0, -1}, {p, 0, 1}, {-p, 0, -1}, {-p, 0, 1}}
	for i := range v {
		v[i] = v[i].mul(0.8)
	}
	return v
}

var icoF = [][]int{{0, 11, 5}, {0, 5, 1}, {0, 1, 7}, {0, 7, 10}, {0, 10, 11}, {1, 5, 9}, {5, 11, 4}, {11, 10, 2}, {10, 7, 6}, {7, 1, 8},
	{3, 9, 4}, {3, 4, 2}, {3, 2, 6}, {3, 6, 8}, {3, 8, 9}, {4, 9, 5}, {2, 4, 11}, {6, 2, 10}, {8, 6, 7}, {9, 8, 1}}

// solid draws a flat-shaded convex body.
func solid(e *Env, vs []vec, fs [][]int) Scene {
	gr := e.grad("rainbow")
	return F(func(g *grid.Grid, t, dt float64) {
		b := e.buf()
		s := math.Min(float64(b.W), float64(b.H)) * 1.32
		p, q := make([]vec, len(vs)), make([]vec, len(vs))
		for i, v := range vs {
			q[i] = v.turn(t)
			w := 1 / (q[i].z + 4.6)
			p[i] = vec{float64(b.W)/2 + q[i].x*w*s, float64(b.H)/2 + q[i].y*w*s, w}
		}
		for i, f := range fs {
			n := q[f[1]].sub(q[f[0]]).cross(q[f[2]].sub(q[f[0]])).unit()
			mid := q[f[0]].add(q[f[1]]).add(q[f[2]]).mul(1.0 / 3)
			if n.dot(mid) < 0 {
				n = n.mul(-1)
			}
			if n.dot(mid.add(vec{0, 0, 4.6})) < 0 { // outward normal faces the viewer
				l := math.Max(0, n.dot(vec{-0.45, -0.65, -0.61}))
				c := gr.At(frac(float64(i)/float64(len(fs)) + t*0.03))
				poly(b, f, p, func(x, y float64) col.C {
					return c.Scale(0.24 + 0.85*l + 0.12*(1-y/float64(b.H))).Add(col.Hex(0xffffff).Scale(math.Pow(l, 10) * 0.35))
				})
			}
		}
		b.Blit(g)
	})
}

// poly fills a convex polygon.
func poly(b *Buf, f []int, p []vec, c func(x, y float64) col.C) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, i := range f {
		lo, hi = math.Min(lo, p[i].y), math.Max(hi, p[i].y)
	}
	for y := max(0, int(math.Ceil(lo-0.5))); y < b.H && float64(y)+0.5 <= hi; y++ {
		var xs []float64
		yy := float64(y) + 0.5
		for i := range f {
			a, d := p[f[i]], p[f[(i+1)%len(f)]]
			if (a.y <= yy) != (d.y <= yy) {
				xs = append(xs, a.x+(yy-a.y)/(d.y-a.y)*(d.x-a.x))
			}
		}
		if len(xs) < 2 {
			continue
		}
		sort.Float64s(xs)
		for x := max(0, int(math.Ceil(xs[0]-0.5))); x < b.W && float64(x)+0.5 <= xs[len(xs)-1]; x++ {
			b.P[y*b.W+x] = c(float64(x), float64(y))
		}
	}
}
