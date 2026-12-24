package fx

import (
	"math"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// move redraws every cell somewhere else.
func (e *Env) move(f func(x, y, l int) (dx, dy float64)) {
	e.each(func(x, y, l int, c grid.Cell) {
		dx, dy := f(x, y, l)
		e.put(x+rnd(dx), y+rnd(dy), c)
	})
}

// light redraws every cell in place with its brightness scaled.
func (e *Env) light(f func(x, y, l int) float64) {
	e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, lit(c, f(x, y, l))) })
}

// Loops. t is seconds; they never end.
var loops = []Effect{
	{"shine", "a glint of light crosses now and then", 0, 0, func(e *Env, t, _ float64) {
		span := float64(e.PW) + float64(e.PH)*1.5
		pos := math.Mod(t*math.Max(26, span*0.55), span*1.9+24) - 8
		e.light(func(x, y, l int) float64 {
			d := math.Abs(float64(x-e.X) + float64(y-e.Y)*1.5 - pos)
			return 1 + 0.95*math.Exp(-d*d/18)
		})
	}},
	{"streaks", "comets of light run sideways through the strokes", 0, 0, func(e *Env, t, _ float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			b := 0.0
			for k := 0; k < 2; k++ {
				sp := 18 + 34*hash(y, k+1)
				w := float64(e.PW) + 30 + 40*hash(y, k+5)
				d := math.Mod(t*sp+hash(y, k+9)*w, w) - float64(x-e.X)
				if d >= 0 {
					b += math.Exp(-d / 7)
				}
			}
			e.put(x, y, lit(c, 0.42+1.45*b))
		})
	}},
	{"streaks-down", "light runs down through the letters", 0, 0, func(e *Env, t, _ float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			b := 0.0
			for k := 0; k < 2; k++ {
				sp := 5 + 9*hash(x, k+1)
				w := float64(e.PH) + 6 + 12*hash(x, k+5)
				d := math.Mod(t*sp+hash(x, k+9)*w, w) - float64(y-e.Y)
				if d >= 0 {
					b += math.Exp(-d / 2.2)
				}
			}
			e.put(x, y, lit(c, 0.42+1.45*b))
		})
	}},
	{"scanner", "a scanning bar with an afterglow", 0, 0, func(e *Env, t, _ float64) {
		ph := math.Mod(t*0.62, 2)
		pos, dir := ph, 1.0
		if ph > 1 {
			pos, dir = 2-ph, -1
		}
		e.light(func(x, y, l int) float64 {
			d := (pos*1.1 - 0.05 - e.u(x)) * dir
			if d < 0 {
				return 0.38 + 0.9*math.Exp(d*60)
			}
			return 0.38 + 1.5*math.Exp(-d*7)
		})
	}},
	{"pulse", "breathes in and out", 0, 0, func(e *Env, t, _ float64) {
		k := 0.5 - 0.5*math.Cos(t*2.4)
		e.light(func(x, y, l int) float64 { return 0.38 + 0.95*k*k })
	}},
	{"heartbeat", "lub-dub, lub-dub", 0, 0, func(e *Env, t, _ float64) {
		b := math.Mod(t, 1.05)
		k := math.Exp(-b*9) + 0.75*math.Exp(-math.Abs(b-0.26)*16)
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, tint(lit(c, 0.62+0.75*k), hx(0xff3a5a), 0.45*k)) })
	}},
	{"neon", "a glass tube sign with a loose contact", 0, 1, func(e *Env, t, _ float64) {
		on := func(l int) float64 {
			if hash(l, 77) < 0.72 && l != 2 {
				return 1 + 0.05*math.Sin(t*50+float64(l))
			}
			q := noise(t*1.3, float64(l)*9, 0)
			if q > 0.60 {
				return 0.22 + 0.9*math.Round(hash(int(t*22), l))
			}
			return 1
		}
		// Light on the wall behind: each empty cell takes the strongest glow.
		glow := map[int]col.C{}
		e.each(func(x, y, l int, c grid.Cell) {
			k := on(l)
			for dy := -1; dy <= 1; dy++ {
				for dx := -3; dx <= 3; dx++ {
					if q := e.Src.At(x+dx, y+dy); q == nil || !q.Empty() {
						continue
					}
					i := (y+dy)*e.W + x + dx
					v := fg(c).Scale(0.42 * k * math.Exp(-0.55*math.Hypot(float64(dx), float64(dy)*1.6)))
					if v.Lum() > glow[i].Lum() && v.Lum() > 0.20 {
						glow[i] = v
					}
				}
			}
		})
		for i, v := range glow {
			d := &e.Dst.C[i]
			if d.R == 0 {
				d.R = ' '
			}
			if d.BG.Ok() {
				v = d.BG.Add(v.Scale(0.6))
			}
			d.BG = v
		}
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, lit(c, on(l)*1.12)) })
	}},
	{"wave", "ripples like a flag", 0, 2, func(e *Env, t, _ float64) {
		e.move(func(x, y, l int) (float64, float64) { return 0, 1.6 * math.Sin(float64(x)*0.17-t*4.2) })
	}},
	{"wave-letters", "letters bob on a swell", 0, 2, func(e *Env, t, _ float64) {
		e.move(func(x, y, l int) (float64, float64) { return 0, 1.5 * math.Sin(float64(l)*0.75-t*3.6) })
	}},
	{"hop", "a stadium wave of hopping letters", 0, 3, func(e *Env, t, _ float64) {
		n := float64(e.last) + 6
		e.move(func(x, y, l int) (float64, float64) {
			d := math.Mod(t*9, n) - float64(l)
			if d < 0 || d > 3 {
				return 0, 0
			}
			return 0, -3 * math.Sin(d/3*math.Pi)
		})
	}},
	{"sway", "seaweed in a gentle current", 0, 0, func(e *Env, t, _ float64) {
		e.move(func(x, y, l int) (float64, float64) { return 2.4 * math.Sin(float64(y)*0.45+t*2.2), 0 })
	}},
	{"ripple", "rings spread from the middle", 0, 2, func(e *Env, t, _ float64) {
		cx, cy := e.mid()
		e.each(func(x, y, l int, c grid.Cell) {
			r := math.Hypot(float64(x)-cx, (float64(y)-cy)*2)
			s := math.Sin(r*0.32 - t*5)
			e.put(x, y+rnd(1.1*s), lit(c, 0.95+0.4*s))
		})
	}},
	{"shake", "shivers", 0, 1, func(e *Env, t, _ float64) {
		f := int(t * 16)
		e.move(func(x, y, l int) (float64, float64) {
			return math.Floor(hash(l, f)*3) - 1, math.Floor(hash(l, f+500)*1.6 - 0.3)
		})
	}},
	{"earthquake", "tremors come and go", 0, 2, func(e *Env, t, _ float64) {
		k := math.Pow(noise(t*0.8, 3, 1), 3) * 9
		f := int(t * 24)
		dx, dy := (hash(1, f)-0.5)*k*2, (hash(2, f)-0.5)*k*0.8
		e.move(func(x, y, l int) (float64, float64) { return dx + (hash(y, f)-0.5)*k*0.7, dy })
	}},
	{"glitch", "bursts of digital corruption", 0, 0, func(e *Env, t, _ float64) {
		k := 0.0
		if q := noise(t*1.7, 5, 2); q > 0.52 {
			k = (q - 0.52) * 2.6
		}
		e.glitch(t, k)
	}},
	{"chromatic", "red and cyan drift apart", 0, 0, func(e *Env, t, _ float64) {
		d := rnd(1.6 + 1.4*math.Sin(t*1.9))
		e.each(func(x, y, l int, c grid.Cell) {
			e.put(x-d, y, grid.Cell{R: c.R, FG: hx(0xff2a5a).Scale(0.8), A: c.A})
		})
		e.each(func(x, y, l int, c grid.Cell) {
			if d > 0 {
				e.under(x+d, y, grid.Cell{R: c.R, FG: hx(0x1ad8f0).Scale(0.8), A: c.A})
			}
		})
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, c) })
	}},
	{"spin", "the whole piece turns in space", 0, 0, func(e *Env, t, _ float64) { e.scale(math.Cos(t*1.7), 1) }},
	{"spin-letters", "letters turn one after another", 0, 0, func(e *Env, t, _ float64) {
		n := float64(e.last)
		e.turn(func(l int) float64 {
			d := math.Mod(t*7, n+9) - float64(l)*n/(n+0.001)
			if d < 0 || d > 5 {
				return 1
			}
			return math.Cos(d / 5 * 2 * math.Pi)
		}, false)
	}},
	{"twist", "a ribbon winding round itself", 0, 0, func(e *Env, t, _ float64) {
		cx, _ := e.mid()
		for y := e.Y; y < e.Y+e.PH; y++ {
			k := math.Cos(math.Sin(t*0.9)*2.4*(e.v(y)-0.5)*2 + math.Sin(t*0.45)*1.2)
			if math.Abs(k) < 0.04 {
				k = 0.04
			}
			for x := 0; x < e.W; x++ {
				if fx := cx + (float64(x)+0.5-cx)/k; fx >= float64(e.X) && fx < float64(e.X+e.PW) {
					e.put(x, y, lit(e.at(fx, float64(y)), 0.35+0.65*math.Abs(k)))
				}
			}
		}
	}},
	{"marquee", "runs past like a ticker", 0, 0, func(e *Env, t, _ float64) {
		w := e.PW + max(8, e.W/6)
		if w < e.W {
			w = e.W + 4
		}
		off := int(t * 22)
		for y := e.Y; y < e.Y+e.PH; y++ {
			for x := 0; x < e.W; x++ {
				if sx := (x + off) % w; sx < e.PW {
					e.put(x, y, e.at(float64(e.X+sx), float64(y)))
				}
			}
		}
	}},
	{"credits", "rolls up the screen", 0, 0, func(e *Env, t, _ float64) {
		h := e.PH + max(3, e.H/3)
		if h < e.H {
			h = e.H + 2
		}
		off := int(t * 4.5)
		for y := 0; y < e.H; y++ {
			if sy := (y + off) % h; sy < e.PH {
				k := math.Min(1, math.Min(float64(y+1), float64(e.H-y))/3)
				for x := e.X; x < e.X+e.PW; x++ {
					e.put(x, y, lit(e.at(float64(x), float64(e.Y+sy)), k))
				}
			}
		}
	}},
	{"crawl", "recedes into space, a long time ago", 0, 4, func(e *Env, t, _ float64) {
		cx := float64(e.W) / 2
		px, _ := e.mid()
		h := float64(e.PH) + 14
		for y := 0; y < e.H; y++ {
			z := (float64(y) + 1.5) / float64(e.H) // 1 at the bottom edge, 0 at the horizon
			d := 1/z - 1                           // distance
			sy := math.Mod(float64(e.PH)+2-d*float64(e.PH+6)*0.55+t*2.2-6+h*20, h)
			if sy >= float64(e.PH) {
				continue
			}
			for x := 0; x < e.W; x++ {
				if fx := px + (float64(x)+0.5-cx)/(0.25+0.85*z); fx >= float64(e.X) && fx < float64(e.X+e.PW) {
					e.put(x, y, lit(e.at(fx, float64(e.Y)+sy), clamp(z*1.5-0.05)))
				}
			}
		}
	}},
	{"bounce", "drifts from edge to edge and never quite hits the corner", 0, 0, func(e *Env, t, _ float64) {
		tri := func(v, m float64) (float64, int) {
			if m <= 0 {
				return 0, 0
			}
			k := v / m
			n := int(k)
			if n%2 == 1 {
				return m * (1 - frac(k)), n
			}
			return m * frac(k), n
		}
		x0, a := tri(t*13+float64(e.X), float64(e.W-e.PW))
		y0, b := tri(t*4.7+float64(e.Y), float64(e.H-e.PH))
		to := e.grad("neon-rainbow").At(frac(float64(a+b) * 0.27))
		e.each(func(x, y, l int, c grid.Cell) {
			if a+b > 0 {
				c = tint(c, to.WithLum(fg(c).Lum()), 0.75)
			}
			e.put(x-e.X+int(x0), y-e.Y+int(y0), c)
		})
	}},
	{"fire", "the letters are burning", 0, 5, func(e *Env, t, _ float64) {
		gr := e.grad("#5a1408,#e8301a,#ff9a1a,#ffe86a,#fffbe0")
		for x := 0; x < e.W; x++ {
			top := -1 // nearest ink below the current row
			for y := e.H - 1; y >= 0; y-- {
				c := e.Src.C[y*e.W+x]
				if !c.Empty() {
					top = y
					n := noise(float64(x)*0.35, float64(y)*0.35+t*5, t)
					e.put(x, y, tint(c, gr.Clamp(0.45+0.6*n), 0.8))
					continue
				}
				if top < 0 {
					continue
				}
				d := float64(top - y)
				hgt := 5.5 * noise(float64(x)*0.24, t*2.6, 1) * (0.6 + 0.8*noise(float64(x)*0.6, float64(y)*0.5+t*7, 2))
				if d < hgt {
					k := 1 - d/hgt
					r := []rune("'*░▒▓")[min(4, int(k*5))]
					if e.Chars {
						r = rune(".'*%#"[min(4, int(k*5))])
					}
					e.put(x, y, grid.Cell{R: r, FG: gr.Clamp(k * 0.85)})
				}
			}
		}
	}},
	{"electric", "sparks crawl along the edges", 0, 2, func(e *Env, t, _ float64) {
		f := int(t * 15)
		e.each(func(x, y, l int, c grid.Cell) {
			k := math.Pow(noise(float64(x)*0.13-t*3, float64(y)*0.3, t*2), 5) * 6
			e.put(x, y, tint(c, hx(0xd8f4ff), k))
		})
		for i := 0; i < 5; i++ {
			x, y := e.X+int(hash(i, f/2)*float64(e.PW)), e.Y+int(hash(i, f/2+99)*float64(e.PH))
			if hash(i, f/3) > 0.5 {
				continue
			}
			for k := 0; k < 9; k++ {
				d := int(hash(i*9+k, f)*3) - 1
				e.under(x, y, grid.Cell{R: [3]rune{e.alt('╱', '/'), e.alt('─', '-'), e.alt('╲', '\\')}[d+1], FG: col.Lerp(hx(0xffffff), hx(0x3a9aff), float64(k)/9)})
				x, y = x+1, y+d
			}
		}
	}},
	{"sparkle", "stars twinkle on the surface", 0, 1, func(e *Env, t, _ float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			if h := e.rnd(x, y, 1); h > 0.93 {
				if k := math.Sin(t*(1.5+2*e.rnd(x, y, 2)) + h*900); k > 0.72 {
					c.R = e.alt([]rune("·✧✦")[min(2, int((k-0.72)*11))], '*')
					c.FG, c.BG = hx(0xffffff), 0
				}
			}
			e.put(x, y, c)
		})
		for i := 0; i < e.PW/5; i++ {
			q := frac(t*0.45 + hash(i, 3))
			n := int(t*0.45 + hash(i, 3))
			if q < 0.5 {
				x, y := e.X-2+int(hash(i, n)*float64(e.PW+4)), e.Y-1+int(hash(i, n+77)*float64(e.PH+2))
				e.under(x, y, grid.Cell{R: e.alt([]rune("·✧✦✧·")[int(q*10)], '+'), FG: e.grad("#ffe88a,#ffffff").At(hash(i, 9))})
			}
		}
	}},
	{"rainbow", "every hue slides through", 0, 0, func(e *Env, t, _ float64) {
		gr := e.grad("rainbow")
		e.each(func(x, y, l int, c grid.Cell) {
			v := gr.At(frac(e.u(x)*0.8 + e.v(y)*0.2 - t*0.35))
			c.FG = v.Scale(0.55 + 0.45*fg(c).Lum())
			e.put(x, y, c)
		})
	}},
	{"disco", "a new colour for every letter on every beat", 0, 0, func(e *Env, t, _ float64) {
		gr := e.grad("neon-rainbow")
		b := int(t * 2.3)
		e.each(func(x, y, l int, c grid.Cell) {
			k := 0.75 + 0.5*math.Exp(-frac(t*2.3)*4)
			e.put(x, y, lit(tint(c, gr.At(hash(l, b)), 1), k))
		})
	}},
	{"traffic", "chasing lights round a theatre sign", 0, 1, func(e *Env, t, _ float64) {
		gr := e.grad("#ffe86a,#ff8a3a")
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, c) })
		n := 0
		bulb := func(x, y int) {
			k := 0.18
			if (n-int(t*9))%4 == 0 || (n-int(t*9))%4 == -1 {
				k = 1
			}
			e.put(x, y, grid.Cell{R: e.alt('●', 'o'), FG: gr.At(frac(float64(n) * 0.13)).Scale(k)})
			n++
		}
		x0, y0, x1, y1 := e.X-3, e.Y-1, e.X+e.PW+2, e.Y+e.PH
		for x := x0; x < x1; x += 2 {
			bulb(x, y0)
		}
		for y := y0; y < y1; y++ {
			bulb(x1, y)
		}
		for x := x1; x > x0; x -= 2 {
			bulb(x, y1)
		}
		for y := y1; y > y0; y-- {
			bulb(x0, y)
		}
	}},
	{"noise", "poor reception", 0, 0, func(e *Env, t, _ float64) {
		f := int(t * 18)
		k := 0.05 + 0.25*math.Pow(noise(t*0.7, 1, 4), 2)
		e.each(func(x, y, l int, c grid.Cell) {
			if h := e.rnd(x, y, f); h < k {
				c.R = e.glyph("▓▒░:·%#", x, y, t)
				c = lit(c, 0.5+h/k)
			}
			e.put(x, y, c)
		})
	}},
	{"crt", "scan lines, a rolling band and a soft flicker", 0, 0, func(e *Env, t, _ float64) {
		band := math.Mod(t*0.33, 1.5)
		fl := 0.96 + 0.05*math.Sin(t*47)
		e.light(func(x, y, l int) float64 {
			k := 1.0
			if y%2 == 1 {
				k = 0.66
			}
			d := e.v(y) - band
			return k * fl * (1 + 0.55*math.Exp(-d*d*60))
		})
	}},
	{"vhs", "a worn-out tape", 0, 0, func(e *Env, t, _ float64) {
		f := int(t * 12)
		tr := int(math.Mod(t*5, float64(e.PH)*1.8+6))
		for y := 0; y < e.H; y++ {
			d := rnd(noise(float64(y)*0.35, t*3, 0)*1.7 - 0.6)
			if k := y - e.Y - tr; k >= 0 && k < 2 {
				d += rnd((hash(y, f) - 0.3) * 9)
			}
			for x := 0; x < e.W; x++ {
				c, g := e.at(float64(x-d), float64(y)), e.at(float64(x-d-1), float64(y))
				if c.Empty() && !g.Empty() {
					e.put(x, y, grid.Cell{R: g.R, FG: hx(0xff2a7a).Scale(0.55)})
				} else if !c.Empty() {
					v := fg(c)
					l := v.Lum() * 0.9
					e.put(x, y, tint(c, col.RGB(uint8(l*230), uint8(l*215), uint8(l*255)), 0.35))
				}
				if k := y - e.Y - tr; k >= 0 && k < 2 && hash(x+f*3, y) > 0.72 && x >= e.X && x < e.X+e.PW {
					e.put(x, y, grid.Cell{R: e.alt('▀', '-'), FG: hx(0xe8e8ff)})
				}
			}
		}
	}},
	{"echo", "copies trail behind as it drifts", 0, 2, func(e *Env, t, _ float64) {
		for k := 5; k >= 0; k-- {
			q := t - float64(k)*0.09
			dx, dy := rnd(4.5*math.Sin(q*1.9)), rnd(1.6*math.Sin(q*2.7))
			e.each(func(x, y, l int, c grid.Cell) {
				if k > 0 {
					c = lit(c, 0.42*math.Pow(0.68, float64(k-1)))
					c.BG = 0
				}
				e.put(x+dx, y+dy, c)
			})
		}
	}},
	{"sundial", "a shadow swings round as the light moves", 0, 2, func(e *Env, t, _ float64) {
		s, k := math.Sincos(t * 0.8)
		dx, dy := rnd(k*4), rnd(s*2)
		e.each(func(x, y, l int, c grid.Cell) {
			e.put(x+dx, y+dy, grid.Cell{R: e.alt('░', ':'), FG: fg(c).Scale(0.32)})
		})
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, c) })
	}},
	{"spotlight", "a torch searches in the dark", 0, 0, func(e *Env, t, _ float64) {
		x0 := float64(e.X) + float64(e.PW)*(0.5+0.48*math.Sin(t*0.9))
		y0 := float64(e.Y) + float64(e.PH)*(0.5+0.4*math.Sin(t*1.37+1))
		r := math.Max(7, float64(e.PH)*1.15)
		e.light(func(x, y, l int) float64 {
			d := math.Hypot(float64(x)+0.5-x0, (float64(y)+0.5-y0)*2) / r
			return 0.12 + 1.1*(1-smooth((d-0.6)/0.6))
		})
	}},
	{"lens", "a magnifying glass wanders over", 0, 0, func(e *Env, t, _ float64) {
		x0 := float64(e.X) + float64(e.PW)*(0.5+0.45*math.Sin(t*0.8))
		y0 := float64(e.Y) + float64(e.PH)*(0.5+0.3*math.Sin(t*1.3))
		r := math.Max(6, float64(e.PH)*1.1)
		for y := 0; y < e.H; y++ {
			for x := 0; x < e.W; x++ {
				dx, dy := float64(x)+0.5-x0, (float64(y)+0.5-y0)*2
				d := math.Hypot(dx, dy) / r
				if d >= 1 {
					e.put(x, y, lit(e.at(float64(x), float64(y)), 0.75))
					continue
				}
				z := 0.45 + 0.55*d*d
				c := e.at(x0+dx*z, y0+dy*z/2)
				if d > 0.9 && c.Empty() {
					c = grid.Cell{R: e.alt('·', '.'), FG: hx(0x8a9ac8)}
				}
				e.put(x, y, lit(c, 1.18))
			}
		}
	}},
	{"pond", "mirrored in rippling water", 0, -1, func(e *Env, t, _ float64) {
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, c) })
		w := e.Y + e.PH
		for y := w; y < e.H; y++ {
			k := y - w
			sy := w - 1 - k
			if sy < e.Y {
				break
			}
			d := math.Sin(float64(k)*1.1-t*3.4) * (0.7 + float64(k)*0.35)
			for x := 0; x < e.W; x++ {
				if c := e.at(float64(x)+d, float64(sy)); !c.Empty() {
					switch c.R {
					case '▀':
						c.R = '▄'
					case '▄':
						c.R = '▀'
					case '/':
						c.R = '\\'
					case '\\':
						c.R = '/'
					}
					c.BG = 0
					e.put(x, y, tint(lit(c, 0.62-0.42*float64(k)/float64(e.PH)), hx(0x2a6ac8), 0.35))
				}
			}
		}
	}},
	{"snow", "snow falls and settles on the letters", 0, 3, func(e *Env, t, _ float64) {
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, c) })
		for x := 0; x < e.W; x++ { // drifts on every ledge, deeper with time
			for y := 1; y < e.H; y++ {
				if !e.Src.C[y*e.W+x].Empty() && e.Src.C[(y-1)*e.W+x].Empty() {
					if k := clamp(t/14)*1.6 - 0.8*hash(x, y); k > 0 {
						r := []rune("▁▂▃▄")[min(3, int(k*4))]
						e.under(x, y-1, grid.Cell{R: e.alt(r, '_'), FG: hx(0xf4f8ff)})
					}
				}
			}
		}
		for i := 0; i < e.W*e.H/26; i++ {
			sp := 2 + 3*hash(i, 1)
			y := math.Mod(t*sp+hash(i, 2)*float64(e.H), float64(e.H))
			x := hash(i, 3)*float64(e.W) + 2*math.Sin(t*0.9+hash(i, 4)*6)
			e.under(int(x), int(y), grid.Cell{R: []rune(".*·•")[i%map[bool]int{true: 2, false: 4}[e.Chars]], FG: hx(0xffffff).Scale(0.45 + 0.5*hash(i, 5))})
		}
	}},
	{"rainfall", "rain drums on the letters", 0, 3, func(e *Env, t, _ float64) {
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, c) })
		for i := 0; i < e.W/2; i++ {
			sp := 16 + 14*hash(i, 1)
			life := t*sp/float64(e.H) + hash(i, 2)
			n := int(life)
			x, y := int(hash(i, n+3)*float64(e.W)), int(frac(life)*float64(e.H))
			hit := e.H
			for k := 0; k < e.H; k++ {
				if !e.Src.C[k*e.W+min(x, e.W-1)].Empty() {
					hit = k
					break
				}
			}
			if y < hit-1 {
				e.under(x, y, grid.Cell{R: e.alt('│', '|'), FG: hx(0x6aa8e8).Scale(0.5 + 0.5*hash(i, 5))})
			} else if y < hit+3 && hit > 0 {
				e.under(x+(y-hit)*(i%2*2-1), hit-1, grid.Cell{R: []rune("*'.,")[clampInt(y-hit+1, 3)], FG: hx(0xb8dcff)})
			}
		}
	}},
	{"code", "the letters are windows onto falling code", 0, 0, func(e *Env, t, _ float64) {
		gr := e.grad("#04300f,#12a83e,#7affa8,#f0fff4")
		e.each(func(x, y, l int, c grid.Cell) {
			sp := 7 + 9*hash(x, 1)
			w := float64(e.PH) + 9
			d := math.Mod(t*sp+hash(x, 2)*w*3, w) - float64(y-e.Y)
			if d < 0 {
				d += w
			}
			c.R, c.BG = e.glyph(katakana, x, y, t*0.4+hash(x, y)*3), 0
			c.FG = gr.Clamp(1.05 * math.Exp(-d*0.24))
			e.put(x, y, c)
		})
	}},
	{"typewriter", "types itself, pauses, deletes itself, starts again", 0, 0, func(e *Env, t, _ float64) {
		n := float64(e.last)
		typ, wait := n/11, 1.8
		q := math.Mod(t, typ*1.4+wait*1.4)
		k := n
		switch {
		case q < typ:
			k = q * 11
		case q > typ+wait:
			k = n - (q-typ-wait)*28
		}
		e.each(func(x, y, l int, c grid.Cell) {
			if float64(l) <= k {
				e.put(x, y, c)
			}
		})
		if frac(t*1.8) < 0.6 || q < typ {
			r := e.letter[max(1, min(e.last, int(math.Max(k, 1))))]
			x := r.x1
			if k < 1 {
				x = r.x0
			}
			for y := r.y0; y < r.y1; y++ {
				e.put(x, y, grid.Cell{R: e.alt('▌', '|'), FG: hx(0xffffff)})
			}
		}
	}},
	{"swirl", "stirred slowly", 0, 1, func(e *Env, t, _ float64) {
		cx, cy := e.mid()
		k := math.Sin(t*0.8) * 1.6
		m := math.Hypot(float64(e.PW)/2, float64(e.PH))
		for y := 0; y < e.H; y++ {
			for x := 0; x < e.W; x++ {
				dx, dy := float64(x)+0.5-cx, (float64(y)+0.5-cy)*2
				r := math.Hypot(dx, dy) / m
				a := k * math.Pow(clamp(1-r), 2)
				s, c := math.Sincos(a)
				e.put(x, y, e.at(cx+dx*c-dy*s, cy+(dx*s+dy*c)/2))
			}
		}
	}},
	{"heat", "seen through desert air", 0, 0, func(e *Env, t, _ float64) {
		e.move(func(x, y, l int) (float64, float64) {
			return (noise(float64(y)*0.55-t*2.6, float64(x)*0.03, t*0.6) - 0.5) * 4.4, 0
		})
	}},
	{"haunt", "letters drift out of this world and back", 0, 2, func(e *Env, t, _ float64) {
		e.each(func(x, y, l int, c grid.Cell) {
			k := clamp(1.5*noise(t*0.55, float64(l)*3.7, 0) - 0.12)
			dy := 1.3 * math.Sin(t*1.4+float64(l)) * (1 - k)
			if e.rnd(x, y, int(t*7)) < k*1.6+0.06 {
				e.put(x, y+rnd(dy), tint(lit(c, 0.18+0.9*k), hx(0x8a9aff), 0.55*(1-k)))
			}
		})
	}},
	{"fireflies", "fireflies light up whatever they pass", 0, 2, func(e *Env, t, _ float64) {
		const n = 9
		var px, py, pk [n]float64
		for i := range px {
			f := float64(i)
			px[i] = float64(e.X) + float64(e.PW)*(0.5+0.56*math.Sin(t*(0.31+0.05*f)+f*2.1))
			py[i] = float64(e.Y) + float64(e.PH)*(0.5+0.75*math.Sin(t*(0.43+0.04*f)+f*1.3))
			pk[i] = 0.45 + 0.55*math.Sin(t*2.1+f*1.9)
		}
		e.light(func(x, y, l int) float64 {
			k := 0.16
			for i := range px {
				d := math.Hypot(float64(x)-px[i], (float64(y)-py[i])*2)
				k += 1.1 * math.Max(0, pk[i]) * math.Exp(-d*0.23)
			}
			return math.Min(k, 1.6)
		})
		for i := range px {
			if pk[i] > 0.1 {
				e.put(int(px[i]), int(py[i]), grid.Cell{R: e.alt('●', '*'), FG: hx(0xf0ff7a).Scale(0.35 + 0.65*pk[i])})
			}
		}
	}},
	{"storm", "flickers in a thunderstorm", 0, 1, func(e *Env, t, _ float64) {
		n := int(t / 1.7)
		q := t - (float64(n)+hash(n, 1)*0.5)*1.7
		k := 0.0
		if q > 0 && hash(n, 2) > 0.25 {
			k = math.Exp(-q*6) + 0.8*math.Exp(-math.Abs(q-0.22)*22)
		}
		if k > 0.45 {
			e.bolt(int(hash(n, 4)*float64(e.W)), n*7+int(t*14)%2, hx(0xe0ecff).Scale(clamp(k)))
		}
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, tint(lit(c, 0.42+0.7*k), hx(0xe0ecff), k*0.6)) })
	}},
	{"jelly", "wobbles", 0, 1, func(e *Env, t, _ float64) {
		cx, _ := e.mid()
		e.move(func(x, y, l int) (float64, float64) {
			k := math.Sin(t*6 - float64(y)*0.5)
			return (float64(x) - cx) * 0.055 * k, 0.8 * math.Sin(t*6+float64(x)*0.12)
		})
	}},
	{"orbit", "little moons circle the words", 0, 3, func(e *Env, t, _ float64) {
		cx, cy := e.mid()
		gr := e.grad("#ffe86a,#ff6ad8,#6ae8ff")
		moon := func(front bool) {
			for i := 0; i < 5; i++ {
				for k := 0; k < 7; k++ {
					a := t*1.5 + float64(i)*6.283/5 - float64(k)*0.07
					if (math.Sin(a) > 0) != front {
						continue
					}
					x, y := cx+math.Cos(a)*(float64(e.PW)/2+4), cy+math.Sin(a)*(float64(e.PH)/2+1.2)
					r := e.alt([]rune("●•·····")[k], rune("O*....."[k]))
					e.put(rnd(x), rnd(y), grid.Cell{R: r, FG: gr.At(float64(i) / 5).Scale(math.Pow(0.72, float64(k)) * (0.75 + 0.25*math.Sin(a)))})
				}
			}
		}
		moon(false)
		e.each(func(x, y, l int, c grid.Cell) { e.put(x, y, c) })
		moon(true)
	}},
}

func clampInt(v, m int) int { return max(0, min(m, v)) }
