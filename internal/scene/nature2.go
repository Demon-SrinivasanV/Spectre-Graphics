package scene

import (
	"math"
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

var fishShapes = [][2]string{
	{`><((('>`, `<')))><`}, {`><>`, `<><`}, {`>-==>`, `<==-<`}, {`><{{{o>`, `<o}}}><`},
	{"  __\n\\/ o\\\n/\\__/", " __\n/o \\/\n\\__/\\"},
	{"   ,\n}`-==--.\n}.-.  o >\n   `--'", "     ,\n.--==-'{\n< o  .-.{\n`--'"},
	{"|\\   \\\\\\\\__\n| \\_/    o \\\n>  _   (( <_\n| / \\__+___/\n|/     |/", "    __////   /|\n  / o    \\_/ |\n _> ))   _  <\n  \\___+__/ \\ |\n     \\|     \\|"},
}

func aquarium(e *Env) Scene {
	gr := e.grad("neon-rainbow")
	type fish struct {
		x, y, v, c float64
		k          int
	}
	fs := make([]fish, e.n(3+float64(e.W*e.H)/190))
	for i := range fs {
		k := e.R.Intn(len(fishShapes))
		if e.H < 12 {
			k = e.R.Intn(4)
		}
		fs[i] = fish{e.R.Float64() * float64(e.W), rnd(e.R, 2, math.Max(3, float64(e.H)-8)), rnd(e.R, 2, 9) * float64(1-2*e.R.Intn(2)), e.R.Float64(), k}
	}
	type bub struct{ x, y float64 }
	var bs []bub
	weed := max(2, e.W/11)
	return F(func(g *grid.Grid, t, dt float64) {
		h := float64(g.H)
		for y := 0; y < g.H; y++ {
			for x := 0; x < g.W; x++ {
				ray := math.Max(0, noise(float64(x)*0.09-float64(y)*0.07+t*0.15, t*0.2, 0)-0.45) * (1 - float64(y)/h) * 0.9
				c := col.Lerp(col.Hex(0x0a4a8a), col.Hex(0x031230), float64(y)/h).Add(col.Hex(0x8ae0ff).Scale(ray))
				if y == 0 {
					c = col.Lerp(c, col.Hex(0x9fe8ff), 0.4+0.3*sin(float64(x)*0.5+t*2))
				}
				if s := h - 1.6 - 0.8*sin(float64(x)*0.17); float64(y) >= s {
					c = col.Lerp(col.Hex(0xb89a5a), col.Hex(0x6a5430), hash(x, y))
				}
				g.SetBG(x, y, c)
			}
		}
		for i := 0; i < weed; i++ {
			x0 := hash(i, 4) * float64(g.W)
			n := int(h * (0.2 + 0.4*hash(i, 5)))
			for k := 0; k < n; k++ {
				x := int(x0 + sin(t*0.9+float64(k)*0.45+float64(i))*(0.4+float64(k)*0.09))
				r := '('
				if (k+int(t*1.6))%2 == 0 {
					r = ')'
				}
				if c := g.At(x, g.H-2-k); c != nil {
					c.R, c.FG = r, col.Lerp(col.Hex(0x1f6a2f), col.Hex(0x8fe06a), float64(k)/float64(n))
				}
			}
		}
		for i := range fs {
			f := &fs[i]
			f.x += f.v * dt
			f.y += sin(t*0.7+float64(i)) * dt * 0.5
			s := fishShapes[f.k][0]
			if f.v < 0 {
				s = fishShapes[f.k][1]
			}
			ls := strings.Split(s, "\n")
			w := 0
			for _, l := range ls {
				w = max(w, len(l))
			}
			if f.v > 0 && f.x > float64(g.W)+2 {
				f.x, f.y = -float64(w), rnd(e.R, 2, math.Max(3, h-8))
			}
			if f.v < 0 && f.x < -float64(w)-2 {
				f.x, f.y = float64(g.W), rnd(e.R, 2, math.Max(3, h-8))
			}
			for j, l := range ls {
				for q, r := range l {
					if r == ' ' {
						continue
					}
					if c := g.At(int(f.x)+q, int(f.y)+j); c != nil {
						c.R, c.FG = r, gr.At(frac(f.c+float64(q)*0.02))
						if r == 'o' || r == '\'' {
							c.FG = col.Hex(0xffffff)
						}
					}
				}
			}
			if e.R.Float64() < dt*0.35 {
				bs = append(bs, bub{f.x + float64(w)/2, f.y})
			}
		}
		if e.R.Float64() < dt*1.5 {
			bs = append(bs, bub{float64(g.W) * 0.7, h - 2})
		}
		q := bs[:0]
		for _, b := range bs {
			b.y -= dt * 5
			b.x += sin(t*4+b.y) * dt * 1.5
			if b.y > 0.5 {
				r := '.'
				if b.y < h*0.6 {
					r = 'o'
				}
				if b.y < h*0.3 {
					r = 'O'
				}
				if c := g.At(int(b.x), int(b.y)); c != nil {
					c.R, c.FG = r, col.Hex(0xc8f0ff)
				}
				q = append(q, b)
			}
		}
		bs = q
	})
}

// bonsai grows a tree by letting branches wander, leaf by leaf.
func bonsai(e *Env) Scene {
	leaf := e.grad("#2f7a34,#5fbf4a,#a8e86a,#ff9ac8")
	type cell struct {
		x, y int
		r    rune
		c    col.C
	}
	var tree []cell
	potW := min(31, e.W-2)
	base := e.H - 5
	var grow func(x, y, life float64, dir int, kind int)
	budget := 0
	grow = func(x, y, life float64, dir, kind int) {
		full := life
		for life > 0 && budget < 9000 {
			budget++
			life--
			dx, dy := 0, 0
			switch kind {
			case 0: // trunk
				if life > full*0.75 || e.R.Intn(3) == 0 {
					dy = -1
				}
				dx = e.R.Intn(3) - 1
				if life < full*0.4 {
					dx = e.R.Intn(5) - 2
				}
			case 1: // branch
				dx = dir
				if e.R.Intn(3) == 0 {
					dx += dir
				}
				if e.R.Intn(4) == 0 {
					dy = -1
				}
				if e.R.Intn(9) == 0 {
					dy = 1
				}
			default: // leaves
				dx, dy = e.R.Intn(7)-3, e.R.Intn(3)-1
			}
			x += float64(dx)
			y = math.Min(y+float64(dy), float64(base-1))
			if kind == 0 && int(life)%5 == 0 && life < full*0.8 && life > 3 {
				grow(x, y, life*0.7+2, 1-2*e.R.Intn(2), 1)
			}
			if life < 4 || kind == 2 {
				c := leaf.At(clamp(rnd(e.R, 0, 0.72) + (float64(base)-y)/float64(base+1)*0.2))
				if e.R.Intn(60) == 0 {
					c = leaf.At(1)
				}
				tree = append(tree, cell{int(x), int(y), []rune("&&%&*")[e.R.Intn(5)], c})
				if kind != 2 && e.R.Intn(2) == 0 {
					grow(x, y, 7+float64(e.R.Intn(12)), 0, 2)
				}
				continue
			}
			r := '|'
			switch {
			case dy == 0:
				r = '~'
			case dx < 0:
				r = '\\'
			case dx > 0:
				r = '/'
			}
			br := col.Lerp(col.Hex(0x6a4424), col.Hex(0xc08a4a), e.R.Float64())
			tree = append(tree, cell{int(x), int(y), r, br})
			if kind == 0 && life > full*0.35 {
				tree = append(tree, cell{int(x) + 1, int(y), []rune("|/\\")[e.R.Intn(3)], br.Scale(0.85)})
			}
		}
	}
	plant := func() {
		tree, budget = tree[:0], 0
		grow(float64(e.W)/2, float64(base), math.Min(float64(base)*1.7, 46), 0, 0)
	}
	plant()
	born := 0.0
	return F(func(g *grid.Grid, t, dt float64) {
		n := int((t - born) * 42)
		if n > len(tree)+42*9 {
			born = t
			plant()
			n = 0
		}
		for i := 0; i < n && i < len(tree); i++ {
			c := tree[i]
			g.Set(c.x, c.y, c.r, c.c)
		}
		x0 := (g.W - potW) / 2
		pot := []string{":" + strings.Repeat("_", max(0, potW-2)) + ":", " \\" + strings.Repeat(" ", max(0, potW-4)) + "/ ", "  \\" + strings.Repeat("_", max(0, potW-6)) + "/  ", "  (_)" + strings.Repeat(" ", max(0, potW-10)) + "(_)  "}
		for i, p := range pot {
			for k, r := range p {
				if k < potW && r != ' ' {
					g.Set(x0+k, base+i, r, col.Lerp(col.Hex(0x8fb8ff), col.Hex(0x3f5fd0), float64(i)/3))
				}
			}
			if i > 0 && i < 3 {
				for k := i + 1; k < potW-i-1; k++ {
					g.SetBG(x0+k, base+i, col.Hex(0x1a2a5a))
				}
			}
		}
		for k := 1; k < potW-1; k++ {
			if hash(k, 1) > 0.35 {
				g.Set(x0+k, base, []rune(".,:")[int(hash(k, 2)*3)], col.Hex(0x7fbf5a))
			}
		}
	})
}
