package pix

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"html"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// SVG pictures hold real characters. Letters are text in a font that travels in
// the file, cut down to what is used; blocks, lines and dots are exact shapes, so
// they join without gaps at any size. Every letter has a place of its own, which
// keeps the picture in order even where a viewer refuses the font.
//
// Motion is plain CSS. Cells that never change are drawn once. Cells that only
// change colour are drawn once and get a colour animation. Everything else is
// drawn once for every stretch of time in which it stays the same.

// mark is what one cell shows once defaults and attributes are worked out.
type mark struct {
	r      rune // 0 = nothing but background
	wide   bool
	a      grid.Attr
	fg, bg col.C
}

func (k Look) mark(g *grid.Grid, i int) (m mark) {
	c := &g.C[i]
	if c.R == grid.Wide {
		return m
	}
	m.r, m.a = c.R, c.A&(grid.Bold|grid.Italic|grid.Underline|grid.Strike)
	m.wide = (i+1)%g.W != 0 && g.C[i+1].R == grid.Wide
	m.fg, m.bg = c.FG, c.BG
	if !m.fg.Ok() {
		m.fg = k.FG
	}
	if c.A&grid.Reverse != 0 {
		if !m.bg.Ok() {
			m.bg = k.BG
		}
		m.fg, m.bg = m.bg, m.fg
	}
	if c.A&grid.Dim != 0 {
		m.fg = col.Lerp(k.BG, m.fg, 0.55)
	}
	switch {
	case m.r <= ' ':
		m.r = 0
	case m.r == '█':
		m.r, m.bg = 0, m.fg
	case m.r >= '░' && m.r <= '▓':
		under := m.bg
		if !under.Ok() {
			under = k.BG
		}
		m.r, m.bg = 0, col.Lerp(under, m.fg, float64(m.r-'░'+1)*0.25)
	}
	if m.r == 0 {
		if m.a &= grid.Underline | grid.Strike; m.a == 0 {
			m.fg = 0
		}
	}
	if !m.bg.Ok() {
		m.bg = 0
	}
	return m
}

// ink is a colour, or the number of a colour animation.
type ink struct {
	c     col.C
	track int
}

type rect struct{ x, y, w, h int }

type glyph struct {
	x, y int
	r    rune
}

// drawn collects everything of one ink that is visible at the same times.
type drawn struct {
	solid  []rect // backgrounds and blocks
	lines  []rect // thin strokes
	curves []string
	dots   [][2]int
	text   map[grid.Attr][]glyph
}

// span is a stretch of time: n frames starting with frame from, possibly round
// the end of the loop. n == 0 means always.
type span struct{ from, n int }

type layer struct {
	under, over map[ink]*drawn // backgrounds, and what stands on them
}

type svg struct {
	k      Look
	layers map[span]*layer
	chars  map[rune]bool
	seqs   map[string]int
	tracks [][]col.C
	used   map[string]bool // classes
}

func (s *svg) at(p span) *layer {
	l := s.layers[p]
	if l == nil {
		l = &layer{map[ink]*drawn{}, map[ink]*drawn{}}
		s.layers[p] = l
	}
	return l
}

func pick(m map[ink]*drawn, i ink) *drawn {
	d := m[i]
	if d == nil {
		d = &drawn{text: map[grid.Attr][]glyph{}}
		m[i] = d
	}
	return d
}

// put draws a cell. The colours come separately because they may be animated.
func (s *svg) put(l *layer, cx, cy int, m mark, fg, bg ink) {
	x, y, w := cx*CellW+s.k.Pad, cy*CellH+s.k.Pad, CellW
	if m.wide {
		w *= 2
	}
	if m.bg.Ok() {
		d := pick(l.under, bg)
		d.solid = append(d.solid, rect{x, y, w, CellH})
	}
	if m.r == 0 && m.a == 0 {
		return
	}
	d := pick(l.over, fg)
	if m.a&grid.Underline != 0 {
		d.lines = append(d.lines, rect{x, y + 14, w, 1})
	}
	if m.a&grid.Strike != 0 {
		d.lines = append(d.lines, rect{x, y + 8, w, 1})
	}
	line := m.r >= 0x2500 && m.r < 0x2580
	switch {
	case m.r == 0:
		return
	case m.r == '╭':
		d.curves = append(d.curves, fmt.Sprintf("M%d %dv-5q0-4 4-4v1q-3 0-3 3v5z", x+4, y+16))
		return
	case m.r == '╮':
		d.curves = append(d.curves, fmt.Sprintf("M%d %dq5 0 5 4v5h-1v-5q0-3-4-3z", x, y+7))
		return
	case m.r == '╰':
		d.curves = append(d.curves, fmt.Sprintf("M%d %dv4q0 4 4 4v-1q-3 0-3-3v-4z", x+4, y))
		return
	case m.r == '╯':
		d.curves = append(d.curves, fmt.Sprintf("M%d %dv4q0 4-5 4v-1q4 0 4-3v-4z", x+5, y))
		return
	case m.r >= '╱' && m.r <= '╳':
		if m.r != '╲' {
			d.curves = append(d.curves, fmt.Sprintf("M%d %dh-.7l-7.3 14.6v1.4h.7l7.3-14.6z", x+8, y))
		}
		if m.r != '╱' {
			d.curves = append(d.curves, fmt.Sprintf("M%d %dh.7l7.3 14.6v1.4h-.7l-7.3-14.6z", x, y))
		}
		return
	case m.r >= 0x2800 && m.r <= 0x28ff:
		for i, p := range [8][2]int{{2, 2}, {2, 6}, {2, 10}, {6, 2}, {6, 6}, {6, 10}, {2, 14}, {6, 14}} {
			if (m.r-0x2800)>>i&1 != 0 {
				d.dots = append(d.dots, [2]int{x + p[0], y + p[1]})
			}
		}
		return
	case !line && (m.r < 0x2580 || m.r > 0x259f && m.r < 0x1cc00 || m.r > 0x1ceff && m.r < 0x1fb00 || m.r > 0x1fbff):
		a := m.a & (grid.Bold | grid.Italic)
		d.text[a] = append(d.text[a], glyph{x, y + 13, m.r})
		s.chars[m.r] = true
		return
	}
	// Lines and mosaics have to meet at the edges of their cells exactly.
	b, _ := font.Bits(m.r)
	for j, row := range b {
		for i := 0; i < w; i++ {
			if row>>(15-i)&1 == 0 {
				continue
			}
			n := i + 1
			for n < w && row>>(15-n)&1 != 0 {
				n++
			}
			if r := (rect{x + i, y + j, n - i, 1}); line {
				d.lines = append(d.lines, r)
			} else {
				d.solid = append(d.solid, r)
			}
			i = n
		}
	}
}

// near returns a function that rounds colours to a palette of 255, if there are
// more. What moves needs a shape for every shade it goes through, and most of
// those are too close to tell apart.
func (k Look) near(fs []*grid.Grid) func(col.C) col.C {
	count := map[uint32]int{}
	if len(fs) > 1 {
		for _, g := range fs {
			for i := range g.C {
				m := k.mark(g, i)
				for _, c := range [2]col.C{m.fg, m.bg} {
					if c.Ok() {
						r, g, b := c.RGB()
						count[uint32(r)<<16|uint32(g)<<8|uint32(b)]++
					}
				}
			}
		}
	}
	if len(count) <= 255 {
		return func(c col.C) col.C { return c }
	}
	pal, seen := palette(count, 255), map[col.C]col.C{0: 0}
	return func(c col.C) col.C {
		if v, ok := seen[c]; ok {
			return v
		}
		r, g, b := c.RGB()
		best, to := math.MaxInt, c
		for _, p := range pal {
			dr, dg, db := int(p.R)-int(r), int(p.G)-int(g), int(p.B)-int(b)
			if d := dr*dr*3 + dg*dg*5 + db*db*2; d < best {
				best, to = d, col.RGB(p.R, p.G, p.B)
			}
		}
		seen[c] = to
		return to
	}
}

// track returns the number of a colour animation, numbering new ones from 1.
func (s *svg) track(cs []col.C) ink {
	same := true
	b := make([]byte, 0, 4*len(cs))
	for _, c := range cs {
		same = same && c == cs[0]
		b = append(b, byte(c>>24), byte(c>>16), byte(c>>8), byte(c))
	}
	if same {
		return ink{c: cs[0]}
	}
	n, ok := s.seqs[string(b)]
	if !ok {
		s.tracks = append(s.tracks, append([]col.C(nil), cs...))
		n = len(s.tracks)
		s.seqs[string(b)] = n
	}
	return ink{track: n}
}

// merge joins rectangles that touch, first sideways, then downwards.
func merge(rs []rect) []rect {
	join := func(less func(a, b rect) bool, touch func(a, b rect) bool, grow func(a *rect, b rect)) {
		sort.Slice(rs, func(i, j int) bool { return less(rs[i], rs[j]) })
		o := rs[:0]
		for _, r := range rs {
			if n := len(o); n > 0 && touch(o[n-1], r) {
				grow(&o[n-1], r)
				continue
			}
			o = append(o, r)
		}
		rs = o
	}
	join(func(a, b rect) bool {
		if a.y != b.y {
			return a.y < b.y
		}
		if a.h != b.h {
			return a.h < b.h
		}
		return a.x < b.x
	}, func(a, b rect) bool { return a.y == b.y && a.h == b.h && a.x+a.w == b.x }, func(a *rect, b rect) { a.w += b.w })
	join(func(a, b rect) bool {
		if a.x != b.x {
			return a.x < b.x
		}
		if a.w != b.w {
			return a.w < b.w
		}
		return a.y < b.y
	}, func(a, b rect) bool { return a.x == b.x && a.w == b.w && a.y+a.h == b.y }, func(a *rect, b rect) { a.h += b.h })
	return rs
}

// pair writes two numbers as short as a path allows.
func pair(b []byte, x, y int) []byte {
	b = strconv.AppendInt(b, int64(x), 10)
	if y >= 0 {
		b = append(b, ' ')
	}
	return strconv.AppendInt(b, int64(y), 10)
}

// rects writes rectangles as one path. Wherever one could meet a neighbour of
// another colour it is made half a unit too large. Shapes that merely touch mix
// with the background along their common edge, which shows as a hairline.
func (s *svg) rects(b []byte, rs []rect, line bool) []byte {
	x, y := 0, 0
	for i, r := range merge(rs) {
		if i == 0 {
			b = append(b, 'M')
		} else {
			b = append(b, 'm')
		}
		w, h := strconv.Itoa(r.w), strconv.Itoa(r.h)
		if !line || (r.x+r.w-s.k.Pad)%CellW == 0 {
			w += ".5"
		}
		if !line || (r.y+r.h-s.k.Pad)%CellH == 0 {
			h += ".5"
		}
		b = append(pair(b, r.x-x, r.y-y), "h"+w+"v"+h+"h-"+w+"z"...)
		x, y = r.x, r.y
	}
	return b
}

func hex(c col.C) string {
	r, g, b := c.RGB()
	if r%17 == 0 && g%17 == 0 && b%17 == 0 {
		return fmt.Sprintf("#%x%x%x", r/17, g/17, b/17)
	}
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// write draws everything of one ink.
func (s *svg) write(b []byte, d *drawn, i ink) []byte {
	colour, class := ` color="`+hex(i.c)+`"`, ""
	if i.track > 0 {
		colour, class = "", "t"+strconv.Itoa(i.track)
	}
	tag := func(name, kind string) { // kind is a class: how to draw it
		b = append(append(b, '<'), name...)
		if k := strings.Trim(kind+" "+class, " "); k != "" {
			b = append(append(append(b, ` class="`...), k...), '"')
			s.used[kind] = true
		}
		b = append(b, colour...)
	}
	many, end := 0, ""
	for _, n := range []int{len(d.solid), len(d.lines), len(d.curves), len(d.dots)} {
		if n > 0 {
			many++
		}
	}
	if many+len(d.text) > 1 {
		tag("g", "")
		b = append(b, '>')
		colour, class, end = "", "", "</g>"
	}
	if len(d.solid) > 0 {
		tag("path", "b")
		b = append(b, ` d="`...)
		b = append(s.rects(b, d.solid, false), `"/>`...)
	}
	if len(d.lines) > 0 {
		tag("path", "")
		b = append(b, ` d="`...)
		b = append(s.rects(b, d.lines, true), `"/>`...)
	}
	if len(d.curves) > 0 {
		tag("path", "")
		b = append(b, ` d="`...)
		b = append(append(b, strings.Join(d.curves, "")...), `"/>`...)
	}
	if len(d.dots) > 0 {
		sort.Slice(d.dots, func(i, j int) bool {
			p, q := d.dots[i], d.dots[j]
			return p[1] < q[1] || p[1] == q[1] && p[0] < q[0]
		})
		tag("path", "d")
		b = append(b, ` d="`...)
		x, y := 0, 0
		for n, p := range d.dots {
			if n == 0 {
				b = append(b, 'M')
			} else {
				b = append(b, 'm')
			}
			b = append(pair(b, p[0]-x, p[1]-y), "h0"...)
			x, y = p[0], p[1]
		}
		b = append(b, `"/>`...)
	}
	for a := grid.Attr(0); a < 8; a++ {
		gs := d.text[a]
		if len(gs) == 0 {
			continue
		}
		at := ""
		if a&grid.Bold != 0 {
			at += ` font-weight="bold"`
		}
		if a&grid.Italic != 0 {
			at += ` font-style="italic"`
		}
		sort.Slice(gs, func(i, j int) bool {
			return gs[i].y < gs[j].y || gs[i].y == gs[j].y && gs[i].x < gs[j].x
		})
		rows := 1
		for n := range gs[1:] {
			if gs[n].y != gs[n+1].y {
				rows++
			}
		}
		line := func(gs []glyph) {
			tag("text", "")
			b = append(append(b, at...), ` x="`...)
			for n, g := range gs {
				if n > 0 {
					b = append(b, ' ')
				}
				b = strconv.AppendInt(b, int64(g.x), 10)
			}
			b = append(b, `" y="`...)
			for n, g := range gs {
				if n > 0 {
					if gs[0].y == gs[len(gs)-1].y {
						break
					}
					b = append(b, ' ')
				}
				b = strconv.AppendInt(b, int64(g.y), 10)
			}
			b = append(b, `">`...)
			for _, g := range gs {
				switch g.r {
				case '<':
					b = append(b, "&lt;"...)
				case '&':
					b = append(b, "&amp;"...)
				default:
					b = append(b, string(g.r)...)
				}
			}
			b = append(b, "</text>"...)
		}
		// Positions count in units of UTF-16, of which rare characters have two.
		// Those stand alone, so nobody has to agree on how to count.
		few := gs[:0:0]
		for _, g := range gs {
			if g.r > 0xffff {
				line([]glyph{g})
			} else {
				few = append(few, g)
			}
		}
		if gs = few; len(gs) == 0 {
			continue
		}
		if len(gs) < 6*rows {
			line(gs)
			continue
		}
		for n := 0; n < len(gs); {
			z := n
			for z < len(gs) && gs[z].y == gs[n].y {
				z++
			}
			line(gs[n:z])
			n = z
		}
	}
	return append(b, end...)
}

func (s *svg) inks(b []byte, m map[ink]*drawn) []byte {
	var is []ink
	for i := range m {
		is = append(is, i)
	}
	sort.Slice(is, func(i, j int) bool {
		return is[i].track < is[j].track || is[i].track == is[j].track && is[i].c < is[j].c
	})
	for _, i := range is {
		b = append(s.write(b, m[i], i), '\n')
	}
	return b
}

// key is a moment of a colour animation.
type key struct {
	at float64 // percent of the whole
	c  col.C
}

// keys picks the moments that matter. In between, colours blend in a straight
// line and stay within a hair of the real ones. Where neighbouring frames have
// little in common the colour jumps instead. The loop is closed: frame n is
// frame 0 again.
func keys(cs []col.C, at []float64, off float64) []key {
	n := len(cs)
	get := func(i int) [3]float64 {
		r, g, b := cs[i%n].RGB()
		return [3]float64{float64(r), float64(g), float64(b)}
	}
	var o []key
	add := func(i int, early float64) { o = append(o, key{at[i]/at[n]*100 - early, cs[i%n]}) }
	var split func(a, z int)
	split = func(a, z int) {
		p, q, worst, w := get(a), get(z), off, -1
		for i := a + 1; i < z; i++ {
			k, c := (at[i]-at[a])/(at[z]-at[a]), get(i)
			for j := range c {
				if e := math.Abs(p[j] + (q[j]-p[j])*k - c[j]); e > worst {
					worst, w = e, i
				}
			}
		}
		if w >= 0 {
			split(a, w)
			add(w, 0)
			split(w, z)
		}
	}
	from := 0
	for i := 0; i <= n; i++ {
		jump := i == n
		if !jump {
			p, q := get(i), get(i+1)
			for j := range p {
				jump = jump || math.Abs(p[j]-q[j]) > 56
			}
		}
		if !jump || from > i {
			continue
		}
		add(from, 0)
		if split(from, i); i > from {
			add(i, 0)
		}
		if i < n { // stay until the last moment
			o = append(o, key{at[i+1]/at[n]*100 - 0.01, cs[i]})
		}
		from = i + 1
	}
	return o
}

func num(v float64, digits int) string {
	s := strconv.FormatFloat(v, 'f', digits, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

func writeSVG(w *bufio.Writer, shot *Shot) error {
	k := shot.Look
	k.Scale = 1
	fs := shot.Frames
	W, H, n := shot.last().W, shot.last().H, len(fs)
	for _, g := range fs {
		if g.W != W || g.H != H {
			return fmt.Errorf("the frames differ in size")
		}
	}
	s := &svg{k: k, layers: map[span]*layer{}, chars: map[rune]bool{}, seqs: map[string]int{}, used: map[string]bool{}}
	at := make([]float64, n+1) // when each frame starts
	for i := range fs {
		at[i+1] = at[i] + shot.Delay[i]
	}
	poster := shot.poster()
	near := k.near(fs)
	ms, fgs, bgs := make([]mark, n), make([]col.C, n), make([]col.C, n)
	for p := 0; p < W*H; p++ {
		same, calm := true, true
		for i, g := range fs {
			m := k.mark(g, p)
			ms[i], fgs[i], bgs[i] = m, m.fg, m.bg
			same = same && m == ms[0]
			calm = calm && m.r == ms[0].r && m.a == ms[0].a && m.wide == ms[0].wide && m.bg.Ok() == ms[0].bg.Ok()
		}
		x, y := p%W, p/W
		if same || calm {
			s.put(s.at(span{}), x, y, ms[0], s.track(fgs), s.track(bgs))
			continue
		}
		for i := range ms {
			ms[i].fg, ms[i].bg = near(ms[i].fg), near(ms[i].bg)
		}
		// Start at a change, so that no stretch is cut in two by the loop's end.
		first := 0
		for i := range ms {
			if ms[i] != ms[(i+n-1)%n] {
				first = i
				break
			}
		}
		for i := 0; i < n; {
			m, j := ms[(first+i)%n], i+1
			for j < n && ms[(first+j)%n] == m {
				j++
			}
			if m != (mark{}) {
				s.put(s.at(span{(first + i) % n, j - i}), x, y, m, ink{c: m.fg}, ink{c: m.bg})
			}
			i = j
		}
	}

	pw, ph := k.Size(W, H)
	z := max(1, shot.Look.Scale)
	fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" fill="currentColor">`+"\n", pw, ph, pw*z, ph*z)
	if shot.Title != "" {
		fmt.Fprintf(w, "<title>%s</title>\n", html.EscapeString(shot.Title))
	}

	var css []byte
	add := func(f string, a ...any) { css = append(css, fmt.Sprintf(f, a...)...) }
	if len(s.chars) > 0 {
		var cs []rune
		for r := range s.chars {
			cs = append(cs, r)
		}
		f, err := font.MonoFont(cs)
		if err != nil {
			return err
		}
		add("@font-face{font-family:s;src:url(data:font/woff;base64,%s)}\n", base64.StdEncoding.EncodeToString(f))
		add("text{font-family:s,ui-monospace,Menlo,Consolas,\"DejaVu Sans Mono\",monospace;font-size:13.288px;text-rendering:geometricPrecision}\n")
	}
	total, off := num(at[n], 3), 3.0
	if k.Rough > 0 {
		off = float64(k.Rough)
	}
	for i, cs := range s.tracks {
		add(".t%d{color:%s;animation:t%d %ss linear infinite}@keyframes t%d{", i+1, hex(cs[poster]), i+1, total, i+1)
		ks := keys(cs, at, off)
		add("0%%,to{color:%s}", hex(cs[0]))
		for _, k := range ks[1 : len(ks)-1] {
			add("%s%%{color:%s}", num(k.at, 2), hex(k.c))
		}
		add("}\n")
	}
	var spans []span
	for p := range s.layers {
		if p.n > 0 {
			spans = append(spans, p)
		}
	}
	sort.Slice(spans, func(i, j int) bool {
		return spans[i].from < spans[j].from || spans[i].from == spans[j].from && spans[i].n < spans[j].n
	})
	class := map[span]string{}
	if len(spans) > 0 {
		add(".v{visibility:hidden;animation:%ss steps(1) infinite}.p{visibility:visible}\n", total)
		lens := map[string]int{}
		for i, p := range spans {
			end := at[min(p.from+p.n, n)] - at[p.from]
			if p.from+p.n > n {
				end += at[p.from+p.n-n]
			}
			l := num((end+0.001)/at[n]*100, 3) // a millisecond too long rather than a gap
			if lens[l] == 0 {
				lens[l] = len(lens) + 1
				add("@keyframes k%d{0%%{visibility:visible}%s%%{visibility:hidden}}", lens[l], l)
			}
			add(".v%d{animation-name:k%d;animation-delay:%ss}\n", i, lens[l], num(at[p.from]-at[n], 4))
			class[p] = "v v" + strconv.Itoa(i)
			if (poster-p.from+n)%n < p.n {
				class[p] += " p"
			}
		}
	}
	var body []byte
	for pass := 0; pass < 2; pass++ {
		for _, p := range append([]span{{}}, spans...) {
			l := s.layers[p]
			if l == nil {
				continue
			}
			m := l.under
			if pass == 1 {
				m = l.over
			}
			if len(m) == 0 {
				continue
			}
			if p.n == 0 {
				body = s.inks(body, m)
				continue
			}
			body = append(append(append(body, `<g class="`...), class[p]...), "\">\n"...)
			body = append(s.inks(body, m), "</g>\n"...)
		}
	}
	if s.used["b"] {
		add(".b{shape-rendering:crispEdges}\n")
	}
	if s.used["d"] {
		add(".d{fill:none;stroke:currentColor;stroke-width:2.7;stroke-linecap:round}\n")
	}
	if len(spans)+len(s.tracks) > 0 {
		add("@media(prefers-reduced-motion:reduce){*{animation:none!important}}\n")
	}
	if len(css) > 0 {
		w.WriteString("<style>\n")
		w.Write(css)
		w.WriteString("</style>\n")
	}

	if !k.Clear {
		fmt.Fprintf(w, `<rect width="100%%" height="100%%" rx="%d" fill="%s"/>`+"\n", k.Round, hex(k.BG))
	}
	w.Write(body)
	_, err := w.WriteString("</svg>\n")
	return err
}

// poster is the frame that stands for the whole: what to show where nothing may
// move. It is the last one that is not half empty.
func (s *Shot) poster() int {
	most, ink := 0, make([]int, len(s.Frames))
	for i, g := range s.Frames {
		for j := range g.C {
			if !g.C[j].Empty() {
				ink[i]++
			}
		}
		most = max(most, ink[i])
	}
	for i := len(ink) - 1; i > 0; i-- {
		if ink[i]*10 >= most*9 {
			return i
		}
	}
	return 0
}
