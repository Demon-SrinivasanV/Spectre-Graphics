package scene

import (
	"math"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// ticker runs f a fixed number of times per second whatever the frame rate.
func ticker(rate float64, f func()) func(dt float64) {
	acc := 0.0
	return func(dt float64) {
		for acc += math.Min(dt, 0.25); acc > 0; acc -= 1 / rate {
			f()
		}
	}
}

func init() {
	add("life", "simulation", "Conway's Game of Life, coloured by age", func(e *Env) Scene {
		gr := e.grad("#ffffff,#8affc8,#2ac8ff,#7a5aff,#3a1a6a")
		b := e.buf()
		w, h := b.W, b.H
		age, nxt := make([]int, w*h), make([]int, w*h)
		seed := func() {
			for i := range age {
				age[i] = 0
				if e.R.Float64() < 0.28 {
					age[i] = 1
				}
			}
		}
		seed()
		gen, last, still := 0, 0, 0
		tick := ticker(14, func() {
			pop := 0
			for y := 0; y < h; y++ {
				u, d := (y+h-1)%h*w, (y+1)%h*w
				for x := 0; x < w; x++ {
					l, r := (x+w-1)%w, (x+1)%w
					n := 0
					for _, i := range [8]int{u + l, u + x, u + r, y*w + l, y*w + r, d + l, d + x, d + r} {
						if age[i] > 0 {
							n++
						}
					}
					i := y*w + x
					nxt[i] = 0
					if n == 3 || n == 2 && age[i] > 0 {
						nxt[i] = age[i] + 1
						pop++
					}
				}
			}
			age, nxt = nxt, age
			if gen++; pop == last {
				still++
			} else {
				still = 0
			}
			last = pop
			if still > 60 || gen > 1500 || pop < 4 {
				gen, still = 0, 0
				seed()
			}
		})
		return F(func(g *grid.Grid, t, dt float64) {
			tick(dt)
			for i, a := range age {
				b.P[i] = 0
				if a > 0 {
					b.P[i] = gr.At(1 - math.Exp(-float64(a)*0.07))
				}
			}
			b.Blit(g)
		})
	})
	add("brain", "simulation", "Brian's Brain, a restless automaton", func(e *Env) Scene {
		gr := e.grad("#ffffff,#3a7aff")
		b := e.buf()
		w, h := b.W, b.H
		a, n := make([]uint8, w*h), make([]uint8, w*h)
		for i := range a {
			if e.R.Float64() < 0.12 {
				a[i] = 2
			}
		}
		tick := ticker(16, func() {
			on := 0
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					i := y*w + x
					n[i] = 0
					if a[i] == 2 {
						n[i] = 1
						on++
					} else if a[i] == 0 {
						c := 0
						for dy := -1; dy <= 1; dy++ {
							for dx := -1; dx <= 1; dx++ {
								if a[(y+dy+h)%h*w+(x+dx+w)%w] == 2 {
									c++
								}
							}
						}
						if c == 2 {
							n[i] = 2
						}
					}
				}
			}
			a, n = n, a
			if on < 3 {
				for k := 0; k < w*h/12+4; k++ {
					a[e.R.Intn(w*h)] = 2
				}
			}
		})
		return F(func(g *grid.Grid, t, dt float64) {
			tick(dt)
			for i, v := range a {
				b.P[i] = [3]col.C{0, gr.At(1), gr.At(0)}[v]
			}
			b.Blit(g)
		})
	})
	add("spirals", "simulation", "a cyclic automaton winding itself into spirals", func(e *Env) Scene {
		gr := e.grad("rainbow")
		b := e.buf()
		w, h := b.W, b.H
		const N = 14
		a, n := make([]uint8, w*h), make([]uint8, w*h)
		for i := range a {
			a[i] = uint8(e.R.Intn(N))
		}
		tick := ticker(20, func() {
			copy(n, a)
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					i := y*w + x
					v := (a[i] + 1) % N
					if a[(y+h-1)%h*w+x] == v || a[(y+1)%h*w+x] == v || a[y*w+(x+1)%w] == v || a[y*w+(x+w-1)%w] == v {
						n[i] = v
					}
				}
			}
			a, n = n, a
		})
		for i := 0; i < 24; i++ { // let the first spirals form
			tick(0.25)
		}
		return F(func(g *grid.Grid, t, dt float64) {
			tick(dt)
			for i, v := range a {
				b.P[i] = gr.At(float64(v) / N)
			}
			b.Blit(g)
		})
	})
	add("coral", "simulation", "reaction and diffusion growing like coral", func(e *Env) Scene {
		gr := e.grad("#050a1a,#0a4a6a,#1fc8b0,#ffe8b0,#ff7a5a")
		b := e.buf()
		w, h := b.W, b.H
		A, B := make([]float32, w*h), make([]float32, w*h)
		A2, B2 := make([]float32, w*h), make([]float32, w*h)
		seed := func() {
			for i := range A {
				A[i], B[i] = 1, 0
			}
			for k := 0; k < 3+w*h/420; k++ {
				cx, cy := e.R.Intn(w), e.R.Intn(h)
				for dy := -2; dy <= 2; dy++ {
					for dx := -2; dx <= 2; dx++ {
						B[(cy+dy+h)%h*w+(cx+dx+w)%w] = 1
					}
				}
			}
		}
		seed()
		f, k := float32(0.0545), float32(0.062)
		run := func() {
			each(h, func(y int) {
				u, d := (y+h-1)%h*w, (y+1)%h*w
				for x := 0; x < w; x++ {
					l, r, i := (x+w-1)%w, (x+1)%w, y*w+x
					la := 0.2*(A[u+x]+A[d+x]+A[y*w+l]+A[y*w+r]) + 0.05*(A[u+l]+A[u+r]+A[d+l]+A[d+r]) - A[i]
					lb := 0.2*(B[u+x]+B[d+x]+B[y*w+l]+B[y*w+r]) + 0.05*(B[u+l]+B[u+r]+B[d+l]+B[d+r]) - B[i]
					q := A[i] * B[i] * B[i]
					A2[i] = max(0, min(1, A[i]+la-q+f*(1-A[i])))
					B2[i] = max(0, min(1, B[i]+0.5*lb+q-(k+f)*B[i]))
				}
			})
			A, A2, B, B2 = A2, A, B2, B
		}
		for i := 0; i < 200; i++ {
			run()
		}
		age := 0.0
		return F(func(g *grid.Grid, t, dt float64) {
			for i := 0; i < 10; i++ {
				run()
			}
			if age += dt; age > 45 {
				age = 0
				f, k = float32(rnd(e.R, 0.03, 0.058)), float32(rnd(e.R, 0.0595, 0.0635))
				seed()
			}
			for i := range B {
				b.P[i] = gr.At(clamp(float64(B[i])*2.6 + 0.12*sin(t*0.5)*float64(B[i])))
			}
			b.Blit(g)
		})
	})
	add("slime", "simulation", "thousands of slime-mould agents finding paths", func(e *Env) Scene {
		gr := e.grad("#02040a,#1a3a0a,#6ac81a,#e8ff6a,#ffffff")
		b := e.buf()
		w, h := b.W, b.H
		tr, t2 := make([]float32, w*h), make([]float32, w*h)
		type ag struct{ x, y, a float64 }
		as := make([]ag, e.n(float64(w*h)*0.10))
		for i := range as {
			as[i] = ag{e.R.Float64() * float64(w), e.R.Float64() * float64(h), e.R.Float64() * 2 * math.Pi}
		}
		tick := ticker(40, func() {
			sense := func(a ag, o float64) float32 {
				x, y := int(a.x+cos(a.a+o)*7), int(a.y+sin(a.a+o)*7)
				return tr[wrap(y, h)*w+wrap(x, w)]
			}
			for i := range as {
				a := &as[i]
				c, l, r := sense(*a, 0), sense(*a, -0.75), sense(*a, 0.75)
				switch {
				case c >= l && c >= r:
				case c < l && c < r:
					a.a += 0.6 * float64(1-2*e.R.Intn(2))
				case l > r:
					a.a -= 0.6
				case r > l:
					a.a += 0.6
				}
				a.a += rnd(e.R, -0.12, 0.12)
				a.x = math.Mod(a.x+cos(a.a)*0.9+float64(w), float64(w))
				a.y = math.Mod(a.y+sin(a.a)*0.9+float64(h), float64(h))
				if p := &tr[int(a.y)%h*w+int(a.x)%w]; *p < 1.6 {
					*p += 0.4
				}
			}
			for y := 0; y < h; y++ {
				u, d := (y+h-1)%h*w, (y+1)%h*w
				for x := 0; x < w; x++ {
					l, r := y*w+(x+w-1)%w, y*w+(x+1)%w
					t2[y*w+x] = (tr[y*w+x]*4 + tr[u+x] + tr[d+x] + tr[l] + tr[r]) / 8 * 0.9
				}
			}
			tr, t2 = t2, tr
		})
		return F(func(g *grid.Grid, t, dt float64) {
			tick(dt)
			for i, v := range tr {
				b.P[i] = gr.At(clamp(float64(v) * 0.8))
			}
			b.Blit(g)
		})
	})
	add("boids", "simulation", "flocks that steer themselves", func(e *Env) Scene {
		gr := e.grad("#ffd86a,#ff6a5a,#d84ad8,#5a8aff")
		d := e.dots()
		w, h := float64(d.W), float64(d.H)
		type bd struct {
			x, y, vx, vy float64
			f            int // flock
		}
		bs := make([]bd, e.n(math.Min(240, 30+w*h/280)))
		for i := range bs {
			a := e.R.Float64() * 6.283
			bs[i] = bd{e.R.Float64() * w, e.R.Float64() * h, cos(a) * 30, sin(a) * 30, i * 4 / len(bs)}
		}
		m := math.Min(w, h) * 0.22 // how close to the edge they dare to go
		return F(func(g *grid.Grid, t, dt float64) {
			dt = math.Min(dt, 0.05)
			d.Clear()
			for i := range bs {
				p := &bs[i]
				var cx, cy, ax, ay, sx, sy, n float64
				for j := range bs {
					q := &bs[j]
					dx, dy := q.x-p.x, q.y-p.y
					r := dx*dx + dy*dy
					if r > 900 || i == j {
						continue
					}
					if r < 70 {
						sx, sy = sx-dx/(r+2), sy-dy/(r+2)
					}
					if q.f == p.f {
						n++
						cx, cy, ax, ay = cx+dx, cy+dy, ax+q.vx, ay+q.vy
					}
				}
				if n > 0 {
					p.vx += (cx/n*0.7 + (ax/n-p.vx)*1.6) * dt
					p.vy += (cy/n*0.7 + (ay/n-p.vy)*1.6) * dt
				}
				way := noise(t*0.22, float64(p.f)*7.3, 1) * 15 // each flock has a mind of its own
				p.vx += (sx*95 + cos(way)*14) * dt
				p.vy += (sy*95 + sin(way)*14) * dt
				p.vx += (math.Max(0, m-p.x) - math.Max(0, p.x-w+m)) * 7 * dt
				p.vy += (math.Max(0, m-p.y) - math.Max(0, p.y-h+m)) * 7 * dt
				s := math.Hypot(p.vx, p.vy)
				k := math.Max(24, math.Min(48, s)) / math.Max(s, 0.1)
				p.vx, p.vy = p.vx*k, p.vy*k
				p.x += p.vx * dt
				p.y += p.vy * dt
				c := gr.At(float64(p.f)/3.01 + 0.08*sin(math.Atan2(p.vy, p.vx)))
				l := 3.4 / math.Max(s*k, 1)
				d.Line(p.x, p.y, 0, p.x-p.vx*l, p.y-p.vy*l, 0, c, c.Scale(0.55))
			}
			d.Blit(g)
		})
	})
	add("sand", "simulation", "coloured sand pouring into heaps", func(e *Env) Scene {
		gr := e.grad("sunset")
		b := e.buf()
		w, h := b.W, b.H
		full := 0
		tick := ticker(70, func() {
			for y := h - 2; y >= 0; y-- {
				for x := 0; x < w; x++ {
					i := y*w + x
					if !b.P[i].Ok() {
						continue
					}
					if !b.P[i+w].Ok() {
						b.P[i+w], b.P[i] = b.P[i], 0
						continue
					}
					s := 1 - 2*e.R.Intn(2)
					for k := 0; k < 2; k++ {
						if nx := x + s; nx >= 0 && nx < w && !b.P[i+w+s].Ok() && !b.P[i+s].Ok() {
							b.P[i+w+s], b.P[i] = b.P[i], 0
							break
						}
						s = -s
					}
				}
			}
		})
		return F(func(g *grid.Grid, t, dt float64) {
			for k := 0; k < 3; k++ {
				x := int(float64(w) * (0.5 + 0.4*sin(t*(0.31+0.17*float64(k))+float64(k)*2)))
				for j := 0; j < 1+int(e.Density); j++ {
					xx := min(max(x+e.R.Intn(3)-1, 0), w-1)
					if !b.P[xx].Ok() {
						b.P[xx] = gr.At(frac(t*0.045 + float64(k)*0.33)).Scale(rnd(e.R, 0.8, 1.05))
					}
				}
			}
			tick(dt)
			full = 0
			for x := 0; x < w; x++ {
				if b.P[min(h/4, h-1)*w+x].Ok() {
					full++
				}
			}
			if full > w*2/5 {
				for x := 0; x < w; x++ { // open the trapdoor
					for y := h - 1; y > h-1-max(1, h/16); y-- {
						b.P[y*w+x] = 0
					}
				}
			}
			b.Blit(g)
		})
	})
	add("forest-fire", "simulation", "trees grow, lightning strikes, fire spreads", func(e *Env) Scene {
		b := e.buf()
		w, h := b.W, b.H
		a, n := make([]uint8, w*h), make([]uint8, w*h)
		for i := range a {
			if e.R.Float64() < 0.5 {
				a[i] = uint8(1 + e.R.Intn(60))
			}
		}
		tick := ticker(18, func() {
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					i := y*w + x
					v := a[i]
					n[i] = v
					switch {
					case v >= 200:
						n[i] = v - 14
						if n[i] < 200 {
							n[i] = 0
						}
					case v == 0:
						if e.R.Float64() < 0.012 {
							n[i] = 1
						}
					default:
						if v < 120 && e.R.Intn(4) == 0 {
							n[i]++
						}
						hot := e.R.Float64() < 0.07/float64(w*h)
						for _, o := range [4][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
							if xx, yy := x+o[0], y+o[1]; xx >= 0 && yy >= 0 && xx < w && yy < h && a[yy*w+xx] >= 228 && e.R.Float64() < 0.82 {
								hot = true
							}
						}
						if hot {
							n[i] = 255
						}
					}
				}
			}
			a, n = n, a
		})
		fire, wood := e.grad("#2a0a04,#d8421c,#ffb03a,#fff6c0"), col.New(col.Hex(0x5f8f3a), col.Hex(0x2f7a34), col.Hex(0x14502a))
		return F(func(g *grid.Grid, t, dt float64) {
			tick(dt)
			for i, v := range a {
				switch {
				case v >= 200:
					b.P[i] = fire.At(float64(v-200) / 55)
				case v == 0:
					b.P[i] = col.Hex(0x14100c)
				default:
					b.P[i] = wood.At(float64(v) / 120)
				}
			}
			b.Blit(g)
		})
	})
	add("ant", "simulation", "Langton's ants building highways", func(e *Env) Scene {
		gr := e.grad("neon")
		b := e.buf()
		w, h := b.W, b.H
		type ant struct{ x, y, d, c int }
		as := make([]ant, e.n(4))
		for i := range as {
			as[i] = ant{w/4 + e.R.Intn(w/2+1), h/4 + e.R.Intn(h/2+1), e.R.Intn(4), i}
		}
		n := 0
		return F(func(g *grid.Grid, t, dt float64) {
			for k := 0; k < int(math.Min(dt, 0.1)*2600); k++ {
				for i := range as {
					a := &as[i]
					p := &b.P[a.y*w+a.x]
					if p.Ok() {
						*p = 0
						a.d = (a.d + 3) % 4
					} else {
						*p = gr.At(frac(float64(a.c)/float64(len(as)) + float64(n)*0.000012))
						a.d = (a.d + 1) % 4
					}
					a.x = (a.x + [4]int{0, 1, 0, -1}[a.d] + w) % w
					a.y = (a.y + [4]int{-1, 0, 1, 0}[a.d] + h) % h
				}
				n++
			}
			if n > 90000 {
				n = 0
				b.Clear()
			}
			b.Blit(g)
			for _, a := range as {
				g.Set(a.x, a.y/2, '●', col.Hex(0xffffff))
			}
		})
	})
	add("rule30", "simulation", "one-line automata scrolling by: 30, 90, 110, 184…", func(e *Env) Scene {
		gr := e.grad("sunset")
		b := e.buf()
		w := b.W
		rules := []uint8{30, 90, 110, 184, 150, 73, 105, 45}
		k, line := 0, 0
		row := make([]bool, w)
		row[w/2] = true
		tick := ticker(26, func() {
			copy(b.P, b.P[w:])
			nx := make([]bool, w)
			for x := range row {
				v := 0
				for i, o := range [3]int{1, 0, -1} {
					if row[(x+o+w)%w] {
						v |= 1 << i
					}
				}
				nx[x] = rules[k]>>v&1 != 0
				c := col.C(0)
				if row[x] {
					c = gr.At(frac(float64(line)*0.006 + float64(x)/float64(w)*0.3))
				}
				b.P[(b.H-1)*w+x] = c
			}
			row = nx
			if line++; line%(b.H*2+20) == 0 {
				k = (k + 1) % len(rules)
				for x := range row {
					row[x] = k%2 == 0 && x == w/2 || k%2 == 1 && e.R.Intn(2) == 0
				}
			}
		})
		for i := 0; i < b.H; i++ {
			tick(1.0 / 26)
		}
		return F(func(g *grid.Grid, t, dt float64) { tick(dt); b.Blit(g) })
	})
	add("maze", "simulation", "carves a maze, then solves it", func(e *Env) Scene {
		gr := e.grad("rainbow")
		w, h := (e.W-1)/2, e.H*2/2-1
		w, h = max(w/1, 1), max((e.H*2-1)/2, 1)
		b := e.buf()
		var wall []bool
		var stack []int
		var seen []bool
		var from []int
		var queue, path []int
		phase, wait := 0, 0.0
		W := 2*w + 1
		reset := func() {
			wall = make([]bool, W*(2*h+1))
			for i := range wall {
				wall[i] = true
			}
			seen, from = make([]bool, w*h), make([]int, w*h)
			stack, queue, path, phase, wait = []int{0}, nil, nil, 0, 0
			seen[0] = true
			wall[W+1] = false
		}
		reset()
		dirs := [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
		return F(func(g *grid.Grid, t, dt float64) {
			for k := 0; k < 1+int(dt*float64(w*h)*0.35); k++ {
				switch phase {
				case 0:
					if len(stack) == 0 {
						phase = 1
						for i := range seen {
							seen[i], from[i] = false, -1
						}
						seen[0], queue = true, []int{0}
						break
					}
					c := stack[len(stack)-1]
					x, y := c%w, c/w
					o := e.R.Perm(4)
					done := true
					for _, d := range o {
						nx, ny := x+dirs[d][0], y+dirs[d][1]
						if nx < 0 || ny < 0 || nx >= w || ny >= h || seen[ny*w+nx] {
							continue
						}
						seen[ny*w+nx] = true
						wall[(2*y+1+dirs[d][1])*W+2*x+1+dirs[d][0]] = false
						wall[(2*ny+1)*W+2*nx+1] = false
						stack = append(stack, ny*w+nx)
						done = false
						break
					}
					if done {
						stack = stack[:len(stack)-1]
					}
				case 1:
					if len(queue) == 0 || seen[w*h-1] {
						for c := w*h - 1; c >= 0; c = from[c] {
							path = append(path, c)
						}
						phase = 2
						break
					}
					c := queue[0]
					queue = queue[1:]
					x, y := c%w, c/w
					for _, d := range dirs {
						nx, ny := x+d[0], y+d[1]
						if nx < 0 || ny < 0 || nx >= w || ny >= h || seen[ny*w+nx] || wall[(2*y+1+d[1])*W+2*x+1+d[0]] {
							continue
						}
						seen[ny*w+nx], from[ny*w+nx] = true, c
						queue = append(queue, ny*w+nx)
					}
				}
			}
			if phase == 2 {
				if wait += dt; wait > 4 {
					reset()
				}
			}
			b.Clear()
			for y := 0; y < 2*h+1; y++ {
				for x := 0; x < W; x++ {
					if wall[y*W+x] {
						b.Set(x, y, col.Lerp(col.Hex(0x2a3a7a), col.Hex(0x6a4aa8), float64(x+y)/float64(W+2*h)))
					}
				}
			}
			if phase == 0 && len(stack) > 0 {
				for i, c := range stack {
					b.Set(2*(c%w)+1, 2*(c/w)+1, col.Hex(0xff8a5a).Scale(0.25+0.75*float64(i)/float64(len(stack))))
				}
			}
			if phase >= 1 {
				for c, s := range seen {
					if s {
						b.Set(2*(c%w)+1, 2*(c/w)+1, col.Hex(0x1f4a6a))
					}
				}
			}
			n := int(wait * 1.2 * float64(len(path)))
			for i := 0; i < len(path)-1 && i < n; i++ {
				c, d := path[len(path)-1-i], path[len(path)-2-i]
				k := gr.At(frac(float64(i)/float64(len(path)) - t*0.3))
				x0, y0, x1, y1 := 2*(c%w)+1, 2*(c/w)+1, 2*(d%w)+1, 2*(d/w)+1
				b.Set(x0, y0, k)
				b.Set((x0+x1)/2, (y0+y1)/2, k)
				b.Set(x1, y1, k)
			}
			b.Blit(g)
		})
	})
	add("sorting", "simulation", "eight sorting algorithms at work", sorting)
	add("pendulum", "simulation", "a double pendulum drawing chaos", func(e *Env) Scene {
		gr := e.grad("neon-rainbow")
		d := e.dots()
		type pt struct{ x, y float64 }
		a1, a2, w1, w2 := 2.0+e.R.Float64(), 2.4+e.R.Float64(), 0.0, 0.0
		var tr []pt
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			r := math.Min(float64(d.W), float64(d.H)) * 0.235
			for k := 0; k < 12; k++ {
				h := math.Min(dt, 0.05) / 12 * 1.4
				const G = 9.8
				dd := a1 - a2
				den := 3 - cos(2*dd)
				n1 := (-3*G*sin(a1) - G*sin(a1-2*a2) - 2*sin(dd)*(w2*w2+w1*w1*cos(dd))) / den
				n2 := 2 * sin(dd) * (2*w1*w1 + 2*G*cos(a1) + w2*w2*cos(dd)) / den
				w1, w2 = w1+n1*h, w2+n2*h
				a1, a2 = a1+w1*h, a2+w2*h
				x := sin(a1) + sin(a2)
				y := cos(a1) + cos(a2)
				tr = append(tr, pt{x, y})
			}
			if len(tr) > 4200 {
				tr = tr[len(tr)-4200:]
			}
			cx, cy := float64(d.W)/2, float64(d.H)*0.46
			for i := 1; i < len(tr); i++ {
				f := float64(i) / float64(len(tr))
				c := gr.At(frac(t*0.05 - float64(len(tr)-i)*0.0006)).Scale(0.15 + 0.85*f*f)
				d.Line(cx+tr[i-1].x*r, cy+tr[i-1].y*r, f, cx+tr[i].x*r, cy+tr[i].y*r, f, c, c)
			}
			x1, y1 := cx+sin(a1)*r, cy+cos(a1)*r
			x2, y2 := x1+sin(a2)*r, y1+cos(a2)*r
			wh := col.Hex(0xffffff)
			d.Line(cx, cy, 2, x1, y1, 2, wh, wh)
			d.Line(x1, y1, 2, x2, y2, 2, wh, wh)
			for k := 0.0; k < 6.28; k += 0.4 {
				d.Plot(int(x1+cos(k)*2), int(y1+sin(k)*2), 3, col.Hex(0xffc84a))
				d.Plot(int(x2+cos(k)*2.4), int(y2+sin(k)*2.4), 3, col.Hex(0xff5a7a))
			}
			d.Blit(g)
		})
	})
	add("pendulum-wave", "simulation", "fifteen pendulums drifting in and out of step", func(e *Env) Scene {
		gr := e.grad("rainbow")
		b := e.buf()
		return F(func(g *grid.Grid, t, dt float64) {
			b.Fade(math.Pow(0.004, dt))
			n := min(15, max(3, b.H/3))
			for i := 0; i < n; i++ {
				a := sin(t * (2.0 + float64(i)*0.085))
				x := float64(b.W)/2 + a*float64(b.W)*0.44
				y := (float64(i) + 0.5) / float64(n) * float64(b.H)
				for dy := -1; dy <= 0; dy++ {
					for dx := -1; dx <= 1; dx++ {
						b.Set(int(x)+dx, int(y)+dy, gr.At(float64(i)/float64(n)))
					}
				}
			}
			b.Blit(g)
		})
	})
	add("attractor", "simulation", "the Lorenz butterfly, traced in light", func(e *Env) Scene {
		gr := e.grad("aurora")
		d := e.dots()
		p := vec{0.1, 0, 20}
		var tr []vec
		for k := 0; k < 900; k++ {
			p = p.add(vec{10 * (p.y - p.x), p.x*(28-p.z) - p.y, p.x*p.y - 8.0/3*p.z}.mul(0.005))
			tr = append(tr, p)
		}
		return F(func(g *grid.Grid, t, dt float64) {
			for k := 0; k < 14; k++ {
				h := 0.005
				p = p.add(vec{10 * (p.y - p.x), p.x*(28-p.z) - p.y, p.x*p.y - 8.0/3*p.z}.mul(h))
				tr = append(tr, p)
			}
			if keep := 900 + 8*(d.W+d.H); len(tr) > keep {
				tr = tr[len(tr)-keep:]
			}
			d.Clear()
			s := math.Min(float64(d.W)/52, float64(d.H)/54)
			var q vec
			for i, v := range tr {
				r := vec{v.x, v.y, v.z - 25}.rotX(math.Pi / 2).rotY(t * 0.25)
				if i > 0 && i%2 == 0 {
					f := float64(i) / float64(len(tr))
					c := gr.At(frac(v.z/50 + t*0.03)).Scale(0.2 + 0.8*f*f)
					d.Line(float64(d.W)/2+q.x*s, float64(d.H)/2+q.y*s, f, float64(d.W)/2+r.x*s, float64(d.H)/2+r.y*s, f, c, c)
				}
				if i%2 == 0 {
					q = r
				}
			}
			d.Blit(g)
		})
	})
	add("fluid", "simulation", "coloured ink stirred in water", func(e *Env) Scene {
		gr := e.grad("neon-rainbow")
		b := e.buf()
		w, h := b.W, b.H
		n := w * h
		u, v, u2, v2 := make([]float32, n), make([]float32, n), make([]float32, n), make([]float32, n)
		pr, dv := make([]float32, n), make([]float32, n)
		var ink, ink2 [3][]float32
		for i := range ink {
			ink[i], ink2[i] = make([]float32, n), make([]float32, n)
		}
		samp := func(f []float32, x, y float32) float32 {
			x, y = float32(math.Max(0, math.Min(float64(x), float64(w)-1.001))), float32(math.Max(0, math.Min(float64(y), float64(h)-1.001)))
			i, j := int(x), int(y)
			fx, fy := x-float32(i), y-float32(j)
			i1, j1 := min(i+1, w-1), min(j+1, h-1)
			return (f[j*w+i]*(1-fx)+f[j*w+i1]*fx)*(1-fy) + (f[j1*w+i]*(1-fx)+f[j1*w+i1]*fx)*fy
		}
		return F(func(g *grid.Grid, t, dt float64) {
			d := float32(math.Min(dt, 0.05) * 26)
			for k := 0; k < 3; k++ {
				f := float64(k)
				x, y := float64(w)*(0.5+0.36*sin(t*(0.5+0.13*f)+f*2.1)), float64(h)*(0.5+0.34*cos(t*(0.63+0.1*f)+f*1.3))
				vx, vy := cos(t*(0.5+0.13*f)+f*2.1)*2.6, -sin(t*(0.63+0.1*f)+f*1.3)*2.6
				r, gg, bb := gr.At(frac(t*0.05 + f*0.33)).RGB()
				R := math.Max(2, float64(h)*0.07)
				for yy := int(y - R*2); yy <= int(y+R*2); yy++ {
					for xx := int(x - R*2); xx <= int(x+R*2); xx++ {
						if xx < 1 || yy < 1 || xx >= w-1 || yy >= h-1 {
							continue
						}
						q := float32(math.Exp(-(math.Pow(float64(xx)-x, 2) + math.Pow(float64(yy)-y, 2)) / (R * R)))
						i := yy*w + xx
						u[i] += float32(vx) * q * 0.5
						v[i] += float32(vy) * q * 0.5
						for c, z := range [3]uint8{r, gg, bb} {
							ink[c][i] = min(1.2, ink[c][i]+float32(z)/255*q*0.16)
						}
					}
				}
			}
			each(h, func(y int) {
				for x := 0; x < w; x++ {
					i := y*w + x
					px, py := float32(x)-u[i]*d, float32(y)-v[i]*d
					u2[i], v2[i] = samp(u, px, py)*0.994, samp(v, px, py)*0.994
				}
			})
			u, u2, v, v2 = u2, u, v2, v
			for y := 1; y < h-1; y++ {
				for x := 1; x < w-1; x++ {
					i := y*w + x
					dv[i] = -0.5 * (u[i+1] - u[i-1] + v[i+w] - v[i-w])
					pr[i] *= 0.6
				}
			}
			for k := 0; k < 14; k++ {
				for y := 1; y < h-1; y++ {
					for x := 1; x < w-1; x++ {
						i := y*w + x
						pr[i] = (dv[i] + pr[i-1] + pr[i+1] + pr[i-w] + pr[i+w]) / 4
					}
				}
			}
			for y := 1; y < h-1; y++ {
				for x := 1; x < w-1; x++ {
					i := y*w + x
					u[i] -= 0.5 * (pr[i+1] - pr[i-1])
					v[i] -= 0.5 * (pr[i+w] - pr[i-w])
				}
			}
			each(h, func(y int) {
				for x := 0; x < w; x++ {
					i := y*w + x
					px, py := float32(x)-u[i]*d, float32(y)-v[i]*d
					for c := range ink {
						ink2[c][i] = samp(ink[c], px, py) * 0.992
					}
					q := func(f float32) uint8 { return uint8(math.Min(255, float64(f)*255)) }
					b.P[i] = col.RGB(q(ink2[0][i]), q(ink2[1][i]), q(ink2[2][i]))
				}
			})
			ink, ink2 = ink2, ink
			b.Blit(g)
		})
	})
}

// sorting shows one algorithm after another as coloured bars.
func sorting(e *Env) Scene {
	gr := e.grad("rainbow")
	b := e.buf()
	n := b.W
	type op struct{ i, j, v int } // j<0 writes v to i, otherwise swaps
	algos := []struct {
		name string
		f    func(a []int, out func(op))
	}{
		{"quicksort", func(a []int, out func(op)) {
			var q func(l, r int)
			q = func(l, r int) {
				if l >= r {
					return
				}
				p, k := a[(l+r)/2], l
				a[(l+r)/2], a[r] = a[r], a[(l+r)/2]
				out(op{(l + r) / 2, r, 0})
				for i := l; i < r; i++ {
					if a[i] < p {
						a[i], a[k] = a[k], a[i]
						out(op{i, k, 0})
						k++
					}
				}
				a[k], a[r] = a[r], a[k]
				out(op{k, r, 0})
				q(l, k-1)
				q(k+1, r)
			}
			q(0, len(a)-1)
		}},
		{"merge sort", func(a []int, out func(op)) {
			var m func(l, r int)
			m = func(l, r int) {
				if r-l < 2 {
					return
				}
				c := (l + r) / 2
				m(l, c)
				m(c, r)
				t := append([]int{}, a[l:r]...)
				i, j := 0, c-l
				for k := l; k < r; k++ {
					if j >= r-l || i < c-l && t[i] <= t[j] {
						a[k] = t[i]
						i++
					} else {
						a[k] = t[j]
						j++
					}
					out(op{k, -1, a[k]})
				}
			}
			m(0, len(a))
		}},
		{"heapsort", func(a []int, out func(op)) {
			sift := func(i, n int) {
				for {
					c := 2*i + 1
					if c >= n {
						return
					}
					if c+1 < n && a[c+1] > a[c] {
						c++
					}
					if a[i] >= a[c] {
						return
					}
					a[i], a[c] = a[c], a[i]
					out(op{i, c, 0})
					i = c
				}
			}
			for i := len(a) / 2; i >= 0; i-- {
				sift(i, len(a))
			}
			for k := len(a) - 1; k > 0; k-- {
				a[0], a[k] = a[k], a[0]
				out(op{0, k, 0})
				sift(0, k)
			}
		}},
		{"shell sort", func(a []int, out func(op)) {
			for g := len(a) / 2; g > 0; g /= 2 {
				for i := g; i < len(a); i++ {
					for j := i; j >= g && a[j-g] > a[j]; j -= g {
						a[j], a[j-g] = a[j-g], a[j]
						out(op{j, j - g, 0})
					}
				}
			}
		}},
		{"cocktail shaker", func(a []int, out func(op)) {
			for l, r := 0, len(a)-1; l < r; {
				for i := l; i < r; i++ {
					if a[i] > a[i+1] {
						a[i], a[i+1] = a[i+1], a[i]
						out(op{i, i + 1, 0})
					}
				}
				r--
				for i := r; i > l; i-- {
					if a[i-1] > a[i] {
						a[i], a[i-1] = a[i-1], a[i]
						out(op{i, i - 1, 0})
					}
				}
				l++
			}
		}},
		{"radix sort", func(a []int, out func(op)) {
			for s := 0; 1<<s <= len(a); s += 2 {
				var bk [4][]int
				for _, v := range a {
					bk[v>>s&3] = append(bk[v>>s&3], v)
				}
				k := 0
				for _, q := range bk {
					for _, v := range q {
						a[k] = v
						out(op{k, -1, v})
						k++
					}
				}
			}
		}},
		{"comb sort", func(a []int, out func(op)) {
			for g, sw := len(a), true; g > 1 || sw; {
				g = max(1, g*10/13)
				sw = false
				for i := 0; i+g < len(a); i++ {
					if a[i] > a[i+g] {
						a[i], a[i+g] = a[i+g], a[i]
						out(op{i, i + g, 0})
						sw = true
					}
				}
			}
		}},
		{"insertion sort", func(a []int, out func(op)) {
			for i := 1; i < len(a); i++ {
				for j := i; j > 0 && a[j-1] > a[j]; j-- {
					a[j], a[j-1] = a[j-1], a[j]
					out(op{j, j - 1, 0})
				}
			}
		}},
	}
	var a []int
	var ops []op
	k, pos, wait := e.R.Intn(len(algos)), 0.0, 0.0
	start := func() {
		a = e.R.Perm(n)
		ops = ops[:0]
		c := append([]int{}, a...)
		algos[k].f(c, func(o op) { ops = append(ops, o) })
		pos, wait = 0, 0
	}
	start()
	hot := map[int]bool{}
	return F(func(g *grid.Grid, t, dt float64) {
		for k := range hot {
			delete(hot, k)
		}
		to := pos + dt*float64(len(ops))/7
		for i := int(pos); i < int(to) && i < len(ops); i++ {
			o := ops[i]
			if o.j < 0 {
				a[o.i] = o.v
			} else {
				a[o.i], a[o.j] = a[o.j], a[o.i]
				hot[o.j] = true
			}
			hot[o.i] = true
		}
		pos = to
		if int(pos) >= len(ops) {
			if wait += dt; wait > 1.6 {
				k = (k + 1) % len(algos)
				start()
			}
		}
		b.Clear()
		for x, v := range a {
			h := 1 + v*(b.H-3)/max(n, 1)
			c := gr.At(float64(v) / float64(n) * 0.98)
			if hot[x] && int(pos) < len(ops) {
				c = col.Hex(0xffffff)
			} else if wait > 0 && float64(x) < wait*1.4*float64(n) {
				c = c.Add(col.Hex(0x404040))
			}
			for y := 0; y < h; y++ {
				b.Set(x, b.H-1-y, c.Scale(0.55+0.45*float64(y)/float64(h)))
			}
		}
		b.Blit(g)
		g.Put(1, 0, algos[k].name, col.Hex(0xffffff), grid.Bold)
	})
}
