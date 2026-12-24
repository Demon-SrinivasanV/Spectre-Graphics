package scene

import (
	"math"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

func init() {
	add("starfield", "space", "stars rushing past the window", func(e *Env) Scene { return stars(e, false) })
	add("warp", "space", "the jump to light speed", func(e *Env) Scene { return stars(e, true) })
	add("galaxy", "space", "a spiral galaxy turning", func(e *Env) Scene {
		gr := e.grad("#fff6dc,#ffcf8a,#ff7ab8,#7a6aff,#3a7aff")
		b := e.buf()
		n := e.n(2600)
		type star struct{ r, a, z, m float64 }
		st := make([]star, n)
		for i := range st {
			r := math.Pow(e.R.Float64(), 0.7)
			arm := float64(e.R.Intn(3)) * 2.0944
			st[i] = star{r, arm + r*4.6 + e.R.NormFloat64()*(0.42-0.26*r), e.R.NormFloat64() * 0.03 * (1.3 - r), 0.25 + e.R.Float64()*0.75}
		}
		return F(func(g *grid.Grid, t, dt float64) {
			b.Clear()
			sz := float64(min(b.W, b.H*2)) * 0.52
			for i, s := range st {
				a := s.a - t*0.22/(0.25+s.r)
				p := vec{s.r * cos(a), s.z, s.r * sin(a)}.rotX(0.62 + 0.18*sin(t*0.2)).rotZ(0.25)
				x, y := float64(b.W)/2+p.x*sz, float64(b.H)/2-p.y*sz
				tw := 0.75 + 0.25*sin(t*3+float64(i))
				b.Glow(int(x), int(y), gr.At(clamp(s.r+0.05*sin(float64(i)))), s.m*tw*0.75)
			}
			for y := 0; y < b.H; y++ {
				for x := 0; x < b.W; x++ {
					d := math.Hypot(float64(x)-float64(b.W)/2, (float64(y)-float64(b.H)/2)*1.6) / sz
					if d < 0.4 {
						b.Glow(x, y, col.Hex(0xffe9c0), math.Pow(1-d/0.4, 3)*0.9)
					}
				}
			}
			b.Blit(g)
		})
	})
	add("black-hole", "space", "light bending around nothing", func(e *Env) Scene {
		gr := e.grad("#1a0500,#a83208,#ff8a1c,#ffe0a0,#ffffff")
		return shader(e, func(u, v, t float64) col.C {
			r := math.Hypot(u, v)
			hole := 0.27
			bg := col.C(0)
			// Stars behind, pushed outwards by gravity.
			k := 1 + 0.12/(r*r+0.02)
			sx, sy := int(math.Floor(u/k*60)), int(math.Floor(v/k*60))
			if h := hash(sx+500, sy+500); h > 0.985 && r > hole {
				bg = col.Hex(0xc8d8ff).Scale(0.3 + 0.6*math.Abs(sin(t+h*900)))
			} else {
				bg = col.RGB(3, 3, 8)
			}
			if r < hole {
				bg = col.RGB(0, 0, 0)
			}
			light := 0.0
			disc := func(x, y, gain float64) {
				d := math.Hypot(x, y)
				if d < 0.36 || d > 1.35 {
					return
				}
				a := math.Atan2(y, x)
				n := fbm(d*5, a*2+t*1.4/(d*d+0.2), 1) + fbm(d*11+9, cos(a)*3+t*0.8/d, 2)*0.6
				f := step(0.36, 0.46, d) * (1 - step(0.7, 1.35, d))
				boost := 1 + 0.65*(-x/d) // the side turning towards us is brighter
				light += n * f * boost * gain
			}
			disc(u, v/0.20, 1.0) // the disc seen edge-on
			if v > 0 && r < hole {
				// in front of the hole
			} else if r < hole {
				light = 0
			}
			halo := math.Exp(-math.Pow((r-hole-0.045)/0.03, 2))*1.0 + math.Exp(-math.Pow((r-hole-0.12)/0.08, 2))*0.35*(0.7+0.5*fbm(math.Atan2(v, u)*2+t*0.5, r*8, 3))
			if r >= hole-0.01 {
				light += halo * (1 - 0.35*u)
			}
			if light < 0.03 {
				return bg
			}
			return col.Lerp(bg, gr.At(clamp(light*0.72)), clamp(light*1.8))
		})
	})
	add("nebula", "space", "drifting clouds of glowing gas", func(e *Env) Scene {
		gr := e.grad("#02020a,#1a0f4a,#6a1f8a,#e04a9a,#ffb88a,#fff6e0")
		return shader(e, func(u, v, t float64) col.C {
			x, y := u*1.3+t*0.03, v*1.3
			w := fbm(x+4, y+2, t*0.05)
			n := fbm(x*1.8+w*1.7, y*1.8+w*1.4+t*0.02, t*0.04)
			c := gr.At(clamp((n - 0.28) * 1.9))
			if h := hash(int(u*70+900), int(v*70+900)); h > 0.994 {
				c = c.Add(col.Hex(0xdfe8ff).Scale(0.4 + 0.6*math.Abs(sin(t*1.5+h*3000))))
			}
			return c
		})
	})
	add("planet", "space", "a small blue world with clouds and city lights", func(e *Env) Scene {
		return shader(e, func(u, v, t float64) col.C {
			const R = 0.78
			r2 := (u*u + v*v) / (R * R)
			if r2 > 1 {
				d := math.Sqrt(r2) - 1
				bg := col.RGB(2, 3, 10)
				if h := hash(int(u*60+900), int(v*60+900)); h > 0.99 {
					bg = col.Hex(0xcfd8ff).Scale(0.3 + 0.7*math.Abs(sin(t+h*500)))
				}
				return bg.Add(col.Hex(0x3a8aff).Scale(math.Exp(-d*16) * 0.8 * clamp(0.65-u*0.6)))
			}
			z := math.Sqrt(1 - r2)
			n := vec{u / R, v / R, z}
			p := n.rotZ(-0.4).rotY(t * 0.18)
			h := fbm(p.x*1.7+5, p.y*1.7+3, p.z*1.7+7)*0.7 + fbm(p.x*4+1, p.y*4, p.z*4)*0.3
			cl := fbm(p.x*2.2+t*0.03+20, p.y*4.2, p.z*2.2+4)
			lat := math.Abs(p.y)
			var c col.C
			switch {
			case lat > 0.82-h*0.12:
				c = col.Hex(0xf2f8ff)
			case h > 0.53:
				c = col.Lerp(col.Hex(0x2f7a3a), col.Hex(0xb89a5a), clamp((h-0.53)*9))
			default:
				c = col.Lerp(col.Hex(0x06245a), col.Hex(0x1f78c8), clamp((h-0.3)*4.5))
			}
			land := h > 0.53
			sun := n.dot(vec{-0.68, -0.32, 0.66})
			day := clamp(sun*1.5 + 0.12)
			if cl > 0.55 {
				c = col.Lerp(c, col.Hex(0xffffff), clamp((cl-0.55)*6))
			}
			c = c.Scale(day)
			if land && day < 0.12 && hash(int(p.x*40+90), int(p.y*40+90)) > 0.72 {
				c = c.Add(col.Hex(0xffc86a).Scale(0.55))
			}
			return c.Add(col.Hex(0x4a9aff).Scale(math.Pow(1-z, 3) * 0.6 * day))
		})
	})
	add("moon", "space", "the phases of the moon", func(e *Env) Scene {
		return shader(e, func(u, v, t float64) col.C {
			const R = 0.8
			r2 := (u*u + v*v) / (R * R)
			if r2 > 1 {
				if h := hash(int(u*60+900), int(v*60+900)); h > 0.99 {
					return col.Hex(0xcfd8ff).Scale(0.25 + 0.6*math.Abs(sin(t+h*500)))
				}
				return col.RGB(4, 5, 12)
			}
			z := math.Sqrt(1 - r2)
			x, y := u/R, v/R
			h := fbm(x*2.2+3, y*2.2+5, z*2.2)
			c := col.Lerp(col.Hex(0x8a8a92), col.Hex(0xf4f0e2), clamp((h-0.3)*2.6))
			for i := 0; i < 14; i++ {
				cx, cy, cr := hash(i, 3)*1.6-0.8, hash(i, 5)*1.6-0.8, 0.05+hash(i, 7)*0.11
				if d := math.Hypot(x-cx, y-cy) / cr; d < 1 {
					c = c.Scale(0.78 + 0.3*d + 0.1*(x-cx)/cr)
				} else if d < 1.25 {
					c = c.Scale(1.08)
				}
			}
			a := t * 0.35
			sun := x*sin(a) + z*cos(a)
			return c.Scale(clamp(sun*2.4)*0.97 + 0.03)
		})
	})
	add("solar-system", "space", "eight planets on their rounds", func(e *Env) Scene {
		b := e.buf()
		pl := []struct {
			r, s, v float64
			c       uint32
		}{{0.13, 0.9, 4.1, 0xb8a88a}, {0.2, 1.3, 1.62, 0xffd9a0}, {0.28, 1.4, 1, 0x4aa8ff}, {0.36, 1.1, 0.53, 0xff6a3c}, {0.52, 2.6, 0.24, 0xe8b88a}, {0.67, 2.2, 0.16, 0xf0d8a0}, {0.82, 1.7, 0.09, 0x9ff0f0}, {0.95, 1.7, 0.06, 0x4a6aff}}
		return F(func(g *grid.Grid, t, dt float64) {
			b.Clear()
			cx, cy := float64(b.W)/2, float64(b.H)/2
			sx, sy := cx*0.97, cy*0.95
			for i := 0; i < b.W*b.H/70; i++ {
				b.Set(int(hash(i, 1)*float64(b.W)), int(hash(i, 2)*float64(b.H)), col.Hex(0xaab8ff).Scale(0.15+0.4*math.Abs(sin(t*0.8+float64(i)))))
			}
			for i, p := range pl {
				for k := 0; k < 420; k++ {
					a := float64(k) / 420 * 2 * math.Pi
					b.Glow(int(cx+cos(a)*p.r*sx), int(cy+sin(a)*p.r*sy), col.Hex(0x30406a), 0.16)
				}
				a := t*p.v*0.9 + float64(i)*2.2
				x, y := cx+cos(a)*p.r*sx, cy+sin(a)*p.r*sy
				s := p.s * math.Max(1, float64(b.H)/55)
				for dy := -s; dy <= s; dy++ {
					for dx := -s; dx <= s; dx++ {
						if dx*dx+dy*dy <= s*s {
							l := 1 - 0.35*math.Hypot(x+dx-cx, y+dy-cy)/math.Hypot(x-cx+1, y-cy+1)*0.5
							b.Set(int(x+dx), int(y+dy), col.Hex(p.c).Scale(l))
						}
					}
				}
				if i == 5 {
					for k := -s * 2.1; k <= s*2.1; k++ {
						b.Set(int(x+k), int(y+k*0.25), col.Hex(0xe0c890))
					}
				}
			}
			sr := math.Max(3, float64(b.H)*0.05)
			for y := -2 * sr; y <= 2*sr; y++ {
				for x := -2 * sr; x <= 2*sr; x++ {
					if d := math.Hypot(x, y) / sr; d < 2 {
						b.Glow(int(cx+x), int(cy+y), col.Hex(0xffc84a), clamp(1.5-d*0.8))
					}
				}
			}
			b.Blit(g)
		})
	})
	add("comets", "space", "a meteor shower over dark hills", func(e *Env) Scene {
		b := e.buf()
		type comet struct{ x, y, vx, vy, l float64 }
		var cs []comet
		return F(func(g *grid.Grid, t, dt float64) {
			b.Fade(math.Pow(0.03, dt))
			for i := 0; i < b.W*b.H/45; i++ {
				b.Set(int(hash(i, 1)*float64(b.W)), int(hash(i, 2)*float64(b.H)), col.Hex(0xcfd8ff).Scale(0.12+0.5*math.Pow(math.Abs(sin(t*0.7+float64(i))), 3)))
			}
			if e.R.Float64() < dt*2.4*e.Density {
				s := rnd(e.R, 0.7, 1.5) * float64(b.H)
				cs = append(cs, comet{e.R.Float64() * float64(b.W) * 1.3, -2, -s * 0.9, s * 0.55, rnd(e.R, 0.5, 1)})
			}
			k := cs[:0]
			for _, c := range cs {
				for i := 0; i < 8; i++ {
					c.x += c.vx * dt / 8
					c.y += c.vy * dt / 8
					b.Glow(int(c.x), int(c.y), col.Lerp(col.Hex(0x6ab8ff), col.Hex(0xffffff), c.l), 0.9)
				}
				if c.y < float64(b.H) && c.x > -5 {
					k = append(k, c)
				}
			}
			cs = k
			for x := 0; x < b.W; x++ {
				h := float64(b.H) * (0.80 + 0.1*fbm(float64(x)*0.04, 3, 0) - 0.05*sin(float64(x)*0.03))
				for y := int(h); y < b.H; y++ {
					b.Set(x, y, col.Lerp(col.Hex(0x0c1420), col.Hex(0x05080e), (float64(y)-h)/math.Max(1, float64(b.H)-h)))
				}
			}
			b.Blit(g)
		})
	})
	add("eclipse", "space", "a total eclipse and its corona", func(e *Env) Scene {
		return shader(e, func(u, v, t float64) col.C {
			r, a := math.Hypot(u, v), math.Atan2(v, u)
			x := 1.5 * sin(t*0.12)
			d := math.Hypot(u-x*0.9, v-x*0.15)
			dark := 1 - step(0, 0.9, math.Abs(x))
			c := col.Lerp(col.Hex(0x4a8ad8), col.Hex(0x05060f), clamp(dark*1.15))
			if dark > 0.6 && hash(int(u*60+900), int(v*60+900)) > 0.99 {
				c = c.Add(col.Hex(0xffffff).Scale((dark - 0.6) * 1.6))
			}
			ray := fbm(cos(a)*2.4+5, sin(a)*2.4+5, t*0.12) + 0.5*fbm(cos(a)*6+5, sin(a)*6+5, t*0.2)
			c = c.Add(col.Hex(0xfff0d0).Scale(clamp(math.Exp(-(r-0.42)*(5.5-ray*3)) * (0.35 + ray*0.7))))
			if r < 0.42 {
				c = col.Hex(0xfff6d8)
			}
			if d < 0.425 {
				edge := step(0.36, 0.425, d) * dark
				c = col.Lerp(col.RGB(4, 5, 12), col.Hex(0xff8a5a), edge*0.35)
			}
			return c
		})
	})
}

func stars(e *Env, warp bool) Scene {
	gr := e.grad("#ffffff,#bfd4ff,#8fb0ff,#ffe9c0")
	n := e.n(float64(e.W*e.H) / 7)
	type star struct{ x, y, z, c float64 }
	st := make([]star, n)
	put := func(s *star, z float64) {
		*s = star{rnd(e.R, -1, 1), rnd(e.R, -1, 1), z, e.R.Float64()}
	}
	for i := range st {
		put(&st[i], rnd(e.R, 0.05, 1))
	}
	b := e.buf()
	return F(func(g *grid.Grid, t, dt float64) {
		v := 0.28
		if warp {
			v = 0.35 + 1.5*math.Pow(0.5-0.5*cos(t*0.5), 3)
			b.Fade(math.Pow(0.02, dt))
		} else {
			b.Clear()
		}
		cx, cy := float64(b.W)/2, float64(b.H)/2
		for i := range st {
			s := &st[i]
			oz := s.z
			s.z -= v * dt
			if s.z < 0.02 {
				put(s, 1)
				continue
			}
			x0, y0 := cx+s.x/oz*cx*0.6, cy+s.y/oz*cy*0.9
			x1, y1 := cx+s.x/s.z*cx*0.6, cy+s.y/s.z*cy*0.9
			l := clamp(1.15 - s.z)
			c := gr.At(s.c)
			if !warp {
				b.Set(int(x1), int(y1), c.Scale(l*l))
				continue
			}
			k := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
			for j := 0; j <= k && k < 200; j++ {
				f := float64(j) / float64(k)
				b.Glow(int(x0+(x1-x0)*f), int(y0+(y1-y0)*f), c, l*l*0.8)
			}
		}
		b.Blit(g)
	})
}
