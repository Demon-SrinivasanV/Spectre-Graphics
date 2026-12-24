package scene

import (
	"fmt"
	"math"
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

var alienArt = [3][2][]string{
	{{"...##...", "..####..", ".######.", "##.##.##", "########", "..#..#..", ".#.##.#.", "#.#..#.#"}, {"...##...", "..####..", ".######.", "##.##.##", "########", ".#.##.#.", "#......#", ".#....#."}},
	{{"..#.....#..", "...#...#...", "..#######..", ".##.###.##.", "###########", "#.#######.#", "#.#.....#.#", "...##.##..."}, {"..#.....#..", "#..#...#..#", "#.#######.#", "###.###.###", "###########", ".#########.", "..#.....#..", ".#.......#."}},
	{{"....####....", ".##########.", "############", "###..##..###", "############", "...##..##...", "..##.##.##..", "##........##"}, {"....####....", ".##########.", "############", "###..##..###", "############", "..###..###..", ".##..##..##.", "..##....##.."}},
}

func invaders(e *Env) Scene {
	gr := e.grad("#ff5ad8,#5ad8ff,#8aff6a,#ffe14a")
	b := e.buf()
	cols := max(1, min(9, (b.W-10)/14))
	rows := max(1, min(4, (b.H-16)/11))
	alive := make([]bool, cols*rows)
	left := 0
	ox, oy, dir := 2.0, 4.0, 1.0
	reset := func() {
		for i := range alive {
			alive[i] = true
		}
		left, ox, oy = len(alive), 2, 4
	}
	reset()
	ship := float64(b.W) / 2
	type shot struct{ x, y, v float64 }
	var ss []shot
	var ps []spark
	cool, score := 0.0, 0
	return F(func(g *grid.Grid, t, dt float64) {
		dt = math.Min(dt, 0.05)
		b.Clear()
		for i := 0; i < b.W*b.H/90; i++ {
			b.Set(int(hash(i, 1)*float64(b.W)), int(math.Mod(hash(i, 2)*float64(b.H)+t*(1+3*hash(i, 3)), float64(b.H))), col.Hex(0xffffff).Scale(0.12+0.25*hash(i, 4)))
		}
		sp := 5 + 26*(1-float64(left)/float64(len(alive)))
		ox += dir * sp * dt
		minX, maxX, target := 1e9, -1e9, -1.0
		for i, a := range alive {
			if a {
				x := ox + float64(i%cols)*14
				minX, maxX = math.Min(minX, x), math.Max(maxX, x+11)
				if target < 0 || math.Abs(x+5-ship) < math.Abs(target-ship) {
					target = x + 5 + dir*sp*0.4
				}
			}
		}
		if maxX > float64(b.W)-1 && dir > 0 || minX < 1 && dir < 0 {
			dir = -dir
			oy += 2
		}
		if left == 0 || oy+float64(rows)*11 > float64(b.H)-6 {
			reset()
		}
		for i, a := range alive {
			if !a {
				continue
			}
			r := i / cols
			fr := alienArt[r%3][int(t*2)%2]
			x, y := int(ox)+i%cols*14, int(oy)+r*11
			for dy, l := range fr {
				for dx, c := range l {
					if c == '#' {
						b.Set(x+dx, y+dy, gr.At(float64(r)/math.Max(1, float64(rows-1))*0.99))
					}
				}
			}
		}
		if target >= 0 {
			ship += math.Max(-38, math.Min(38, (target-ship)*5)) * dt
		}
		if cool -= dt; cool < 0 && math.Abs(target-ship) < 3 {
			ss = append(ss, shot{ship, float64(b.H) - 6, -float64(b.H) * 1.1})
			cool = 0.42
		}
		if e.R.Float64() < dt*0.9 && left > 0 {
			i := e.R.Intn(len(alive))
			if alive[i] {
				ss = append(ss, shot{ox + float64(i%cols)*14 + 5, oy + float64(i/cols)*11 + 8, float64(b.H) * 0.45})
			}
		}
		q := ss[:0]
		for _, s := range ss {
			s.y += s.v * dt
			hit := s.y < 0 || s.y > float64(b.H)
			if s.v < 0 {
				for i, a := range alive {
					x, y := ox+float64(i%cols)*14, oy+float64(i/cols)*11
					if a && s.x >= x-0.5 && s.x <= x+11.5 && s.y >= y && s.y <= y+8 {
						alive[i], hit = false, true
						left--
						score += 10 * (rows - i/cols)
						for k := 0; k < 22; k++ {
							an, v := e.R.Float64()*6.28, rnd(e.R, 4, 24)
							ps = append(ps, spark{s.x, y + 4, cos(an) * v, sin(an) * v, 0.6, 0.6, gr.At(float64(i/cols) / math.Max(1, float64(rows-1)) * 0.99)})
						}
						break
					}
				}
			}
			if !hit {
				c := col.Hex(0xffffff)
				if s.v > 0 {
					c = col.Hex(0xff5a5a)
				}
				b.Set(int(s.x), int(s.y), c)
				b.Set(int(s.x), int(s.y)+1, c)
				q = append(q, s)
			}
		}
		ss = q
		p2 := ps[:0]
		for _, p := range ps {
			p.life -= dt
			p.x += p.vx * dt
			p.y += p.vy * dt
			if p.life > 0 {
				b.Glow(int(p.x), int(p.y), p.c, p.life/p.max)
				p2 = append(p2, p)
			}
		}
		ps = p2
		for dy, l := range []string{".....#.....", "....###....", ".#########.", "###########"} {
			for dx, c := range l {
				if c == '#' {
					b.Set(int(ship)-5+dx, b.H-4+dy, col.Hex(0x6aff8a))
				}
			}
		}
		b.Blit(g)
		g.Put(1, 0, fmt.Sprintf("SCORE %05d", score), col.Hex(0xffffff), grid.Bold)
	})
}

func snake(e *Env) Scene {
	gr := e.grad("#e8ff6a,#4aff8a,#1f9aff")
	w, h := max(4, e.W/2), max(4, e.H)
	type pt struct{ x, y int }
	var s []pt
	var food pt
	wait := 0.0
	place := func() {
		for k := 0; k < 400; k++ {
			food = pt{e.R.Intn(w), e.R.Intn(h)}
			free := true
			for _, p := range s {
				free = free && p != food
			}
			if free {
				return
			}
		}
	}
	reset := func() {
		s = []pt{{w / 2, h / 2}, {w/2 - 1, h / 2}, {w/2 - 2, h / 2}}
		wait = 0
		place()
	}
	reset()
	dirs := []pt{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	// next finds the first step of the shortest path to the food, or failing
	// that any step that leaves the most room.
	next := func() (pt, bool) {
		busy := make([]bool, w*h)
		for _, p := range s[:len(s)-1] {
			busy[p.y*w+p.x] = true
		}
		free := func(p pt) bool { return p.x >= 0 && p.y >= 0 && p.x < w && p.y < h && !busy[p.y*w+p.x] }
		from := make([]int, w*h)
		for i := range from {
			from[i] = -1
		}
		q := []pt{s[0]}
		from[s[0].y*w+s[0].x] = -2
		for len(q) > 0 {
			c := q[0]
			q = q[1:]
			if c == food {
				for {
					f := from[c.y*w+c.x]
					if f == s[0].y*w+s[0].x || f < 0 {
						return c, true
					}
					c = pt{f % w, f / w}
				}
			}
			for _, d := range dirs {
				n := pt{c.x + d.x, c.y + d.y}
				if free(n) && from[n.y*w+n.x] == -1 {
					from[n.y*w+n.x] = c.y*w + c.x
					q = append(q, n)
				}
			}
		}
		best, room := pt{}, -1
		for _, d := range dirs {
			n := pt{s[0].x + d.x, s[0].y + d.y}
			if !free(n) {
				continue
			}
			seen := map[pt]bool{n: true}
			f := []pt{n}
			for len(f) > 0 && len(seen) < 600 {
				c := f[0]
				f = f[1:]
				for _, d := range dirs {
					m := pt{c.x + d.x, c.y + d.y}
					if free(m) && !seen[m] {
						seen[m] = true
						f = append(f, m)
					}
				}
			}
			if len(seen) > room {
				best, room = n, len(seen)
			}
		}
		return best, room >= 0
	}
	tick := ticker(17, func() {
		if wait > 0 {
			return
		}
		n, ok := next()
		if !ok {
			wait = 1.6
			return
		}
		s = append([]pt{n}, s...)
		if n == food {
			place()
		} else {
			s = s[:len(s)-1]
		}
	})
	return F(func(g *grid.Grid, t, dt float64) {
		tick(dt)
		if wait > 0 {
			if wait -= dt; wait <= 0 {
				reset()
			}
		}
		put := func(p pt, c col.C) {
			g.Set(p.x*2, p.y, '█', c)
			g.Set(p.x*2+1, p.y, '█', c)
		}
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if (x+y)%2 == 0 {
					g.SetBG(x*2, y, col.Hex(0x0c1410))
					g.SetBG(x*2+1, y, col.Hex(0x0c1410))
				}
			}
		}
		put(food, col.Lerp(col.Hex(0xff3a4a), col.Hex(0xffa0a0), 0.5+0.5*sin(t*6)))
		for i := len(s) - 1; i >= 0; i-- {
			c := gr.At(float64(i) / float64(len(s)))
			if wait > 0 && int(wait*8)%2 == 0 {
				c = col.Hex(0xff5a5a)
			}
			put(s[i], c)
		}
		g.Set(s[0].x*2, s[0].y, '•', col.Hex(0x101010))
		g.C[min(len(g.C)-1, s[0].y*g.W+s[0].x*2)].BG = gr.At(0)
		g.Set(s[0].x*2+1, s[0].y, '•', col.Hex(0x101010))
		g.C[min(len(g.C)-1, s[0].y*g.W+s[0].x*2+1)].BG = gr.At(0)
		g.Put(1, 0, fmt.Sprint(len(s)-3), col.Hex(0xffffff), grid.Bold)
	})
}

var tet = [][]string{
	{"0,1 1,1 2,1 3,1", "1,0 1,1 1,2 1,3"}, {"0,0 1,0 0,1 1,1"}, {"1,0 0,1 1,1 2,1", "1,0 1,1 2,1 1,2", "0,1 1,1 2,1 1,2", "1,0 0,1 1,1 1,2"},
	{"1,0 2,0 0,1 1,1", "0,0 0,1 1,1 1,2"}, {"0,0 1,0 1,1 2,1", "1,0 0,1 1,1 0,2"},
	{"0,0 0,1 1,1 2,1", "0,0 1,0 0,1 0,2", "0,0 1,0 2,0 2,1", "1,0 1,1 0,2 1,2"}, {"2,0 0,1 1,1 2,1", "0,0 0,1 0,2 1,2", "0,0 1,0 2,0 0,1", "0,0 1,0 1,1 1,2"},
}

func tetris(e *Env) Scene {
	pal := []uint32{0x2ad8ff, 0xffe14a, 0xb86aff, 0x5aff7a, 0xff4a5a, 0x4a7aff, 0xffa03a}
	if e.Grad != nil {
		for i := range pal {
			r, g, b := e.Grad.At(float64(i) / 7).RGB()
			pal[i] = uint32(r)<<16 | uint32(g)<<8 | uint32(b)
		}
	}
	W, H := 10, max(6, min(24, e.H-1))
	W = min(W, max(4, (e.W-2)/2))
	var shapes [7][][][2]int
	for i, rs := range tet {
		for _, r := range rs {
			var c [][2]int
			for _, p := range strings.Fields(r) {
				c = append(c, [2]int{int(p[0] - '0'), int(p[2] - '0')})
			}
			shapes[i] = append(shapes[i], c)
		}
	}
	well := make([]int, W*H)
	fits := func(w []int, c [][2]int, x, y int) bool {
		for _, p := range c {
			xx, yy := x+p[0], y+p[1]
			if xx < 0 || xx >= W || yy >= H || yy >= 0 && w[yy*W+xx] != 0 {
				return false
			}
		}
		return true
	}
	k, rot, x, y, tx, tr, lines := 0, 0, 0, 0, 0, 0, 0
	next := e.R.Intn(7)
	flash := []int{}
	hold := 0.0
	spawn := func() {
		k, next = next, e.R.Intn(7)
		rot, x, y = 0, W/2-2, -1
		best := math.Inf(-1)
		for r := range shapes[k] {
			for xx := -2; xx < W; xx++ {
				if !fits(well, shapes[k][r], xx, -1) {
					continue
				}
				yy := -1
				for fits(well, shapes[k][r], xx, yy+1) {
					yy++
				}
				t := append([]int{}, well...)
				for _, p := range shapes[k][r] {
					if yy+p[1] >= 0 {
						t[(yy+p[1])*W+xx+p[0]] = 1
					}
				}
				cl, holes, bump, agg, ph := 0, 0, 0, 0, -1
				for j := 0; j < H; j++ {
					n := 0
					for i := 0; i < W; i++ {
						if t[j*W+i] != 0 {
							n++
						}
					}
					if n == W {
						cl++
					}
				}
				for i := 0; i < W; i++ {
					h := 0
					for j := 0; j < H; j++ {
						if t[j*W+i] != 0 {
							if h == 0 {
								h = H - j
							}
						} else if h > 0 {
							holes++
						}
					}
					agg += h
					if ph >= 0 {
						bump += int(math.Abs(float64(h - ph)))
					}
					ph = h
				}
				if s := -0.51*float64(agg) + 0.76*float64(cl) - 0.55*float64(holes) - 0.18*float64(bump); s > best {
					best, tx, tr = s, xx, r
				}
			}
		}
		if math.IsInf(best, -1) {
			for i := range well {
				well[i] = 0
			}
			lines, tx, tr = 0, x, 0
		}
	}
	spawn()
	tick := ticker(24, func() {
		if hold > 0 {
			return
		}
		if rot != tr {
			rot = (rot + 1) % len(shapes[k])
			return
		}
		if x < tx {
			x++
		} else if x > tx {
			x--
		}
		if fits(well, shapes[k][rot], x, y+1) {
			y++
			return
		}
		for _, p := range shapes[k][rot] {
			if j := (y+p[1])*W + x + p[0]; j >= 0 && j < len(well) {
				well[j] = k + 1
			}
		}
		flash = flash[:0]
		for j := 0; j < H; j++ {
			n := 0
			for i := 0; i < W; i++ {
				if well[j*W+i] != 0 {
					n++
				}
			}
			if n == W {
				flash = append(flash, j)
			}
		}
		if len(flash) > 0 {
			hold = 0.35
		}
		spawn()
	})
	return F(func(g *grid.Grid, t, dt float64) {
		if hold > 0 {
			if hold -= dt; hold <= 0 {
				for _, j := range flash {
					copy(well[W:(j+1)*W], well[:j*W])
					for i := 0; i < W; i++ {
						well[i] = 0
					}
					lines++
				}
				flash = flash[:0]
			}
		}
		tick(dt)
		x0, y0 := (g.W-W*2-2)/2, max(0, (g.H-H-1)/2)
		put := func(i, j int, c col.C) {
			if j < 0 {
				return
			}
			g.Set(x0+1+i*2, y0+j, '█', c)
			g.Set(x0+2+i*2, y0+j, '█', c.Scale(0.86))
		}
		for j := 0; j < H; j++ {
			g.Set(x0, y0+j, '▐', col.Hex(0x4a5070))
			g.Set(x0+W*2+1, y0+j, '▌', col.Hex(0x4a5070))
			for i := 0; i < W; i++ {
				if v := well[j*W+i]; v != 0 {
					put(i, j, col.Hex(pal[v-1]))
				} else {
					g.Set(x0+1+i*2, y0+j, '·', col.Hex(0x1f2438))
				}
			}
		}
		for i := 0; i < W*2+2; i++ {
			g.Set(x0+i, y0+H, '▀', col.Hex(0x4a5070))
		}
		if hold > 0 {
			for _, j := range flash {
				for i := 0; i < W; i++ {
					put(i, j, col.Hex(0xffffff).Scale(0.5+0.5*math.Abs(sin(hold*30))))
				}
			}
		} else {
			for _, p := range shapes[k][rot] {
				put(x+p[0], y+p[1], col.Hex(pal[k]))
			}
		}
		if x1 := x0 + W*2 + 5; x1+8 < g.W {
			g.Put(x1, y0+1, "NEXT", col.Hex(0x8a90b0))
			for _, p := range shapes[next][0] {
				g.Set(x1+p[0]*2, y0+3+p[1], '█', col.Hex(pal[next]))
				g.Set(x1+p[0]*2+1, y0+3+p[1], '█', col.Hex(pal[next]).Scale(0.86))
			}
			g.Put(x1, y0+7, "LINES", col.Hex(0x8a90b0))
			g.Put(x1, y0+8, fmt.Sprint(lines), col.Hex(0xffffff), grid.Bold)
		}
	})
}
