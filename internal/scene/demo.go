package scene

import (
	"math"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

func init() {
	add("plasma", "demoscene", "swirling plasma straight from a 1992 demo", func(e *Env) Scene {
		gr := e.grad("rainbow")
		return shader(e, func(u, v, t float64) col.C {
			a := sin(u*3+t) + sin(v*3+t*0.7) + sin((u+v)*2.2+t*1.1) + sin(math.Hypot(u+sin(t*0.4), v+cos(t*0.3))*5-t)
			return gr.At(frac(a*0.125 + t*0.05))
		})
	})
	add("tunnel", "demoscene", "flight through an endless tunnel", func(e *Env) Scene {
		gr := e.grad("synthwave")
		return shader(e, func(u, v, t float64) col.C {
			u, v = u+0.25*sin(t*0.6), v+0.2*cos(t*0.5)
			r, a := math.Hypot(u, v)+1e-6, math.Atan2(v, u)/math.Pi
			d := 0.45/r + t*1.1
			k := 0.55 + 0.45*sin(a*8*math.Pi/2+t)*sin(d*6)
			return gr.At(0.5 + 0.5*sin(d*1.1+a*math.Pi)).Scale(clamp(r*1.5) * k)
		})
	})
	add("metaballs", "demoscene", "blobs that melt into each other", func(e *Env) Scene {
		gr := e.grad("neon-rainbow")
		return shader(e, func(u, v, t float64) col.C {
			s := 0.0
			for i := 0; i < 6; i++ {
				f := float64(i)
				x, y := sin(t*(0.5+f*0.09)+f*2.1)*(0.9+0.15*f), cos(t*(0.4+f*0.11)+f*1.3)*0.75
				s += 0.07 / ((u-x)*(u-x) + (v-y)*(v-y) + 0.004)
			}
			if s < 0.75 {
				return gr.At(frac(0.6 + s*0.2 + t*0.03)).Scale(s * s * 0.35)
			}
			return gr.At(frac(s*0.12 + t*0.05)).Scale(math.Min(1.15, 0.65+s*0.22))
		})
	})
	add("lava-lamp", "demoscene", "warm wax rising and falling in glass", func(e *Env) Scene {
		gr := e.grad("#3a0a2a,#c8203a,#ff7a2e,#ffd84a")
		return shader(e, func(u, v, t float64) col.C {
			w := 0.42 + 0.16*v
			if math.Abs(u) > w {
				if math.Abs(u) < w+0.05 {
					return col.Hex(0x8a8aa8)
				}
				return col.Hex(0x08060c)
			}
			s := 0.0
			for i := 0; i < 7; i++ {
				f := float64(i)
				y := 1.15 * sin(t*(0.22+f*0.035)+f*2.4)
				x := 0.22 * sin(t*(0.31+f*0.05)+f*4)
				r := 0.10 + 0.035*sin(f*5+t*0.3)
				s += r * r * 3.2 / ((u-x)*(u-x) + (v-y)*(v-y)*0.75 + 0.003)
			}
			s += 0.9 * math.Exp(-(1.05-v)*6)
			if s > 1 {
				return gr.At(clamp(0.45 + (s-1)*0.18 + v*0.2))
			}
			return col.Lerp(col.Hex(0x2a0a3a), col.Hex(0x7a1f3a), clamp(v*0.5+0.5)).Scale(0.55 + s*0.5)
		})
	})
	add("copper", "demoscene", "bouncing copper bars", func(e *Env) Scene {
		gr := e.grad("rainbow")
		b := e.buf()
		return F(func(g *grid.Grid, t, dt float64) {
			n := 9
			for y := 0; y < b.H; y++ {
				c := col.Hex(0x05050a)
				best := -2.0
				for i := 0; i < n; i++ {
					f := float64(i)
					p := (0.5 + 0.42*sin(t*1.3+f*0.42)) * float64(b.H)
					h := math.Max(2, float64(b.H)*0.055)
					if d := math.Abs(float64(y) - p); d < h {
						if z := cos(t*1.3 + f*0.42); z > best {
							best = z
							k := 1 - d/h
							c = gr.At(f / float64(n)).Scale(0.25 + k*0.85)
							if k > 0.8 {
								c = col.Lerp(c, col.Hex(0xffffff), (k-0.8)*3)
							}
						}
					}
				}
				for x := 0; x < b.W; x++ {
					b.P[y*b.W+x] = c
				}
			}
			b.Blit(g)
		})
	})
	add("mandelbrot", "demoscene", "a slow dive into the Mandelbrot set", func(e *Env) Scene {
		gr := e.grad("#000764,#206bcb,#edffff,#ffaa00,#000200:loop")
		b := e.buf()
		spots := [][2]float64{{-0.743643887, 0.131825904}, {-0.1015, 0.9563}, {-1.25066, 0.02012}, {0.2549870375, -0.0005679790}}
		return F(func(g *grid.Grid, t, dt float64) {
			leg := 24.0
			p := spots[int(t/leg)%len(spots)]
			k := math.Mod(t, leg) / leg
			z := 1.5 * math.Pow(0.00006, 0.5-0.5*cos(k*2*math.Pi))
			it := 90 + int(-math.Log2(z)*24)
			s := 2 / float64(max(1, min(b.W, b.H)))
			at := func(x, y float64) col.C {
				cx, cy := p[0]+(x-float64(b.W)/2)*s*z, p[1]+(y-float64(b.H)/2)*s*z
				zx, zy, n := 0.0, 0.0, 0
				for ; n < it && zx*zx+zy*zy < 64; n++ {
					zx, zy = zx*zx-zy*zy+cx, 2*zx*zy+cy
				}
				if n == it {
					return col.RGB(0, 0, 8)
				}
				f := float64(n) + 1 - math.Log2(math.Log(zx*zx+zy*zy)/2/math.Ln2)
				return gr.At(frac(math.Log(math.Max(f, 0)+3)*0.42 + t*0.01))
			}
			each(b.H, func(y int) {
				for x := 0; x < b.W; x++ { // two samples a pixel calm the busy edges
					fx, fy := float64(x), float64(y)
					b.P[y*b.W+x] = col.Lerp(at(fx+0.25, fy+0.25), at(fx+0.75, fy+0.75), 0.5)
				}
			})
			b.Blit(g)
		})
	})
	add("julia", "demoscene", "a Julia set that never stops changing shape", func(e *Env) Scene {
		gr := e.grad("aurora")
		return shader(e, func(u, v, t float64) col.C {
			cx, cy := 0.7885*cos(t*0.21), 0.7885*sin(t*0.21)
			x, y, n := u*1.35, v*1.35, 0
			for ; n < 60 && x*x+y*y < 16; n++ {
				x, y = x*x-y*y+cx, 2*x*y+cy
			}
			if n == 60 {
				return col.RGB(4, 4, 12)
			}
			f := float64(n) + 1 - math.Log2(math.Log(x*x+y*y)/2/math.Ln2)
			return gr.At(frac(f*0.045 + t*0.04)).Scale(clamp(0.2 + f/16))
		})
	})
	add("voronoi", "demoscene", "living stained glass", func(e *Env) Scene {
		gr := e.grad("neon")
		n := e.n(16)
		return shader(e, func(u, v, t float64) col.C {
			a, b, id := 9.0, 9.0, 0
			for i := 0; i < n; i++ {
				f := float64(i)
				x, y := 1.7*sin(t*0.3*(0.5+hash(i, 1))+f*7.1), 1.1*cos(t*0.27*(0.5+hash(i, 2))+f*3.7)
				if d := math.Hypot(u-x, v-y); d < a {
					a, b, id = d, a, i
				} else if d < b {
					b = d
				}
			}
			k := step(0.01, 0.07, b-a)
			return gr.At(frac(float64(id)/float64(n) + t*0.02)).Scale(k * (1.05 - a*0.8))
		})
	})
	add("kaleidoscope", "demoscene", "mirrors turning over coloured glass", func(e *Env) Scene {
		gr := e.grad("candy")
		return shader(e, func(u, v, t float64) col.C {
			r, a := math.Hypot(u, v), math.Atan2(v, u)+t*0.12
			seg := math.Pi / 4
			a = math.Abs(math.Mod(math.Abs(a), 2*seg) - seg)
			x, y := r*cos(a), r*sin(a)
			n := fbm(x*2.6+t*0.25, y*2.6-t*0.2, t*0.2)
			m := sin(x*9+t) * sin(y*9-t*0.8)
			return gr.At(frac(n*1.8 + r*0.35 - t*0.05)).Scale(clamp(0.5 + 0.55*m + (1-r)*0.25))
		})
	})
	add("moire", "demoscene", "two sets of rings interfering", func(e *Env) Scene {
		gr := e.grad("ice")
		return shader(e, func(u, v, t float64) col.C {
			a := sin(math.Hypot(u-0.6*sin(t*0.7), v-0.4*cos(t*0.5)) * 26)
			b := sin(math.Hypot(u+0.6*cos(t*0.6), v+0.4*sin(t*0.8)) * 26)
			return gr.At(clamp(0.5 + 0.5*a*b))
		})
	})
	add("interference", "demoscene", "waves from three stones in a pond", func(e *Env) Scene {
		gr := e.grad("ocean")
		return shader(e, func(u, v, t float64) col.C {
			s := 0.0
			for i := 0; i < 3; i++ {
				f := float64(i) * 2.094
				d := math.Hypot(u-0.9*cos(f+t*0.1), v-0.6*sin(f+t*0.1))
				s += sin(d*15-t*4) / (1 + d*1.4)
			}
			return gr.At(clamp(0.45 + s*0.3))
		})
	})
	add("hypnosis", "demoscene", "a spiral that looks back", func(e *Env) Scene {
		gr := e.grad("#0a0a12,#f4f4ff:hard:loop")
		return shader(e, func(u, v, t float64) col.C {
			r, a := math.Hypot(u, v), math.Atan2(v, u)/(2*math.Pi)
			return gr.At(frac(a*3 + math.Log(r+0.05)*1.4 - t*0.6))
		})
	})
	add("vortex", "demoscene", "colour draining away", func(e *Env) Scene {
		gr := e.grad("vaporwave")
		return shader(e, func(u, v, t float64) col.C {
			r := math.Hypot(u, v)
			a := math.Atan2(v, u) + 2.6/(r+0.25) - t*0.9
			n := fbm(cos(a)*2+3, sin(a)*2+3, r*2-t*0.5)
			return gr.At(frac(n*1.5 + r*0.3)).Scale(clamp(r*1.9) * (0.5 + n))
		})
	})
	add("rotozoom", "demoscene", "a chessboard spinning and breathing", func(e *Env) Scene {
		gr := e.grad("sunset")
		return shader(e, func(u, v, t float64) col.C {
			z := 2.2 + 1.6*sin(t*0.6)
			s, c := math.Sincos(t * 0.5)
			x, y := (u*c-v*s)*z+t*0.6, (u*s+v*c)*z
			k := (int(math.Floor(x*1.5)) + int(math.Floor(y*1.5))) & 1
			f := gr.At(frac(x*0.09 + y*0.07))
			if k == 0 {
				return f.Scale(0.22)
			}
			return f
		})
	})
	add("fire", "nature", "the classic bottom-up flames", func(e *Env) Scene {
		gr := e.grad("#000000,#1f0707,#5f0f07,#a72f07,#df5707,#df9f2f,#ffff8f,#ffffff")
		b := e.buf()
		heat := make([]float64, b.W*(b.H+2))
		acc := 0.0
		stepFire := func(t float64) {
			for x := 0; x < b.W; x++ {
				k := 0.75 + 0.35*noise(float64(x)*0.12, t*1.6, 0)
				heat[(b.H+1)*b.W+x], heat[b.H*b.W+x] = k, k
			}
			cool := 1.9 / float64(b.H+4)
			for y := 0; y < b.H; y++ {
				for x := 0; x < b.W; x++ {
					dx := e.R.Intn(3) - 1
					sx := min(max(x+dx, 0), b.W-1)
					heat[y*b.W+x] = math.Max(0, heat[(y+1)*b.W+sx]-e.R.Float64()*cool)
				}
			}
		}
		for i := 0; i < b.H+20; i++ {
			stepFire(float64(i) * 0.03)
		}
		return F(func(g *grid.Grid, t, dt float64) {
			for acc += math.Min(dt, 0.1); acc > 0; acc -= 1.0 / 30 {
				stepFire(t + 100)
			}
			for i := range b.P {
				b.P[i] = 0
				if heat[i] > 0.06 {
					b.P[i] = gr.At(clamp(heat[i]))
				}
			}
			b.Blit(g)
		})
	})
	add("synthwave", "demoscene", "neon grid, striped sun, distant hills", func(e *Env) Scene {
		return shader(e, func(u, v, t float64) col.C {
			hz := 0.12
			if v < hz {
				sky := col.Lerp(col.Hex(0x0b0524), col.Hex(0x5a1a6a), clamp((v+1)/(1+hz)))
				d := math.Hypot(u, v+0.22)
				hill := hz - 0.10*fbm(u*2.2+7, 1, 0) - 0.12*clamp(math.Abs(u)-0.5)*fbm(u*3, 4, 0)*2
				if v > hill {
					return col.Hex(0x1a0833)
				}
				if d < 0.52 {
					if s := (v + 0.22 + 0.52) / 1.04; s > 0.45 && frac(s*11-t*0.35) < (s-0.42)*0.75 {
						return sky
					}
					return col.Lerp(col.Hex(0xffe14a), col.Hex(0xff2f8a), clamp(v+0.74))
				}
				if hash(int(u*90+900), int(v*90+900)) > 0.992 {
					return col.Lerp(sky, col.Hex(0xffffff), 0.4+0.6*math.Abs(sin(t*2+u*40)))
				}
				return col.Lerp(sky, col.Hex(0xff4f9a), clamp(0.75-d)*0.9)
			}
			z := 0.16 / (v - hz + 0.012)
			x := u * z * 3.2
			lx := math.Abs(frac(x+0.5) - 0.5)
			lz := math.Abs(frac(z*1.4+t*1.4) - 0.5)
			w := 0.03 + z*0.028
			k := math.Max(1-lx/w, 0)
			k = math.Max(k, 1-(0.5-lz)/(0.05+z*0.02))
			base := col.Lerp(col.Hex(0x12042a), col.Hex(0x3a0d5a), clamp(1-(v-hz)*1.4))
			return col.Lerp(base, col.Lerp(col.Hex(0x2af6ff), col.Hex(0xff3fd0), clamp(1-(v-hz)*1.2)), clamp(k)*clamp(1.3-z*0.14))
		})
	})
	add("static", "toys", "a television between channels", func(e *Env) Scene {
		return F(func(g *grid.Grid, t, dt float64) {
			b := Buf{W: e.W, H: e.H * 2, P: make([]col.C, e.W*e.H*2), chars: e.Chars}
			roll := int(t*17) % (b.H + 20)
			for y := 0; y < b.H; y++ {
				k := 0.75
				if d := y - roll; d > 0 && d < 8 {
					k = 1.2
				}
				for x := 0; x < b.W; x++ {
					v := uint8(e.R.Intn(200))
					b.P[y*b.W+x] = col.RGB(v, v, uint8(min(255, int(v)+18))).Scale(k)
				}
			}
			b.Blit(g)
		})
	})
}
