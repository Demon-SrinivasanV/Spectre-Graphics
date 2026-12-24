package fx

import (
	"math"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// Entrances. p runs from 0 (nothing there) to 1 (finished). All randomness is
// hashed from positions, so every entrance also works backwards as an exit.
var entrances = []Effect{
	{"type", "typed letter by letter", 2.5, 0, func(e *Env, t, p float64) {
		n := p * (float64(e.last) + 0.999)
		e.each(func(x, y, l int, c grid.Cell) {
			if float64(l) <= n {
				e.put(x, y, c)
			}
		})
		if p < 1 {
			r := e.letter[min(e.last, int(n))]
			x := r.x1
			if n < 1 {
				r = e.letter[min(1, e.last)]
				x = r.x0
			}
			for y := r.y0; y < r.y1; y++ {
				e.put(x, y, grid.Cell{R: e.alt('▌', '|'), FG: hx(0xffffff)})
			}
		}
	}},
	{"print", "a dot-matrix head hammers out row after row", 3, 0, func(e *Env, t, p float64) {
		n := p * float64(e.PH)
		row, f := int(n), frac(n)
		if row%2 == 1 {
			f = 1 - f
		}
		e.each(func(x, y, l int, c grid.Cell) {
			r := y - e.Y
			if r < row || r == row && (row%2 == 0 && e.u(x) < f || row%2 == 1 && e.u(x) > f) {
				e.put(x, y, c)
			}
		})
		if p < 1 {
			e.put(e.X+int(f*float64(e.PW)), e.Y+row, grid.Cell{R: e.alt('█', '#'), FG: hx(0xffffff)})
		}
	}},
	{"decrypt", "ciphertext resolving into the message", 2.6, 0, func(e *Env, t, p float64) {
		gr := e.grad("#0a5a2a,#2aff7a,#c8ffe0")
		e.each(func(x, y, l int, c grid.Cell) {
			a := 0.12 + 0.68*e.rnd(x, y, 1)*(0.4+0.6*e.u(x))
			switch {
			case p >= a+0.05:
				e.put(x, y, lit(c, 1+0.9*(1-part(p, a+0.05, 0.15))))
			case p > 0.12*e.rnd(x, y, 2):
				e.put(x, y, grid.Cell{R: e.glyph(secret, x, y, t+e.rnd(x, y, 5)), FG: gr.At(0.3 + 0.5*e.rnd(x, y, int(t*10)))})
			}
		})
	}},
	{"binary", "ones and zeros streaming in from the left", 2.4, 0, func(e *Env, t, p float64) {
		gr := e.grad("#0a3a5a,#2ac8ff,#e0faff")
		e.each(func(x, y, l int, c grid.Cell) {
			a := e.u(x)*0.7 + 0.12*e.rnd(1, y, 1)
			if p > a+0.16 {
				e.put(x, y, c)
			} else if p > a {
				r := '0'
				if e.rnd(x, y, int(t*18)) > 0.5 {
					r = '1'
				}
				e.put(x, y, grid.Cell{R: r, FG: gr.At((p - a) / 0.16)})
			}
		})
	}},
	{"matrix", "digital rain that leaves the text behind", 4, 0, func(e *Env, t, p float64) {
		gr := e.grad("#032a10,#0f8a35,#3aff7a")
		n := float64(e.H)
		wet := 1 - part(p, 0.82, 0.16) // the rain dies away at the end
		for x := 0; x < e.W && wet > 0; x++ {
			for k := 0; k < 3; k++ {
				sp := 0.8 + 0.9*e.rnd(x, k, 1)
				head := (p*2.3-0.75*e.rnd(x, k, 2)-0.62*float64(k)*0.8)*n*sp + 0
				if k == 2 && p > 0.72 {
					continue
				}
				tail := n * (0.35 + 0.4*e.rnd(x, k, 3))
				for y := 0; y < e.H; y++ {
					d := head - float64(y)
					if d < 0 || d > tail {
						continue
					}
					c := grid.Cell{R: e.glyph(katakana, x, y, t*0.6+e.rnd(x, y, 9)), FG: gr.At(1 - d/tail).Scale(wet)}
					if d < 1 {
						c.FG = hx(0xf0fff4).Scale(wet)
					}
					e.put(x, y, c)
				}
			}
		}
		e.each(func(x, y, l int, c grid.Cell) {
			sp := 0.8 + 0.9*e.rnd(x, 0, 1)
			pass := (float64(y)/(n*sp) + 0.75*e.rnd(x, 0, 2)) / 2.3
			if q := part(p, pass+0.05, 0.3); p > pass+0.05 {
				e.put(x, y, tint(c, gr.At(0.95), 1-q))
			} else if p > pass {
				e.put(x, y, grid.Cell{R: e.glyph(katakana, x, y, t), FG: hx(0xf0fff4)})
			}
		})
	}},
	{"rain", "characters fall into place", 2.6, 2, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			a := 0.62 * (0.45*(1-e.v(y)) + 0.55*e.rnd(x, y, 1))
			if q := part(p, a, 0.38); q > 0 {
				e.put(x, rnd(float64(y)-(1-q*q)*float64(y+2)), c)
			}
		})
	}},
	{"snowfall", "characters drift down like snow", 3.6, 2, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			a := 0.5 * (0.3*(1-e.v(y)) + 0.7*e.rnd(x, y, 1))
			q := part(p, a, 0.5)
			if q == 0 {
				return
			}
			dx := math.Sin(q*9+e.rnd(x, y, 2)*6) * (1 - q) * 5
			if q < 0.94 {
				c.R, c.FG = e.alt('•', '*'), col.Lerp(hx(0xffffff), fg(c), q*0.6)
			}
			e.put(x+rnd(dx), rnd(float64(y)-(1-q)*float64(y+2)), c)
		})
	}},
	{"slide", "rows slide in from alternate sides", 1.8, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			q := out(part(p, 0.4*e.v(y), 0.6))
			d := float64(e.W) * (1 - q)
			if (y-e.Y)%2 == 0 {
				d = -d
			}
			e.put(x+rnd(d), y, c)
		})
	}},
	{"slide-left", "arrives from the right", 1.4, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			e.put(x+rnd(float64(e.W-e.X)*(1-out(part(p, 0.35*e.u(x), 0.65)))), y, c)
		})
	}},
	{"slide-right", "arrives from the left", 1.4, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			e.put(x-rnd(float64(e.X+e.PW)*(1-out(part(p, 0.35*(1-e.u(x)), 0.65)))), y, c)
		})
	}},
	{"rise", "letters rise from below", 1.8, 2, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			q := part(p, 0.55*float64(l-1)/float64(e.last), 0.45)
			if q > 0 {
				e.put(x, y+rnd((1-back(q))*float64(e.PH+1)), lit(c, 0.3+0.7*q))
			}
		})
	}},
	{"drop", "letters drop and bounce", 2.4, 2, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			q := part(p, 0.5*float64(l-1)/float64(e.last), 0.5)
			if q > 0 {
				e.put(x, y-rnd((1-bounce(q))*float64(e.Y+e.PH)), c)
			}
		})
	}},
	{"sweep", "a bright edge wipes across", 1.6, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			k := (p*1.25 - e.u(x)) / 0.18
			if k > 0 {
				e.put(x, y, tint(e.melt(c, k), hx(0xffffff), 1-(k-0.6)/0.8))
			}
		})
	}},
	{"diagonal", "wipes in from the corner", 1.6, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			if k := (p*1.2 - (e.u(x)*0.7 + e.v(y)*0.3)) / 0.15; k > 0 {
				e.put(x, y, e.melt(c, k))
			}
		})
	}},
	{"curtain", "opens from the middle", 1.6, 0, func(e *Env, t, p float64) {
		q := smooth(p)
		e.each(func(x, y, l int, c grid.Cell) {
			if math.Abs(e.u(x)-0.5)*2 <= q {
				e.put(x, y, c)
			}
		})
		if p < 1 {
			for y := e.Y; y < e.Y+e.PH; y++ {
				for _, s := range [2]float64{-1, 1} {
					e.put(e.X+int((0.5+s*q/2)*float64(e.PW)), y, grid.Cell{R: e.alt('┃', '|'), FG: e.grad("#ff3a5a,#8a0a2a").At(float64(y-e.Y) / float64(e.PH))})
				}
			}
		}
	}},
	{"blinds", "slats turn to show the picture", 1.5, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			if k := p*1.5 - float64((x-e.X)%8)/8 - 0.2*e.u(x); k > 0 {
				e.put(x, y, e.melt(c, k*5))
			}
		})
	}},
	{"iris", "a circle opens", 1.6, 0, func(e *Env, t, p float64) {
		cx, cy := e.mid()
		m := math.Hypot(float64(e.PW)/2, float64(e.PH)) + 1
		e.each(func(x, y, l int, c grid.Cell) {
			d := math.Hypot(float64(x)+0.5-cx, (float64(y)+0.5-cy)*2)
			if k := smooth(p)*(m+3) - d; k > 0 {
				e.put(x, y, tint(c, hx(0xffffff), 1-k/3))
			}
		})
	}},
	{"fade", "comes up out of the dark", 1.8, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			if p > 0.02 {
				e.put(x, y, lit(c, smooth(p)))
			}
		})
	}},
	{"fade-letters", "letters light up one after another", 2.2, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			if q := part(p, 0.65*float64(l-1)/float64(e.last), 0.35); q > 0 {
				e.put(x, y, lit(c, smooth(q)))
			}
		})
	}},
	{"dissolve", "condenses out of thin air", 2, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			e.put(x, y, e.melt(c, part(p, 0.7*e.rnd(x, y, 1), 0.3)*1.01))
		})
	}},
	{"clouds", "patches spread and join up", 2.2, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			n := fbm(float64(x)*0.11+float64(e.Seed%97), float64(y)*0.22, 0)
			e.put(x, y, e.melt(c, (p*1.15-clamp((n-0.2)*1.6)*0.9)/0.12))
		})
	}},
	{"scatter", "flies together from everywhere", 2, 2, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			q := smooth(part(p, 0.25*e.rnd(x, y, 3), 0.75))
			sx, sy := e.rnd(x, y, 1)*float64(e.W), e.rnd(x, y, 2)*float64(e.H)
			e.put(rnd(sx+(float64(x)-sx)*q), rnd(sy+(float64(y)-sy)*q), lit(c, 0.35+0.65*q))
		})
	}},
	{"explode", "bursts out of the middle", 1.7, 2, func(e *Env, t, p float64) {
		cx, cy := e.mid()
		e.each(func(x, y, l int, c grid.Cell) {
			q := back(part(p, 0.12*e.rnd(x, y, 1), 0.88))
			e.put(rnd(cx+(float64(x)-cx)*q), rnd(cy+(float64(y)-cy)*q), lit(c, 1+0.9*(1-p)))
		})
	}},
	{"vortex", "spirals into position", 2.6, 2, func(e *Env, t, p float64) {
		cx, cy := e.mid()
		e.each(func(x, y, l int, c grid.Cell) {
			q := smooth(part(p, 0.2*e.rnd(x, y, 1), 0.8))
			dx, dy := float64(x)-cx, (float64(y)-cy)*2
			r, a := math.Hypot(dx, dy)+(1-q)*float64(e.W)*0.5, math.Atan2(dy, dx)+(1-q)*(5+3*e.rnd(x, y, 2))
			e.put(rnd(cx+math.Cos(a)*r), rnd(cy+math.Sin(a)*r/2), lit(c, 0.3+0.7*q))
		})
	}},
	{"black-hole", "swallowed by a black hole, then flung back out", 4, 2, func(e *Env, t, p float64) {
		cx, cy := e.mid()
		big := math.Min(float64(e.PW)/4, float64(e.H)) * 0.5
		e.each(func(x, y, l int, c grid.Cell) {
			sx, sy := e.rnd(x, y, 1)*float64(e.W), e.rnd(x, y, 2)*float64(e.H)
			if q := part(p, 0.12+0.25*e.rnd(x, y, 3), 0.25); q < 1 { // a starfield, falling in
				dx, dy := sx-cx, (sy-cy)*2
				r, a := math.Hypot(dx, dy)*(1-in(q)), math.Atan2(dy, dx)+in(q)*4
				e.put(rnd(cx+math.Cos(a)*r), rnd(cy+math.Sin(a)*r/2), grid.Cell{R: e.alt([]rune(".·+*")[int(e.rnd(x, y, 4)*4)], '.'), FG: lit(c, 0.35+0.4*e.rnd(x, y, 5)).FG})
			} else if q := out(part(p, 0.68, 0.32)); q > 0 {
				e.put(rnd(cx+(float64(x)-cx)*q), rnd(cy+(float64(y)-cy)*q), lit(c, 2-q))
			}
		})
		if r := big * math.Min(part(p, 0.1, 0.4), 1-part(p, 0.6, 0.08)); r > 0.5 {
			gr := e.grad("#ffb03a,#ff5a3a,#ffffff")
			for a := 0.0; a < 6.283; a += 0.5 / r {
				w := r * (1 + 0.08*math.Sin(a*3-t*9))
				e.put(rnd(cx+math.Cos(a)*w), rnd(cy+math.Sin(a)*w/2), grid.Cell{R: e.alt('●', 'o'), FG: gr.At(frac(a/6.283 - t*0.8))})
			}
		}
	}},
	{"swarm", "letters arrive in swooping flocks", 2.8, 3, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			q := smooth(part(p, 0.45*float64(l-1)/float64(e.last), 0.55))
			k := 1 - q
			a := hash(l, 5) * 6.283
			dx := math.Cos(a+k*3)*float64(e.W)*0.7*k + math.Sin(k*9+hash(l, 6)*6)*7*k
			dy := math.Sin(a+k*3)*float64(e.H)*0.9*k + math.Cos(k*7+hash(l, 7)*6)*3*k
			if q > 0 {
				e.put(x+rnd(dx+(e.rnd(x, y, 8)-0.5)*9*k), y+rnd(dy+(e.rnd(x, y, 9)-0.5)*4*k), c)
			}
		})
	}},
	{"zoom", "grows from a speck", 1.4, 0, func(e *Env, t, p float64) { e.scale(out(p), out(p)) }},
	{"zoom-out", "far too close, then steps back", 1.6, 2, func(e *Env, t, p float64) {
		if p > 0.02 {
			e.scale(1+5*(1-out(p)), 1+5*(1-out(p)))
		}
	}},
	{"spin-in", "turns on its axis until it faces you", 2, 0, func(e *Env, t, p float64) {
		q := out(p)
		e.scale(math.Cos((1-q)*math.Pi*5)*(0.3+0.7*q), 0.3+0.7*q)
	}},
	{"flip", "letters turn over like cards", 2.2, 0, func(e *Env, t, p float64) {
		e.turn(func(l int) float64 {
			return -math.Cos(math.Pi * smooth(part(p, 0.6*float64(l-1)/float64(e.last), 0.4)))
		}, true)
	}},
	{"unfold", "opens from a line in the middle", 1.4, 0, func(e *Env, t, p float64) {
		e.scale(out(part(p, 0, 0.35))*0.999+0.001, math.Max(0.02, out(part(p, 0.3, 0.7))))
	}},
	{"tv", "an old television warming up", 1.8, 0, func(e *Env, t, p float64) {
		cx, cy := e.mid()
		if p < 0.4 {
			w := float64(e.PW) / 2 * out(p/0.4)
			for x := int(cx - w); x <= int(cx+w); x++ {
				e.put(x, int(cy), grid.Cell{R: e.alt('━', '='), FG: hx(0xffffff).Scale(1 - 0.6*math.Abs(float64(x)-cx)/(w+1))})
			}
			return
		}
		h := out((p-0.4)/0.6) * (float64(e.PH)/2 + 0.6)
		e.each(func(x, y, l int, c grid.Cell) {
			if math.Abs(float64(y)+0.5-cy) <= h {
				e.put(x, y, lit(c, 1+1.0*(1-p)/0.6))
			}
		})
	}},
	{"static", "tuning in a distant station", 2.6, 0, func(e *Env, t, p float64) {
		roll := int((1 - smooth(p*1.2)) * float64(e.PH) * 2.4)
		f := int(t * 24)
		for y := e.Y; y < e.Y+e.PH; y++ {
			j := 0
			if e.rnd(1, y, f) > p+0.15 {
				j = int((e.rnd(2, y, f) - 0.5) * 14 * (1 - p))
			}
			for x := e.X; x < e.X+e.PW; x++ {
				if e.rnd(x, y, f+7) > p*1.15+0.05 {
					g := e.rnd(x, y, f+9)
					e.put(x, y, grid.Cell{R: []rune(" .:░▒▓")[int(g*float64(map[bool]int{true: 3, false: 6}[e.Chars]))], FG: hx(0xffffff).Scale(0.25 + 0.6*g)})
					continue
				}
				e.put(x, y, e.at(float64(x+j), float64(e.Y+(y-e.Y+roll)%e.PH)))
			}
		}
	}},
	{"glitch-in", "a corrupted signal that pulls itself together", 2, 0, func(e *Env, t, p float64) {
		if hash(int(t*13), 4) < p*2.5 { // no picture at all to begin with
			e.glitch(t, 1.3*(1-p)*(1-p))
		}
	}},
	{"beams", "searchlights sweep the rows and columns", 3, 0, func(e *Env, t, p float64) {
		gr := e.grad("#ffffff,#5af0ff,#2a5aff")
		e.each(func(x, y, l int, c grid.Cell) {
			a := 0.40 * e.rnd(1, y, 1)
			pos := (p - a) / 0.30 * 1.4
			d := pos - e.u(x)
			if (y-e.Y)%2 == 1 {
				d = pos - (1 - e.u(x))
			}
			b := 0.35 + 0.35*e.rnd(x, 1, 2)
			d2 := (p-b)/0.2*1.6 - e.v(y)
			q := part(p, 0.74+0.09*e.u(x), 0.06)
			switch {
			case q >= 1:
				e.put(x, y, lit(c, 1+0.8*(1-part(p, 0.80+0.09*e.u(x), 0.1))))
			case d > 0 && d < 0.25 || d2 > 0 && d2 < 0.4:
				k := d / 0.25
				if !(d > 0 && d < 0.25) {
					k = d2 / 0.4
				}
				if k < 0.12 {
					c.R = e.alt('▒', '#')
				}
				e.put(x, y, tint(c, gr.At(k), 1-k*0.6))
			case d > 0 || d2 > 0:
				e.put(x, y, lit(c, 0.30+0.7*q))
			}
		})
	}},
	{"laser", "etched by a laser, sparks and all", 4, 3, func(e *Env, t, p float64) {
		n := p * float64(e.PW*e.PH+10*e.PH)
		hx0, hy := -1, 0
		e.each(func(x, y, l int, c grid.Cell) {
			i := float64((x-e.X)*e.PH + (y - e.Y))
			if (x-e.X)%2 == 1 {
				i = float64((x-e.X)*e.PH + e.PH - 1 - (y - e.Y))
			}
			if i > n {
				return
			}
			if d := (n - i) / float64(e.PH); d < 9 {
				c = tint(c, col.Lerp(hx(0xffffff), hx(0xff7a1a), d/4), 1-d/9)
			}
			if i > n-3 {
				hx0, hy = x, y
			}
			e.put(x, y, c)
		})
		if hx0 < 0 || p >= 1 {
			return
		}
		for y := hy - 1; y >= 0; y-- { // the beam comes down at an angle
			e.under(hx0+(hy-y)*2, y, grid.Cell{R: e.alt('╱', '/'), FG: col.Lerp(hx(0xffffff), hx(0x3affff), float64(hy-y)/4)})
		}
		for i := 0; i < 12; i++ {
			a, l := hash(i, int(t*9))*3.14, frac(t*3+hash(i, 2))
			e.under(hx0+rnd(math.Cos(a)*l*9), hy+rnd(-math.Sin(a)*l*3+l*l*5), grid.Cell{R: []rune("*+.'")[i%4], FG: e.grad("#ffffff,#ffd84a,#ff5a1a").Clamp(l)})
		}
	}},
	{"burn", "flames lick up and leave the text behind", 3, 2, func(e *Env, t, p float64) {
		gr := e.grad("#ffffff,#ffe86a,#ff9a1a,#e8301a,#5a1408")
		for y := 0; y < e.H; y++ {
			for x := 0; x < e.W; x++ {
				c := e.Src.C[y*e.W+x]
				n := noise(float64(x)*0.16, float64(e.Seed%91), 0)*0.5 + noise(float64(x)*0.5, float64(y)*0.4-t*4, t)*0.22
				k := p*1.75 - (1-e.v(y))*0.8 - n*0.55 // how long since the fire got here
				switch {
				case k > 0.42 && !c.Empty():
					e.put(x, y, tint(c, gr.At(0.5), 1-(k-0.42)/0.28))
				case k > 0 && (!c.Empty() && k <= 0.42 || k < 0.2 && x >= e.X-1 && x <= e.X+e.PW && e.rnd(x, y, int(t*11)) > 0.55 && y >= e.Y-2 && y < e.Y+e.PH):
					r := []rune("▓▒░*'")[min(4, int(k/0.42*5))]
					if e.Chars {
						r = rune("#%*+'"[min(4, int(k/0.42*5))])
					}
					e.put(x, y, grid.Cell{R: r, FG: gr.At(k / 0.42)})
				}
			}
		}
	}},
	{"spray", "sprayed on from a can", 2.4, 0, func(e *Env, t, p float64) {
		// The can moves in a zigzag; paint lands around it.
		e.each(func(x, y, l int, c grid.Cell) {
			w := math.Sin(e.u(x)*18)*0.5 + 0.5
			a := e.u(x)*0.78 + math.Abs(w-e.v(y))*0.06
			e.put(x, y, e.melt(c, part(p, a+0.16*math.Pow(e.rnd(x, y, 1), 2), 0.03)))
			if d := p - a; d > -0.05 && d < 0.05 && e.rnd(x, y, int(t*20)) > 0.6 {
				e.put(x+rnd((e.rnd(x, y, 4)-0.5)*8), y+rnd((e.rnd(x, y, 5)-0.5)*3), grid.Cell{R: '.', FG: fg(c)})
			}
		})
	}},
	{"fireworks", "each letter goes up as a rocket", 4, 4, func(e *Env, t, p float64) {
		type spark struct {
			x, y int
			c    grid.Cell
		}
		e.each(func(x, y, l int, c grid.Cell) {
			a := 0.55 * hash(l, 3)
			q := part(p, a, 0.45)
			if q == 0 {
				return
			}
			bx, _ := e.letter[l].mid()
			top := float64(e.Y) - 1 + float64(e.PH)*0.5*hash(l, 4)
			if q < 0.35 { // climbing
				k := out(q / 0.35)
				yy := float64(e.H) + (top-float64(e.H))*k
				e.put(rnd(bx), rnd(yy), grid.Cell{R: e.alt('▲', '^'), FG: hx(0xffffff)})
				e.under(rnd(bx), rnd(yy)+1, grid.Cell{R: e.alt('┃', '|'), FG: hx(0xffb84a)})
				return
			}
			k := (q - 0.35) / 0.65
			b, s := out(k/0.45), smooth((k-0.45)/0.55)
			ang, r := e.rnd(x, y, 5)*6.283, math.Sqrt(e.rnd(x, y, 6))
			ex, ey := bx+math.Cos(ang)*r*13*b, top+math.Sin(ang)*r*5*b+k*1.5
			if s < 0.9 {
				c.R = e.alt([]rune("*+·")[min(2, int(k*3))], '*')
				c.FG = col.Lerp(hx(0xffffff), fg(c), k*1.6)
			}
			e.put(rnd(ex+(float64(x)-ex)*s), rnd(ey+(float64(y)-ey)*s), c)
		})
	}},
	{"crest", "a wave rolls through and leaves letters", 2.4, 1, func(e *Env, t, p float64) {
		gr := e.grad("#0a4a8a,#2ab8e8,#e0faff")
		e.each(func(x, y, l int, c grid.Cell) {
			d := p*1.35 - e.u(x) - 0.03*math.Sin(float64(y)*1.3+t*5)
			switch {
			case d > 0.3:
				e.put(x, y, c)
			case d > 0:
				k := 1 - math.Abs(d/0.3*2-1)
				r := []rune("▁▂▃▄▅▆▇█")[min(7, int(k*8))]
				if e.Chars {
					r = rune("..~="[min(3, int(k*4))])
				}
				e.put(x, y, grid.Cell{R: r, FG: gr.At(k)})
			}
		})
	}},
	{"rings", "circles in orbit before settling", 3, 3, func(e *Env, t, p float64) {
		cx, cy := e.mid()
		e.each(func(x, y, l int, c grid.Cell) {
			k := 1 + int(e.rnd(x, y, 1)*4)
			r := math.Min(float64(e.W)/2, float64(e.H)) * float64(k) / 4.5
			a := e.rnd(x, y, 2)*6.283 + t*(1.8-0.3*float64(k))*float64(1-k%2*2)
			sx, sy := cx+math.Cos(a)*r, cy+math.Sin(a)*r/2
			q := smooth(part(p, 0.45+0.2*e.rnd(x, y, 3), 0.35))
			if part(p, 0.2*e.rnd(x, y, 4), 0.1) > 0 {
				e.put(rnd(sx+(float64(x)-sx)*q), rnd(sy+(float64(y)-sy)*q), c)
			}
		})
	}},
	{"crumble", "dust rises and becomes the text", 2.8, 1, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			q := part(p, 0.55*(0.5*e.u(x)+0.5*e.rnd(x, y, 1)), 0.45)
			k := 1 - q
			if q < 0.6 {
				c.R = []rune(".,:'")[int(e.rnd(x, y, 2)*4)]
				c = lit(c, 0.4+0.6*q)
			}
			if q > 0 || p < 1 {
				e.put(x+rnd((e.rnd(x, y, 3)-0.5)*4*k), min(e.H-1, y+rnd(k*k*float64(e.H))), c)
			}
		})
	}},
	{"drip", "columns run down like wet paint", 2.6, 1, func(e *Env, t, p float64) {
		for x := e.X; x < e.X+e.PW; x++ {
			q := part(p, 0.6*noise(float64(x)*0.21, float64(e.Seed%53), 3)*1.2-0.05, 0.42)
			edge := float64(e.PH) * q
			for y := 0; y < e.PH; y++ {
				if float64(y) < edge {
					c := e.at(float64(x), float64(e.Y+y))
					if q < 1 && float64(y) > edge-1.2 && !c.Empty() {
						c.R = e.alt('▼', 'v')
					}
					e.put(x, e.Y+y, c)
				}
			}
		}
	}},
	{"shatter", "shards fly together", 2.2, 3, func(e *Env, t, p float64) {
		cx, cy := e.mid()
		k := 1 - smooth(p)
		e.each(func(x, y, l int, c grid.Cell) {
			gx, gy := (x-e.X+(y-e.Y)%2*2)/5, (y-e.Y)/2 // shards of 5×2 cells
			vx, vy := (float64(e.X+gx*5)-cx)*1.3+(hash(gx, gy*3+1)-0.5)*40, (float64(e.Y+gy*2)-cy)*2+(hash(gx, gy*3+2)-0.7)*14
			e.put(x+rnd(vx*k), y+rnd(vy*k+k*k*float64(e.H)*0.7), lit(c, 1-0.5*k))
		})
	}},
	{"ink", "bleeds out from the heart of each letter", 1.9, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			r := e.letter[l]
			mx, my := r.mid()
			d := math.Hypot((float64(x)+0.5-mx)/math.Max(1, float64(r.x1-r.x0)), (float64(y)+0.5-my)/math.Max(1, float64(r.y1-r.y0))) * 1.35
			e.put(x, y, e.melt(c, (p*1.35-0.3*hash(l, 2)-d+0.15*(e.rnd(x, y, 1)-0.5))/0.12))
		})
	}},
	{"domino", "toppled letters stand up in turn", 2.4, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			q := back(part(p, 0.6*float64(l-1)/float64(e.last), 0.4))
			r := e.letter[l]
			h := float64(r.y1 - y)
			s, k := math.Sincos((1 - q) * math.Pi / 2 * 0.98)
			e.put(x+rnd(s*h*2), r.y1-rnd(h*k), lit(c, 0.35+0.65*clamp(q)))
		})
	}},
	{"slot", "letters roll like a fruit machine", 2.6, 0, func(e *Env, t, p float64) {
		h := float64(e.PH + 1)
		for y := 0; y < e.PH; y++ {
			for x := e.X; x < e.X+e.PW; x++ {
				q := out(part(p, 0, 0.5+0.5*e.u(x)))
				off := (1 - q) * h * (3 + 4*math.Floor(e.u(x)*8)/8)
				if yy := math.Mod(float64(y)-off+h*50, h); int(yy) < e.PH {
					c := e.at(float64(x), float64(e.Y)+math.Floor(yy))
					e.put(x, e.Y+y, lit(c, 0.55+0.45*q))
				}
			}
		}
	}},
	{"warp", "drops out of hyperspace", 1.5, 0, func(e *Env, t, p float64) {
		cx, _ := e.mid()
		q := in(p)
		if p >= 0.72 {
			e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, lit(c, 2-part(p, 0.72, 0.28))) })
			return
		}
		e.each(func(x, y, l int, c grid.Cell) {
			d := (float64(x) - cx) * (0.15 + q*2.4)
			n := 1 + int(math.Abs(d)*0.45*p)
			for k := 0; k < n; k++ {
				e.under(rnd(cx+d)+k, y, grid.Cell{R: e.alt('─', '-'), FG: col.Lerp(fg(c), hx(0xffffff), 0.6).Scale(0.3 + 0.7*p*(1-float64(k)/float64(n)))})
			}
		})
	}},
	{"mosaic", "coarse blocks sharpen into the picture", 1.9, 0, func(e *Env, t, p float64) {
		k := math.Pow(2, math.Ceil((1-p)*4)) // block size 16, 8, 4, 2, 1
		if k <= 1 {
			e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, c) })
			return
		}
		w, h := int(k)*2, int(k)
		for y := 0; y < e.PH; y++ {
			for x := 0; x < e.PW; x++ {
				bx, by := x/w*w, y/h*h
				n, all := 0, 0
				var c grid.Cell
				for j := by; j < by+h && j < e.PH; j += max(1, h/3) {
					for i := bx; i < bx+w; i += max(1, w/4) {
						all++
						if q := e.at(float64(e.X+i), float64(e.Y+j)); !q.Empty() {
							n++
							c = q
						}
					}
				}
				if f := float64(n) / float64(max(all, 1)); f > 0.12 {
					c.BG = 0
					e.put(e.X+x, e.Y+y, e.melt(c, math.Min(0.99, 0.2+f)))
				}
			}
		}
	}},
	{"assemble", "a conveyor brings one column at a time", 2.2, 0, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			q := part(p, 0.7*e.u(x), 0.3)
			if d := rnd((1 - q) * (1 - q) * float64(e.W-x)); q > 0 {
				e.put(x+d, y, c)
			}
		})
	}},
	{"lightning", "struck out of the dark", 2.2, 0, func(e *Env, t, p float64) {
		f := int(p * 9)
		flash := f > 0 && (f%3 == 1 || hash(f, e.Seed+1) > 0.6) && frac(p*9) < 0.55 && p < 0.8
		e.each(func(x, y, l int, c grid.Cell) {
			switch {
			case p >= 0.8:
				e.put(x, y, lit(c, 2-part(p, 0.8, 0.2)))
			case flash:
				e.put(x, y, tint(c, hx(0xe8f0ff), 0.75))
			}
		})
		if flash {
			e.bolt(int((0.1+0.8*hash(f, 5))*float64(e.W)), f, hx(0xffffff))
		}
	}},
	{"ghost", "fades in like something you should not have woken", 2.8, 1, func(e *Env, t, p float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			q := smooth(part(p, 0.45*hash(l, 1), 0.55))
			dy := math.Sin(t*2.2+float64(l)*0.9) * 1.4 * (1 - q)
			dx := math.Sin(t*1.7+float64(y)*0.8) * 3 * (1 - q)
			if e.rnd(x, y, int(t*5)) < q*1.5+0.02 && q > 0 {
				e.put(x+rnd(dx), y+rnd(dy), tint(lit(c, 0.2+0.8*q), hx(0x8a9aff), 0.6*(1-q)))
			}
		})
	}},
}

// scale draws the piece stretched about its middle.
func (e *Env) scale(sx, sy float64) {
	cx, cy := e.mid()
	if math.Abs(sx) < 1e-3 || math.Abs(sy) < 1e-3 {
		return
	}
	for y := 0; y < e.H; y++ {
		fy := cy + (float64(y)+0.5-cy)/sy
		if fy < float64(e.Y) || fy >= float64(e.Y+e.PH) {
			continue
		}
		for x := 0; x < e.W; x++ {
			fx := cx + (float64(x)+0.5-cx)/sx
			if fx < float64(e.X) || fx >= float64(e.X+e.PW) {
				continue
			}
			e.put(x, y, lit(e.at(fx, fy), 0.45+0.55*math.Min(1, math.Abs(sx))))
		}
	}
}

// turn squeezes every letter by the cosine of its angle, as if it were turning
// on an upright axis. Backs are darker, or missing when hollow is set.
func (e *Env) turn(f func(l int) float64, hollow bool) {
	for l := 1; l <= e.last; l++ {
		k := f(l)
		if math.Abs(k) < 0.08 || k < 0 && hollow {
			continue
		}
		r := e.letter[l]
		cx, _ := r.mid()
		for y := r.y0; y < r.y1; y++ {
			for x := r.x0; x < r.x1; x++ {
				fx := cx + (float64(x)+0.5-cx)/k
				if fx < float64(r.x0) || fx >= float64(r.x1) {
					continue
				}
				c := e.at(fx, float64(y))
				if int(c.L) != l && c.L != 0 {
					continue
				}
				if k < 0 {
					c = lit(c, 0.35)
				}
				e.put(x, y, lit(c, 0.55+0.45*math.Abs(k)))
			}
		}
	}
}

// bolt draws a jagged flash from the top of the canvas to the piece.
func (e *Env) bolt(x, seed int, c col.C) {
	for y := 0; y < e.Y+e.PH; y++ {
		d := int(hash(seed*31+y, 3)*3) - 1
		r := [3]rune{e.alt('╱', '/'), e.alt('│', '|'), e.alt('╲', '\\')}[d+1]
		e.put(x, y, grid.Cell{R: r, FG: c})
		if hash(seed*17+y, 9) > 0.8 { // a branch
			s := int(hash(seed+y, 4)*2)*2 - 1
			for k := 1; k < 4; k++ {
				e.put(x+s*k, y+k-1, grid.Cell{R: r, FG: c.Scale(1 - float64(k)*0.22)})
			}
		}
		x += d
	}
}

// glitch tears the picture: k 0 is clean, 1 is a mess.
func (e *Env) glitch(t, k float64) {
	f := int(t * 13)
	for y := 0; y < e.H; y++ {
		band := y / 2
		dx := 0
		if hash(band+f*7, 1) < k*0.55 {
			dx = rnd((hash(band+f*3, 2) - 0.5) * 22 * k)
		}
		split := 0
		if hash(band+f*5, 3) < k*0.7 {
			split = 1 + int(k*2)
		}
		for x := 0; x < e.W; x++ {
			c := e.at(float64(x-dx), float64(y))
			if split > 0 { // red and cyan ghosts either side
				if l := e.at(float64(x-dx+split), float64(y)); c.Empty() && !l.Empty() {
					l.FG, l.BG = hx(0xff2a5a), 0
					e.put(x, y, l)
					continue
				}
				if l := e.at(float64(x-dx-split), float64(y)); c.Empty() && !l.Empty() {
					l.FG, l.BG = hx(0x2af0ff), 0
					e.put(x, y, l)
					continue
				}
			}
			if c.Empty() {
				continue
			}
			if hash(x*13+f, y*7+f) < k*0.10 {
				c.R = e.glyph("▓▒░█▚▞#%&@", x, y, t)
			}
			e.put(x, y, c)
		}
	}
}
