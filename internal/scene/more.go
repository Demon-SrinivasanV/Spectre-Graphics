package scene

import (
	"math"
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// curve draws a path of points bit by bit, then starts again with the next one.
func curve(e *Env, gr *col.Gradient, secs float64, paths ...[][2]float64) Scene {
	d := e.dots()
	return F(func(g *grid.Grid, t, dt float64) {
		p := paths[int(t/(secs+2))%len(paths)]
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, q := range p {
			x0, y0, x1, y1 = math.Min(x0, q[0]), math.Min(y0, q[1]), math.Max(x1, q[0]), math.Max(y1, q[1])
		}
		s := math.Min(float64(d.W-3)/math.Max(x1-x0, 1e-9), float64(d.H-3)/math.Max(y1-y0, 1e-9))
		ox, oy := (float64(d.W)-s*(x1-x0))/2-s*x0, (float64(d.H)-s*(y1-y0))/2-s*y0
		n := int(clamp(math.Mod(t, secs+2)/secs) * float64(len(p)-1))
		d.Clear()
		for i := 1; i <= n; i++ {
			c := gr.At(frac(float64(i)/float64(len(p))*2 - t*0.1))
			if n-i < len(p)/60+2 && n < len(p)-1 {
				c = col.Hex(0xffffff)
			}
			d.Line(ox+p[i-1][0]*s, oy+p[i-1][1]*s, float64(i), ox+p[i][0]*s, oy+p[i][1]*s, float64(i), c, c)
		}
		d.Blit(g)
	})
}

// turtle walks an L-system string: F forward, + and - turn, [ and ] branch.
func turtle(axiom string, rules map[rune]string, n int, turn, start float64) [][2]float64 {
	s := axiom
	for i := 0; i < n; i++ {
		var b strings.Builder
		for _, r := range s {
			if x, ok := rules[r]; ok {
				b.WriteString(x)
			} else {
				b.WriteRune(r)
			}
		}
		s = b.String()
	}
	x, y, a := 0.0, 0.0, start
	p := [][2]float64{{0, 0}}
	for _, r := range s {
		switch r {
		case 'F', 'G':
			x += math.Cos(a)
			y += math.Sin(a)
			p = append(p, [2]float64{x, y})
		case '+':
			a += turn
		case '-':
			a -= turn
		}
	}
	return p
}

func init() {
	add("hilbert", "geometry", "space-filling curves drawing themselves", func(e *Env) Scene {
		h := map[rune]string{'A': "+BF-AFA-FB+", 'B': "-AF+BFB+FA-"}
		q := math.Pi / 2
		return curve(e, e.grad("rainbow"), 9,
			turtle("A", h, 5, q, 0),
			turtle("F+XF+F+XF", map[rune]string{'X': "XF-F+F-XF+F+XF-F+F-X"}, 4, q, 0),
			turtle("X", map[rune]string{'X': "X+YF++YF-FX--FXFX-YF+", 'Y': "-FX+YFYF++YF+FX--FX-Y"}, 4, math.Pi/3, 0),
			turtle("FX", map[rune]string{'X': "X+YF+", 'Y': "-FX-Y"}, 12, q, 0))
	})
	add("dragon-curve", "geometry", "a strip of paper folded again and again", func(e *Env) Scene {
		return curve(e, e.grad("fire"), 10, turtle("FX", map[rune]string{'X': "X+YF+", 'Y': "-FX-Y"}, 13, math.Pi/2, 0))
	})
	add("snowflake", "geometry", "Koch snowflakes and their cousins", func(e *Env) Scene {
		return curve(e, e.grad("ice"), 8,
			turtle("F--F--F", map[rune]string{'F': "F+F--F+F"}, 4, math.Pi/3, 0),
			turtle("F-F-F-F-F", map[rune]string{'F': "F-F-F++F+F-F"}, 3, 2*math.Pi/5, 0),
			turtle("F+F+F+F", map[rune]string{'F': "F+F-F-FF+F+F-F"}, 3, math.Pi/2, 0))
	})
	add("chaos-game", "geometry", "fractals appearing out of random dots", func(e *Env) Scene {
		gr := e.grad("neon-rainbow")
		d := e.dots()
		x, y := 0.5, 0.5
		last := -1
		return F(func(g *grid.Grid, t, dt float64) {
			k := int(t/9) % 5
			if k != last {
				last = k
				d.Clear()
			}
			s := math.Min(float64(d.W), float64(d.H))
			for i := 0; i < 120+int(s*s/90); i++ {
				var px, py, c float64
				if k == 4 { // Barnsley's fern
					r := e.R.Float64()
					switch {
					case r < 0.01:
						x, y = 0, 0.16*y
					case r < 0.86:
						x, y = 0.85*x+0.04*y, -0.04*x+0.85*y+1.6
					case r < 0.93:
						x, y = 0.2*x-0.26*y, 0.23*x+0.22*y+1.6
					default:
						x, y = -0.15*x+0.28*y, 0.26*x+0.24*y+0.44
					}
					px, py, c = float64(d.W)/2+x*s*0.098, float64(d.H)-1-y*s*0.0985, y/10
				} else {
					n := [4]int{3, 5, 6, 4}[k]
					f := [4]float64{0.5, 0.618, 0.6667, 0.5}[k]
					v := e.R.Intn(n)
					a := float64(v)/float64(n)*2*math.Pi - math.Pi/2
					if k == 3 { // a square needs a rule against repeating itself
						for v == int(y*1e9)%4 {
							v = e.R.Intn(n)
						}
						a = float64(v)/4*2*math.Pi - math.Pi/4
					}
					x, y = x+(cos(a)-x)*f, y+(sin(a)-y)*f
					px, py, c = float64(d.W)/2+x*s*0.49, float64(d.H)/2+y*s*0.49, float64(v)/float64(n)
				}
				d.Plot(int(px), int(py), t, gr.At(frac(c+t*0.02)))
			}
			d.Blit(g)
		})
	})
	add("truchet", "geometry", "turning tiles that weave ribbons", func(e *Env) Scene {
		gr := e.grad("aurora")
		return shader(e, func(u, v, t float64) col.C {
			x, y := u*3.2+t*0.3, v*3.2
			i, j := math.Floor(x), math.Floor(y)
			fx, fy := x-i, y-j
			h := hash(int(i)+500, int(j)+500)
			tw := step(0, 0.25, frac(t*0.23+h*7)) * math.Pi / 2
			a := tw
			if h > 0.5 {
				a += math.Pi / 2
			}
			s, c := math.Sincos(a)
			px, py := (fx-0.5)*c-(fy-0.5)*s+0.5, (fx-0.5)*s+(fy-0.5)*c+0.5
			d := math.Min(math.Abs(math.Hypot(px, py)-0.5), math.Abs(math.Hypot(1-px, 1-py)-0.5))
			k := 1 - step(0.13, 0.22, d)
			return col.Lerp(col.Hex(0x0b0d1a), gr.At(frac(x*0.07+y*0.05+t*0.05)), k*(0.65+0.35*(1-d*5)))
		})
	})
	add("newton", "demoscene", "Newton's method hunting for roots", func(e *Env) Scene {
		gr := e.grad("neon-rainbow")
		return shader(e, func(u, v, t float64) col.C {
			s, c := math.Sincos(t * 0.12)
			z := complex((u*c-v*s)*1.4, (u*s+v*c)*1.4)
			a := complex(1+0.45*sin(t*0.37), 0.35*cos(t*0.29))
			n := 0
			for ; n < 28; n++ {
				z2 := z * z
				d := 3 * z2
				if d == 0 {
					break
				}
				nz := z - a*(z2*z-1)/d
				if e := nz - z; real(e)*real(e)+imag(e)*imag(e) < 1e-6 {
					break
				}
				z = nz
			}
			q := math.Atan2(imag(z), real(z)) / (2 * math.Pi)
			return gr.At(frac(q + 0.02*float64(n))).Scale(1.1 - float64(n)*0.036)
		})
	})
	add("burning-ship", "demoscene", "the Burning Ship fractal, sailing in and out", func(e *Env) Scene {
		gr := e.grad("#0a0406,#5a0a0a,#e8501c,#ffd05a,#fffbe0:loop")
		return shader(e, func(u, v, t float64) col.C {
			z := math.Pow(0.006, 0.5-0.5*cos(t*0.22))
			cx, cy := -1.762+u*z*1.3, -0.028+v*z*1.3
			x, y, n := 0.0, 0.0, 0
			for ; n < 120 && x*x+y*y < 40; n++ {
				x, y = x*x-y*y+cx, 2*math.Abs(x*y)+cy
			}
			if n == 120 {
				return col.RGB(8, 3, 4)
			}
			f := float64(n) + 1 - math.Log2(math.Log(x*x+y*y)/2)
			return gr.At(frac(math.Log(math.Max(f, 0)+2)*0.55 + 0.1))
		})
	})
	add("flow", "geometry", "particles combed by an invisible wind", func(e *Env) Scene {
		gr := e.grad("sunset")
		b := e.buf()
		type p struct{ x, y, l, c float64 }
		ps := make([]p, e.n(float64(b.W*b.H)/9))
		return F(func(g *grid.Grid, t, dt float64) {
			b.Fade(math.Pow(0.09, dt))
			for i := range ps {
				q := &ps[i]
				if q.l -= dt; q.l <= 0 || q.x < 0 || q.y < 0 || q.x >= float64(b.W) || q.y >= float64(b.H) {
					*q = p{e.R.Float64() * float64(b.W), e.R.Float64() * float64(b.H), rnd(e.R, 1, 4), e.R.Float64()}
				}
				a := fbm(q.x*0.022, q.y*0.022, t*0.06) * 4 * math.Pi
				q.x += cos(a) * dt * 15
				q.y += sin(a) * dt * 15
				b.Set(int(q.x), int(q.y), gr.At(frac(a/(4*math.Pi)*1.4+t*0.03)))
			}
			b.Blit(g)
		})
	})
	add("constellation", "space", "drifting points that join hands", func(e *Env) Scene {
		gr := e.grad("#5ad8ff,#b86aff,#ff5ab8")
		d := e.dots()
		type p struct{ x, y, vx, vy float64 }
		ps := make([]p, e.n(math.Min(140, 12+float64(d.W*d.H)/330)))
		for i := range ps {
			ps[i] = p{e.R.Float64() * float64(d.W), e.R.Float64() * float64(d.H), rnd(e.R, -5, 5), rnd(e.R, -5, 5)}
		}
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			for i := range ps {
				q := &ps[i]
				q.x += q.vx * dt
				q.y += q.vy * dt
				if q.x < 0 || q.x > float64(d.W) {
					q.vx = -q.vx
				}
				if q.y < 0 || q.y > float64(d.H) {
					q.vy = -q.vy
				}
			}
			for i, a := range ps {
				for _, b := range ps[i+1:] {
					if r := math.Hypot(a.x-b.x, a.y-b.y); r < 26 {
						k := 0.12 + 0.75*(1-r/26)
						d.Line(a.x, a.y, k, b.x, b.y, k, gr.At(a.x/float64(d.W)).Scale(k), gr.At(b.x/float64(d.W)).Scale(k))
					}
				}
				for o := 0; o < 4; o++ {
					d.Plot(int(a.x)+o%2, int(a.y)+o/2, 9, col.Hex(0xffffff))
				}
			}
			d.Blit(g)
		})
	})
	add("ripples", "nature", "raindrops on a still pond", func(e *Env) Scene {
		gr := e.grad("#04102a,#0a3a6a,#2a9ac8,#dffaff")
		b := e.buf()
		w, h := b.W, b.H
		p, q := make([]float32, w*h), make([]float32, w*h)
		tick := ticker(40, func() {
			if e.R.Float64() < 0.05*e.Density {
				x, y := 1+e.R.Intn(max(1, w-2)), 1+e.R.Intn(max(1, h-2))
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if xx, yy := x+dx, y+dy; xx >= 0 && yy >= 0 && xx < w && yy < h {
							p[yy*w+xx] -= 1.6
						}
					}
				}
			}
			for y := 1; y < h-1; y++ {
				for x := 1; x < w-1; x++ {
					i := y*w + x
					q[i] = ((p[i-1]+p[i+1]+p[i-w]+p[i+w])/2 - q[i]) * 0.984
				}
			}
			p, q = q, p
		})
		return F(func(g *grid.Grid, t, dt float64) {
			tick(dt)
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					i := y*w + x
					s := 0.0
					if x > 0 && y > 0 && x < w-1 && y < h-1 {
						// Differences two apart, because the wave rule moves odd and
						// even squares separately.
						s = float64(p[i+1]-p[i-1]) + float64(p[i+w]-p[i-w])
					}
					b.P[i] = gr.At(clamp(0.36 + s*0.55 + 0.04*sin(float64(x)*0.1+float64(y)*0.2+t)))
				}
			}
			b.Blit(g)
		})
	})
	add("flag", "toys", "a flag rippling in the wind", func(e *Env) Scene {
		gr := e.grad("#ff3a4a,#ff9a2e,#ffe14a,#3fd86a,#2a9aff,#a05aff")
		gr.At(0)
		return shader(e, func(u, v, t float64) col.C {
			x := u + 1.12
			if x > -0.05 && x < 0 {
				return col.Hex(0xb8b8c8).Scale(0.7 + 6*(0.05+x))
			}
			if x < 0 || x > 2.2 {
				return 0
			}
			k := x / 2.2
			wv := sin(x*4.2-t*4.4) + 0.4*sin(x*7+v*2-t*6)
			y := v + 0.06*wv*k + 0.1
			if y < -0.72 || y > 0.72 {
				return 0
			}
			sh := cos(x*4.2-t*4.4)*k*0.3 + 0.12*cos(x*7+v*2-t*6)*k
			return gr.Clamp((y + 0.72) / 1.44).Scale(0.85 - sh)
		})
	})
	add("hearts", "party", "hearts floating up", func(e *Env) Scene {
		gr := e.grad("#ff5a8a,#ff2e5a,#ffb0c8,#c81f6a")
		b := e.buf()
		type ht struct{ x, y, s, v, p float64 }
		hs := make([]ht, e.n(6+float64(e.W*e.H)/130))
		mk := func(any bool) ht {
			s := rnd(e.R, 2, 6)
			y := float64(b.H) + s*2
			if any {
				y = e.R.Float64() * float64(b.H)
			}
			return ht{e.R.Float64() * float64(b.W), y, s, rnd(e.R, 5, 13), e.R.Float64() * 9}
		}
		for i := range hs {
			hs[i] = mk(true)
		}
		return F(func(g *grid.Grid, t, dt float64) {
			b.Clear()
			for i := range hs {
				h := &hs[i]
				h.y -= h.v * dt
				if h.y < -h.s*2 {
					*h = mk(false)
				}
				cx := h.x + sin(t*1.3+h.p)*2.4
				s := h.s * (1 + 0.1*math.Pow(math.Max(0, sin(t*5+h.p)), 6))
				for y := -s * 1.3; y <= s*1.3; y++ {
					for x := -s * 1.3; x <= s*1.3; x++ {
						u, v := x/s*1.1, -y/s*1.1
						if k := u*u + v*v - 1; k*k*k-u*u*v*v*v <= 0 {
							b.Set(int(cx+x), int(h.y+y), gr.At(frac(h.p)).Scale(0.8+0.25*(v-u*0.5)))
						}
					}
				}
			}
			b.Blit(g)
		})
	})
	add("confetti", "party", "a cannon's worth of paper", func(e *Env) Scene {
		gr := e.grad("candy")
		type bit struct{ x, y, vx, vy, p, c float64 }
		var bs []bit
		next := 0.0
		return F(func(g *grid.Grid, t, dt float64) {
			dt = math.Min(dt, 0.08)
			w, h := float64(g.W), float64(g.H)
			if next -= dt; next < 0 {
				next = 1.9
				side := e.R.Intn(3)
				for i := 0; i < e.n(26+w*h/24); i++ {
					b := bit{0, h, rnd(e.R, 0.25, 1.1) * w, -rnd(e.R, 0.7, 1.75) * h, e.R.Float64() * 9, e.R.Float64()}
					if side == 1 {
						b.x, b.vx = w, -b.vx
					} else if side == 2 {
						b.x, b.vx = w/2, rnd(e.R, -0.6, 0.6)*w
					}
					bs = append(bs, b)
				}
			}
			q := bs[:0]
			for _, b := range bs {
				b.vx *= math.Pow(0.3, dt)
				b.vy = math.Min(b.vy+h*1.5*dt, h*0.3)
				b.x += (b.vx + sin(t*5+b.p)*3) * dt
				b.y += b.vy * dt
				if b.y > h+1 {
					continue
				}
				r := []rune("▀■▄▌◆▐●▖")[int(frac(t*1.7+b.p)*8)]
				g.Set(int(b.x), int(b.y), r, gr.At(b.c).Scale(0.72+0.4*math.Abs(sin(t*8+b.p))))
				q = append(q, b)
			}
			bs = q
		})
	})
	add("balloons", "party", "balloons let go on purpose", func(e *Env) Scene {
		gr := e.grad("candy")
		b := e.buf()
		type bl struct{ x, y, s, v, p, c float64 }
		bs := make([]bl, e.n(4+float64(e.W)/11))
		mk := func(any bool) bl {
			s := rnd(e.R, 0.07, 0.14) * math.Max(30, float64(b.H))
			y := float64(b.H) + s*1.5
			if any {
				y = e.R.Float64() * float64(b.H) * 1.4
			}
			return bl{e.R.Float64() * float64(b.W), y, s, rnd(e.R, 0.09, 0.2) * float64(b.H), e.R.Float64() * 9, e.R.Float64()}
		}
		for i := range bs {
			bs[i] = mk(true)
		}
		return F(func(g *grid.Grid, t, dt float64) {
			for y := 0; y < b.H; y++ {
				c := col.Lerp(col.Hex(0x3a8ae0), col.Hex(0xcdeeff), float64(y)/float64(b.H))
				for x := 0; x < b.W; x++ {
					b.P[y*b.W+x] = c
				}
			}
			for i := range bs {
				q := &bs[i]
				q.y -= q.v * dt
				if q.y < -q.s*3 {
					*q = mk(false)
				}
				cx := q.x + sin(t*0.8+q.p)*2
				for k := 0.0; k < q.s*2.2; k++ {
					b.Set(int(cx+sin(k*0.5+t*2+q.p)*1.1), int(q.y+q.s*1.25+k), col.Hex(0xf0f0f0))
				}
				for y := -q.s * 1.2; y <= q.s*1.25; y++ {
					for x := -q.s; x <= q.s; x++ {
						r := math.Hypot(x/q.s, y/q.s/1.2)
						if y > q.s*0.9 {
							r = math.Hypot(x/q.s*1.3, y/q.s/1.25)
						}
						if r <= 1 {
							l := math.Hypot(x/q.s+0.35, y/q.s+0.45)
							c := gr.At(q.c).Scale(1.05 - 0.35*r*r)
							if l < 0.26 {
								c = col.Lerp(c, col.Hex(0xffffff), 0.75)
							}
							b.Set(int(cx+x), int(q.y+y), c)
						}
					}
				}
			}
			b.Blit(g)
		})
	})
	add("lanterns", "party", "paper lanterns rising over a river", func(e *Env) Scene {
		b := e.buf()
		gl := e.grad("#ffd88a,#ff9a3a")
		type ln struct{ x, y, s, p float64 }
		ls := make([]ln, e.n(10+float64(e.W*e.H)/60))
		for i := range ls {
			ls[i] = ln{e.R.Float64(), e.R.Float64() * 1.2, math.Pow(e.R.Float64(), 1.6), e.R.Float64() * 9}
		}
		return F(func(g *grid.Grid, t, dt float64) {
			hz := int(float64(b.H) * 0.8)
			for y := 0; y < b.H; y++ {
				c := col.Lerp(col.Hex(0x050818), col.Hex(0x2a1a3a), float64(y)/float64(hz))
				if y > hz {
					c = col.Hex(0x0c0a1c)
				}
				for x := 0; x < b.W; x++ {
					b.P[y*b.W+x] = c
				}
			}
			for i := range ls {
				l := &ls[i]
				l.y -= dt * (0.02 + 0.05*l.s)
				if l.y < -0.1 {
					l.y, l.x = 1, e.R.Float64()
				}
				x, y := l.x*float64(b.W)+sin(t*0.5+l.p)*3*l.s, l.y*float64(hz)
				s := (0.6 + 2*l.s) * math.Max(1, float64(b.H)/50)
				fl := 0.85 + 0.15*noise(t*5, l.p, 0)
				for dy := -s * 3; dy <= s*3; dy++ {
					for dx := -s * 3; dx <= s*3; dx++ {
						if int(y+dy) >= hz {
							continue
						}
						if math.Abs(dx) <= s*(0.8+0.15*dy/s) && math.Abs(dy) <= s*1.2 {
							b.Set(int(x+dx), int(y+dy), gl.At(clamp(0.6-dy/s*0.5)).Scale(fl*(0.55+0.5*l.s)))
						} else {
							b.Glow(int(x+dx), int(y+dy), gl.At(0.5), 0.22*fl*math.Exp(-math.Hypot(dx, dy)/s))
						}
					}
				}
				ry := float64(hz) + (float64(hz)-y)*0.22 + 1
				b.Glow(int(x+sin(t*3+ry)*0.8), int(ry), gl.At(0.7), 0.35*fl*(0.4+l.s))
			}
			b.Blit(g)
		})
	})
	add("atom", "space", "electrons whizzing around a nucleus", func(e *Env) Scene {
		gr := e.grad("#2af6ff,#ff3fd0,#ffe14a,#5aff8a")
		d := e.dots()
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			r := math.Min(float64(d.W), float64(d.H)) * 0.46
			cx, cy := float64(d.W)/2, float64(d.H)/2
			at := func(o int, a float64) vec {
				return vec{cos(a), sin(a) * 0.32, sin(a) * 0.9}.rotZ(float64(o)*math.Pi/4 + t*0.15).rotY(t * 0.4)
			}
			for o := 0; o < 4; o++ {
				c := gr.At(float64(o) / 4)
				var p vec
				for k := 0; k <= 120; k++ {
					q := at(o, float64(k)/120*2*math.Pi)
					if k > 0 {
						d.Line(cx+p.x*r, cy+p.y*r, p.z, cx+q.x*r, cy+q.y*r, q.z, c.Scale(0.32+0.2*p.z), c.Scale(0.32+0.2*q.z))
					}
					p = q
				}
				for tr := 0; tr < 12; tr++ {
					q := at(o, t*(2.4+0.3*float64(o))+float64(o)-float64(tr)*0.05)
					s := 1.6 + q.z*0.6
					for y := -s; y <= s; y++ {
						for x := -s; x <= s; x++ {
							if x*x+y*y <= s*s*(1-float64(tr)/14) {
								d.Plot(int(cx+q.x*r+x), int(cy+q.y*r+y), q.z+1, col.Lerp(col.Hex(0xffffff), c, float64(tr)/5))
							}
						}
					}
				}
			}
			for i := 0; i < 14; i++ {
				q := vec{hash(i, 1) - 0.5, hash(i, 2) - 0.5, hash(i, 3) - 0.5}.unit().mul(r * 0.09).turn(t * 1.6)
				c := col.Hex([2]uint32{0xff5a4a, 0x5a8aff}[i%2])
				s := r * 0.055
				for y := -s; y <= s; y++ {
					for x := -s; x <= s; x++ {
						if x*x+y*y <= s*s {
							d.Plot(int(cx+q.x+x), int(cy+q.y+y), 3+q.z/r, c.Scale(1.05-0.35*math.Hypot(x+s/3, y+s/3)/s))
						}
					}
				}
			}
			d.Blit(g)
		})
	})
	add("cradle", "toys", "Newton's cradle, clicking away", func(e *Env) Scene {
		gr := e.grad("#8fd8ff,#c8b8ff,#ffc8e8,#ffe8b0,#b8ffd8")
		b := e.buf()
		return F(func(g *grid.Grid, t, dt float64) {
			b.Clear()
			w, h := float64(b.W), float64(b.H)
			r := math.Min(w/16, h/9)
			l := h * 0.62
			x0, y0 := w/2-4*r, h*0.1
			for x := int(x0 - 3*r); x <= int(x0+11*r); x++ {
				b.Set(x, int(y0), col.Hex(0x9a8a7a))
				b.Set(x, int(y0)-1, col.Hex(0xc8b8a0))
			}
			a := sin(t*3.1) * 0.7
			for i := 0; i < 5; i++ {
				q := 0.0
				if i == 0 && a < 0 || i == 4 && a > 0 {
					q = a
				}
				px := x0 + float64(i)*2*r
				bx, by := px+sin(q)*l, y0+cos(q)*l
				for k := 0.0; k < l-r; k++ {
					b.Set(int(px+(bx-px)*k/l), int(y0+(by-y0)*k/l), col.Hex(0x5a6080))
				}
				for y := -r; y <= r; y++ {
					for x := -r; x <= r; x++ {
						if d := math.Hypot(x, y) / r; d <= 1 {
							k := 1.1 - 0.75*math.Hypot(x/r+0.35, y/r+0.35)*0.7
							c := gr.At(float64(i) / 5).Scale(k)
							if math.Hypot(x/r+0.35, y/r+0.4) < 0.24 {
								c = col.Hex(0xffffff)
							}
							b.Set(int(bx+x), int(by+y), c)
						}
					}
				}
			}
			b.Blit(g)
		})
	})
	add("gears", "toys", "clockwork that meshes", func(e *Env) Scene {
		gr := e.grad("#ffc84a,#c87a3a,#8a9ab0,#e8a05a")
		gr.At(0)
		type gear struct {
			x, y, r float64
			n       int
			a, v, c float64
		}
		gs := []gear{{0, 0, 0.42, 16, 0, 1, 0}}
		put := func(from int, ang float64, n int) {
			f := gs[from]
			r := f.r * float64(n) / float64(f.n)
			d := f.r + r
			v := -f.v * float64(f.n) / float64(n)
			// Line a gap of the new gear up with a tooth of the old one.
			a := math.Pi/float64(n) + ang + math.Pi - (f.a-ang)*float64(f.n)/float64(n)*-1
			gs = append(gs, gear{f.x + cos(ang)*d, f.y + sin(ang)*d, r, n, a, v, float64(len(gs)) * 0.27})
		}
		put(0, 0.35, 10)
		put(0, 2.6, 12)
		put(1, -0.9, 20)
		put(2, 3.9, 18)
		put(0, -1.7, 8)
		put(3, 0.8, 14)
		put(4, 2.6, 10)
		return shader(e, func(u, v, t float64) col.C {
			for _, q := range gs {
				dx, dy := u-q.x, v-q.y
				r := math.Hypot(dx, dy)
				if r > q.r*1.16 {
					continue
				}
				a := math.Atan2(dy, dx) - q.a - q.v*t*0.6
				k := cos(a * float64(q.n))
				if r > q.r+0.045*clamp(k*2.5+0.2)*2-0.045 {
					continue
				}
				c := gr.At(frac(q.c)).Scale(0.75 + 0.25*sin(math.Atan2(dy, dx)*2+0.7))
				if r < q.r*0.16 {
					return col.Hex(0x0a0a10)
				}
				if r > q.r*0.34 && r < q.r*0.72 && frac(a/(2*math.Pi)*5) > 0.24 {
					continue
				}
				if r > q.r*0.86 {
					c = c.Scale(1.15)
				}
				return c
			}
			return col.Hex(0x0e1018)
		})
	})
	add("hourglass", "time", "a minute, one grain at a time", func(e *Env) Scene {
		sand := e.grad("#ffe8a0,#e8b04a,#c8843a")
		b := e.buf()
		const span = 60.0
		return F(func(g *grid.Grid, t, dt float64) {
			b.Clear()
			h := float64(b.H) - 2
			w := math.Min(h*0.36, float64(b.W)/2-2)
			cx, cy := float64(b.W)/2, float64(b.H)/2
			f := math.Mod(t, span) / span
			half := h/2 - 2
			wide := func(y float64) float64 { // inner half width at height y from the neck
				k := math.Abs(y) / half
				return math.Max(0.8, w*0.86*math.Pow(math.Min(1, k*1.12), 0.8))
			}
			for y := -half; y <= half; y++ {
				r := wide(y)
				for x := -r - 1; x <= r+1; x++ {
					c := col.C(0)
					edge := math.Abs(x) > r
					switch {
					case edge:
						c = col.Hex(0xa8c8e8)
					case y < 0 && -y < half*math.Pow(1-f, 0.62)*0.9+math.Abs(x)*0.12 && f < 1:
						c = sand.At(hash(int(x)+50, int(y+f*half*3)+90))
					case y > 0 && half-y < half*math.Pow(f, 0.62)*0.95-math.Abs(x)*0.42+1:
						c = sand.At(hash(int(x)+50, int(y)+90))
					case y >= 0 && math.Abs(x) < 0.6 && f < 0.995:
						if hash(int(y-t*30), 3) > 0.25 {
							c = sand.At(0.2)
						}
					case x < -r*0.55 && x > -r*0.75:
						c = col.Hex(0x1c2a3c)
					}
					if c.Ok() {
						b.Set(int(math.Round(cx+x)), int(cy+y), c)
					}
				}
			}
			for x := -w - 1; x <= w+1; x++ {
				for k := 0; k < 2; k++ {
					b.Set(int(math.Round(cx+x)), int(cy-half)-1-k, col.Hex(0xb8743a).Scale(1-0.2*float64(k)))
					b.Set(int(math.Round(cx+x)), int(cy+half)+1+k, col.Hex(0xb8743a).Scale(1-0.2*float64(k)))
				}
			}
			b.Blit(g)
		})
	})
	add("plasma-globe", "toys", "lightning in a glass ball", func(e *Env) Scene {
		gr := e.grad("#3a0a6a,#a03aff,#ff8aff,#ffffff")
		return shader(e, func(u, v, t float64) col.C {
			v += 0.08
			r, a := math.Hypot(u, v), math.Atan2(v, u)
			if r > 0.86 {
				if v > 0.62 && math.Abs(u) < 0.42+(v-0.7)*0.5 && v < 1.06 {
					return col.Hex(0x3a3f55).Scale(0.75 + 0.5*(0.4-math.Abs(u)))
				}
				return 0
			}
			k := 0.0
			for i := 0; i < 7; i++ {
				f := float64(i)
				b := f*0.9 + sin(t*0.4+f*3)*0.7 + 0.55*(fbm(r*3.4-t*1.4, f*9, t*0.7)-0.5)*2*r
				d := math.Abs(math.Mod(a-b+5*math.Pi, 2*math.Pi)-math.Pi) * r
				k += 0.017 / (d + 0.012) * (0.55 + 0.45*noise(t*6, f, 0))
			}
			k = k*0.36 + 0.10*math.Exp(-(0.86-r)*14)*3
			if r < 0.13 {
				return col.Lerp(gr.At(1), gr.At(0.6), r/0.13)
			}
			c := gr.At(clamp(k))
			if k < 0.2 {
				c = col.Lerp(col.Hex(0x0a0418), gr.At(0.2), k*4)
			}
			if h := math.Hypot(u+0.38, v+0.42); h < 0.16 {
				c = c.Add(col.Hex(0xffffff).Scale(0.32 * (1 - h/0.16)))
			}
			return c
		})
	})
	add("lighthouse", "places", "a beam sweeping over a dark sea", func(e *Env) Scene {
		return shader(e, func(u, v, t float64) col.C {
			hz := 0.45
			lx, ly := -0.75, -0.32
			c := col.Lerp(col.Hex(0x04060f), col.Hex(0x14243f), clamp((v+1)*0.6))
			if v < hz && hash(int(u*70+900), int(v*70+900)) > 0.988 {
				c = c.Add(col.Hex(0x9ab0ff).Scale(0.5))
			}
			if v >= hz {
				w := sin((v-hz)*60/(v-hz+0.3)+t*2+u*4)*0.5 + 0.5
				c = col.Lerp(col.Hex(0x061426), col.Hex(0x12324f), w*0.7)
			}
			a := t * 0.9
			for i := 0; i < 2; i++ { // two beams, foreshortened as they turn
				q := a + float64(i)*math.Pi
				dir, face := cos(q), sin(q)
				dx, dy := u-lx, v-ly
				if dx*dir > 0 {
					along := math.Abs(dx)
					sp := math.Abs(dy) / (0.03 + along*0.13)
					k := math.Exp(-sp*sp*1.6) * math.Abs(dir) * math.Exp(-along*0.55) * 0.75
					if v >= hz {
						k *= 1.4
					}
					c = c.Add(col.Hex(0xfff0b0).Scale(k))
				}
				if face > 0.86 {
					c = c.Add(col.Hex(0xfff6d8).Scale(math.Exp(-math.Hypot(dx, dy)*6) * (face - 0.86) * 9))
				}
			}
			tw := 0.075 + (v-ly)*0.055
			if v > ly+0.06 && v < 0.5 && math.Abs(u-lx) < tw {
				sh := 0.45 + 0.4*(1-math.Abs(u-lx-0.03)/tw)
				if int(math.Floor((v-ly)*7))%2 == 0 {
					return col.Hex(0xd8382e).Scale(sh)
				}
				return col.Hex(0xf0ece0).Scale(sh)
			}
			if math.Abs(u-lx) < 0.06 && v > ly-0.06 && v <= ly+0.06 {
				return col.Hex(0xfff0a0)
			}
			if v > ly-0.13 && v <= ly-0.06 && math.Abs(u-lx) < (v-ly+0.13)*1.1 {
				return col.Hex(0x7a2020)
			}
			if v > 0.42+0.5*math.Pow(math.Abs(u-lx)*1.4, 2) {
				return col.Hex(0x14120f).Add(col.Hex(0x2a2620).Scale(fbm(u*9, v*9, 0)))
			}
			return c
		})
	})
	add("road", "places", "a night drive on an endless highway", func(e *Env) Scene {
		b := e.buf()
		neon := e.grad("#ff3fd0,#2af6ff")
		return F(func(g *grid.Grid, t, dt float64) {
			w, h := float64(b.W), float64(b.H)
			hz := h * 0.42
			pos := t * 26
			for y := 0; y < b.H; y++ {
				fy := float64(y)
				if fy < hz {
					c := col.Lerp(col.Hex(0x070618), col.Hex(0x5a1f5a), math.Pow(fy/hz, 2))
					for x := 0; x < b.W; x++ {
						q := c
						if m := fbm(float64(x)*0.05+3+t*0.02, 2, 0) * h * 0.24; hz-fy < m {
							q = col.Hex(0x120a24)
						} else if hash(x, y) > 0.993 {
							q = q.Add(col.Hex(0x8090c0))
						}
						b.P[y*b.W+x] = q
					}
					continue
				}
				p := (fy - hz + 1) / (h - hz)
				z := 1 / p
				bend := (sin((pos+z*7)*0.021)*1.1 + sin((pos+z*7)*0.009)) * (1 - p) * (1 - p) * w * 0.32
				cx := w/2 + bend
				rw := p * w * 0.46
				seg := int(math.Floor((pos + z*7) / 5))
				for x := 0; x < b.W; x++ {
					d := (float64(x) - cx) / rw
					var c col.C
					switch a := math.Abs(d); {
					case a < 0.02+0.01/p*0.3 && seg%2 == 0:
						c = col.Hex(0xfff0c0)
					case a < 0.93:
						c = col.Hex(0x1c1c2a)
						if seg%2 == 0 {
							c = col.Hex(0x20202f)
						}
						c = c.Add(col.Hex(0xfff0b0).Scale(0.34 * math.Exp(-math.Pow(math.Abs(a-0.42)*3, 2)) * p * (1 - p) * 3))
					case a < 1.03:
						c = neon.At(float64(seg&7) / 7)
					default:
						c = col.Hex(0x0a1420)
						if seg%4 < 2 {
							c = col.Hex(0x0d1a28)
						}
					}
					b.P[y*b.W+x] = c.Scale(0.5 + 0.6*p)
				}
			}
			for k := 0; k < 12; k++ { // roadside lamps
				z := float64(k)*4 + 4 - math.Mod(pos/7, 4)
				if z < 1.05 {
					continue
				}
				p := 1 / z
				bend := (sin((pos+z*7)*0.021)*1.1 + sin((pos+z*7)*0.009)) * (1 - p) * (1 - p) * w * 0.32
				y := hz + p*(h-hz)
				for _, s := range [2]float64{-1, 1} {
					x := w/2 + bend + s*p*w*0.56
					l := p * h * 0.75
					for q := 0.0; q < l; q++ {
						b.Set(int(x), int(y-q), col.Hex(0x4a4a66).Scale(0.4+p))
					}
					r := math.Max(0.6, p*2.4)
					for dy := -r * 2; dy <= r*2; dy++ {
						for dx := -r * 2; dx <= r*2; dx++ {
							b.Glow(int(x-s*p*w*0.03+dx), int(y-l+dy), neon.At(0.5+0.49*s), math.Exp(-math.Hypot(dx, dy)/r*1.4))
						}
					}
				}
			}
			b.Blit(g)
		})
	})
	add("jellyfish", "nature", "jellyfish pulsing in the deep", func(e *Env) Scene {
		gr := e.grad("#ff8ad8,#8a8aff,#5af0e8,#ffc88a")
		b := e.buf()
		type jf struct{ x, y, s, p, c float64 }
		js := make([]jf, e.n(3+float64(e.W)/24))
		for i := range js {
			js[i] = jf{e.R.Float64(), e.R.Float64(), rnd(e.R, 0.07, 0.15), e.R.Float64() * 9, e.R.Float64()}
		}
		return F(func(g *grid.Grid, t, dt float64) {
			w, h := float64(b.W), float64(b.H)
			for y := 0; y < b.H; y++ {
				c := col.Lerp(col.Hex(0x0a2a5a), col.Hex(0x020612), float64(y)/h)
				for x := 0; x < b.W; x++ {
					b.P[y*b.W+x] = c
				}
			}
			for i := range js {
				j := &js[i]
				pulse := math.Max(0, sin(t*2+j.p))
				j.y -= dt * (0.015 + 0.075*pulse)
				j.x += sin(t*0.3+j.p) * dt * 0.012
				if j.y < -0.35 {
					j.y, j.x = 1.15, e.R.Float64()
				}
				s := j.s * math.Max(36, h)
				cx, cy := j.x*w, j.y*h
				bw, bh := s*(1-0.24*pulse), s*(0.75+0.2*pulse)
				c := gr.At(frac(j.c))
				for k := 0; k < 7; k++ {
					o := (float64(k)/6 - 0.5) * 1.6
					for q := 0.0; q < s*2.2; q++ {
						f := q / (s * 2.2)
						b.Glow(int(cx+o*bw+sin(q*0.28-t*3+j.p+float64(k))*(0.6+f*2.6)), int(cy+q), c, 0.42*(1-f))
					}
				}
				for y := -bh; y <= bh*0.25; y++ {
					for x := -bw; x <= bw; x++ {
						r := math.Hypot(x/bw, y/bh)
						if y > 0 {
							r = math.Hypot(x/bw, y/bh*2.6)
							if frac(x/bw*2.5+0.5) < 0.3 {
								continue
							}
						}
						if r <= 1 {
							b.Glow(int(cx+x), int(cy+y), c, 0.22+0.6*math.Pow(r, 4)+0.4*math.Exp(-math.Hypot(x/bw, y/bh+0.4)*4)*(0.6+pulse))
						}
					}
				}
			}
			b.Blit(g)
		})
	})
	add("candle", "nature", "one quiet candle", func(e *Env) Scene {
		gr := e.grad("#3a0f02,#e8601c,#ffb83a,#fff4c8")
		return shader(e, func(u, v, t float64) col.C {
			fl := noise(t*3.1, 1, 0) - 0.5
			gust := math.Pow(noise(t*0.31, 7, 0), 4) * 3
			glow := math.Exp(-math.Hypot(u, v+0.1)*1.9) * (0.5 + 0.12*fl)
			c := col.Hex(0x05030a).Add(col.Hex(0xff8a2a).Scale(glow * 0.75))
			if v > 0.3 && v < 0.94 && math.Abs(u) < 0.19 {
				k := 1 - math.Abs(u-0.04)/0.23
				w := col.Lerp(col.Hex(0x9a7a5a), col.Hex(0xfff0d0), k)
				w = col.Lerp(w, col.Hex(0xffa84a), math.Exp(-(v-0.3)*4.5)*0.75)
				return w.Scale(0.35 + 0.65*math.Exp(-(v-0.3)*1.1))
			}
			if d := math.Hypot(u/0.44, (v-0.95)/0.09); d < 1 {
				return col.Hex(0xb8863a).Scale(0.35 + 0.6*(1-d))
			}
			if math.Abs(u-0.01) < 0.013 && v > 0.19 && v <= 0.3 {
				return col.Hex(0x2a1a10)
			}
			h := (0.24 - v) / (0.62 + 0.10*fl)
			if h > -0.05 && h < 1 {
				x := u - h*h*(0.16*fl+0.12*gust*sin(t*9)) - 0.015*sin(t*7+h*6)*h
				w := 0.125 * math.Pow(math.Max(0, 1-h), 0.72) * math.Pow(math.Max(0, h+0.06), 0.36) * 1.5
				if q := 1 - math.Abs(x)/w; w > 0 && q > 0 {
					f := gr.At(clamp(0.24 + q*1.1 - h*0.35))
					if h < 0.16 {
						f = col.Lerp(f, col.Hex(0x3a6aff), (0.16-h)*4.6)
					}
					return col.Lerp(c, f, clamp(q*3.4))
				}
			}
			return c
		})
	})
	add("koi", "nature", "koi circling under lily pads", func(e *Env) Scene {
		b := e.buf()
		type fish struct{ r, a, v, c, p float64 }
		fs := make([]fish, e.n(4+float64(e.W*e.H)/300))
		for i := range fs {
			fs[i] = fish{rnd(e.R, 0.25, 0.95), e.R.Float64() * 7, rnd(e.R, 0.25, 0.5) * float64(1-2*(i%2)), e.R.Float64(), e.R.Float64() * 9}
		}
		skin := e.grad("#ff6a2a,#fff4e8,#ffb02a,#e83a2a")
		return F(func(g *grid.Grid, t, dt float64) {
			w, h := float64(b.W), float64(b.H)
			each(b.H, func(y int) {
				for x := 0; x < b.W; x++ {
					n := fbm(float64(x)*0.05+t*0.1, float64(y)*0.05, t*0.12)
					ca := math.Pow(1-math.Abs(noise(float64(x)*0.11+t*0.2, float64(y)*0.11, t*0.4)-0.5)*2, 9)
					b.P[y*b.W+x] = col.Lerp(col.Hex(0x0a3a44), col.Hex(0x1f7a7a), n).Add(col.Hex(0xbff0e0).Scale(ca * 0.2))
				}
			})
			s := math.Max(1, h/44)
			for _, f := range fs {
				at := func(q float64) (float64, float64) {
					a := f.a + (t-q)*f.v
					return w/2 + cos(a)*f.r*w*0.44 + sin(a*2.3+f.p)*4*s, h/2 + sin(a)*f.r*h*0.42 + cos(a*1.7+f.p)*3*s
				}
				for k := 13; k >= 0; k-- {
					q := float64(k)
					x, y := at(q * 0.62 * s / (math.Abs(f.v) * f.r * w * 0.35))
					x2, y2 := at((q + 1) * 0.62 * s / (math.Abs(f.v) * f.r * w * 0.35))
					dx, dy := x-x2, y-y2
					l := math.Max(math.Hypot(dx, dy), 1e-6)
					wig := sin(t*7-q*0.7+f.p) * q * 0.09 * s
					x, y = x-dy/l*wig, y+dx/l*wig
					r := s * (2.2 - math.Abs(q-3)*0.24)
					if k > 10 {
						r = s * (0.5 + (q-10)*0.65)
					}
					for yy := -r; yy <= r; yy++ {
						for xx := -r; xx <= r; xx++ {
							if xx*xx+yy*yy <= r*r {
								c := skin.At(frac(f.c))
								if hash(k/3, int(f.p*100)) > 0.5 {
									c = col.Hex(0xfff8f0)
								}
								b.Set(int(x+xx), int(y+yy), c.Scale(0.82+0.2*(-yy/r)))
							}
						}
					}
				}
			}
			for i := 0; i < 5+b.W/30; i++ {
				px, py, r := hash(i, 11)*w+sin(t*0.3+float64(i))*1.5, hash(i, 12)*h, (2.6+3.4*hash(i, 13))*s
				ca := hash(i, 14) * 6.28
				for y := -r; y <= r; y++ {
					for x := -r; x <= r; x++ {
						d, a := math.Hypot(x, y)/r, math.Atan2(y, x)
						if d <= 1 && math.Abs(math.Mod(a-ca+3*math.Pi, 2*math.Pi)-math.Pi) > 0.28 {
							b.Set(int(px+x), int(py+y), col.Hex(0x3f9a4a).Scale(0.72+0.3*d+0.12*sin(a*9)))
						}
					}
				}
				if hash(i, 15) > 0.6 {
					for k := 0.0; k < 6.28; k += 0.5 {
						b.Set(int(px+cos(k)*s*1.2), int(py+sin(k)*s*1.2), col.Hex(0xffa8d0))
					}
					b.Set(int(px), int(py), col.Hex(0xffe86a))
				}
			}
			b.Blit(g)
		})
	})
	add("dunes", "places", "sand dunes under a turning sky", func(e *Env) Scene {
		sky := []*col.Gradient{col.New(col.Hex(0x1a1a4a), col.Hex(0xff8a5a)), col.New(col.Hex(0x2a8ae0), col.Hex(0xcdeeff)), col.New(col.Hex(0x3a1a5a), col.Hex(0xff6a4a)), col.New(col.Hex(0x02030f), col.Hex(0x1a2448))}
		for _, s := range sky {
			s.At(0)
		}
		return shader(e, func(u, v, t float64) col.C {
			day := math.Mod(t*0.09, 1) * 4
			i, f := int(day), step(0, 1, frac(day))
			y := clamp((v + 1) * 0.72)
			c := col.Lerp(sky[i%4].Clamp(y), sky[(i+1)%4].Clamp(y), f)
			night := clamp(math.Abs(math.Mod(day+0.4, 4)-3.4) * -1.4 * 1)
			if d := math.Abs(day - 3); d < 1 || day < 0.5 {
				night = clamp(1.2 - d)
			}
			if night > 0 && hash(int(u*70+900), int(v*70+900)) > 0.985 {
				c = c.Add(col.Hex(0xcfd8ff).Scale(night * 0.8))
			}
			a := (day/3 - 0.12) * math.Pi
			if d := math.Hypot(u+cos(a)*1.3, v-0.25+sin(a)*1.05); d < 0.13 {
				c = col.Hex(0xfff4c8)
			} else {
				c = c.Add(col.Hex(0xffb86a).Scale(math.Exp(-d*4) * 0.45 * (1 - night)))
			}
			light := 0.35 + 0.65*clamp(1.25-math.Abs(day-1.1)*0.62)
			for k := 0; k < 4; k++ {
				q := float64(k)
				px := u*(1.1-q*0.16) + q*3 + t*(0.012+0.02*q)
				r := 0.12 + 0.2*q - 0.32*math.Pow(math.Abs(sin(px*(1.5-q*0.12)+q)), 1.4)*(0.55+0.2*q)
				if v > r {
					sl := cos(px*(1.5-q*0.12)+q) * sin(px*(1.5-q*0.12)+q)
					s := col.Lerp(col.Hex(0x8a4a2a), col.Hex(0xf0b86a), clamp(0.5+sl*0.9-(v-r)*0.3))
					s = s.Scale(1 + 0.05*sin((v-r)*60+px*14))
					c = col.Lerp(s, c, 0.45-0.14*q).Scale(light)
				}
			}
			return c
		})
	})
	add("breakout", "games", "a wall, a ball and endless patience", breakout)
	add("asteroids", "games", "a lone ship among the rocks", asteroids)
	add("code", "terminal", "someone very busy writing software", typing)
}

func breakout(e *Env) Scene {
	gr := e.grad("rainbow")
	b := e.buf()
	w, h := float64(b.W), float64(b.H)
	bw := 6
	cols, rows := max(1, b.W/bw), min(8, max(2, b.H/6))
	ox := (b.W - cols*bw) / 2
	var br []bool
	left := 0
	reset := func() {
		br = make([]bool, cols*rows)
		for i := range br {
			br[i] = true
		}
		left = len(br)
	}
	reset()
	x, y, vx, vy := w/2, h*0.7, h*0.5, -h*0.8
	px := w / 2
	pw := math.Max(4, w*0.09)
	var ps []spark
	return F(func(g *grid.Grid, t, dt float64) {
		dt = math.Min(dt, 0.05)
		b.Fade(math.Pow(0.0008, dt))
		for s := 0; s < 4; s++ {
			x += vx * dt / 4
			y += vy * dt / 4
			if x < 0 || x > w-1 {
				vx = -vx
				x = math.Max(0, math.Min(w-1, x))
			}
			if y < 0 {
				vy, y = math.Abs(vy), 0
			}
			if y > h-4 && vy > 0 {
				if math.Abs(x-px) < pw+1.5 {
					vy = -math.Abs(vy)
					vx += (x - px) / pw * h * 0.45
					vx = math.Max(-h, math.Min(h, vx))
				} else if y > h {
					x, y, vx, vy = w/2, h*0.7, rnd(e.R, -0.6, 0.6)*h, -h*0.8
				}
			}
			i, j := (int(x)-ox)/bw, (int(y)-3)/3
			if int(x) >= ox && i < cols && y >= 3 && j < rows && br[j*cols+i] {
				br[j*cols+i] = false
				left--
				vy = -vy
				for k := 0; k < 10; k++ {
					a, v := e.R.Float64()*6.28, rnd(e.R, 4, 20)
					ps = append(ps, spark{x, y, cos(a) * v, sin(a) * v, 0.6, 0.6, gr.At(float64(j) / float64(rows))})
				}
			}
		}
		if left == 0 {
			reset()
		}
		aim := x
		if vy < 0 {
			aim = x*0.4 + w/2*0.6
		}
		aim += sin(t*2.3) * pw * 0.7
		px += math.Max(-w*0.9, math.Min(w*0.9, (aim-px)*9)) * dt
		for i, on := range br {
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < bw-1; dx++ {
					c := col.C(0)
					if on {
						c = gr.At(float64(i/cols) / float64(rows)).Scale(1 - 0.18*float64(dy))
					}
					if on || !b.P[min(len(b.P)-1, (3+i/cols*3+dy)*b.W+ox+i%cols*bw+dx)].Ok() {
						b.Set(ox+i%cols*bw+dx, 3+i/cols*3+dy, c)
					}
				}
			}
		}
		q := ps[:0]
		for _, p := range ps {
			p.life -= dt
			p.x += p.vx * dt
			p.y += p.vy*dt + 6*dt
			if p.life > 0 {
				b.Glow(int(p.x), int(p.y), p.c, p.life/p.max)
				q = append(q, p)
			}
		}
		ps = q
		for k := -pw; k <= pw; k++ {
			b.Set(int(px+k), b.H-2, col.Hex(0xe8ecff))
			b.Set(int(px+k), b.H-1, col.Hex(0x8a94c0))
		}
		for k := 0; k < 4; k++ {
			b.Set(int(x)+k%2, int(y)+k/2, col.Hex(0xffffff))
		}
		b.Blit(g)
	})
}

func asteroids(e *Env) Scene {
	gr := e.grad("#c8d0e8,#8a94b8,#e8c8a0")
	d := e.dots()
	w, h := float64(d.W), float64(d.H)
	type rock struct{ x, y, vx, vy, r, a, va, c float64 }
	type shot struct{ x, y, vx, vy, l float64 }
	var rs []rock
	var ss []shot
	var ps []spark
	big := math.Max(5, math.Min(w, h)*0.11)
	mk := func(x, y, r float64) rock {
		a, v := e.R.Float64()*6.28, rnd(e.R, 4, 10)*(1.4-0.6*r/big)
		return rock{x, y, cos(a) * v, sin(a) * v, r, e.R.Float64() * 6, rnd(e.R, -1, 1), e.R.Float64()}
	}
	sx, sy, svx, svy, sa := w/2, h/2, 0.0, 0.0, 0.0
	cool, dead := 0.0, 0.0
	wrap := func(v, m float64) float64 { return math.Mod(v+m*3, m) }
	near := func(a, b, m float64) float64 { d := math.Mod(a-b+m*2.5, m) - m/2; return d }
	return F(func(g *grid.Grid, t, dt float64) {
		dt = math.Min(dt, 0.05)
		d.Clear()
		if len(rs) == 0 {
			for i := 0; i < e.n(4+w*h/6000); i++ {
				a := e.R.Float64() * 6.28
				rs = append(rs, mk(wrap(sx+cos(a)*w*0.4, w), wrap(sy+sin(a)*h*0.4, h), big))
			}
		}
		for i := 0; i < int(w*h/240); i++ {
			d.Plot(int(hash(i, 1)*w), int(hash(i, 2)*h), -9, col.Hex(0x3a4060))
		}
		best, bi := math.Inf(1), -1
		for i := range rs {
			r := &rs[i]
			r.x, r.y, r.a = wrap(r.x+r.vx*dt, w), wrap(r.y+r.vy*dt, h), r.a+r.va*dt
			if q := math.Hypot(near(r.x, sx, w), near(r.y, sy, h)) - r.r; q < best {
				best, bi = q, i
			}
			var px, py float64
			for k := 0; k <= 11; k++ {
				a := float64(k%11)/11*2*math.Pi + r.a
				l := r.r * (0.72 + 0.38*hash(k%11, int(r.c*1000)))
				x, y := r.x+cos(a)*l, r.y+sin(a)*l
				if k > 0 {
					d.Line(px, py, 0, x, y, 0, gr.At(r.c), gr.At(r.c))
				}
				px, py = x, y
			}
		}
		if dead > 0 {
			if dead -= dt; dead <= 0 {
				sx, sy, svx, svy = w/2, h/2, 0, 0
			}
		} else if bi >= 0 {
			r := rs[bi]
			dx, dy := near(r.x, sx, w), near(r.y, sy, h)
			tt := math.Hypot(dx, dy) / 70
			want := math.Atan2(dy+r.vy*tt, dx+r.vx*tt)
			turn := math.Mod(want-sa+3*math.Pi, 2*math.Pi) - math.Pi
			sa += math.Max(-4.4*dt, math.Min(4.4*dt, turn))
			if cool -= dt; cool < 0 && math.Abs(turn) < 0.12 {
				ss = append(ss, shot{sx + cos(sa)*4, sy + sin(sa)*4, cos(sa) * 70, sin(sa) * 70, math.Min(w, h) / 70 * 0.8})
				cool = 0.28
			}
			if best < 13 { // back away from trouble
				svx -= cos(want) * 34 * dt
				svy -= sin(want) * 34 * dt
			}
			svx *= math.Pow(0.5, dt)
			svy *= math.Pow(0.5, dt)
			sx, sy = wrap(sx+svx*dt, w), wrap(sy+svy*dt, h)
			if best < 1 {
				dead = 1.4
				for k := 0; k < 40; k++ {
					a, v := e.R.Float64()*6.28, rnd(e.R, 3, 30)
					ps = append(ps, spark{sx, sy, cos(a) * v, sin(a) * v, 1.1, 1.1, col.Hex(0xffc84a)})
				}
			}
			pt := func(a, l float64) (float64, float64) { return sx + cos(sa+a)*l, sy + sin(sa+a)*l }
			x0, y0 := pt(0, 5)
			x1, y1 := pt(2.5, 4)
			x2, y2 := pt(-2.5, 4)
			c := col.Hex(0x6affe8)
			d.Line(x0, y0, 5, x1, y1, 5, c, c)
			d.Line(x0, y0, 5, x2, y2, 5, c, c)
			d.Line(x1, y1, 5, x2, y2, 5, c, c)
		}
		q := ss[:0]
	shots:
		for _, s := range ss {
			s.x, s.y, s.l = wrap(s.x+s.vx*dt, w), wrap(s.y+s.vy*dt, h), s.l-dt
			for i, r := range rs {
				if math.Hypot(near(r.x, s.x, w), near(r.y, s.y, h)) < r.r+1 {
					rs = append(rs[:i], rs[i+1:]...)
					if r.r > big*0.35 {
						rs = append(rs, mk(r.x, r.y, r.r*0.55), mk(r.x, r.y, r.r*0.55))
					}
					for k := 0; k < 14; k++ {
						a, v := e.R.Float64()*6.28, rnd(e.R, 3, 22)
						ps = append(ps, spark{r.x, r.y, cos(a) * v, sin(a) * v, 0.7, 0.7, gr.At(r.c)})
					}
					continue shots
				}
			}
			if s.l > 0 {
				d.Plot(int(s.x), int(s.y), 9, col.Hex(0xffff9a))
				d.Plot(int(s.x)+1, int(s.y), 9, col.Hex(0xffff9a))
				q = append(q, s)
			}
		}
		ss = q
		z := ps[:0]
		for _, p := range ps {
			p.life -= dt
			p.x += p.vx * dt
			p.y += p.vy * dt
			if p.life > 0 {
				d.Plot(int(p.x), int(p.y), 4, p.c.Scale(p.life/p.max))
				z = append(z, p)
			}
		}
		ps = z
		d.Blit(g)
	})
}

const listing = `// haunt.go - keeps the ghosts in the machine
package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Ghost struct {
	Name    string
	Opacity float64
	Boos    int
}

func (g *Ghost) Fade(by float64) {
	g.Opacity -= by
	if g.Opacity < 0 {
		g.Opacity = 1 // nobody stays gone
	}
}

func (g *Ghost) Haunt(house chan<- string) {
	for {
		g.Boos++
		house <- fmt.Sprintf("%s says boo (%d)", g.Name, g.Boos)
		time.Sleep(time.Duration(rand.Intn(900)) * time.Millisecond)
	}
}

func main() {
	house := make(chan string)
	for _, n := range []string{"Inky", "Wisp", "Moan", "Drift"} {
		go (&Ghost{Name: n, Opacity: 0.8}).Haunt(house)
	}
	for cry := range house {
		fmt.Println(cry)
	}
}

`

func typing(e *Env) Scene {
	src := []rune(strings.ReplaceAll(listing, "\t", "    "))
	key := map[string]bool{"package": true, "import": true, "type": true, "struct": true, "func": true, "for": true, "range": true, "if": true, "go": true, "chan": true, "return": true, "var": true}
	typ := map[string]bool{"string": true, "float64": true, "int": true, "Ghost": true}
	n, wait := 0.0, 0.0
	return F(func(g *grid.Grid, t, dt float64) {
		if wait -= dt; wait <= 0 {
			n += dt * rnd(e.R, 18, 60)
			if e.R.Float64() < dt*0.6 {
				wait = rnd(e.R, 0.2, 0.8)
			}
		}
		if int(n) > len(src)+90 {
			n = 0
		}
		txt := src[:min(int(n), len(src))]
		lines := strings.Split(string(txt), "\n")
		top := max(0, len(lines)-(g.H-2))
		for y := 0; y < g.H-1 && top+y < len(lines); y++ {
			l := []rune(lines[top+y])
			num := []rune("    ")
			for i, v := 3, top+y+1; v > 0; i, v = i-1, v/10 {
				num[i] = rune('0' + v%10)
			}
			g.Put(0, y, string(num), col.Hex(0x4a5070))
			cm, str := false, false
			for x := 0; x < len(l); x++ {
				c := col.Hex(0xd8dcec)
				if x+1 < len(l) && l[x] == '/' && l[x+1] == '/' && !str {
					cm = true
				}
				switch {
				case cm:
					c = col.Hex(0x6a7a9a)
				case l[x] == '"':
					str = !str
					c = col.Hex(0xa8e07a)
				case str:
					c = col.Hex(0xa8e07a)
				case l[x] >= '0' && l[x] <= '9' && (x == 0 || !isWord(l[x-1])):
					c = col.Hex(0xffb86a)
				case strings.ContainsRune("{}()[]<>*&:=-+,.", l[x]):
					c = col.Hex(0x8ad0ff)
				default:
					a := x
					for a > 0 && isWord(l[a-1]) {
						a--
					}
					b := x
					for b < len(l) && isWord(l[b]) {
						b++
					}
					switch w := string(l[a:b]); {
					case key[w]:
						c = col.Hex(0xff7ab8)
					case typ[w]:
						c = col.Hex(0x7ae8e0)
					case b < len(l) && l[b] == '(':
						c = col.Hex(0x8aa8ff)
					}
				}
				g.Set(6+x, y, l[x], c)
			}
			if top+y == len(lines)-1 && frac(t*1.6) < 0.6 {
				g.Set(6+len(l), y, '▌', col.Hex(0xffffff))
			}
		}
		bar := " NORMAL  haunt.go "
		if int(n) < len(src) {
			bar = " INSERT  haunt.go [+] "
		}
		for x := 0; x < g.W; x++ {
			r := ' '
			if x < len(bar) {
				r = rune(bar[x])
			}
			g.Set(x, g.H-1, r, col.Hex(0x101420))
			g.SetBG(x, g.H-1, col.Lerp(col.Hex(0xff7ab8), col.Hex(0x7a8aff), float64(x)/float64(max(1, g.W))))
		}
	})
}

func isWord(r rune) bool {
	return r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}
