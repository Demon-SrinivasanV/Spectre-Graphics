package font

import (
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"unicode/utf16"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
)

// buf reads big-endian values and returns zero past the end, which keeps the
// parser safe on damaged files.
type buf []byte

func (b buf) u8(i int) int {
	if i < 0 || i >= len(b) {
		return 0
	}
	return int(b[i])
}

func (b buf) u16(i int) int {
	if i < 0 || i > len(b)-2 {
		return 0
	}
	return int(binary.BigEndian.Uint16(b[i:]))
}

func (b buf) i16(i int) int { return int(int16(b.u16(i))) }

func (b buf) u32(i int) int {
	if i < 0 || i > len(b)-4 {
		return 0
	}
	return int(binary.BigEndian.Uint32(b[i:]))
}

func (b buf) from(i int) buf {
	if i < 0 || i > len(b) {
		return nil
	}
	return b[i:]
}

func (b buf) sub(i, n int) buf {
	if i < 0 || n < 0 || i > len(b) || n > len(b)-i {
		return nil
	}
	return b[i : i+n]
}

type point struct{ x, y float32 }

// ttf is a TrueType or OpenType font.
type ttf struct {
	info                  Info
	tab                   map[string]buf
	upem, asc, desc       int
	nGlyph, nHM, longLoca int
	cmap                  buf
	cmapFmt               int
	symbol                bool
	cff                   *cff
	cache                 map[int][][]point
	kern                  map[uint32]int
	capTop, belowBaseline int
	parts                 int // components visited for the current glyph
}

// sfntOffset finds font n inside a file that may be a collection (.ttc).
func sfntOffset(b buf, n int) (int, int) {
	if len(b) >= 12 && string(b[:4]) == "ttcf" {
		c := b.u32(8)
		if n < 0 || n >= c {
			n = 0
		}
		return b.u32(12 + 4*n), c
	}
	return 0, 1
}

func parseTTF(data []byte, index int) (*ttf, error) {
	b := buf(data)
	off, _ := sfntOffset(b, index)
	switch b.u32(off) {
	case 0x00010000, 0x74727565, 0x4f54544f: // 1.0, "true", "OTTO"
	default:
		return nil, errors.New("not a TrueType or OpenType font")
	}
	f := &ttf{tab: map[string]buf{}, cache: map[int][][]point{}, kern: map[uint32]int{}}
	for i := 0; i < b.u16(off+4); i++ {
		e := b.sub(off+12+16*i, 16)
		if e == nil {
			break
		}
		f.tab[string(e[:4])] = b.sub(e.u32(8), e.u32(12))
	}
	head, hhea := f.tab["head"], f.tab["hhea"]
	f.upem = head.u16(18)
	f.longLoca = head.u16(50)
	f.asc, f.desc = hhea.i16(4), -hhea.i16(6)
	f.nHM = hhea.u16(34)
	f.nGlyph = f.tab["maxp"].u16(4)
	if f.upem == 0 || f.nGlyph == 0 {
		return nil, errors.New("font is missing its head or maxp table")
	}
	if len(f.tab["glyf"]) == 0 {
		c, err := parseCFF(f.tab["CFF "])
		if err != nil {
			return nil, errors.New("font has no usable outlines")
		}
		f.cff = c
	}
	f.pickCmap()
	if f.cmap == nil {
		return nil, errors.New("font has no usable character map")
	}
	if k := f.tab["kern"]; k.u16(0) == 0 && k.u16(2) > 0 && k.u16(8)>>8 == 0 {
		for i := 0; i < k.u16(10) && i < 20000; i++ {
			p := 18 + 6*i
			f.kern[uint32(k.u32(p))] = k.i16(p + 4)
		}
	}
	// Trim the line box to what the letters really use, so sizes are honest.
	top, bot := 0, 0
	for _, r := range "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789" {
		for _, c := range f.outline(f.gid(r), 0) {
			for _, p := range c {
				top, bot = max(top, int(p.y)), max(bot, int(-p.y))
			}
		}
	}
	f.capTop, f.belowBaseline = top, bot
	if top == 0 {
		f.capTop, f.belowBaseline = f.asc, f.desc
	}
	f.info = Info{Name: f.name(), Kind: Outline, Height: vectorRows}
	return f, nil
}

// name reads the family and style from the name table.
func (f *ttf) name() string { return sfntName(f.tab["name"]) }

// note collects who made the font and on what terms, from the name table.
func (f *ttf) note() string {
	var o []string
	for _, id := range []int{0, 9, 13} { // copyright, designer, licence
		if s := strings.TrimSpace(sfntString(f.tab["name"], id)); s != "" && (len(o) == 0 || o[len(o)-1] != s) {
			o = append(o, s)
		}
	}
	return strings.Join(o, "\n")
}

func sfntName(n buf) string {
	fam, sty := sfntString(n, 16, 1), sfntString(n, 17, 2)
	if sty != "" && sty != "Regular" {
		return fam + " " + sty
	}
	return fam
}

// sfntString reads the first of the given entries that the name table has.
func sfntString(n buf, ids ...int) string {
	for _, id := range ids {
		best := ""
		for i := 0; i < n.u16(2); i++ {
			r := n.from(6 + 12*i)
			if r.u16(6) != id {
				continue
			}
			s := n.sub(n.u16(4)+r.u16(10), r.u16(8))
			if r.u16(0) == 1 { // Macintosh Roman
				if best == "" {
					best = string(s)
				}
				continue
			}
			u := make([]uint16, len(s)/2)
			for j := range u {
				u[j] = uint16(s.u16(2 * j))
			}
			if v := string(utf16.Decode(u)); v != "" && (best == "" || r.u16(4)&0xff == 9) {
				best = v
			}
		}
		if best != "" {
			return best
		}
	}
	return ""
}

func (f *ttf) pickCmap() {
	c := f.tab["cmap"]
	best := -1
	for i := 0; i < c.u16(2); i++ {
		p, e, o := c.u16(4+8*i), c.u16(6+8*i), c.u32(8+8*i)
		s := c.from(o)
		ft := s.u16(0)
		if ft != 0 && ft != 4 && ft != 6 && ft != 12 {
			continue
		}
		score := 0
		switch {
		case p == 3 && e == 10, p == 0 && e >= 4 && ft == 12:
			score = 5
		case p == 3 && e == 1:
			score = 4
		case p == 0:
			score = 3
		case p == 3 && e == 0:
			score = 2
		case p == 1:
			score = 1
		}
		if score > best {
			best, f.cmap, f.cmapFmt, f.symbol = score, s, ft, p == 3 && e == 0
		}
	}
}

// gid maps a character to its glyph number; 0 means missing.
func (f *ttf) gid(r rune) int {
	if f.symbol && r < 0x100 {
		if g := f.lookup(0xf000 + r); g != 0 {
			return g
		}
	}
	return f.lookup(r)
}

func (f *ttf) lookup(r rune) int {
	c, v := f.cmap, int(r)
	switch f.cmapFmt {
	case 0:
		if v < 256 {
			return c.u8(6 + v)
		}
	case 6:
		if i := v - c.u16(6); i >= 0 && i < c.u16(8) {
			return c.u16(10 + 2*i)
		}
	case 4:
		if v > 0xffff {
			return 0
		}
		n := c.u16(6) / 2
		lo, hi := 0, n
		for lo < hi {
			m := (lo + hi) / 2
			if c.u16(14+2*m) < v {
				lo = m + 1
			} else {
				hi = m
			}
		}
		if lo >= n {
			return 0
		}
		start := c.u16(16 + 2*n + 2*lo)
		if v < start {
			return 0
		}
		delta, ro := c.u16(16+4*n+2*lo), c.u16(16+6*n+2*lo)
		if ro == 0 {
			return (v + delta) & 0xffff
		}
		g := c.u16(16 + 6*n + 2*lo + ro + 2*(v-start))
		if g == 0 {
			return 0
		}
		return (g + delta) & 0xffff
	case 12:
		lo, hi := 0, c.u32(12)
		for lo < hi {
			m := (lo + hi) / 2
			p := 16 + 12*m
			switch {
			case v < c.u32(p):
				hi = m
			case v > c.u32(p+4):
				lo = m + 1
			default:
				return c.u32(p+8) + v - c.u32(p)
			}
		}
	}
	return 0
}

func (f *ttf) advance(g int) int {
	if f.nHM == 0 {
		return f.upem / 2
	}
	return f.tab["hmtx"].u16(4 * min(g, f.nHM-1))
}

// outline returns a glyph as closed polygons in font units, y up.
func (f *ttf) outline(g, depth int) [][]point {
	if o, ok := f.cache[g]; ok {
		return o
	}
	if f.parts++; depth == 0 {
		f.parts = 0
	}
	if g < 0 || g >= f.nGlyph || depth > 6 || f.parts > 400 {
		return nil
	}
	var o [][]point
	if f.cff != nil {
		o = f.cff.outline(g)
	} else {
		o = f.glyf(g, depth)
	}
	f.cache[g] = o
	return o
}

func (f *ttf) glyf(g, depth int) [][]point {
	loca := f.tab["loca"]
	var a, z int
	if f.longLoca != 0 {
		a, z = loca.u32(4*g), loca.u32(4*g+4)
	} else {
		a, z = 2*loca.u16(2*g), 2*loca.u16(2*g+2)
	}
	b := f.tab["glyf"].sub(a, z-a)
	if len(b) < 10 {
		return nil
	}
	n := b.i16(0)
	p := 10
	if n < 0 {
		var out [][]point
		for {
			fl, sub := b.u16(p), b.u16(p+2)
			p += 4
			var dx, dy float32
			if fl&1 != 0 {
				dx, dy = float32(b.i16(p)), float32(b.i16(p+2))
				p += 4
			} else {
				dx, dy = float32(int8(b.u8(p))), float32(int8(b.u8(p+1)))
				p += 2
			}
			if fl&2 == 0 {
				dx, dy = 0, 0
			}
			m := [4]float32{1, 0, 0, 1}
			fx := func() float32 { v := float32(b.i16(p)) / 16384; p += 2; return v }
			switch {
			case fl&8 != 0:
				m[0] = fx()
				m[3] = m[0]
			case fl&0x40 != 0:
				m[0], m[3] = fx(), fx()
			case fl&0x80 != 0:
				m[0], m[1], m[2], m[3] = fx(), fx(), fx(), fx()
			}
			for _, c := range f.outline(sub, depth+1) {
				q := make([]point, len(c))
				for i, v := range c {
					q[i] = point{v.x*m[0] + v.y*m[2] + dx, v.x*m[1] + v.y*m[3] + dy}
				}
				out = append(out, q)
			}
			if fl&0x20 == 0 || p >= len(b) {
				return out
			}
		}
	}
	ends := make([]int, n)
	for i := range ends {
		ends[i] = b.u16(p)
		p += 2
	}
	if n == 0 {
		return nil
	}
	np := ends[n-1] + 1
	if np > 20000 {
		return nil
	}
	p += 2 + b.u16(p)
	flags := make([]byte, 0, np)
	for len(flags) < np && p < len(b) {
		fl := byte(b.u8(p))
		p++
		flags = append(flags, fl)
		if fl&8 != 0 {
			for k := b.u8(p); k > 0 && len(flags) < np; k-- {
				flags = append(flags, fl)
			}
			p++
		}
	}
	if len(flags) < np {
		return nil
	}
	pts := make([]point, np)
	coord := func(short, same byte, set func(i int, v float32)) {
		v := 0
		for i, fl := range flags {
			switch {
			case fl&short != 0:
				d := b.u8(p)
				p++
				if fl&same == 0 {
					d = -d
				}
				v += d
			case fl&same == 0:
				v += b.i16(p)
				p += 2
			}
			set(i, float32(v))
		}
	}
	coord(2, 16, func(i int, v float32) { pts[i].x = v })
	coord(4, 32, func(i int, v float32) { pts[i].y = v })
	var out [][]point
	s := 0
	for _, e := range ends {
		if e < s || e >= np { // out of order in a damaged file
			continue
		}
		out = append(out, quads(pts[s:e+1], flags[s:e+1]))
		s = e + 1
	}
	return out
}

func mid(a, b point) point { return point{(a.x + b.x) / 2, (a.y + b.y) / 2} }

// quads flattens one TrueType contour of on- and off-curve points.
func quads(p []point, fl []byte) []point {
	n := len(p)
	st := -1
	for i := range p {
		if fl[i]&1 != 0 {
			st = i
			break
		}
	}
	var cur point
	if st < 0 {
		cur, st = mid(p[0], p[n-1]), n-1
	} else {
		cur = p[st]
	}
	out := []point{cur}
	var ctl *point
	curve := func(c, e point) {
		s := out[len(out)-1]
		for i := 1; i <= 8; i++ {
			t := float32(i) / 8
			u := 1 - t
			out = append(out, point{u*u*s.x + 2*u*t*c.x + t*t*e.x, u*u*s.y + 2*u*t*c.y + t*t*e.y})
		}
	}
	for k := 1; k <= n; k++ {
		i := (st + k) % n
		q := p[i]
		if fl[i]&1 != 0 {
			if ctl != nil {
				curve(*ctl, q)
				ctl = nil
			} else {
				out = append(out, q)
			}
			continue
		}
		if ctl != nil {
			curve(*ctl, mid(*ctl, q))
		}
		c := q
		ctl = &c
	}
	if ctl != nil {
		curve(*ctl, cur)
	}
	return out
}

func (f *ttf) Info() *Info { return &f.info }

func (f *ttf) Has(r rune) bool {
	if r == ' ' {
		return true
	}
	g := f.gid(r)
	return g != 0 && len(f.outline(g, 0)) > 0
}

func (f *ttf) Line(ls []Letter, o *Opts) *grid.Grid {
	mode := o.Mode
	if mode == raster.Auto {
		mode = raster.Half
		if o.Scale < 1 && o.Rows == 0 || o.Rows > 0 && o.Rows < 6 {
			mode = raster.Braille
		}
	}
	cw, ch := mode.Cell()
	H := int(math.Round(scalableRows(o, mode, f.info.Height) * float64(ch)))
	fy := float64(H) / float64(max(1, f.capTop+f.belowBaseline))
	fx := fy * float64(cw) / float64(ch) * 2
	base := float64(f.capTop) * fy
	x, prev := 0.0, -1
	type place struct {
		cs [][]point
		x  float64
		id int16
	}
	var ps []place
	left, right := 0.0, 0.0
	size := math.Max(8, float64(H))
	for _, l := range ls {
		g := f.gid(l.R)
		if prev >= 0 {
			if k := float64(f.kern[uint32(prev)<<16|uint32(g)]) * fx; math.Abs(k) < size {
				x += k
			}
		}
		cs := f.outline(g, 0)
		if tooFar(cs, fx/size, fy/size) {
			cs = nil
		}
		ps = append(ps, place{cs, x, l.L})
		for _, c := range cs {
			for _, p := range c {
				left, right = math.Min(left, x+float64(p.x)*fx), math.Max(right, x+float64(p.x)*fx)
			}
		}
		x += math.Min(float64(f.advance(g))*fx, 40*size) + float64(o.Gap*cw)
		prev = g
	}
	m := raster.NewMask(int(math.Ceil(math.Max(right, x)-left)), H)
	gain := math.Max(1, o.Weight)
	for _, q := range ps {
		fillGlyph(m, q.cs, q.x-left, base, fx, fy, gain, q.id)
	}
	return finishMask(m, mode, ls, o)
}

// tooFar finds letters that only a damaged file can hold: they reach out more
// than 40 times the height of the line sideways, or 8 times up or down.
func tooFar(cs [][]point, kx, ky float64) bool {
	for _, c := range cs {
		for _, p := range c {
			if !(math.Abs(float64(p.x))*kx < 40 && math.Abs(float64(p.y))*ky < 8) {
				return true
			}
		}
	}
	return false
}

// fillGlyph scan-converts polygons by accumulating signed area per pixel.
func fillGlyph(m *raster.Mask, cs [][]point, ox, base, fx, fy, gain float64, own int16) {
	if len(cs) == 0 {
		return
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range cs {
		for _, p := range c {
			x, y := ox+float64(p.x)*fx, base-float64(p.y)*fy
			x0, x1, y0, y1 = math.Min(x0, x), math.Max(x1, x), math.Min(y0, y), math.Max(y1, y)
		}
	}
	bx, by := math.Floor(x0), math.Floor(y0)
	w, h := int(math.Ceil(x1)-bx)+3, int(math.Ceil(y1)-by)+1
	if w <= 0 || h <= 0 || w*h > 1<<26 {
		return
	}
	a := make([]float32, w*h)
	for _, c := range cs {
		n := len(c)
		for i := range c {
			p, q := c[i], c[(i+1)%n]
			areaLine(a, w, h, ox+float64(p.x)*fx-bx, base-float64(p.y)*fy-by, ox+float64(q.x)*fx-bx, base-float64(q.y)*fy-by)
		}
	}
	for y := 0; y < h; y++ {
		var s float32
		for x := 0; x < w; x++ {
			s += a[y*w+x]
			v := math.Abs(float64(s)) * gain
			if v > 0.02 {
				m.Plot(int(bx)+x, int(by)+y, uint8(math.Min(1, v)*255), own)
			}
		}
	}
}

func areaLine(a []float32, w, h int, x0, y0, x1, y1 float64) {
	if y0 == y1 {
		return
	}
	dir := 1.0
	if y0 > y1 {
		dir, x0, y0, x1, y1 = -1, x1, y1, x0, y0
	}
	dxdy := (x1 - x0) / (y1 - y0)
	x := x0
	for y := int(y0); y < h && float64(y) < y1; y++ {
		row := y * w
		dy := math.Min(float64(y+1), y1) - math.Max(float64(y), y0)
		xn := x + dxdy*dy
		d := dy * dir
		l, r := x, xn
		if l > r {
			l, r = r, l
		}
		lf := math.Floor(l)
		li, ri := int(lf), int(math.Ceil(r))
		if li < 0 || ri+1 >= w {
			x = xn
			continue
		}
		if ri <= li+1 {
			xm := (x+xn)/2 - lf
			a[row+li] += float32(d - d*xm)
			a[row+li+1] += float32(d * xm)
		} else {
			s := 1 / (r - l)
			lo := l - lf
			a0 := 0.5 * s * (1 - lo) * (1 - lo)
			hi := r - math.Ceil(r) + 1
			am := 0.5 * s * hi * hi
			a[row+li] += float32(d * a0)
			if ri == li+2 {
				a[row+li+1] += float32(d * (1 - a0 - am))
			} else {
				a1 := s * (1.5 - lo)
				a[row+li+1] += float32(d * (a1 - a0))
				for i := li + 2; i < ri-1; i++ {
					a[row+i] += float32(d * s)
				}
				a2 := a1 + float64(ri-li-3)*s
				a[row+ri-1] += float32(d * (1 - a2 - am))
			}
			a[row+ri] += float32(d * am)
		}
		x = xn
	}
}
