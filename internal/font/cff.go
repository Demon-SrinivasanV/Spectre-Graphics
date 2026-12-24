package font

import "errors"

// cff holds the parts of a Compact Font Format table needed to draw glyphs.
type cff struct {
	chars, gsubr []buf
	lsubr        [][]buf
	fdsel        func(g int) int
}

func cffIndex(b buf, p int) ([]buf, int) {
	n := b.u16(p)
	if n == 0 {
		return nil, p + 2
	}
	sz := b.u8(p + 2)
	if sz < 1 || sz > 4 {
		return nil, p + 2
	}
	off := func(i int) int {
		v := 0
		for k := 0; k < sz; k++ {
			v = v<<8 | b.u8(p+3+i*sz+k)
		}
		return v
	}
	base := p + 3 + (n+1)*sz - 1
	out := make([]buf, n)
	for i := range out {
		out[i] = b.sub(base+off(i), off(i+1)-off(i))
	}
	return out, base + off(n)
}

// cffDict parses a DICT into operator → operands. Two-byte operators are 1200+n.
func cffDict(b buf) map[int][]int {
	d := map[int][]int{}
	var st []int
	for i := 0; i < len(b); {
		c := b.u8(i)
		i++
		switch {
		case c <= 21:
			if c == 12 {
				c = 1200 + b.u8(i)
				i++
			}
			d[c] = st
			st = nil
		case c == 28:
			st = append(st, b.i16(i))
			i += 2
		case c == 29:
			st = append(st, int(int32(b.u32(i))))
			i += 4
		case c == 30: // real number: only needed to skip past it
			for i < len(b) {
				v := b.u8(i)
				i++
				if v&15 == 15 || v>>4 == 15 {
					break
				}
			}
			st = append(st, 0)
		case c >= 32 && c <= 246:
			st = append(st, c-139)
		case c >= 247 && c <= 250:
			st = append(st, (c-247)*256+b.u8(i)+108)
			i++
		case c >= 251 && c <= 254:
			st = append(st, -(c-251)*256-b.u8(i)-108)
			i++
		}
	}
	return d
}

func parseCFF(b buf) (*cff, error) {
	if len(b) < 4 {
		return nil, errors.New("no CFF table")
	}
	_, p := cffIndex(b, b.u8(2))
	tops, p := cffIndex(b, p)
	_, p = cffIndex(b, p)
	f := &cff{fdsel: func(int) int { return 0 }}
	f.gsubr, _ = cffIndex(b, p)
	if len(tops) == 0 {
		return nil, errors.New("empty CFF table")
	}
	top := cffDict(tops[0])
	if v := top[17]; len(v) == 1 {
		f.chars, _ = cffIndex(b, v[0])
	}
	if len(f.chars) == 0 {
		return nil, errors.New("CFF table has no glyphs")
	}
	private := func(d map[int][]int) []buf {
		v := d[18]
		if len(v) != 2 {
			return nil
		}
		if s := cffDict(b.sub(v[1], v[0]))[19]; len(s) == 1 {
			r, _ := cffIndex(b, v[1]+s[0])
			return r
		}
		return nil
	}
	if fd := top[1236]; len(fd) == 1 { // CID-keyed: one private dictionary per FD
		ds, _ := cffIndex(b, fd[0])
		for _, d := range ds {
			f.lsubr = append(f.lsubr, private(cffDict(d)))
		}
		if s := top[1237]; len(s) == 1 {
			q := b.from(s[0])
			f.fdsel = func(g int) int {
				if q.u8(0) == 0 {
					return q.u8(1 + g)
				}
				for i := 0; i < q.u16(1); i++ {
					if g >= q.u16(3+3*i) && g < q.u16(6+3*i) {
						return q.u8(5 + 3*i)
					}
				}
				return 0
			}
		}
	} else {
		f.lsubr = [][]buf{private(top)}
	}
	return f, nil
}

func bias(n int) int {
	switch {
	case n < 1240:
		return 107
	case n < 33900:
		return 1131
	}
	return 32768
}

// outline runs a Type 2 charstring.
func (f *cff) outline(g int) [][]point {
	if g >= len(f.chars) {
		return nil
	}
	var ls []buf
	if i := f.fdsel(g); i < len(f.lsubr) {
		ls = f.lsubr[i]
	}
	var out [][]point
	var cur []point
	var x, y float32
	var st []float32
	hints, steps := 0, 0
	done := false
	line := func(dx, dy float32) { x += dx; y += dy; cur = append(cur, point{x, y}) }
	move := func(dx, dy float32) {
		if len(cur) > 2 {
			out = append(out, cur)
		}
		cur = nil
		line(dx, dy)
	}
	curve := func(a, b, c, d, e, h float32) {
		p0 := point{x, y}
		p1 := point{x + a, y + b}
		p2 := point{p1.x + c, p1.y + d}
		x, y = p2.x+e, p2.y+h
		for i := 1; i <= 8; i++ {
			t := float32(i) / 8
			u := 1 - t
			k0, k1, k2, k3 := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
			cur = append(cur, point{k0*p0.x + k1*p1.x + k2*p2.x + k3*x, k0*p0.y + k1*p1.y + k2*p2.y + k3*y})
		}
	}
	var run func(b buf, depth int)
	run = func(b buf, depth int) {
		if depth > 10 {
			return
		}
		for i := 0; i < len(b) && !done; {
			if steps++; steps > 200000 {
				done = true
				return
			}
			c := b.u8(i)
			i++
			switch {
			case c == 28:
				st = append(st, float32(b.i16(i)))
				i += 2
				continue
			case c >= 32 && c <= 246:
				st = append(st, float32(c-139))
				continue
			case c >= 247 && c <= 250:
				st = append(st, float32((c-247)*256+b.u8(i)+108))
				i++
				continue
			case c >= 251 && c <= 254:
				st = append(st, float32(-(c-251)*256-b.u8(i)-108))
				i++
				continue
			case c == 255:
				st = append(st, float32(int32(b.u32(i)))/65536)
				i += 4
				continue
			}
			n := len(st)
			switch c {
			case 1, 3, 18, 23:
				hints += n / 2
			case 19, 20:
				hints += n / 2
				i += (hints + 7) / 8
			case 21:
				if n >= 2 {
					move(st[n-2], st[n-1])
				}
			case 22:
				if n >= 1 {
					move(st[n-1], 0)
				}
			case 4:
				if n >= 1 {
					move(0, st[n-1])
				}
			case 5:
				for k := 0; k+1 < n; k += 2 {
					line(st[k], st[k+1])
				}
			case 6, 7:
				for k := 0; k < n; k++ {
					if (k%2 == 0) == (c == 6) {
						line(st[k], 0)
					} else {
						line(0, st[k])
					}
				}
			case 8:
				for k := 0; k+5 < n; k += 6 {
					curve(st[k], st[k+1], st[k+2], st[k+3], st[k+4], st[k+5])
				}
			case 24:
				k := 0
				for ; k+7 < n; k += 6 {
					curve(st[k], st[k+1], st[k+2], st[k+3], st[k+4], st[k+5])
				}
				if k+1 < n {
					line(st[k], st[k+1])
				}
			case 25:
				k := 0
				for ; k+7 < n; k += 2 {
					line(st[k], st[k+1])
				}
				if k+5 < n {
					curve(st[k], st[k+1], st[k+2], st[k+3], st[k+4], st[k+5])
				}
			case 26:
				k := n % 4
				var d float32
				if k == 1 {
					d = st[0]
				}
				for k %= 2; k+3 < n; k += 4 {
					curve(d, st[k], st[k+1], st[k+2], 0, st[k+3])
					d = 0
				}
			case 27:
				k := n % 4
				var d float32
				if k == 1 {
					d = st[0]
				}
				for k %= 2; k+3 < n; k += 4 {
					curve(st[k], d, st[k+1], st[k+2], st[k+3], 0)
					d = 0
				}
			case 30, 31:
				h := c == 31
				for k := 0; k+3 < n; k += 4 {
					var last float32
					if n-k == 5 {
						last = st[k+4]
					}
					if h {
						curve(st[k], 0, st[k+1], st[k+2], last, st[k+3])
					} else {
						curve(0, st[k], st[k+1], st[k+2], st[k+3], last)
					}
					h = !h
				}
			case 10, 29:
				if n == 0 {
					return
				}
				s := ls
				if c == 29 {
					s = f.gsubr
				}
				k := int(st[n-1]) + bias(len(s))
				st = st[:n-1]
				if k >= 0 && k < len(s) {
					run(s[k], depth+1)
				}
				continue
			case 11:
				return
			case 14:
				done = true
			case 12:
				e := b.u8(i)
				i++
				switch {
				case e == 35 && n >= 12:
					curve(st[0], st[1], st[2], st[3], st[4], st[5])
					curve(st[6], st[7], st[8], st[9], st[10], st[11])
				case e == 34 && n >= 7:
					curve(st[0], 0, st[1], st[2], st[3], 0)
					curve(st[4], 0, st[5], -st[2], st[6], 0)
				case e == 36 && n >= 9:
					curve(st[0], st[1], st[2], st[3], st[4], 0)
					curve(st[5], 0, st[6], st[7], st[8], -(st[1] + st[3] + st[7]))
				case e == 37 && n >= 11:
					dx := st[0] + st[2] + st[4] + st[6] + st[8]
					dy := st[1] + st[3] + st[5] + st[7] + st[9]
					curve(st[0], st[1], st[2], st[3], st[4], st[5])
					if abs32(dx) > abs32(dy) {
						curve(st[6], st[7], st[8], st[9], st[10], -dy)
					} else {
						curve(st[6], st[7], st[8], st[9], -dx, st[10])
					}
				}
			}
			st = st[:0]
		}
	}
	run(f.chars[g], 0)
	if len(cur) > 2 {
		out = append(out, cur)
	}
	return out
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
