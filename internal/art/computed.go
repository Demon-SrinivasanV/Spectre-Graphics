package art

import (
	"math"
	"math/rand"
	"runtime"
	"sync"
	"time"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/paint"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pix"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
)

// sheet is what computed pictures are drawn on: 4×8 square pixels per
// character, addressed in units where the shorter side runs from -1 to 1.
type sheet struct {
	*pix.Picture
	R *rand.Rand
	s float64 // pixels per unit
	u float64 // half width in units
	v float64 // half height in units
	m float64 // thinnest line, in pixels, that survives becoming characters
}

func (s *sheet) px(x, y float64) (float64, float64) {
	return x*s.s + float64(s.W)/2, y*s.s + float64(s.H)/2
}

// shade colours every pixel; unset results leave what is there.
func (s *sheet) shade(f func(u, v float64) col.C) {
	n := min(runtime.NumCPU(), 6)
	var wg sync.WaitGroup
	for k := 0; k < n; k++ {
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			for y := k; y < s.H; y += n {
				v := (float64(y) + 0.5 - float64(s.H)/2) / s.s
				for x := 0; x < s.W; x++ {
					if c := f((float64(x)+0.5-float64(s.W)/2)/s.s, v); c.Ok() {
						s.P[y*s.W+x] = c
					}
				}
			}
		}(k)
	}
	wg.Wait()
}

// star scatters bright specks that are exactly one half block in size. It
// returns how bright the one at u,v is, usually 0.
func (s *sheet) star(u, v, share float64) float64 {
	x, y := s.px(u, v)
	if h := hash(int(x/4)+77, int(y/4)+13); h > 1-share {
		return 0.35 + 0.65*(h-1+share)/share
	}
	return 0
}

// line draws a stroke w units thick.
func (s *sheet) line(x0, y0, x1, y1, w float64, c col.C) {
	ax, ay := s.px(x0, y0)
	bx, by := s.px(x1, y1)
	r := math.Max(w*s.s, s.m) / 2
	n := int(math.Max(math.Abs(bx-ax), math.Abs(by-ay))) + 1
	for i := 0; i <= n; i++ {
		f := float64(i) / float64(n)
		x, y := ax+(bx-ax)*f, ay+(by-ay)*f
		for j := int(math.Ceil(y - r)); float64(j) <= y+r; j++ {
			for k := int(math.Ceil(x - r)); float64(k) <= x+r; k++ {
				if d := math.Hypot(float64(k)-x, float64(j)-y); d <= r {
					s.Set(k, j, c)
				}
			}
		}
	}
}

func (s *sheet) disc(x, y, r float64, f func(dx, dy float64) col.C) {
	cx, cy := s.px(x, y)
	k := r * s.s
	for j := int(cy - k); float64(j) <= cy+k; j++ {
		for i := int(cx - k); float64(i) <= cx+k; i++ {
			if dx, dy := (float64(i)-cx)/k, (float64(j)-cy)/k; dx*dx+dy*dy <= 1 {
				if c := f(dx, dy); c.Ok() {
					s.Set(i, j, c)
				}
			}
		}
	}
}

func (s *sheet) path(p [][2]float64, w float64, gr *col.Gradient, fit float64) {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, q := range p {
		x0, y0, x1, y1 = math.Min(x0, q[0]), math.Min(y0, q[1]), math.Max(x1, q[0]), math.Max(y1, q[1])
	}
	k := math.Min(2*s.u/math.Max(x1-x0, 1e-9), 2*s.v/math.Max(y1-y0, 1e-9)) * fit
	for i := 1; i < len(p); i++ {
		s.line((p[i-1][0]-(x0+x1)/2)*k, (p[i-1][1]-(y0+y1)/2)*k, (p[i][0]-(x0+x1)/2)*k, (p[i][1]-(y0+y1)/2)*k, w, gr.Clamp(float64(i)/float64(len(p))))
	}
}

func gradient(s string) *col.Gradient {
	g := col.Get(s)
	if g == nil {
		g, _ = col.ParseGradient(s)
	}
	g.At(0) // built before goroutines share it
	return g
}

func hx(v uint32) col.C      { return col.Hex(v) }
func frac(v float64) float64 { return v - math.Floor(v) }
func clamp(v float64) float64 {
	if !(v > 0) { // also true for NaN
		return 0
	}
	return math.Min(1, v)
}
func ease(a, b, v float64) float64 { v = clamp((v - a) / (b - a)); return v * v * (3 - 2*v) }
func hash(a, b int) float64 {
	h := uint32(a)*374761393 + uint32(b)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64((h^h>>16)&0xffffff) / 0x1000000
}

// Line drawings look best in braille.
var fine = map[string]bool{"fern": true, "koch": true, "rose-curve": true, "spirograph": true, "lissajous": true, "dragon-curve": true}

func computed() []*Piece {
	var o []*Piece
	add := func(id, title, group string, w, h int, f func(s *sheet)) {
		o = append(o, &Piece{ID: id, Title: title, Group: group, Kind: "computed", Free: true, draw: func(z Size) (*grid.Grid, error) {
			cw, ch := w, h
			switch {
			case z.Scale > 0:
				cw, ch = int(float64(w)*z.Scale+0.5), int(float64(h)*z.Scale+0.5)
			case z.W > 0 && z.H > 0:
				k := math.Min(float64(z.W)/float64(w), float64(z.H)/float64(h))
				cw, ch = int(float64(w)*k), int(float64(h)*k)
			case z.W > 0:
				cw, ch = z.W, z.W*h/w
			case z.H > 0:
				cw, ch = z.H*w/h, z.H
			}
			cw, ch = min(max(cw, 4), 1000), min(max(ch, 2), 500)
			p := pix.NewPicture(cw*4, ch*8)
			k := float64(min(p.W, p.H)) / 2
			s := &sheet{Picture: p, R: rand.New(rand.NewSource(z.Seed + 11)), s: k, u: float64(p.W) / 2 / k, v: float64(p.H) / 2 / k}
			st := pix.Style{W: cw, H: ch, Mode: z.Mode}
			if st.Mode == raster.Auto && fine[id] {
				st.Mode, st.Solid = raster.Braille, true
			}
			switch st.Mode {
			case raster.Quad, raster.Sextant, raster.Octant, raster.Braille:
				s.m = 2.5
			default:
				s.m = 4.4
			}
			f(s)
			return pix.Convert(p, st), nil
		}})
	}

	// ---- fractals

	escape := func(x, y, cx, cy float64, n int) float64 {
		i := 0
		for ; i < n && x*x+y*y < 64; i++ {
			x, y = x*x-y*y+cx, 2*x*y+cy
		}
		if i == n {
			return -1
		}
		return float64(i) + 1 - math.Log2(math.Log(x*x+y*y)/2)
	}
	add("mandelbrot", "Mandelbrot Set", "fractals", 64, 26, func(s *sheet) {
		gr := gradient("#05060f,#1a2a7a,#2a9ad8,#ffffff,#ffb03a,#7a1a3a:loop")
		s.shade(func(u, v float64) col.C {
			x, y := u*1.22-0.62, v*1.22
			n := escape(0, 0, x, y, 160)
			if n < 0 {
				return hx(0x05050a)
			}
			return gr.At(frac(math.Log(math.Max(n, 0)+1)*0.33 + 0.74))
		})
	})
	add("julia", "Julia Set", "fractals", 64, 24, func(s *sheet) {
		cs := [][2]float64{{-0.8, 0.156}, {-0.4, 0.6}, {0.285, 0.01}, {-0.70176, -0.3842}, {-0.835, -0.2321}, {-0.7269, 0.1889}, {0, 0.8}}
		c := cs[s.R.Intn(len(cs))]
		gr := gradient("#0a0414,#4a1a8a,#ff4a9a,#ffd88a,#ffffff")
		s.shade(func(u, v float64) col.C {
			n := escape(u*0.92, v*0.92, c[0], c[1], 140)
			if n < 0 {
				return hx(0xfff6e0)
			}
			return gr.Clamp(math.Pow(clamp(n/60), 0.55))
		})
	})
	add("sierpinski", "Sierpinski Triangle", "fractals", 64, 16, func(s *sheet) {
		// Pascal's triangle, odd numbers only, on whole half blocks.
		gr := gradient("#ff5a8a,#ffb03a,#6affa0,#4ab8ff")
		w, h := s.W/4, s.H/4
		n := 1
		for n*2 <= h && n*4 <= w+1 {
			n *= 2
		}
		k := max(1, min(h/n, w/(2*n)))
		ox, oy := (w-(2*n-1)*k)/2, (h-n*k)/2
		for y := 0; y < n; y++ {
			for x := 0; x <= y; x++ {
				if x&(y-x) != 0 {
					continue
				}
				c := gr.Clamp(float64(y) / float64(n))
				for j := 0; j < k*4; j++ {
					for i := 0; i < k*4; i++ {
						s.Set((ox+(n-1-y+2*x)*k)*4+i, (oy+y*k)*4+j, c)
					}
				}
			}
		}
	})
	add("carpet", "Sierpinski Carpet", "fractals", 54, 27, func(s *sheet) {
		gr := gradient("#ffe08a,#ff8a5a,#c83a8a,#4a2aa8")
		s.shade(func(u, v float64) col.C {
			x, y := (u+1)/2, (v+1)/2
			if x < 0 || x >= 1 || y < 0 || y >= 1 {
				return 0
			}
			a, b := x, y
			for i := 0; i < 4; i++ {
				a, b = a*3, b*3
				if int(a) == 1 && int(b) == 1 {
					return hx(0x120a20)
				}
				a, b = frac(a), frac(b)
			}
			return gr.Clamp((x + y) / 2)
		})
	})
	add("fern", "Fern", "fractals", 48, 26, func(s *sheet) {
		gr := gradient("#2a8a3a,#6ad85a,#d0ff8a")
		bend := 0.5 + 0.45*s.R.Float64()
		// Leaflets sit as close together as the characters can still show.
		dot := 0.8 * s.m / s.s
		gap, step := math.Max(0.05, 9*dot), math.Max(0.016, 1.6*dot)
		x, y, a := -0.30, 0.98, -math.Pi/2-0.10
		n := int(1.86 / gap * 2) // half steps: the two sides take turns
		for i := 0; i < n; i++ {
			f := float64(i) / float64(n)
			x1, y1 := x+math.Cos(a)*1.86/float64(n), y+math.Sin(a)*1.86/float64(n)
			c := gr.Clamp(0.45 - y*0.5)
			s.line(x, y, x1, y1, 0.016*(1-f), c.Scale(0.75))
			x, y = x1, y1
			a += bend / float64(n) * (0.4 + 1.2*f)
			if i < 2 {
				continue
			}
			side := float64(i%2*2 - 1)
			reach := 0.92 * math.Sin(math.Pi*(1-f)*0.9+0.10) * math.Pow(1-f, 0.55)
			px, py, pa := x, y, a+side*(1.25-0.35*f)
			m := int(reach / step)
			for j := 0; j < m; j++ { // one pinna, drooping a little, with its leaflets
				g := float64(j) / float64(m)
				qx, qy := px+math.Cos(pa)*step, py+math.Sin(pa)*step
				s.line(px, py, qx, qy, 0, c)
				px, py = qx, qy
				pa -= side * 0.45 / float64(m)
				if l := gap * 0.34 * (1 - g*0.8); j%2 == 1 && l > dot*0.8 {
					for _, w := range [2]float64{-1, 1} {
						s.line(px, py, px+math.Cos(pa+w*1.0)*l, py+math.Sin(pa+w*1.0)*l, 0, col.Lerp(c, hx(0xf0ffb0), 0.25))
					}
				}
			}
		}
	})
	add("tree", "Fractal Tree", "fractals", 60, 26, func(s *sheet) {
		leaf := gradient([]string{"#ff8ac8,#ffc8e8", "#5ac84a,#b8f06a", "#ff8a2a,#ffd04a", "#ff4a3a,#ffb03a"}[s.R.Intn(4)])
		var grow func(x, y, a, l, w float64, n int)
		grow = func(x, y, a, l, w float64, n int) {
			x1, y1 := x+math.Cos(a)*l, y+math.Sin(a)*l
			c := col.Lerp(hx(0x6a4428), hx(0xa8784a), 1-float64(n)/9)
			if n <= 2 {
				c = leaf.At(s.R.Float64())
			}
			s.line(x, y, x1, y1, w, c)
			if n == 0 {
				return
			}
			for i, k := 0, 2+s.R.Intn(2); i < k; i++ {
				t := (float64(i)/float64(k-1)-0.5)*1.05 + (s.R.Float64()-0.5)*0.35
				grow(x1, y1, a+t, l*(0.72+0.12*s.R.Float64()), w*0.62, n-1)
			}
		}
		s.line(-0.9, 0.97, 0.9, 0.97, 0.03, hx(0x3f7a3a))
		grow(0, 0.96, -math.Pi/2, 0.44, 0.10, 8)
	})
	add("koch", "Koch Snowflake", "fractals", 54, 26, func(s *sheet) {
		gr := gradient("#ffffff,#8ad8ff,#3a7aff,#8ad8ff,#ffffff")
		p := [][2]float64{}
		for i := 0; i <= 3; i++ {
			a := float64(i)*2*math.Pi/3 - math.Pi/2
			p = append(p, [2]float64{math.Cos(a), math.Sin(a)})
		}
		for n := 0; n < 4; n++ {
			q := [][2]float64{p[0]}
			for i := 1; i < len(p); i++ {
				a, b := p[i-1], p[i]
				dx, dy := (b[0]-a[0])/3, (b[1]-a[1])/3
				q = append(q, [2]float64{a[0] + dx, a[1] + dy},
					[2]float64{a[0] + 1.5*dx + dy*math.Sqrt(3)/2, a[1] + 1.5*dy - dx*math.Sqrt(3)/2},
					[2]float64{a[0] + 2*dx, a[1] + 2*dy}, b)
			}
			p = q
		}
		s.path(p, 0.02, gr, 0.95)
	})
	add("dragon-curve", "Dragon Curve", "fractals", 60, 24, func(s *sheet) {
		p := [][2]float64{{0, 0}, {1, 0}}
		for n := 0; n < 11; n++ {
			e := p[len(p)-1]
			for i := len(p) - 2; i >= 0; i-- {
				p = append(p, [2]float64{e[0] - (p[i][1] - e[1]), e[1] + (p[i][0] - e[0])})
			}
		}
		s.path(p, 0.012, gradient("#ffe08a,#ff8a2a,#ff3a3a,#c83a9a"), 0.96)
	})
	add("apollonian", "Apollonian Gasket", "fractals", 54, 27, func(s *sheet) {
		// Every gap between three touching circles holds a fourth one. By
		// Descartes' theorem its curvature, and curvature times centre, follow
		// from the circle already on the other side by simple sums.
		type c struct{ k, x, y float64 } // curvature, then centre times curvature
		gr := gradient("#ffd84a,#ff6a5a,#c83ab8,#4a5aff,#3ad8d8")
		r := 1 / (1 + 2/math.Sqrt(3))
		q := [4]c{{-1, 0, 0}}
		for i := 1; i < 4; i++ {
			a := float64(i)*2*math.Pi/3 - math.Pi/2
			q[i] = c{1 / r, math.Cos(a) * (1 - r) / r, math.Sin(a) * (1 - r) / r}
		}
		draw := func(o c, d int) {
			t := gr.At(float64(d) * 0.17)
			s.disc(o.x/o.k*0.97, o.y/o.k*0.97, 0.97/o.k-0.012, func(dx, dy float64) col.C {
				return t.Scale(1.1 - 0.5*math.Hypot(dx+0.3, dy+0.3))
			})
		}
		s.disc(0, 0, 0.985, func(dx, dy float64) col.C { return hx(0x17122e) })
		for i := 1; i < 4; i++ {
			draw(q[i], 0)
		}
		var fill func(q [4]c, skip, d int)
		fill = func(q [4]c, skip, d int) {
			for i := range q {
				if i == skip {
					continue
				}
				var n c
				for j, o := range q {
					f := 2.0
					if j == i {
						f = -1
					}
					n.k, n.x, n.y = n.k+f*o.k, n.x+f*o.x, n.y+f*o.y
				}
				if n.k <= 0 || s.s/n.k < 1.6 || d > 12 {
					continue
				}
				draw(n, d)
				z := q
				z[i] = n
				fill(z, i, d+1)
			}
		}
		fill(q, -1, 1)
	})

	// ---- geometry and patterns

	add("sunflower-spiral", "Phyllotaxis", "geometry", 52, 26, func(s *sheet) {
		gr := gradient("#fff0a0,#ffb02a,#e8501c,#8a1a4a")
		for i := 1; i < 420; i++ {
			r := math.Sqrt(float64(i)/420) * 0.94
			a := float64(i) * 2.399963
			c := gr.Clamp(r)
			s.disc(math.Cos(a)*r, math.Sin(a)*r, 0.031+0.022*r, func(dx, dy float64) col.C {
				return c.Scale(1.08 - 0.45*math.Hypot(dx+0.3, dy+0.3))
			})
		}
	})
	add("rose-curve", "Rose Curve", "geometry", 52, 26, func(s *sheet) {
		k := [][2]float64{{5, 1}, {4, 1}, {7, 1}, {3, 1}, {5, 2}, {7, 2}, {7, 3}, {8, 3}, {5, 3}, {8, 5}, {6, 1}}[s.R.Intn(11)]
		n, d := k[0], k[1]
		gr := gradient("#ff5a9a,#ffa8d0,#ff5a9a,#c83aff,#ff5a9a")
		var p [][2]float64
		for a := 0.0; a <= 2*math.Pi*d; a += 0.01 {
			r := math.Cos(n / d * a)
			p = append(p, [2]float64{r * math.Cos(a), r * math.Sin(a)})
		}
		s.path(p, 0.02, gr, 0.95)
	})
	add("spirograph", "Spirograph", "geometry", 52, 26, func(s *sheet) {
		gcd := func(a, b int) int {
			for b != 0 {
				a, b = b, a%b
			}
			return a
		}
		R, r, g := 96.0, 52.0, 4
		for i := 0; i < 50; i++ { // look for a wheel that takes 5 to 13 turns to close
			a, b := 70+s.R.Intn(40), 25+s.R.Intn(35)
			if q := gcd(a, b); b/q >= 5 && b/q <= 13 {
				R, r, g = float64(a), float64(b), q
				break
			}
		}
		d := r * (0.6 + 0.4*s.R.Float64())
		var p [][2]float64
		for t := 0.0; t <= 2*math.Pi*r/float64(g); t += 0.03 {
			p = append(p, [2]float64{(R-r)*math.Cos(t) + d*math.Cos((R-r)/r*t), (R-r)*math.Sin(t) - d*math.Sin((R-r)/r*t)})
		}
		s.path(p, 0.012, gradient("rainbow"), 0.96)
	})
	add("lissajous", "Lissajous Figure", "geometry", 52, 26, func(s *sheet) {
		k := [][2]float64{{3, 2}, {3, 4}, {5, 4}, {5, 6}, {1, 2}, {7, 6}}[s.R.Intn(6)]
		a, b := k[0], k[1]
		var p [][2]float64
		for t := 0.0; t <= 2*math.Pi+0.01; t += 0.004 {
			p = append(p, [2]float64{math.Cos(a * t), math.Sin(b * t)})
		}
		s.path(p, 0.02, gradient("#5affd8,#4a9aff,#b85aff,#ff5aa8,#5affd8"), 0.94)
	})
	add("mandala", "Mandala", "geometry", 54, 27, func(s *sheet) {
		gr := gradient([]string{"#ffe08a,#ff7a5a,#c83a9a,#5a3ac8,#2a8ac8", "#e8fff0,#5ae8c8,#2a8ab8,#4a3a9a", "#fff0c8,#ffa83a,#d83a4a,#6a1a5a"}[s.R.Intn(3)])
		n := float64(6 + 2*s.R.Intn(4))
		type ring struct{ r, w, k, p, q float64 }
		var rs []ring
		for r := 0.10; r < 0.92; r += 0.13 {
			rs = append(rs, ring{r, 0.02 + 0.035*s.R.Float64(), float64(1 + s.R.Intn(2)), s.R.Float64(), 0.03 + 0.06*s.R.Float64()})
		}
		s.shade(func(u, v float64) col.C {
			r, a := math.Hypot(u, v), math.Atan2(v, u)
			if r > 0.98 {
				return 0
			}
			for i, q := range rs {
				w := math.Cos(a*n*q.k + math.Floor(q.p*2)*math.Pi)
				if d := math.Abs(r - q.r - q.q*w); d < q.w*(0.6+0.4*w) {
					return gr.Clamp(float64(i)/float64(len(rs)) + 0.1*w)
				}
				if f := math.Abs(math.Mod(a*n/2/math.Pi*q.k+100+0.5*float64(i%2), 1) - 0.5); math.Hypot(f*2*math.Pi/n/q.k*q.r*1.0, r-q.r-0.06) < 0.018 {
					return hx(0xffffff)
				}
			}
			return gr.Clamp(r).Scale(0.16)
		})
	})
	add("truchet", "Truchet Tiles", "patterns", 60, 24, func(s *sheet) {
		gr := gradient("#5affd8,#4a9aff,#b85aff")
		o := s.R.Intn(9999)
		s.shade(func(u, v float64) col.C {
			x, y := u*3.5+50, v*3.5+50
			fx, fy := frac(x), frac(y)
			if hash(int(x)+o, int(y)) > 0.5 {
				fx = 1 - fx
			}
			d := math.Min(math.Abs(math.Hypot(fx, fy)-0.5), math.Abs(math.Hypot(1-fx, 1-fy)-0.5))
			return col.Lerp(gr.Clamp((u/s.u+1)/2), hx(0x0c1020), ease(0.13, 0.21, d))
		})
	})
	add("maze", "Maze", "patterns", 61, 25, func(s *sheet) {
		// Each maze pixel is one column wide and half a row high, so walls look even.
		w, h := s.W/4, s.H/4
		cw, ch := (w-1)/2, (h-1)/2
		if cw < 1 || ch < 1 {
			return
		}
		open := make([]int, w*h)
		seen := make([]bool, cw*ch)
		st := []int{0}
		seen[0] = true
		for n := 1; len(st) > 0; n++ {
			c := st[len(st)-1]
			x, y := c%cw, c/cw
			open[(2*y+1)*w+2*x+1] = max(open[(2*y+1)*w+2*x+1], n)
			var d [][2]int
			for _, q := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if a, b := x+q[0], y+q[1]; a >= 0 && b >= 0 && a < cw && b < ch && !seen[b*cw+a] {
					d = append(d, q)
				}
			}
			if len(d) == 0 {
				st = st[:len(st)-1]
				continue
			}
			q := d[s.R.Intn(len(d))]
			seen[(y+q[1])*cw+x+q[0]] = true
			open[(2*y+1+q[1])*w+2*x+1+q[0]] = n
			st = append(st, (y+q[1])*cw+x+q[0])
		}
		gr := gradient("#1a2a5a,#3a4a9a")
		way := gradient("#ffd84a,#ff6a3a")
		for y := 0; y < (2*ch+1)*4; y++ {
			for x := 0; x < (2*cw+1)*4; x++ {
				if open[y/4*w+x/4] == 0 {
					s.Set(x, y, gr.Clamp(float64(y)/float64(s.H)).Scale(1.6))
				}
			}
		}
		for k := 0; k < 16; k++ {
			s.Set(4+k%4, 4+k/4, way.At(0))
			s.Set((2*cw-1)*4+k%4, (2*ch-1)*4+k/4, way.At(1))
		}
	})
	add("stained-glass", "Stained Glass", "patterns", 56, 26, func(s *sheet) {
		type pt struct {
			x, y float64
			c    col.C
		}
		gr := gradient("#ff3a5a,#ffb03a,#ffe86a,#3ac87a,#2a8aff,#8a4aff,#ff5ac8")
		ps := make([]pt, 46)
		for i := range ps {
			ps[i] = pt{(s.R.Float64()*2 - 1) * s.u, (s.R.Float64()*2 - 1) * s.v, gr.At(s.R.Float64())}
		}
		s.shade(func(u, v float64) col.C {
			a, k := 99.0, 0
			for i, p := range ps {
				if d := math.Hypot(u-p.x, v-p.y); d < a {
					a, k = d, i
				}
			}
			lead := 9.0 // distance to the nearest edge between two panes
			for i, p := range ps {
				if i != k {
					dx, dy := p.x-ps[k].x, p.y-ps[k].y
					l := math.Hypot(dx, dy)
					lead = math.Min(lead, l/2-((u-ps[k].x)*dx+(v-ps[k].y)*dy)/math.Max(l, 1e-9))
				}
			}
			if lead < 0.022 {
				return hx(0x14121a)
			}
			return ps[k].c.Scale(0.62 + 0.55*math.Exp(-math.Hypot(u, v+0.3)*0.9))
		})
	})
	add("seigaiha", "Blue Ocean Waves", "patterns", 60, 24, func(s *sheet) {
		s.shade(func(u, v float64) col.C {
			const r = 0.62
			for j := int(math.Floor((v+s.v)/(r/2))) + 2; j >= 0; j-- { // front rows first
				y := float64(j)*r/2 - s.v
				off := float64(j%2) * r
				x := math.Mod(u+off+100*r+r, 2*r) - r
				if d := math.Hypot(x, v-y); d < r && v <= y {
					k := d / r * 3.5
					c := col.Lerp(hx(0x2a6ac8), hx(0x0f2a5a), clamp((v+s.v)/(2*s.v)))
					if frac(k) > 0.60 {
						c = hx(0xeaf6ff)
					}
					return c
				}
			}
			return hx(0x0f2a5a)
		})
	})
	add("rule-30", "Rule 30", "patterns", 63, 31, func(s *sheet) {
		w, h := s.W/4, s.H/4
		row := make([]bool, w)
		row[w/2] = true
		gr := gradient("#ffffff,#8ae8ff,#5a7aff,#a83aff")
		for y := 0; y < h; y++ {
			nx := make([]bool, w)
			for x := range row {
				if row[x] {
					for k := 0; k < 16; k++ {
						s.Set(x*4+k%4, y*4+k/4, gr.Clamp(float64(y)/float64(h)))
					}
				}
				l, r := x > 0 && row[x-1], x < w-1 && row[x+1]
				nx[x] = l != (row[x] || r)
			}
			row = nx
		}
	})
	add("penrose", "Penrose Tiling", "patterns", 60, 26, func(s *sheet) {
		type c2 = complex128
		type tri struct {
			k       int
			a, b, c c2
		}
		phi := complex((1+math.Sqrt(5))/2, 0)
		var ts []tri
		for i := 0; i < 10; i++ {
			p := func(k int) c2 {
				sn, cs := math.Sincos(float64(k) * math.Pi / 10)
				return complex(cs*3, sn*3)
			}
			b, c := p(2*i-1), p(2*i+1)
			if i%2 == 0 {
				b, c = c, b
			}
			ts = append(ts, tri{0, 0, b, c})
		}
		for n := 0; n < 5; n++ {
			var o []tri
			for _, t := range ts {
				if t.k == 0 {
					p := t.a + (t.b-t.a)/phi
					o = append(o, tri{0, t.c, p, t.b}, tri{1, p, t.c, t.a})
				} else {
					q, r := t.b+(t.a-t.b)/phi, t.b+(t.c-t.b)/phi
					o = append(o, tri{1, r, t.c, t.a}, tri{1, q, r, t.b}, tri{0, r, q, t.a})
				}
			}
			ts = o
		}
		fill := [2]*col.Gradient{gradient("#ffd06a,#ff8a5a"), gradient("#3a6ac8,#5a3a9a")}
		for _, t := range ts {
			x0, x1 := math.Min(real(t.a), math.Min(real(t.b), real(t.c))), math.Max(real(t.a), math.Max(real(t.b), real(t.c)))
			y0, y1 := math.Min(imag(t.a), math.Min(imag(t.b), imag(t.c))), math.Max(imag(t.a), math.Max(imag(t.b), imag(t.c)))
			if x0 > s.u || x1 < -s.u || y0 > s.v || y1 < -s.v {
				continue
			}
			ax, ay := s.px(x0, y0)
			bx, by := s.px(x1, y1)
			side := func(p, q c2, x, y float64) float64 {
				return (real(q)-real(p))*(y-imag(p)) - (imag(q)-imag(p))*(x-real(p))
			}
			for y := int(ay); y <= int(by)+1; y++ {
				for x := int(ax); x <= int(bx)+1; x++ {
					u, v := (float64(x)+0.5-float64(s.W)/2)/s.s, (float64(y)+0.5-float64(s.H)/2)/s.s
					a, b, c := side(t.a, t.b, u, v), side(t.b, t.c, u, v), side(t.c, t.a, u, v)
					if a >= 0 && b >= 0 && c >= 0 || a <= 0 && b <= 0 && c <= 0 {
						s.Set(x, y, fill[t.k].Clamp((v/s.v+1)/2))
					}
				}
			}
			s.line(real(t.a), imag(t.a), real(t.b), imag(t.b), 0.01, hx(0x14101e))
			s.line(real(t.a), imag(t.a), real(t.c), imag(t.c), 0.01, hx(0x14101e))
		}
	})
	add("moire", "Moire Rings", "patterns", 56, 26, func(s *sheet) {
		gr := gradient("#0c0a1e,#5a3aff,#5af0ff,#ffffff")
		d := 0.12 + 0.2*s.R.Float64()
		s.shade(func(u, v float64) col.C {
			a, b := math.Sin(math.Hypot(u-d, v)*34), math.Sin(math.Hypot(u+d, v)*34)
			return gr.Clamp((a*b + 1) / 2)
		})
	})

	// ---- space and nature

	add("moon", "Tonight's Moon", "space", 44, 22, func(s *sheet) {
		// Days since a known new moon, 6 January 2000 18:14 UTC.
		d := time.Since(time.Date(2000, 1, 6, 18, 14, 0, 0, time.UTC)).Hours() / 24 / 29.530588853
		ph := frac(d) * 2 * math.Pi
		lx, lz := math.Sin(ph), -math.Cos(ph)
		s.shade(func(u, v float64) col.C {
			r := math.Hypot(u, v) / 0.92
			if r > 1 {
				if k := s.star(u, v, 0.012); k > 0 {
					return hx(0x9aa8d8).Scale(k)
				}
				return 0
			}
			z := math.Sqrt(1 - r*r)
			x, y := u/0.92, v/0.92
			t := 0.62 + 0.5*paint.FBM(x*2.1+4, y*2.1, z*2.1) - 0.28*ease(0.48, 0.62, paint.FBM(x*1.5+9, y*1.5+2, z*1.5))
			for i := 0; i < 16; i++ { // craters
				a, b, k := hash(i, 71)*2-1, hash(i, 72)*2-1, 0.04+0.09*hash(i, 73)
				if q := math.Hypot(x-a*0.8, y-b*0.8) / k; q < 1.25 {
					t += 0.12*ease(0.75, 1, q)*(1-ease(1, 1.25, q)) - 0.09*(1-ease(0.6, 0.95, q))
				}
			}
			l := clamp((x*lx+z*lz)*1.7+0.04) * (0.75 + 0.25*z)
			return col.Lerp(hx(0x10131f), hx(0xf4f0e2).Scale(t), l)
		})
	})
	add("ringed-planet", "Ringed Planet", "space", 64, 24, func(s *sheet) {
		body := gradient("#fff0c8,#e8b87a,#c88a5a,#f0d0a0,#b8784a")
		s.shade(func(u, v float64) col.C {
			if k := s.star(u, v, 0.015); k > 0 {
				return hx(0xaab8e8).Scale(k)
			}
			return 0
		})
		s.shade(func(u, v float64) col.C {
			sn, cs := math.Sincos(-0.32)
			x, y := u*cs-v*sn, u*sn+v*cs
			r := math.Hypot(x, y) / 0.58
			ring := math.Hypot(x, y*3.6)
			if ring > 0.74 && ring < 1.32 && (r > 1 || y > 0) {
				if q := (ring - 0.74) / 0.58; q < 0.62 || q > 0.70 {
					c := gradient("#e8d8b8,#b89a78,#e8d0a0,#8a7058").At(q * 2.5)
					if x > 0.1 && x < 0.62 && y < 0 && r < 1.35 { // the planet's shadow
						c = c.Scale(0.35)
					}
					return c
				}
			}
			if r > 1 {
				return 0
			}
			z := math.Sqrt(1 - r*r)
			l := clamp((-x*0.75-y*0.5+z*0.75*0.58)/0.58*0.85 + 0.12)
			return body.At(clamp(0.5+y/1.16)*2 + 0.05*paint.FBM(x*5, y*22, 0)).Scale(0.12 + l)
		})
	})
	add("galaxy", "Spiral Galaxy", "space", 64, 26, func(s *sheet) {
		s.shade(func(u, v float64) col.C {
			x, y := u*0.8+v*0.3, v*1.5-u*0.25
			r, a := math.Hypot(x, y), math.Atan2(y, x)
			arm := math.Pow(0.5+0.5*math.Cos(2*a+math.Log(r+0.02)*5.2), 2.2)
			n := paint.FBM(x*5+9, y*5+9, 1)
			k := math.Exp(-r*1.9) * (0.25 + arm*n*2.4)
			c := col.Lerp(hx(0x4a6aff), hx(0xff9ad8), clamp(n*1.4-0.3)).Scale(k * 1.7)
			c = c.Add(hx(0xfff0c8).Scale(math.Exp(-r * r * 26)))
			return hx(0x05060f).Add(c).Add(hx(0xcfd8ff).Scale(0.8 * s.star(u, v, 0.03)))
		})
	})
	add("night-sky", "Night Sky", "space", 72, 24, func(s *sheet) {
		s.shade(func(u, v float64) col.C {
			c := col.Lerp(hx(0x050716), hx(0x1c2a52), clamp((v+1)/2))
			band := math.Exp(-math.Pow((v+0.1-u*0.42)*2.1, 2)) * paint.FBM(u*2.6+4, v*2.6+4, 2)
			c = c.Add(col.Lerp(hx(0x6a5aa8), hx(0xd8a8c8), band).Scale(band * 0.75))
			c = c.Add(hx(0xf4f6ff).Scale(s.star(u, v, 0.02+band*0.03)))
			if v > 0.62+0.2*paint.FBM(u*2, 5, 0)-0.12*math.Abs(math.Sin(u*21))*hash(int(math.Floor(u*21/math.Pi))+90, 4) {
				return hx(0x04060a)
			}
			return c
		})
	})
	add("sunset-mountains", "Mountains at Sunset", "places", 72, 24, func(s *sheet) {
		sky := gradient([]string{"#2a1a5a,#c83a7a,#ff9a4a,#ffe08a", "#0a2a6a,#3a7ac8,#ffb08a,#ffe8b8", "#1a0a3a,#7a2a8a,#ff5a6a,#ffc86a"}[s.R.Intn(3)])
		o := s.R.Float64() * 90
		sx := (s.R.Float64() - 0.5) * s.u
		s.shade(func(u, v float64) col.C {
			c := sky.Clamp((v + 1) * 0.72)
			if d := math.Hypot(u-sx, v-0.12); d < 0.24 {
				c = hx(0xfff4c8)
			} else {
				c = c.Add(hx(0xffc86a).Scale(0.5 * math.Exp(-(d-0.24)*5)))
			}
			for k := 0; k < 5; k++ {
				q := float64(k)
				r := 0.02 + q*0.19 - (0.62-0.06*q)*(paint.FBM(u*(1.1+q*0.35)+o+q*17, q*3, 0)-0.3)
				r -= 0.05 * paint.FBM(u*9+o, q, 4)
				if v > r {
					c = col.Lerp(col.Lerp(sky.Clamp(0.85), hx(0x5a2a6a), 0.35+q*0.12), hx(0x0c0818), q/4.4)
					if k < 2 && v < r+0.05 {
						c = c.Add(hx(0xffd8c8).Scale(0.22))
					}
				}
			}
			return c
		})
	})
	add("skyline", "City at Night", "places", 78, 24, func(s *sheet) {
		// Everything here snaps to half blocks, so windows stay sharp.
		w, h := s.W/4, s.H/4
		put := func(x, y int, c col.C) {
			for i := 0; i < 16; i++ {
				s.Set(x*4+i%4, y*4+i/4, c)
			}
		}
		mx, my, mr := w/6+s.R.Intn(max(1, w*2/3)), h/5, float64(h)/11
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				c := col.Lerp(hx(0x0a0c26), hx(0x6a2a5a), float64(y)/float64(h))
				if s.R.Float64() > 0.988 && y < h*2/3 {
					c = hx(0xaab4e0).Scale(0.5 + s.R.Float64()/2)
				}
				if d := math.Hypot(float64(x-mx), float64(y-my)); d < mr && math.Hypot(float64(x-mx)-mr*0.45, float64(y-my)+mr*0.25) > mr*0.85 {
					c = hx(0xfff4d0)
				}
				put(x, y, c)
			}
		}
		for k := 0; k < 3; k++ {
			wall := []col.C{hx(0x3a2a58), hx(0x1f1a38), hx(0x0c0b18)}[k]
			lit := []float64{0.16, 0.30, 0.42}[k]
			for x := -s.R.Intn(4); x < w; {
				bw := 5 + 2*s.R.Intn(4)
				top := h - 2 - int(float64(h)*(0.30+0.42*s.R.Float64())*(1.12-0.26*float64(k)))
				for y := top; y < h; y++ {
					for i := 0; i < bw; i++ {
						c := wall
						if i%2 == 1 && (y-top)%3 == 1 && y < h-2 && s.R.Float64() < lit {
							c = col.Lerp(hx(0xffa83a), hx(0xfff0b8), s.R.Float64()).Scale(0.45 + 0.27*float64(k))
						}
						put(x+i, y, c)
					}
				}
				if s.R.Intn(3) == 0 {
					for y := top - 1; y > top-2-h/12; y-- {
						put(x+bw/2, y, wall)
					}
					if k == 2 {
						put(x+bw/2, top-2-h/12, hx(0xff3a3a))
					}
				}
				x += bw + s.R.Intn(2)*k
			}
		}
	})
	add("synthwave", "Synthwave Sun", "places", 72, 24, func(s *sheet) {
		sun := gradient("#ffe85a,#ff8a3a,#ff2e8a")
		s.shade(func(u, v float64) col.C {
			hz := 0.28
			if v < hz {
				c := col.Lerp(hx(0x0c0424), hx(0x5a1a6a), clamp((v+1)/1.28))
				c = c.Add(hx(0xffffff).Scale(s.star(u, v, 0.018)))
				if d := math.Hypot(u, v+0.18); d < 0.62 {
					if y := (v + 0.18) / 0.62; y < 0.05 || frac(y*7) > 0.12+y*0.45 {
						return sun.Clamp((y + 1) / 2)
					}
				}
				if r := hz - 0.30*ease(0.55, 1.6, math.Abs(u))*(0.35+paint.FBM(u*3.2+7, 1, 0)); v > r {
					return col.Lerp(hx(0x2a0f4a), hx(0x120826), (v-r)*4)
				}
				return c
			}
			z := 1 / (v - hz + 0.02)
			x := u * z * 0.42
			lx, lz := math.Abs(frac(x+0.5)-0.5), math.Abs(frac(z*0.62)-0.5)
			g := math.Max(1-ease(0, 0.022*z*0.5+0.012, lx), 1-ease(0, 0.05*z*0.35, lz))
			return col.Lerp(hx(0x14062a), hx(0xff3fd0), math.Max(clamp(g)*clamp((v-hz)*4.5), math.Exp(-(v-hz)*22)*0.8))
		})
	})
	add("rainbow", "Over the Rainbow", "nature", 70, 24, func(s *sheet) {
		bow := gradient("#ff3a4a,#ff9a2e,#ffe14a,#4ad86a,#3a9aff,#8a5aff")
		s.shade(func(u, v float64) col.C {
			c := col.Lerp(hx(0x4aa0f0), hx(0xd8f0ff), clamp((v+1)*0.6))
			if d := math.Hypot(u*0.86, v-0.75); d > 1.02 && d < 1.38 {
				c = col.Lerp(c, bow.Clamp((1.38-d)/0.36), 0.85)
			}
			if n := paint.FBM(u*1.9+3, v*4+2, 1); n > 0.58 && v < 0.2 {
				c = col.Lerp(c, hx(0xffffff), ease(0.58, 0.68, n))
			}
			for k := 0; k < 3; k++ {
				q := float64(k)
				if r := 0.45 + q*0.17 - 0.16*math.Sin(u*(1.6-q*0.3)+q*2+0.6); v > r {
					c = col.Lerp(hx(0x7ad85a), hx(0x1f7a3a), q/2+(v-r)*0.5)
					if h := s.star(u, v, 0.03); h > 0 {
						c = []col.C{hx(0xffffff), hx(0xffe14a), hx(0xff8ac8)}[int(h*9999)%3]
					}
				}
			}
			return c
		})
	})
	add("snowflake", "Snowflake", "nature", 52, 26, func(s *sheet) {
		// Grow one arm at random and repeat it in twelve-fold symmetry.
		type seg struct{ x0, y0, x1, y1, w float64 }
		arm := []seg{{0, 0, 0.92, 0, 0.05}}
		for x := 0.18; x < 0.88; x += 0.09 + 0.09*s.R.Float64() {
			l := (0.12 + 0.28*s.R.Float64()) * (1.12 - x)
			c, n := math.Cos(math.Pi/3), math.Sin(math.Pi/3)
			arm = append(arm, seg{x, 0, x + l*c, l * n, 0.035})
			if l > 0.16 {
				arm = append(arm, seg{x + l*c*0.55, l * n * 0.55, x + l*c*0.55 + l*0.4, l * n * 0.55, 0.025})
			}
		}
		gr := gradient("#ffffff,#a8e0ff,#5aa8ff")
		for k := 0; k < 6; k++ {
			sn, cs := math.Sincos(float64(k)*math.Pi/3 + math.Pi/6)
			for _, a := range arm {
				for _, m := range [2]float64{1, -1} {
					x0, y0, x1, y1 := a.x0, a.y0*m, a.x1, a.y1*m
					s.line(x0*cs-y0*sn, x0*sn+y0*cs, x1*cs-y1*sn, x1*sn+y1*cs, a.w, gr.Clamp(math.Hypot(x1, y1)))
				}
			}
		}
	})

	// ---- signs and faces

	add("spectre", "Spectre, the House Ghost", "ghosts", 40, 22, func(s *sheet) {
		body := gradient("#ffffff,#c8d8ff,#8a9aff,#b46aff")
		s.shade(func(u, v float64) col.C {
			x := u / 0.74
			top := v + 0.24
			in := false
			if top < 0 {
				in = x*x+top*top/0.46 < 1
			} else {
				in = math.Abs(x) < 1 && v < 0.80+0.13*math.Sin(x*3.5*math.Pi+math.Pi/2)
			}
			if !in {
				if d := math.Hypot(u, v*0.85) - 0.8; d > 0 && d < 0.22 {
					return hx(0x5a4ac8).Scale(0.38 * (1 - d/0.22))
				}
				return 0
			}
			for _, e := range [2]float64{-0.28, 0.28} {
				dx, dy := (u-e)/0.135, (v+0.24)/0.21
				if math.Hypot(dx+0.35, dy+0.4) < 0.34 {
					return hx(0xffffff)
				}
				if dx*dx+dy*dy < 1 {
					return hx(0x1a1440)
				}
				if math.Hypot((u-e*1.62)/0.10, (v-0.05)/0.06) < 1 {
					return hx(0xff9ac8)
				}
			}
			if dx, dy := u/0.10, (v-0.11)/0.11; dx*dx+dy*dy < 1 {
				return hx(0x3a2a6a)
			}
			return body.Clamp((v+0.92)/1.9 + 0.12*math.Abs(x+0.25))
		})
	})
	add("heart", "Heart", "signs", 44, 21, func(s *sheet) {
		gr := gradient("#ff9ab8,#ff3a6a,#a80a3a")
		s.shade(func(u, v float64) col.C {
			x, y := u*1.12, -v*1.12+0.06
			a := x*x + y*y - 0.72
			if a*a*a-1.35*x*x*y*y*y > 0 {
				return 0
			}
			if math.Hypot(x+0.42, y-0.42) < 0.13 {
				return hx(0xffffff)
			}
			return gr.Clamp(0.25 + 0.55*math.Hypot(x+0.35, y-0.35))
		})
	})
	add("yin-yang", "Yin and Yang", "signs", 44, 22, func(s *sheet) {
		s.shade(func(u, v float64) col.C {
			r := math.Hypot(u, v)
			if r > 0.96 {
				return 0
			}
			if r > 0.90 {
				return hx(0x8a94b8)
			}
			light := u > 0
			if math.Hypot(u, v+0.45) < 0.45 {
				light = true
			} else if math.Hypot(u, v-0.45) < 0.45 {
				light = false
			}
			if math.Hypot(u, v+0.45) < 0.13 {
				light = false
			} else if math.Hypot(u, v-0.45) < 0.13 {
				light = true
			}
			if light {
				return hx(0xf4f4ff)
			}
			return hx(0x14141f)
		})
	})
	add("colour-wheel", "Colour Wheel", "signs", 48, 24, func(s *sheet) {
		s.shade(func(u, v float64) col.C {
			r := math.Hypot(u, v)
			if r > 0.97 {
				return 0
			}
			return col.HSV(math.Atan2(v, u)/(2*math.Pi)+1, clamp(r*1.05), 1)
		})
	})
	add("test-card", "Television Test Card", "signs", 64, 20, func(s *sheet) {
		top := []uint32{0xc0c0c0, 0xc0c000, 0x00c0c0, 0x00c000, 0xc000c0, 0xc00000, 0x0000c0}
		mid := []uint32{0x0000c0, 0x131313, 0xc000c0, 0x131313, 0x00c0c0, 0x131313, 0xc0c0c0}
		s.shade(func(u, v float64) col.C {
			x, y := (u/s.u+1)/2, (v/s.v+1)/2
			switch {
			case y < 0.67:
				return hx(top[min(6, int(x*7))])
			case y < 0.75:
				return hx(mid[min(6, int(x*7))])
			case x < 0.18:
				return hx(0x00214c)
			case x < 0.36:
				return hx(0xffffff)
			case x < 0.54:
				return hx(0x32006a)
			case x > 0.71 && x < 0.86:
				return hx([]uint32{0x090909, 0x131313, 0x1d1d1d}[min(2, int((x-0.71)*20))])
			}
			return hx(0x131313)
		})
	})
	add("smiley", "Smiley", "signs", 44, 22, func(s *sheet) {
		s.shade(func(u, v float64) col.C {
			r := math.Hypot(u, v)
			if r > 0.95 {
				return 0
			}
			if math.Hypot((math.Abs(u)-0.32)/0.11, (v+0.28)/0.2) < 1 {
				return hx(0x2a1a0a)
			}
			if r > 0.52 && r < 0.64 && v > 0.12 || math.Hypot(math.Abs(u)-0.57, v-0.12) < 0.075 {
				return hx(0x2a1a0a)
			}
			return col.Lerp(hx(0xfff06a), hx(0xf0a01a), clamp(math.Hypot(u+0.3, v+0.35)-0.15))
		})
	})
	add("eye", "All-Seeing Eye", "signs", 64, 22, func(s *sheet) {
		iris := gradient("#0a3a5a,#2a9ac8,#8af0e0,#e8c86a")
		s.shade(func(u, v float64) col.C {
			w := 0.80 * math.Pow(math.Max(0, math.Cos(u*0.98)), 0.9)
			if math.Abs(u) > 1.6 || math.Abs(v) > w {
				if d := math.Abs(v) - w; math.Abs(u) < 1.62 && d < 0.07 {
					return hx(0x8a5a4a)
				}
				return 0
			}
			r, a := math.Hypot(u, v), math.Atan2(v, u)
			switch {
			case math.Hypot(u+0.16, v+0.18) < 0.09:
				return hx(0xffffff)
			case r < 0.22:
				return hx(0x05050a)
			case r < 0.56:
				return iris.Clamp((0.56-r)/0.34 + 0.25*(paint.FBM(math.Cos(a)*7+9, math.Sin(a)*7+9, r*2)-0.5)).Scale(0.6 + 0.5*ease(0.56, 0.46, r))
			}
			return hx(0xf4efe8).Scale(0.98 - 0.35*math.Abs(u)/1.6 - 0.3*clamp(-v*1.2))
		})
	})
	add("nautilus", "Nautilus Shell", "nature", 52, 25, func(s *sheet) {
		gr := gradient("#fff4e0,#ffc88a,#d87a4a,#8a3a2a")
		s.shade(func(u, v float64) col.C {
			x, y := u*1.02+0.12, v*1.02-0.12
			r, a := math.Hypot(x, y), math.Atan2(y, x)/(2*math.Pi)
			const b = 1.12 // growth per turn, as a power of e
			q := math.Log(r/0.92)/b - a
			n := math.Ceil(q) // whorl number, 0 is the outermost
			if n > 0 {
				return 0
			}
			f := n - q // 0 at the outer wall of this whorl, 1 at the inner one
			t := n + a // turns from the mouth
			if t > 0.02 {
				return 0
			}
			if f < 0.09 {
				return hx(0x5a2418)
			}
			if frac(-t*13+f*0.8) < 0.13 && t < -0.32 {
				return hx(0x7a3a24)
			}
			return gr.At(frac(-t*0.8)*0.6 + f*0.4)
		})
	})
	return o
}
