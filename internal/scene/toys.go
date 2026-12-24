package scene

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/art"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/paint"
)

// piece is the drawing a scene should move around: the caller's, or a default.
func (e *Env) piece(id string) *grid.Grid {
	if e.Piece != nil {
		return e.Piece
	}
	if e.Text != "" {
		return e.word(e.Text, "ansi-shadow")
	}
	if p, err := art.Find(id); err == nil {
		if g, err := p.Draw(art.Size{W: max(8, e.W*2/3), H: max(4, e.H*2/3)}); err == nil {
			return g.Trim()
		}
	}
	return grid.FromText("SPECTRE")
}

// word sets text in a bundled font, uncoloured.
func (e *Env) word(s, id string) *grid.Grid {
	n, err := font.Find(id)
	if err != nil {
		return grid.FromText(s)
	}
	f, err := n.Open()
	if err != nil {
		return grid.FromText(s)
	}
	t := font.Defaults()
	g := font.Set(font.Number([]rune(s)), f, &t).Trim()
	if g.W > e.W && e.W > 0 {
		return grid.FromText(s)
	}
	return g
}

const kana = "ｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄﾅﾆﾇﾈﾉﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓﾔﾕﾖﾗﾘﾙﾚﾛﾜﾝ0123456789:.=*+-<>"

func init() {
	add("matrix", "terminal", "digital rain", func(e *Env) Scene {
		return matrix(e, []rune(kana), e.grad("#e8ffe8,#7dff9a,#1fd84a,#0a7a24,#033a10"))
	})
	add("runes", "terminal", "digital rain in elder futhark", func(e *Env) Scene {
		return matrix(e, []rune("ᚠᚢᚦᚨᚱᚲᚷᚹᚺᚾᛁᛃᛇᛈᛉᛊᛏᛒᛖᛗᛚᛜᛞᛟ"), e.grad("#fff6e0,#ffc84a,#e8701c,#7a2408,#2a0a04"))
	})
	add("binary", "terminal", "ones and zeros falling", func(e *Env) Scene {
		return matrix(e, []rune("01"), e.grad("#ffffff,#8fd0ff,#2a7aff,#0f3a8a,#061a3a"))
	})
	add("pipes", "terminal", "the screensaver everyone remembers", func(e *Env) Scene {
		gr := e.grad("neon-rainbow")
		type pipe struct{ x, y, d, c int }
		n := e.n(4)
		ps := make([]pipe, n)
		cv := grid.New(e.W, e.H)
		start := func(p *pipe) { *p = pipe{e.R.Intn(e.W), e.R.Intn(e.H), e.R.Intn(4), e.R.Intn(1000)} }
		for i := range ps {
			start(&ps[i])
		}
		// Corner for turning from direction a to direction b (up right down left).
		turn := [4][4]rune{{'┃', '┏', '┃', '┓'}, {'┛', '━', '┓', '━'}, {'┃', '┗', '┃', '┛'}, {'┗', '━', '┏', '━'}}
		count := 0
		tick := ticker(34, func() {
			for i := range ps {
				p := &ps[i]
				d := p.d
				if e.R.Intn(6) == 0 {
					d = (p.d + 1 + 2*e.R.Intn(2)) % 4
				}
				cv.Set(p.x, p.y, turn[p.d][d], gr.At(float64(p.c)/1000))
				p.d = d
				p.x += [4]int{0, 1, 0, -1}[d]
				p.y += [4]int{-1, 0, 1, 0}[d]
				if p.x < 0 || p.y < 0 || p.x >= e.W || p.y >= e.H || e.R.Intn(260) == 0 {
					start(p)
				}
				count++
			}
			if count > e.W*e.H*7/10 {
				cv.Clear()
				count = 0
			}
		})
		return F(func(g *grid.Grid, t, dt float64) { tick(dt); copy(g.C, cv.C) })
	})
	add("bounce", "terminal", "a logo bouncing off the edges, hoping for the corner", func(e *Env) Scene {
		p := e.piece("boo")
		gr := e.grad("neon-rainbow")
		x, y, vx, vy, hue := e.R.Float64()*float64(max(1, e.W-p.W)), e.R.Float64()*float64(max(1, e.H-p.H)), 13.0, 5.5, 0.0
		plain := true
		for _, c := range p.C {
			plain = plain && !c.FG.Ok() && !c.BG.Ok()
		}
		return F(func(g *grid.Grid, t, dt float64) {
			x += vx * dt
			y += vy * dt
			mx, my := float64(e.W-p.W), float64(e.H-p.H)
			hit := false
			if x < 0 || x > mx {
				vx, hit = -vx, true
				x = math.Max(0, math.Min(x, mx))
			}
			if y < 0 || y > my {
				vy, hit = -vy, true
				y = math.Max(0, math.Min(y, my))
			}
			if hit {
				hue += 0.17
			}
			q := p.Clone()
			pt := paint.Paint{Fill: col.Solid(gr.At(frac(hue))), Tint: false}
			if plain || hit {
				pt.Apply(q, 0)
			}
			g.Blit(q, int(math.Max(x, 0)), int(math.Max(y, 0)))
		})
	})
	add("scroller", "demoscene", "a sine-wave greetings scroller", func(e *Env) Scene {
		s := e.Text
		if s == "" {
			s = "GREETINGS FROM SPECTRE GRAPHICS ... FONTS, ART AND GHOSTS FOR EVERY TERMINAL ... NO SPRITES WERE HARMED IN THE MAKING OF THIS SCROLLER ... PRESS Q TO ESCAPE ..."
		}
		sub := *e
		sub.W = 1 << 20
		p := sub.word(s, "c64-system")
		gr := e.grad("rainbow")
		return F(func(g *grid.Grid, t, dt float64) {
			for i := 0; i < g.W*g.H/40; i++ {
				v := 2 + hash(i, 3)*14
				x := int(math.Mod(hash(i, 1)*float64(g.W)*9-t*v+1e5*float64(g.W), float64(g.W)))
				g.Set(x, int(hash(i, 2)*float64(g.H)), '·', col.Hex(0xffffff).Scale(v/20))
			}
			off := int(t*22) - g.W
			amp := math.Max(0, float64(g.H-p.H)/2-1)
			for x := 0; x < g.W; x++ {
				sx := x + off
				if sx < 0 {
					continue
				}
				sx %= p.W + g.W/2
				if sx >= p.W {
					continue
				}
				dy := int(float64(g.H-p.H)/2 + amp*sin(float64(x)*0.06+t*2.2))
				for y := 0; y < p.H; y++ {
					if c := p.C[y*p.W+sx]; !c.Empty() {
						c.FG = gr.At(frac(float64(y)/float64(p.H)*0.5 + float64(x)*0.004 + t*0.2))
						if d := g.At(x, y+dy); d != nil {
							*d = c
						}
					}
				}
			}
		})
	})
	add("equalizer", "music", "bars dancing to a tune only they hear", func(e *Env) Scene {
		gr := e.grad("#2aff6a,#e8ff4a,#ff9a2e,#ff2e4a")
		n := max(1, e.W/3)
		lv, pk := make([]float64, n), make([]float64, n)
		return F(func(g *grid.Grid, t, dt float64) {
			beat := math.Pow(math.Max(0, 1-frac(t*2.05)*1.7), 2)
			h := float64(g.H)
			for i := range lv {
				f := float64(i) / float64(n)
				v := beat*math.Exp(-f*5)*0.95 + 0.75*math.Pow(noise(float64(i)*0.45, t*4.2, 0), 1.7)*(1.1-f*0.5) + 0.25*math.Max(0, sin(t*3+f*9))*(1-f)
				if v > lv[i] {
					lv[i] += (v - lv[i]) * math.Min(1, dt*24)
				} else {
					lv[i] -= dt * 1.25
				}
				lv[i] = clamp(lv[i])
				pk[i] = math.Max(pk[i]-dt*0.3, lv[i])
				top := lv[i] * h
				for y := 0; y < g.H; y++ {
					k := top - float64(y)
					if k <= 0 {
						break
					}
					r := '█'
					if k < 1 {
						r = []rune("▁▂▃▄▅▆▇█")[int(k*7.99)]
					}
					c := gr.At(clamp(float64(y) / h * 1.05))
					g.Set(i*3, g.H-1-y, r, c)
					g.Set(i*3+1, g.H-1-y, r, c)
				}
				if y := g.H - 1 - int(pk[i]*h); y >= 0 {
					g.Set(i*3, y, '▔', col.Hex(0xffffff))
					g.Set(i*3+1, y, '▔', col.Hex(0xffffff))
				}
			}
		})
	})
	add("oscilloscope", "music", "Lissajous figures on green phosphor", func(e *Env) Scene {
		gr := e.grad("#0a4a1a,#3aff6a,#e0ffe8")
		d := e.dots()
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			r := math.Min(float64(d.W), float64(d.H)) * 0.46
			for i := 0; i < d.W; i += 2 {
				d.Plot(i, d.H/2, -9, col.Hex(0x0f3a1a))
			}
			for i := 0; i < d.H; i += 2 {
				d.Plot(d.W/2, i, -9, col.Hex(0x0f3a1a))
			}
			a, b := 3+math.Floor(math.Mod(t/7, 4)), 2+math.Floor(math.Mod(t/11, 3))
			px, py := 0.0, 0.0
			for i := 0; i <= 900; i++ {
				p := float64(i) / 900 * 2 * math.Pi
				x := float64(d.W)/2 + sin(a*p+t*0.8)*r*math.Min(1.6, float64(d.W)/float64(d.H))
				y := float64(d.H)/2 + sin(b*p)*r
				if i > 0 {
					c := gr.At(0.35 + 0.65*frac(float64(i)/900-t*0.6))
					d.Line(px, py, 0, x, y, 0, c, c)
				}
				px, py = x, y
			}
			d.Blit(g)
		})
	})
	add("spirograph", "toys", "gears drawing flowers", func(e *Env) Scene {
		gr := e.grad("rainbow")
		d := e.dots()
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			const leg = 9.0
			k := int(t / leg)
			R, r, q := 1.0, 0.18+0.55*hash(k, 1), 0.35+0.6*hash(k, 2)
			r = math.Round(r*20) / 20
			s := math.Min(float64(d.W), float64(d.H)) * 0.47 / (R - r + q*r + 0.05)
			end := math.Min(1, math.Mod(t, leg)/(leg-2)) * 40 * math.Pi
			px, py := 0.0, 0.0
			for a := 0.0; a <= end; a += 0.03 {
				x := float64(d.W)/2 + ((R-r)*cos(a)+q*r*cos((R-r)/r*a))*s
				y := float64(d.H)/2 + ((R-r)*sin(a)-q*r*sin((R-r)/r*a))*s
				if a > 0 {
					c := gr.At(frac(a/40/math.Pi*2 + hash(k, 3) + t*0.05))
					d.Line(px, py, a, x, y, a, c, c)
				}
				px, py = x, y
			}
			d.Blit(g)
		})
	})
	add("radar", "toys", "a sweep picking up blips", func(e *Env) Scene {
		return shader(e, func(u, v, t float64) col.C {
			r, a := math.Hypot(u, v), math.Atan2(v, u)
			if r > 0.97 {
				if r < 1.0 {
					return col.Hex(0x3aff7a)
				}
				return col.RGB(2, 6, 4)
			}
			sw := frac((t*0.9-a)/(2*math.Pi)) * 1.0
			k := math.Pow(1-sw, 5)
			c := col.Hex(0x03140a)
			if math.Abs(frac(r*4+0.5)-0.5) < 0.05 || math.Abs(u) < 0.012 || math.Abs(v) < 0.012 {
				c = col.Hex(0x0f5a2a)
			}
			for i := 0; i < 7; i++ {
				br, ba := 0.2+0.7*hash(i, int(t/14)+1), hash(i, int(t/14)+9)*6.283-3.1416
				if math.Hypot(u-br*cos(ba), v-br*sin(ba)) < 0.045 {
					q := frac((t*0.9 - ba) / (2 * math.Pi))
					c = c.Add(col.Hex(0xbfffd0).Scale(math.Pow(1-q, 2.2)))
				}
			}
			return c.Add(col.Hex(0x2aff6a).Scale(k * 0.75))
		})
	})
	add("heartbeat", "toys", "a steady pulse on the monitor", func(e *Env) Scene {
		gr := e.grad("#0a4a24,#2aff7a,#e8fff0")
		b := e.buf()
		wave := func(x float64) float64 {
			x = frac(x)
			g := func(c, w, a float64) float64 { return a * math.Exp(-(x-c)*(x-c)/(w*w)) }
			return g(0.18, 0.03, 0.14) - g(0.27, 0.012, 0.16) + g(0.30, 0.013, 1) - g(0.335, 0.014, 0.3) + g(0.52, 0.05, 0.26)
		}
		return F(func(g *grid.Grid, t, dt float64) {
			b.Clear()
			for y := 0; y < b.H; y++ {
				for x := 0; x < b.W; x++ {
					if x%10 == 0 || y%10 == 0 {
						b.P[y*b.W+x] = col.Hex(0x04180c)
					}
				}
			}
			head := math.Mod(t*float64(b.W)*0.28, float64(b.W))
			py := -1
			for x := 0; x < b.W; x++ {
				age := math.Mod(head-float64(x)+float64(b.W), float64(b.W))
				tt := t - age/(float64(b.W)*0.28)
				y := int(float64(b.H)*0.66 - wave(tt*1.15)*float64(b.H)*0.52)
				k := math.Pow(1-age/float64(b.W), 1.4)
				if age < float64(b.W)*0.96 {
					lo, hi := y, y
					if py >= 0 {
						lo, hi = min(py, y), max(py, y)
					}
					for yy := lo; yy <= hi; yy++ {
						b.Set(x, yy, gr.At(k))
					}
				}
				py = y
			}
			b.Blit(g)
			hit := math.Pow(math.Max(0, 1-math.Abs(frac(t*1.15)-0.30)*9), 1)
			g.Put(max(0, g.W-10), 0, fmt.Sprintf("♥ %3d BPM", 69), col.Lerp(col.Hex(0x7a1f2a), col.Hex(0xff4a5a), hit), grid.Bold)
		})
	})
	add("clock", "time", "a big clock with the date", func(e *Env) Scene {
		id := "ansi-shadow"
		switch {
		case e.W < 26:
			id = "term"
		case e.W < 72:
			id = "future"
		}
		gr := e.grad("aurora")
		return F(func(g *grid.Grid, t, dt float64) {
			now := time.Now()
			w := e.word(now.Format("15:04:05"), id)
			p := paint.Paint{Fill: gr, Map: paint.ByName("diagonal"), Speed: 0.12, Repeat: 1}
			p.Apply(w, t)
			x, y := (g.W-w.W)/2, (g.H-w.H-2)/2
			g.Blit(w, x, y)
			d := now.Format("Monday, 2 January 2006")
			g.Put((g.W-len(d))/2, y+w.H+1, d, gr.At(frac(t*0.1)).Scale(0.8))
		})
	})
	add("analog", "time", "a clock with hands", func(e *Env) Scene {
		gr := e.grad("#2af6ff,#ff3fd0,#ffe14a")
		d := e.dots()
		return F(func(g *grid.Grid, t, dt float64) {
			d.Clear()
			now := time.Now()
			r := math.Min(float64(d.W), float64(d.H)) * 0.47
			cx, cy := float64(d.W)/2, float64(d.H)/2
			for a := 0.0; a < 6.283; a += 0.6 / r {
				d.Plot(int(cx+cos(a)*r), int(cy+sin(a)*r), 0, gr.At(frac(a/6.283+t*0.03)))
			}
			for i := 0; i < 60; i++ {
				s, c := math.Sincos(float64(i) * math.Pi / 30)
				l, k := 0.95, col.Hex(0x4a5578)
				if i%5 == 0 {
					l, k = 0.86, col.Hex(0xffffff)
				}
				d.Line(cx+s*r*l, cy-c*r*l, 1, cx+s*r*0.98, cy-c*r*0.98, 1, k, k)
			}
			sec := float64(now.Second()) + float64(now.Nanosecond())/1e9
			mn := float64(now.Minute()) + sec/60
			hr := float64(now.Hour()%12) + mn/60
			hand := func(turn, l, w float64, c col.C) {
				s, k := math.Sincos(turn * 2 * math.Pi)
				for o := -w; o <= w; o += 0.5 {
					d.Line(cx+k*o, cy+s*o, 5, cx+s*r*l, cy-k*r*l, 5, c, c)
				}
			}
			hand(hr/12, 0.5, 1.5, gr.At(0))
			hand(mn/60, 0.76, 1, gr.At(0.5))
			hand(sec/60, 0.84, 0, gr.At(1))
			d.Blit(g)
		})
	})
	add("binary-clock", "time", "the time in glowing bits", func(e *Env) Scene {
		gr := e.grad("neon")
		return F(func(g *grid.Grid, t, dt float64) {
			s := time.Now().Format("150405")
			w, h := 4, 2
			if g.W < 42 || g.H < 14 {
				w, h = 2, 1
			}
			x0, y0 := (g.W-(6*(w+2)+4))/2, (g.H-4*(h+1)-2)/2
			for i, r := range s {
				x := x0 + i*(w+2) + i/2*2
				for b := 0; b < 4; b++ {
					c := col.Hex(0x1a2036)
					if int(r-'0')>>(3-b)&1 != 0 {
						c = gr.At(float64(i) / 5)
					}
					for yy := 0; yy < h; yy++ {
						for xx := 0; xx < w; xx++ {
							g.Set(x+xx, y0+b*(h+1)+yy, '█', c)
						}
					}
				}
				g.Set(x+w/2, y0+4*(h+1), r, gr.At(float64(i)/5).Scale(0.8))
			}
		})
	})
	add("spectre", "spooky", "our ghost flying past on a rainbow", func(e *Env) Scene {
		gr := e.grad("rainbow")
		b := e.buf()
		return F(func(g *grid.Grid, t, dt float64) {
			b.Clear()
			for i := 0; i < b.W*b.H/70; i++ {
				v := 8 + hash(i, 3)*50
				x := int(math.Mod(hash(i, 1)*float64(b.W)-t*v+1e5*float64(b.W), float64(b.W)))
				b.Set(x, int(hash(i, 2)*float64(b.H)), col.Hex(0xffffff).Scale(0.15+v/70))
			}
			r := math.Max(3, float64(b.H)*0.2)
			cx, cy := float64(b.W)*0.62, float64(b.H)/2+sin(t*3)*float64(b.H)*0.05
			for x := 0; x < int(cx); x++ {
				o := math.Round(sin(float64(x)*0.35+t*9)) + sin(t*3-(cx-float64(x))*0.02)*float64(b.H)*0.05
				for k := -r * 0.85; k < r*0.85; k++ {
					f := (k/(r*0.85) + 1) / 2
					b.Set(x, int(float64(b.H)/2+o+k), gr.At(f*0.86).Scale(0.35+0.65*float64(x)/cx))
				}
			}
			Ghost(b, cx, cy, r, t*2, col.Hex(0xffffff), 1, false)
			b.Blit(g)
		})
	})
	add("train", "terminal", "for everyone who types sl instead of ls", func(e *Env) Scene {
		p, err := art.Find("steam-train")
		if err != nil {
			return F(func(*grid.Grid, float64, float64) {})
		}
		tr, err := p.Draw(art.Size{})
		if err != nil {
			return F(func(*grid.Grid, float64, float64) {})
		}
		type puff struct{ x, y, a float64 }
		var ps []puff
		body := tr.Sub(0, 3, tr.W, tr.H-4)
		return F(func(g *grid.Grid, t, dt float64) {
			x := float64(g.W) - math.Mod(t*17, float64(g.W+tr.W+20))
			y := (g.H - body.H) / 2
			for i := 0; i < g.W; i++ {
				g.Set(i, y+body.H, '═', col.Hex(0x8a8a9a))
				if (i+int(t*17))%4 == 0 {
					g.Set(i, y+body.H+1, '▀', col.Hex(0x7a4a28))
				}
			}
			q := body.Clone()
			for i := range q.C { // turn the wheels
				if q.C[i].R == 'O' || q.C[i].R == '@' {
					q.C[i].R = []rune("|/-\\")[int(t*9)%4]
					q.C[i].FG = col.Hex(0xffe08a)
				}
			}
			g.Blit(q, int(x), y)
			if e.R.Float64() < dt*8 {
				ps = append(ps, puff{x + 4, float64(y) - 1, 0})
			}
			k := ps[:0]
			for _, s := range ps {
				s.a += dt
				s.x += dt * 3
				s.y -= dt * (2.2 - s.a*0.4)
				if s.a < 4 {
					for i, r := range []string{"o", "()", "(@)", "(  )", "( . )"}[min(4, int(s.a*1.6))] {
						g.Set(int(s.x)+i, int(s.y), r, col.Hex(0xe8e8f0).Scale(1-s.a*0.22))
					}
					k = append(k, s)
				}
			}
			ps = k
		})
	})
	add("invaders", "games", "space invaders playing themselves", invaders)
	add("snake", "games", "a snake that plays on its own", snake)
	add("tetris", "games", "falling blocks, stacked by a patient robot", tetris)
	add("pong", "games", "two computers, one ball", func(e *Env) Scene {
		gr := e.grad("#2af6ff,#ff3fd0")
		b := e.buf()
		w, h := float64(b.W), float64(b.H)
		x, y, vx, vy := w/2, h/2, w*0.42, h*0.33
		p := [2]float64{h / 2, h / 2}
		sc := [2]int{}
		pl := math.Max(3, h*0.11)
		return F(func(g *grid.Grid, t, dt float64) {
			dt = math.Min(dt, 0.05)
			b.Fade(math.Pow(0.002, dt))
			x += vx * dt
			y += vy * dt
			if y < 1 || y > h-2 {
				vy = -vy
				y = math.Max(1, math.Min(h-2, y))
			}
			for i := range p {
				if (vx < 0) == (i == 0) {
					aim := y + sin(t*1.7+float64(i))*pl*0.95
					p[i] += math.Max(-h*0.75, math.Min(h*0.75, (aim-p[i])*7)) * dt
				} else {
					p[i] += (h/2 - p[i]) * dt
				}
			}
			for i, px := range [2]float64{2, w - 3} {
				if (i == 0 && x <= px+1 && vx < 0) || (i == 1 && x >= px-1 && vx > 0) {
					if math.Abs(y-p[i]) <= pl+1 {
						vx = -vx * 1.03
						vy += (y - p[i]) / pl * h * 0.3
						vy = math.Max(-h, math.Min(h, vy))
					} else {
						sc[1-i]++
						x, y, vx, vy = w/2, h/2, w*0.42*float64(1-2*i), h*rnd(e.R, -0.45, 0.45)
					}
				}
			}
			for k := 0.0; k < h; k += 4 {
				b.Set(int(w/2), int(k), col.Hex(0x2a3050))
				b.Set(int(w/2), int(k)+1, col.Hex(0x2a3050))
			}
			for k := -pl; k <= pl; k++ {
				b.Set(1, int(p[0]+k), gr.At(0))
				b.Set(2, int(p[0]+k), gr.At(0))
				b.Set(b.W-2, int(p[1]+k), gr.At(1))
				b.Set(b.W-3, int(p[1]+k), gr.At(1))
			}
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					b.Set(int(x)+dx, int(y)+dy, col.Hex(0xffffff))
				}
			}
			b.Blit(g)
			s := fmt.Sprintf("%d   %d", sc[0], sc[1])
			g.Put((g.W-len(s))/2+1, 0, s, col.Hex(0xffffff), grid.Bold)
		})
	})
	add("city", "places", "a rainy neon city at night", func(e *Env) Scene {
		b := e.buf()
		neon := e.grad("neon")
		type bld struct {
			x, w, h, l int
			hue        float64
		}
		var bs []bld
		for l := 0; l < 3; l++ {
			for x := -3; x < b.W; {
				w := 5 + e.R.Intn(8) + l*2
				bs = append(bs, bld{x, w, int(float64(b.H) * rnd(e.R, 0.3, 0.72) * (1 - 0.18*float64(l))), l, e.R.Float64()})
				x += w + e.R.Intn(3)
			}
		}
		rn := rain(&Env{W: e.W, H: e.H, R: e.R, Opts: Opts{Density: 0.6 * e.Density}}, false)
		return F(func(g *grid.Grid, t, dt float64) {
			for y := 0; y < b.H; y++ {
				c := col.Lerp(col.Hex(0x05061a), col.Hex(0x4a1a5a), math.Pow(float64(y)/float64(b.H), 1.5))
				for x := 0; x < b.W; x++ {
					b.P[y*b.W+x] = c
				}
			}
			for i, q := range bs {
				base := col.Lerp(col.Hex(0x2a1a44), col.Hex(0x0a0a1a), float64(q.l)/2)
				for y := b.H - q.h; y < b.H; y++ {
					for x := q.x; x < q.x+q.w; x++ {
						c := base
						wx, wy := x-q.x, y-(b.H-q.h)
						if wx%2 == 1 && wy%3 == 1 && wx < q.w-1 && wy > 1 {
							if v := hash(i*31+wx, wy*7+int(t*0.15+hash(i, wy+wx*9)*40)); v > 0.62 {
								c = col.Lerp(col.Hex(0xffd88a), col.Hex(0x8ad8ff), hash(i, wx*3+wy)).Scale(0.4 + 0.25*float64(q.l))
							}
						}
						b.Set(x, y, c)
					}
				}
				if q.l == 2 && q.hue > 0.45 && q.w > 8 { // a neon sign
					on := 1.0
					if hash(int(t*9), i) > 0.93 {
						on = 0.25
					}
					for k := 0; k < min(q.h-4, 9); k++ {
						b.Set(q.x+q.w-2, b.H-q.h+3+k, neon.At(q.hue).Scale(on))
						b.Glow(q.x+q.w-1, b.H-q.h+3+k, neon.At(q.hue), 0.3*on)
						b.Glow(q.x+q.w-3, b.H-q.h+3+k, neon.At(q.hue), 0.3*on)
					}
				}
			}
			b.Blit(g)
			back := g.Clone()
			top := grid.New(g.W, g.H)
			rn.Frame(top, t, dt)
			for i := range top.C {
				if top.C[i].R != 0 && hash(i, 77) > 0.2 {
					c := back.C[i]
					bg := c.BG
					if !bg.Ok() {
						bg = c.FG
					}
					g.C[i] = grid.Cell{R: top.C[i].R, FG: top.C[i].FG.Scale(0.8), BG: bg}
				}
			}
		})
	})
	add("eyes", "spooky", "eyes opening in the dark", func(e *Env) Scene {
		gr := e.grad("#ffe14a,#ff5a3c,#8aff6a,#5ad8ff")
		type eye struct{ x, y, s, at, l, c float64 }
		var es []eye
		b := e.buf()
		return F(func(g *grid.Grid, t, dt float64) {
			b.Clear()
			if len(es) < e.n(4+float64(e.W*e.H)/220) && e.R.Float64() < dt*5 {
				s := rnd(e.R, 1.6, 3.6)
				n := eye{rnd(e.R, s*3, float64(b.W)-s*3), rnd(e.R, s*2, float64(b.H)-s*2), s, t, rnd(e.R, 3, 8), e.R.Float64()}
				ok := true
				for _, q := range es {
					if math.Abs(q.x-n.x) < (q.s+n.s)*3.2 && math.Abs(q.y-n.y) < (q.s+n.s)*1.4 {
						ok = false
					}
				}
				if ok {
					es = append(es, n)
				}
			}
			q := es[:0]
			lx, ly := sin(t*0.7), cos(t*0.9)*0.6
			for _, y := range es {
				a := t - y.at
				if a > y.l {
					continue
				}
				open := math.Min(1, math.Min(a*4, (y.l-a)*4))
				if frac(t*0.31+y.c*9) < 0.04 {
					open *= 0.12
				}
				for _, o := range [2]float64{-1.45, 1.45} {
					for dy := -y.s; dy <= y.s; dy++ {
						for dx := -y.s * 1.25; dx <= y.s*1.25; dx++ {
							u, v := dx/(y.s*1.25), dy/math.Max(y.s*open, 0.4)
							if u*u+v*v > 1 {
								continue
							}
							c := gr.At(y.c)
							if math.Hypot(dx-lx*y.s*0.5, dy-ly*y.s*0.5) < y.s*0.42 {
								c = col.Hex(0x050505)
							}
							b.Set(int(y.x+o*y.s+dx), int(y.y+dy), c)
						}
					}
				}
				q = append(q, y)
			}
			es = q
			b.Blit(g)
		})
	})
	add("disco", "party", "a dance floor with a mirror ball", func(e *Env) Scene {
		gr := e.grad("neon-rainbow")
		return shader(e, func(u, v, t float64) col.C {
			d := math.Hypot(u, v+0.42)
			if d < 0.33 {
				z := math.Sqrt(0.33*0.33 - d*d)
				a, l := math.Atan2(u, z)+t*0.6, math.Asin((v+0.42)/0.33)
				i, j := int(math.Floor(a*7)), int(math.Floor(l*7))
				k := hash(i+99, j+int(t*3.1)+50)
				return col.Lerp(col.Hex(0x6a7088), col.Hex(0xffffff), k*k).Scale(0.45 + 0.75*z/0.33)
			}
			if math.Abs(u) < 0.012 && v < -0.7 {
				return col.Hex(0x5a6078)
			}
			c := col.RGB(8, 6, 16)
			for i := 0; i < 5; i++ {
				a := math.Atan2(u, v+0.42)
				b := sin(t*0.5+float64(i)*1.25) * 1.4
				c = c.Add(gr.At(frac(float64(i)*0.2 + t*0.1)).Scale(math.Exp(-math.Abs(a-b)*16) * 0.55 * clamp(1.3-d*0.5)))
			}
			if v > 0.45 {
				z := 0.5 / (v - 0.2)
				i, j := int(math.Floor(u*z*3+50)), int(math.Floor(z*6))
				k := hash(i, j*13+int(t*2.05))
				c = c.Add(gr.At(k).Scale(0.25 + 0.75*step(0.35, 0.9, k)))
			}
			return c
		})
	})
	add("hexdump", "terminal", "looks like hacking, does nothing", func(e *Env) Scene {
		gr := e.grad("#0a5a2a,#2aff7a,#d8ffe4")
		var ls []string
		addr := 0x7ffe0000
		words := []string{"SPECTRE", "ghost.o", "\\x7fELF", "GLYPHS..", "font.tdf", "boo!...."}
		tick := ticker(16, func() {
			var s, a strings.Builder
			txt := words[e.R.Intn(len(words))]
			for i := 0; i < 16; i++ {
				c := byte(e.R.Intn(256))
				if i < len(txt) && e.R.Intn(3) == 0 {
					c = txt[i]
				}
				fmt.Fprintf(&s, "%02x ", c)
				if i == 7 {
					s.WriteByte(' ')
				}
				if c < 32 || c > 126 {
					c = '.'
				}
				a.WriteByte(c)
			}
			ls = append(ls, fmt.Sprintf("%08x  %s |%s|", addr, s.String(), a.String()))
			addr += 16
			if len(ls) > e.H {
				ls = ls[1:]
			}
		})
		for i := 0; i < e.H; i++ {
			tick(1.0 / 16)
		}
		return F(func(g *grid.Grid, t, dt float64) {
			tick(dt)
			for y, l := range ls {
				k := float64(y+1) / float64(len(ls))
				for x := 0; x < len(l) && x < g.W; x++ {
					if l[x] == ' ' {
						continue
					}
					v := k * (0.5 + 0.35*hash(x/3, addr/16-len(ls)+y))
					if x < 8 {
						v = k * 0.35
					}
					if x > 60 {
						v = k * 0.9
					}
					g.Set(x, y, rune(l[x]), gr.At(clamp(v)))
				}
			}
			g.Set(min(g.W-1, 80), g.H-1, '█', gr.At(0.5+0.5*sin(t*8)))
		})
	})
	add("hallway", "spooky", "a haunted hotel corridor", func(e *Env) Scene {
		return shader(e, func(u, v, t float64) col.C {
			k := math.Max(math.Abs(u)*0.8, math.Abs(v)) + 1e-6
			z := 0.55/k + t*0.7
			c := col.Lerp(col.Hex(0x3a2a4a), col.Hex(0x05040a), clamp(1.15-k))
			if math.Abs(u)*0.8 > math.Abs(v) { // walls with doors
				if q := frac(z * 0.5); q < 0.5 && v/k < 0.9 && v/k > -0.45 {
					c = c.Scale(0.45)
					if q > 0.44 {
						c = col.Hex(0xc8a84a).Scale(clamp(k * 0.8))
					}
				}
				if q := frac(z*0.5 + 0.25); q < 0.06 && math.Abs(v/k+0.35) < 0.12 {
					c = col.Hex(0xffb84a).Scale(clamp(k*1.2) * (0.75 + 0.25*sin(t*17+math.Floor(z*0.5)*5)))
				}
			} else if v > 0 {
				if (int(math.Floor(z*2))+int(math.Floor(u/k*4+100)))&1 == 0 {
					c = c.Scale(0.55)
				}
				if math.Abs(u/k) < 0.35 {
					c = col.Hex(0x7a1f2a).Scale(clamp(k*1.1) * (0.75 + 0.25*float64(int(z*4)&1)))
				}
			}
			return c.Scale(math.Min(1.7, k*2.6+0.12))
		})
	})
}

func matrix(e *Env, set []rune, gr *col.Gradient) Scene {
	type drop struct {
		y, v float64
		n    int
	}
	ds := make([][]drop, e.W)
	mk := func(far bool) drop {
		d := drop{-rnd(e.R, 0, float64(e.H)*1.6), rnd(e.R, 6, 24), 5 + e.R.Intn(max(1, e.H))}
		if far {
			d.y = rnd(e.R, -float64(e.H), float64(e.H)*1.5)
		}
		return d
	}
	for x := range ds {
		n := 1
		if e.R.Float64() < 0.35*e.Density {
			n = 2
		}
		for i := 0; i < n; i++ {
			ds[x] = append(ds[x], mk(true))
		}
	}
	ch := make([]rune, e.W*e.H)
	for i := range ch {
		ch[i] = set[e.R.Intn(len(set))]
	}
	msg := []rune(e.Text)
	return F(func(g *grid.Grid, t, dt float64) {
		for k := 0; k < len(ch)/60+1; k++ {
			ch[e.R.Intn(len(ch))] = set[e.R.Intn(len(set))]
		}
		lit := make([]float64, len(g.C))
		for x := range ds {
			for i := range ds[x] {
				d := &ds[x][i]
				d.y += d.v * dt
				if d.y-float64(d.n) > float64(e.H) {
					*d = mk(false)
				}
				for k := 0; k < d.n; k++ {
					y := int(math.Floor(d.y)) - k
					if y < 0 || y >= g.H || x >= g.W {
						continue
					}
					l := 1 - float64(k)/float64(d.n)
					if k > 0 {
						l *= 0.86
					}
					if j := y*g.W + x; l > lit[j] {
						lit[j] = l
						a := grid.Attr(0)
						if k == 0 {
							a = grid.Bold
						}
						g.C[j] = grid.Cell{R: ch[y*e.W+x], FG: gr.At(1 - l), A: a}
					}
				}
			}
		}
		if len(msg) > 0 { // the message condenses out of the rain
			x0, y := (g.W-len(msg)*2)/2, g.H/2
			for i, r := range msg {
				if t*3 > float64(i)+2*hash(i, 5)+3 {
					g.Set(x0+i*2, y, r, col.Hex(0xffffff))
					if c := g.At(x0+i*2, y); c != nil {
						c.A = grid.Bold
					}
				}
			}
		}
	})
}
