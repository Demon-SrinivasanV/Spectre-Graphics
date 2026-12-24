package scene

import (
	"math"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

type spark struct {
	x, y, vx, vy, life, max float64
	c                       col.C
}

func init() {
	add("rain", "weather", "steady rain with splashes", func(e *Env) Scene { return rain(e, false) })
	add("storm", "weather", "driving rain and forked lightning", func(e *Env) Scene { return rain(e, true) })
	add("snow", "weather", "snow that settles on the ground", func(e *Env) Scene {
		gr := e.grad("#ffffff,#dfeeff,#a8c8f0")
		type flake struct{ x, y, v, p, s float64 }
		fl := make([]flake, e.n(float64(e.W*e.H)/14))
		for i := range fl {
			fl[i] = flake{e.R.Float64() * float64(e.W), e.R.Float64() * float64(e.H), rnd(e.R, 1.6, 6), e.R.Float64() * 7, e.R.Float64()}
		}
		b := e.buf()
		pile := make([]float64, e.W)
		return F(func(g *grid.Grid, t, dt float64) {
			for i := range fl {
				f := &fl[i]
				f.y += f.v * dt
				f.x += (sin(t*0.8+f.p)*1.1 + 0.8*sin(t*0.13)) * dt * (0.5 + f.s)
				x := int(f.x+float64(e.W)*4) % e.W
				if f.y >= float64(e.H)-pile[x]/2 {
					l, r := max(0, x-1), min(e.W-1, x+1)
					k := x
					if pile[l] < pile[k]-0.6 {
						k = l
					} else if pile[r] < pile[k]-0.6 {
						k = r
					}
					if pile[k] < float64(e.H)*0.7 {
						pile[k] += 0.16
					}
					f.y, f.x = -1, e.R.Float64()*float64(e.W)
				}
				ch := '.'
				if f.s > 0.85 {
					ch = '❄'
				} else if f.s > 0.6 {
					ch = '*'
				} else if f.s > 0.3 {
					ch = '•'
				}
				g.Set(x, int(f.y), ch, gr.At(1-f.s))
			}
			b.Clear()
			for x, p := range pile {
				if t > 1 && p > float64(e.H)*0.5 {
					pile[x] -= dt * 2 // the pile melts before it buries the screen
				}
				for y := 0; y < int(p); y++ {
					b.Set(x, b.H-1-y, col.Lerp(col.Hex(0xbfd4f0), col.Hex(0xffffff), float64(y)/math.Max(p, 1)))
				}
			}
			b.Blit(g)
		})
	})
	add("fireworks", "party", "rockets, bursts and falling sparks", func(e *Env) Scene {
		gr := e.grad("neon-rainbow")
		b := e.buf()
		type rocket struct{ x, y, vy, top, hue float64 }
		var rs []rocket
		var ps []spark
		next := 0.0
		burst := func(x, y, hue float64) {
			n := 60 + e.R.Intn(70)
			v := rnd(e.R, 0.35, 0.62) * float64(b.H)
			kind := e.R.Intn(4)
			for i := 0; i < n; i++ {
				a := e.R.Float64() * 2 * math.Pi
				s := v * math.Sqrt(e.R.Float64())
				c := gr.At(frac(hue + rnd(e.R, -0.05, 0.05)))
				switch kind {
				case 1: // ring
					s = v * rnd(e.R, 0.92, 1)
				case 2: // two colours
					if i%2 == 0 {
						c = gr.At(frac(hue + 0.45))
					}
				case 3: // heart
					a = float64(i) / float64(n) * 2 * math.Pi
					hx, hy := 16*math.Pow(sin(a), 3), -(13*cos(a) - 5*cos(2*a) - 2*cos(3*a) - cos(4*a))
					l := rnd(e.R, 1.4, 2.3)
					ps = append(ps, spark{x, y, hx / 17 * v, hy / 17 * v, l, l, c})
					continue
				}
				l := rnd(e.R, 0.9, 2.2)
				ps = append(ps, spark{x, y, cos(a) * s, sin(a) * s, l, l, c})
			}
		}
		return F(func(g *grid.Grid, t, dt float64) {
			dt = math.Min(dt, 0.1)
			b.Fade(math.Pow(0.012, dt))
			if next -= dt; next < 0 {
				next = rnd(e.R, 0.15, 0.95) / e.Density
				rs = append(rs, rocket{rnd(e.R, 0.12, 0.88) * float64(b.W), float64(b.H), -float64(b.H) * rnd(e.R, 0.75, 1.1), rnd(e.R, 0.12, 0.45) * float64(b.H), e.R.Float64()})
			}
			k := rs[:0]
			for _, r := range rs {
				r.y += r.vy * dt
				b.Glow(int(r.x), int(r.y), col.Hex(0xffe0a0), 1)
				b.Glow(int(r.x+rnd(e.R, -1, 1)), int(r.y)+2, col.Hex(0xff9a4a), 0.6)
				if r.y <= r.top {
					burst(r.x, r.y, r.hue)
				} else {
					k = append(k, r)
				}
			}
			rs = k
			q := ps[:0]
			for _, p := range ps {
				p.life -= dt
				if p.life <= 0 {
					continue
				}
				p.vx *= math.Pow(0.22, dt)
				p.vy = p.vy*math.Pow(0.22, dt) + float64(b.H)*0.22*dt
				p.x += p.vx * dt
				p.y += p.vy * dt
				f := p.life / p.max
				if f > 0.25 || e.R.Float64() < 0.5 {
					b.Glow(int(p.x), int(p.y), col.Lerp(p.c, col.Hex(0xffffff), clamp(f*1.6-1)), 0.35+f*0.8)
				}
				q = append(q, p)
			}
			ps = q
			b.Blit(g)
		})
	})
	add("fountain", "nature", "water arcing up and back down", func(e *Env) Scene {
		gr := e.grad("#ffffff,#9fe8ff,#2a8aff,#0a3aa0")
		b := e.buf()
		var ps []spark
		return F(func(g *grid.Grid, t, dt float64) {
			dt = math.Min(dt, 0.08)
			b.Fade(math.Pow(0.0004, dt))
			h := float64(b.H)
			for i := 0; i < e.n(dt*float64(b.W)*7); i++ {
				a := rnd(e.R, -0.34, 0.34) + 0.1*sin(t*0.9)
				v := h * rnd(e.R, 1.25, 1.62)
				ps = append(ps, spark{float64(b.W) / 2, h - 3, sin(a) * v, -cos(a) * v, 3, 3, 0})
			}
			q := ps[:0]
			for _, p := range ps {
				p.vy += h * 1.55 * dt
				p.x += p.vx * dt
				p.y += p.vy * dt
				if p.y > h-3 && p.vy > 0 {
					if p.vy > h*0.25 {
						p.vy, p.vx, p.y = -p.vy*0.18, p.vx*0.5+rnd(e.R, -5, 5), h-3
					} else {
						continue
					}
				}
				b.Glow(int(p.x), int(p.y), gr.At(clamp(p.y/h)), 0.8)
				q = append(q, p)
			}
			ps = q
			for x := 0; x < b.W; x++ {
				for y := b.H - 3; y < b.H; y++ {
					b.Set(x, y, gr.At(0.62+0.2*sin(float64(x)*0.5+t*4)+0.1*float64(y-b.H+3)))
				}
			}
			b.Blit(g)
		})
	})
	add("fireflies", "nature", "a summer night in the tall grass", func(e *Env) Scene {
		b := e.buf()
		n := e.n(float64(e.W*e.H) / 60)
		type fly struct{ x, y, p, q float64 }
		fs := make([]fly, n)
		for i := range fs {
			fs[i] = fly{e.R.Float64() * float64(b.W), e.R.Float64() * float64(b.H) * 0.9, e.R.Float64() * 40, e.R.Float64() * 40}
		}
		glow := e.grad("#e8ff6a")
		return F(func(g *grid.Grid, t, dt float64) {
			for y := 0; y < b.H; y++ {
				c := col.Lerp(col.Hex(0x060a1c), col.Hex(0x10243a), float64(y)/float64(b.H))
				for x := 0; x < b.W; x++ {
					b.P[y*b.W+x] = c
				}
			}
			for i := range fs {
				f := &fs[i]
				f.x += (noise(f.p, t*0.35, 1) - 0.5) * 16 * dt
				f.y += (noise(f.q, t*0.35, 2) - 0.5) * 11 * dt
				f.x = math.Mod(f.x+float64(b.W), float64(b.W))
				f.y = math.Min(math.Max(f.y, 0), float64(b.H)-2)
				l := math.Pow(math.Max(0, sin(t*1.3+f.p)), 3)
				for dy := -3; dy <= 3; dy++ {
					for dx := -3; dx <= 3; dx++ {
						if d := math.Hypot(float64(dx), float64(dy)); d < 3.4 {
							b.Glow(int(f.x)+dx, int(f.y)+dy, glow.At(f.p/40), l*math.Exp(-d*1.25))
						}
					}
				}
			}
			for x := 0; x < b.W; x++ {
				h := float64(b.H) * (0.10 + 0.16*hash(x, 9))
				sway := sin(t*0.9+float64(x)*0.13) * 1.6
				for k := 0.0; k < h; k++ {
					b.Set(x+int(sway*k/h*1.3), b.H-1-int(k), col.Lerp(col.Hex(0x06140c), col.Hex(0x1f4a2a), k/h))
				}
			}
			b.Blit(g)
		})
	})
	add("sakura", "nature", "cherry blossom on the breeze", func(e *Env) Scene {
		return leaves(e, "#ffd0e4,#ff9ac8,#ffe8f2,#f070b0", "✿❀*•", 0.8)
	})
	add("autumn", "nature", "leaves letting go", func(e *Env) Scene {
		return leaves(e, "#ff8a2e,#d8421c,#ffc84a,#a8481c,#e8a03a", "❦❧♣*,", 1.2)
	})
	add("bubbles", "nature", "soap bubbles rising and popping", func(e *Env) Scene {
		gr := e.grad("pastel-rainbow")
		type bub struct{ x, y, r, v, p float64 }
		var bs []bub
		b := e.buf()
		return F(func(g *grid.Grid, t, dt float64) {
			b.Clear()
			if e.R.Float64() < dt*2.6*e.Density && len(bs) < e.n(26) {
				r := rnd(e.R, 0.04, 0.16) * float64(b.H)
				bs = append(bs, bub{e.R.Float64() * float64(b.W), float64(b.H) + r, r, float64(b.H) * rnd(e.R, 0.1, 0.2), e.R.Float64() * 9})
			}
			q := bs[:0]
			for _, u := range bs {
				u.y -= u.v * dt
				u.x += sin(t*1.1+u.p) * dt * 5
				if u.y < -u.r || e.R.Float64() < dt*0.05 {
					continue
				}
				for y := int(u.y - u.r); y <= int(u.y+u.r); y++ {
					for x := int(u.x - u.r); x <= int(u.x+u.r); x++ {
						dx, dy := (float64(x)-u.x)/u.r, (float64(y)-u.y)/u.r
						if d := math.Hypot(dx, dy); d <= 1 {
							a := math.Atan2(dy, dx) / 6.283
							k := math.Pow(d, 5)*0.85 + 0.06
							b.Glow(x, y, gr.At(frac(a+u.p+t*0.1)), k)
							if h := math.Hypot(dx+0.4, dy+0.4); h < 0.2 {
								b.Glow(x, y, col.Hex(0xffffff), 0.8*(1-h*4))
							}
						}
					}
				}
				q = append(q, u)
			}
			bs = q
			b.Blit(g)
		})
	})
	add("aurora", "nature", "northern lights over a frozen lake", func(e *Env) Scene {
		gr := e.grad("#0affa0,#2af6c8,#7a6aff,#ff5ad8")
		return shader(e, func(u, v, t float64) col.C {
			hz := 0.45
			vv := v
			if v > hz {
				vv = 2*hz - v + 0.02*sin(v*70+t*2)
			}
			c := col.Lerp(col.Hex(0x02040f), col.Hex(0x0a1f3a), clamp((vv+1)*0.6))
			if hash(int(u*60+900), int(vv*60+900)) > 0.991 && vv < hz-0.12 {
				c = c.Add(col.Hex(0xcfe0ff).Scale(0.5))
			}
			for i := 0; i < 3; i++ {
				f := float64(i)
				base := 0.12 - 0.16*f + 0.20*fbm(u*0.9+f*7+t*0.05, f, t*0.08) + 0.08*sin(u*2.2+t*0.3+f)
				if d := base - vv; d > -0.03 {
					ray := 0.45 + 0.55*fbm(u*7+f*3, t*0.35, f)
					k := math.Exp(-math.Max(d, 0)*3.1) * ray * step(-0.03, 0.03, d) * (0.95 - 0.2*f)
					c = c.Add(gr.At(clamp(d * 1.15)).Scale(k))
				}
			}
			hill := hz - 0.07 - 0.10*fbm(u*2.4+20, 1, 0)
			if vv > hill && vv <= hz {
				c = col.Hex(0x02060c)
			}
			if v > hz {
				c = c.Scale(0.55).Add(col.Hex(0x041222))
			}
			return c
		})
	})
	add("ocean", "nature", "sunset over moving water", func(e *Env) Scene {
		return shader(e, func(u, v, t float64) col.C {
			hz := -0.05
			sun := vec{0.25, -0.18, 0}
			if v < hz {
				c := col.Get("sunset").At(clamp((v + 1.05) / 1.05))
				d := math.Hypot(u-sun.x, v-sun.y)
				c = c.Add(col.Hex(0xffe9b0).Scale(math.Exp(-d*4) * 0.7))
				if d < 0.17 {
					c = col.Hex(0xfff6d0)
				}
				cl := fbm(u*1.6+t*0.03, v*6, 2)
				if cl > 0.55 {
					c = col.Lerp(c, col.Hex(0xff9aa0), clamp((cl-0.55)*2.4))
				}
				return c
			}
			z := 1 / (v - hz + 0.06)
			w := sin(z*2.2+t*1.4+u*z*0.5) + 0.6*sin(z*3.7-t*1.1+u*z*1.1) + 0.5*(fbm(u*z*1.4, z*2+t*0.8, t*0.3)*2-1)
			c := col.Lerp(col.Hex(0x9a4a6a), col.Hex(0x0a1f44), clamp((v-hz)*1.6))
			c = c.Scale(0.85 + 0.17*w)
			gl := math.Exp(-math.Abs(u-sun.x)*(2.4+3/(z*0.4+0.2))) * clamp(0.4+w*0.7)
			return c.Add(col.Hex(0xffc88a).Scale(clamp(gl) * 0.85))
		})
	})
	add("clouds", "nature", "a fair-weather sky going by", func(e *Env) Scene {
		return shader(e, func(u, v, t float64) col.C {
			sky := col.Lerp(col.Hex(0x1f6ac8), col.Hex(0xa8dcff), clamp((v+1)*0.55))
			x, y := u*0.9+t*0.07, v*1.7
			n := fbm(x*1.5, y*1.5, t*0.03)
			m := fbm(x*1.5-0.05, y*1.5-0.09, t*0.03)
			k := step(0.46, 0.68, n)
			return col.Lerp(sky, col.Lerp(col.Hex(0xc4d2e6), col.Hex(0xffffff), clamp(0.5+(n-m)*5)), k)
		})
	})
	add("aquarium", "nature", "fish, weed and bubbles", aquarium)
	add("campfire", "nature", "a crackling fire under the stars", func(e *Env) Scene {
		gr := e.grad("#000000,#3a0a02,#a8280a,#ff7a1a,#ffd05a,#fff8d0")
		b := e.buf()
		var ps []spark
		return F(func(g *grid.Grid, t, dt float64) {
			s := 2 / float64(max(1, min(b.W, b.H)))
			glow := 0.8 + 0.2*noise(t*4, 1, 1)
			each(b.H, func(y int) {
				v := (float64(y) - float64(b.H)/2) * s
				for x := 0; x < b.W; x++ {
					u := (float64(x) - float64(b.W)/2) * s
					c := col.Lerp(col.Hex(0x03040c), col.Hex(0x0c1024), clamp((v+1)*0.5))
					if hash(x, y) > 0.994 && v < 0.2 {
						c = col.Hex(0xdfe6ff).Scale(0.35 + 0.5*math.Abs(sin(t+float64(x))))
					}
					if v > 0.7 {
						c = col.Lerp(col.Hex(0x16120c), col.Hex(0x5a3414), math.Exp(-math.Abs(u)*1.7)*glow)
					}
					c = c.Add(col.Hex(0xff7a2a).Scale(0.26 * glow * math.Exp(-math.Hypot(u, v-0.45)*2.3)))
					for i := -1.0; i <= 1; i += 2 { // crossed logs
						lx, ly := u*cos(0.3*i)+(v-0.72)*sin(0.3*i), (v-0.72)*cos(0.3*i)-u*sin(0.3*i)
						if math.Abs(ly) < 0.05 && math.Abs(lx) < 0.42 {
							c = col.Lerp(col.Hex(0x3a2210), col.Hex(0xff6a1c), clamp(0.55-math.Abs(lx)*1.6+0.3*noise(lx*14, t, 0)))
						}
					}
					h := 0.68 - v
					if h > 0 && h < 1.25 {
						w := 0.46 * math.Pow(1-h/1.25, 0.7)
						n := fbm(u*3.4+3, v*2.4+t*2.1, t*0.5)
						k := 1 - math.Abs(u+(n-0.5)*h*0.8)/math.Max(w, 0.01)
						k = k*1.1 + (n-0.52)*1.7 - h*0.3
						if k > 0 {
							c = col.Lerp(c, gr.At(clamp(k*1.25)), clamp(k*4))
						}
					}
					b.P[y*b.W+x] = c
				}
			})
			if e.R.Float64() < dt*9 {
				ps = append(ps, spark{float64(b.W)/2 + rnd(e.R, -4, 4), float64(b.H) * 0.7, rnd(e.R, -5, 5), -float64(b.H) * rnd(e.R, 0.2, 0.45), 2, 2, 0})
			}
			q := ps[:0]
			for _, p := range ps {
				p.life -= dt
				p.x += (p.vx + 8*(noise(p.y*0.1, t, 3)-0.5)) * dt
				p.y += p.vy * dt
				if p.life > 0 {
					b.Glow(int(p.x), int(p.y), col.Hex(0xffa04a), p.life/2)
					q = append(q, p)
				}
			}
			ps = q
			b.Blit(g)
		})
	})
	add("grass", "nature", "wind crossing a meadow", func(e *Env) Scene {
		gr := e.grad("#0f3a1c,#2f8a3c,#9fe06a")
		return F(func(g *grid.Grid, t, dt float64) {
			b := e.buf()
			for y := 0; y < b.H; y++ {
				c := col.Lerp(col.Hex(0x7ac0f0), col.Hex(0xe8f6ff), float64(y)/float64(b.H))
				for x := 0; x < b.W; x++ {
					b.P[y*b.W+x] = c
				}
			}
			for row := 0; row < 4; row++ {
				for x := -4; x < b.W+4; x++ {
					hh := hash(x*3+row, row*7)
					h := float64(b.H) * (0.30 + 0.10*float64(row) + 0.22*hh) * 0.9
					base := float64(b.H) + float64(3-row)*-float64(b.H)*0.05
					w := (noise(float64(x)*0.045-t*0.9, float64(row), t*0.2) - 0.25) * 2
					for k := 0.0; k < h; k++ {
						f := k / h
						b.Set(x+int(w*f*f*h*0.34), int(base-k), gr.At(clamp(f*0.9+0.08*float64(row)-0.15)).Scale(0.6+0.13*float64(row)+0.15*w*f))
					}
					if hh > 0.965 {
						fx, fy := x+int(w*h*0.34), int(base-h)
						c := col.Get("candy").At(frac(hh * 91))
						b.Set(fx, fy, c)
						b.Set(fx+1, fy, c)
						b.Set(fx, fy-1, c)
					}
				}
			}
			b.Blit(g)
		})
	})
	add("bonsai", "nature", "a little tree that grows while you watch", bonsai)
	add("waterfall", "nature", "a curtain of falling water and mist", func(e *Env) Scene {
		gr := e.grad("#0a2a5a,#1f78c8,#8fdcff,#ffffff")
		return shader(e, func(u, v, t float64) col.C {
			w := 0.42 + 0.06*fbm(v*2, 1, 0)
			if v > 0.62 {
				n := fbm(u*3, (v-0.6)*9-t*0.6, t*0.5)
				m := math.Exp(-math.Abs(v-0.62)*7-math.Abs(u)*1.4) * (0.6 + n)
				return col.Lerp(gr.At(clamp(0.2+n*0.5)), col.Hex(0xffffff), clamp(m))
			}
			if math.Abs(u) < w {
				n := fbm(u*11, v*1.6-t*2.3, 0)*0.65 + fbm(u*25, v*3-t*3.6, 4)*0.35
				edge := step(0, 0.12, w-math.Abs(u))
				c := gr.At(clamp(0.12 + n*1.05*edge + math.Max(0, v)*0.25))
				return col.Lerp(c, col.Hex(0xffffff), clamp((v-0.35)*1.7*n))
			}
			r := fbm(u*3.2, v*3.2, 5)
			c := col.Lerp(col.Hex(0x1a1f22), col.Hex(0x5a665a), clamp((r-0.25)*1.8))
			if fbm(u*5+9, v*5, 2) > 0.56 {
				c = col.Lerp(c, col.Hex(0x3f8a3c), 0.75)
			}
			return c.Scale(0.75 + 0.35*clamp(1.2-math.Abs(u)))
		})
	})
	add("bats", "spooky", "bats pouring across the moon", func(e *Env) Scene {
		b := e.buf()
		type bat struct{ x, y, v, p, s float64 }
		bs := make([]bat, e.n(18))
		for i := range bs {
			bs[i] = bat{e.R.Float64() * float64(b.W), e.R.Float64() * float64(b.H) * 0.8, rnd(e.R, 6, 18), e.R.Float64() * 9, rnd(e.R, 0.6, 1.5)}
		}
		return F(func(g *grid.Grid, t, dt float64) {
			mx, my, mr := float64(b.W)*0.66, float64(b.H)*0.4, float64(b.H)*0.28
			for y := 0; y < b.H; y++ {
				for x := 0; x < b.W; x++ {
					d := math.Hypot(float64(x)-mx, float64(y)-my) / mr
					c := col.Lerp(col.Hex(0x0a0618), col.Hex(0x2a1444), float64(y)/float64(b.H))
					if d < 1 {
						c = col.Hex(0xfff0c0).Scale(0.86 + 0.16*fbm(float64(x)*0.14, float64(y)*0.14, 0))
					} else {
						c = c.Add(col.Hex(0xffd88a).Scale(math.Exp(-(d-1)*3) * 0.4))
					}
					cl := fbm(float64(x)*0.03+t*0.12, float64(y)*0.1, 3)
					if cl > 0.56 {
						c = col.Lerp(c, col.Hex(0x1a1030), clamp((cl-0.56)*5)*0.75)
					}
					b.P[y*b.W+x] = c
				}
			}
			for i := range bs {
				q := &bs[i]
				q.x += q.v * dt
				q.y += sin(t*1.7+q.p) * dt * 4
				if q.x > float64(b.W)+8 {
					q.x, q.y = -8, e.R.Float64()*float64(b.H)*0.8
				}
				fl := sin(t*13 + q.p)
				k := q.s * math.Max(1, float64(b.H)/46)
				for dx := -4 * k; dx <= 4*k; dx++ {
					a := math.Abs(dx) / k
					yy := -fl * a * 0.75 * k
					th := (1.5 - a*0.3) * k * 0.7
					for dy := 0.0; dy < math.Max(1, th); dy++ {
						b.Set(int(q.x+dx), int(q.y+yy+dy), col.Hex(0x07040e))
					}
				}
				b.Set(int(q.x-k*0.5), int(q.y-k), col.Hex(0x07040e))
				b.Set(int(q.x+k*0.5), int(q.y-k), col.Hex(0x07040e))
			}
			b.Blit(g)
		})
	})
	add("ghosts", "spooky", "friendly ghosts drifting by", func(e *Env) Scene {
		gr := e.grad("#ffffff,#bfe9ff,#d8c8ff,#c8ffe8")
		b := e.buf()
		type gh struct{ x, y, v, p, s float64 }
		n := e.n(5 + float64(e.W)/40)
		gs := make([]gh, n)
		for i := range gs {
			gs[i] = gh{e.R.Float64() * float64(b.W), rnd(e.R, 0.2, 0.8) * float64(b.H), rnd(e.R, 3, 9) * float64(1-2*(i%2)), e.R.Float64() * 9, rnd(e.R, 0.10, 0.2)}
		}
		return F(func(g *grid.Grid, t, dt float64) {
			for y := 0; y < b.H; y++ {
				for x := 0; x < b.W; x++ {
					m := fbm(float64(x)*0.035+t*0.1, float64(y)*0.07, t*0.08)
					b.P[y*b.W+x] = col.Lerp(col.Hex(0x05060f), col.Hex(0x2a2450), clamp(m*1.2-0.35)*float64(y)/float64(b.H)+0.05)
				}
			}
			for i := range gs {
				q := &gs[i]
				q.x += q.v * dt
				w := float64(b.W)
				if q.x < -12 {
					q.x = w + 10
				} else if q.x > w+12 {
					q.x = -10
				}
				Ghost(b, q.x, q.y+sin(t*1.4+q.p)*3, q.s*float64(b.H), t+q.p, gr.At(frac(q.p*0.3)), 0.72+0.22*sin(t*0.8+q.p), q.v < 0)
			}
			b.Blit(g)
		})
	})
}

// Ghost paints the project's mascot: r is half its width, a its opacity.
func Ghost(b *Buf, cx, cy, r, t float64, c col.C, a float64, left bool) {
	for y := int(cy - r*1.3); y <= int(cy+r*1.6); y++ {
		for x := int(cx - r); x <= int(cx+r); x++ {
			u, v := (float64(x)-cx)/r, (float64(y)-cy)/r
			in := false
			if v < 0 {
				in = u*u+v*v*0.75 < 1
			} else {
				in = math.Abs(u) < 1 && v < 1.25+0.2*sin(u*9+t*4)
			}
			if !in || x < 0 || y < 0 || x >= b.W || y >= b.H {
				continue
			}
			sh := c.Scale(0.74 + 0.3*(1-math.Abs(u+0.35)*0.6) - 0.16*v)
			k := a
			look := 0.12
			if left {
				look = -0.12
			}
			for _, ex := range [2]float64{-0.36, 0.36} {
				if d := math.Hypot((u-ex-look)/0.17, (v+0.12)/0.26); d < 1 {
					sh, k = col.Hex(0x10131c), math.Min(1, a+0.4)
				}
			}
			if d := math.Hypot((u-look)/0.13, (v-0.36)/0.14); d < 1 {
				sh, k = col.Hex(0x2a2f45), math.Min(1, a+0.3)
			}
			for _, ex := range [2]float64{-0.62, 0.62} {
				if d := math.Hypot((u-ex-look)/0.15, (v-0.2)/0.1); d < 1 {
					sh = col.Lerp(sh, col.Hex(0xff8fb0), 0.7)
				}
			}
			p := &b.P[y*b.W+x]
			if p.Ok() {
				*p = col.Lerp(*p, sh, clamp(k))
			} else {
				*p = sh.Scale(clamp(k))
			}
		}
	}
}

func rain(e *Env, storm bool) Scene {
	gr := e.grad("#3a5a8a,#6a9ad8,#c8e8ff")
	type drop struct{ x, y, v, l float64 }
	n := float64(e.W*e.H) / 22
	if storm {
		n *= 1.7
	}
	ds := make([]drop, e.n(n))
	h := float64(e.H)
	for i := range ds {
		ds[i] = drop{e.R.Float64() * float64(e.W) * 1.4, e.R.Float64() * h, rnd(e.R, 0.9, 1.7) * math.Max(h, 12), e.R.Float64()}
	}
	type splash struct{ x, a float64 }
	var sp []splash
	slant := 0.12
	ch := '│'
	if storm {
		slant = 0.55
		ch = '╱'
	}
	flash, next := 0.0, 1.0
	var bolt [][3]float64
	return F(func(g *grid.Grid, t, dt float64) {
		if storm {
			if next -= dt; next < 0 {
				next = rnd(e.R, 1.2, 5)
				flash = 1
				bolt = bolt[:0]
				var fork func(x, y, w float64)
				fork = func(x, y, w float64) {
					for y < h-1 && w > 0.2 {
						bolt = append(bolt, [3]float64{x, y, w})
						x += rnd(e.R, -1.7, 1.7)
						y += rnd(e.R, 0.4, 1)
						if e.R.Float64() < 0.07 && w > 0.5 {
							fork(x, y, w*0.5)
						}
						if w < 0.9 && e.R.Float64() < 0.06 {
							return
						}
					}
				}
				fork(rnd(e.R, 0.15, 0.85)*float64(e.W), 0, 1)
			}
			flash = math.Max(0, flash-dt*2.2)
			fl := flash * (0.6 + 0.4*sin(t*60))
			for y := 0; y < g.H; y++ {
				for x := 0; x < g.W; x++ {
					c := fbm(float64(x)*0.03+t*0.25, float64(y)*0.12, t*0.1)
					k := clamp(1.25 - float64(y)/h*1.5)
					g.SetBG(x, y, col.Lerp(col.Hex(0x05070f), col.Hex(0x2c3450), c*k).Add(col.Hex(0x8a9aff).Scale(fl*0.55*k*(0.4+c))))
				}
			}
			if flash > 0.25 {
				for _, p := range bolt {
					g.Set(int(p[0]), int(p[1]), []rune("╲│╱┃")[int(hash(int(p[0]*9), int(p[1]*9))*4)], col.Lerp(col.Hex(0x9ab0ff), col.Hex(0xffffff), flash*p[2]))
				}
			}
		}
		for i := range ds {
			d := &ds[i]
			d.y += d.v * dt
			d.x -= d.v * dt * slant
			if d.y >= h {
				if e.R.Float64() < 0.5 {
					sp = append(sp, splash{d.x, 0})
				}
				d.y, d.x = rnd(e.R, -4, 0), e.R.Float64()*float64(e.W)*(1+slant*1.2)
			}
			for k := 0; k < 1+int(d.l*2.4); k++ {
				if c := g.At(int(d.x+float64(k)*slant), int(d.y)-k); c != nil && d.y >= 0 {
					c.R, c.FG = ch, gr.At(d.l).Scale(1-0.3*float64(k))
				}
			}
		}
		q := sp[:0]
		for _, s := range sp {
			s.a += dt * 7
			if s.a < 3 {
				g.Set(int(s.x), g.H-1, []rune("˙ᵕ‿")[0], gr.At(1))
				r := []rune(".oO")[int(s.a)]
				g.Set(int(s.x), g.H-1, r, gr.At(1-s.a/4))
				q = append(q, s)
			}
		}
		sp = q
	})
}

func leaves(e *Env, colours, shapes string, v float64) Scene {
	gr := e.grad(colours)
	sh := []rune(shapes)
	type leaf struct{ x, y, v, p, c float64 }
	ls := make([]leaf, e.n(float64(e.W*e.H)/34))
	for i := range ls {
		ls[i] = leaf{e.R.Float64() * float64(e.W), e.R.Float64() * float64(e.H), rnd(e.R, 1.4, 4) * v, e.R.Float64() * 9, e.R.Float64()}
	}
	return F(func(g *grid.Grid, t, dt float64) {
		gust := 3 + 5*noise(t*0.3, 1, 0)
		for i := range ls {
			l := &ls[i]
			l.y += l.v * dt * (0.6 + 0.5*sin(t*1.8+l.p))
			l.x += (gust + 5*sin(t*1.5+l.p)) * dt
			if l.y > float64(g.H) {
				l.y, l.x = -1, e.R.Float64()*float64(g.W)*1.2-float64(g.W)*0.2
			}
			x := int(math.Mod(l.x+float64(g.W)*8, float64(g.W)))
			f := 0.5 + 0.5*cos(t*2.5+l.p*3)
			g.Set(x, int(l.y), sh[int(l.p*7+t*0.6)%len(sh)], gr.At(l.c).Scale(0.55+0.5*f))
		}
	})
}
