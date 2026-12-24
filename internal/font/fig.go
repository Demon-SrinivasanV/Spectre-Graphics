package font

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// FIGlet layout bits, as defined by the FIGfont 2 standard.
const (
	smEqual = 1 << iota
	smLowline
	smHierarchy
	smPair
	smBigX
	smHardblank
	smKern
	smSmush
)

const figRules = 63

// fig is a FIGlet or TOIlet font. Glyphs are parsed the first time they are used.
type fig struct {
	info   Info
	h      int
	base   int
	hard   rune
	mode   int
	rtl    bool
	latin1 bool
	src    []byte
	lines  []int32 // byte offset of every line, plus the end
	at     map[rune]int32
	g      map[rune]*figGlyph
	note   string
}

type figGlyph struct {
	w   int
	c   []grid.Cell
	ink bool
}

var deutsch = [...]rune{196, 214, 220, 228, 246, 252, 223}

// Unzip unpacks a FIGlet font that is stored as a zip archive, which FIGlet and
// TOIlet both allow. Other data is returned as it is.
func Unzip(b []byte) ([]byte, error) {
	if !bytes.HasPrefix(b, []byte("PK\x03\x04")) {
		return b, nil
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil || len(z.File) == 0 {
		return nil, errors.New("damaged zipped FIGlet font")
	}
	r, err := z.File[0].Open()
	if err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(r, 64<<20))
}

func parseFIG(b []byte) (*fig, error) {
	b, err := Unzip(b)
	if err != nil {
		return nil, err
	}
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	if len(b) < 8 || (string(b[:4]) != "flf2" && string(b[:4]) != "tlf2") {
		return nil, errors.New("not a FIGlet font (missing flf2a/tlf2a header)")
	}
	f := &fig{src: b, at: map[rune]int32{}, g: map[rune]*figGlyph{}, latin1: !utf8.Valid(b)}
	for p := 0; p < len(b); {
		f.lines = append(f.lines, int32(p))
		n := bytes.IndexByte(b[p:], '\n')
		if n < 0 {
			break
		}
		p += n + 1
	}
	f.lines = append(f.lines, int32(len(b)))
	head := f.line(0)
	if len(head) < 6 {
		return nil, errors.New("bad FIGlet header")
	}
	rest := head[5:]
	if f.latin1 {
		f.hard, rest = rune(rest[0]), rest[1:]
	} else {
		r, n := utf8.DecodeRune(rest)
		f.hard, rest = r, rest[n:]
	}
	var v []int
	for _, s := range strings.Fields(string(rest)) {
		n, err := strconv.Atoi(s)
		if err != nil {
			break
		}
		v = append(v, n)
	}
	if len(v) < 5 || v[0] < 1 || v[0] > 500 {
		return nil, errors.New("bad FIGlet header")
	}
	f.h, f.base = v[0], v[1]
	old, comments := v[3], v[4]
	switch {
	case len(v) > 6:
		f.mode = v[6] & 255 // neither kern nor smush set means full width
	case old == 0:
		f.mode = smKern
	case old > 0:
		f.mode = old&31 | smSmush
	}
	f.rtl = len(v) > 5 && v[5] == 1
	ln := 1 + comments
	if comments < 0 || comments > len(f.lines) || ln > len(f.lines)-1 {
		return nil, errors.New("FIGlet font ends inside its comments")
	}
	f.note = strings.ToValidUTF8(string(b[f.lines[min(1, ln)]:f.lines[ln]]), "?")
	n := len(f.lines) - 1
	for r := rune(32); r < 127 && ln+f.h <= n; r++ {
		f.at[r] = int32(ln)
		ln += f.h
	}
	for _, r := range deutsch {
		if ln+f.h > n || f.tagged(ln) {
			break
		}
		f.at[r] = int32(ln)
		ln += f.h
	}
	for ln+f.h < n {
		t := strings.Fields(string(f.line(ln)))
		if len(t) == 0 {
			ln++
			continue
		}
		c, err := strconv.ParseInt(t[0], 0, 64)
		if err != nil {
			ln++
			continue
		}
		if c >= 0 && c <= 0x10ffff {
			if _, dup := f.at[rune(c)]; !dup || c > 126 {
				f.at[rune(c)] = int32(ln + 1)
			}
		}
		ln += 1 + f.h
	}
	if len(f.at) == 0 {
		return nil, errors.New("FIGlet font has no characters")
	}
	f.info = Info{Kind: FIG, Height: f.h}
	return f, nil
}

// tagged reports whether a line starts a code-tagged character, which happens
// when a font leaves out the seven German letters.
func (f *fig) tagged(ln int) bool {
	t := strings.Fields(string(f.line(ln)))
	if len(t) < 2 {
		return false
	}
	_, err := strconv.ParseInt(t[0], 0, 64)
	return err == nil
}

func (f *fig) line(i int) []byte {
	b := f.src[f.lines[i]:f.lines[i+1]]
	return bytes.TrimRight(b, "\r\n")
}

func (f *fig) glyph(r rune) *figGlyph {
	if g, ok := f.g[r]; ok {
		return g
	}
	at, ok := f.at[r]
	if !ok {
		return nil
	}
	rows := make([][]grid.Cell, f.h)
	w := 0
	for i := range rows {
		rows[i] = f.cells(f.line(int(at) + i))
		w = max(w, len(rows[i]))
	}
	g := &figGlyph{w: w, c: make([]grid.Cell, w*f.h)}
	for y, row := range rows {
		copy(g.c[y*w:], row)
		for x := range g.c[y*w : (y+1)*w] {
			c := &g.c[y*w+x]
			if c.R == 0 {
				c.R = ' '
			}
			if c.R != ' ' && c.R != f.hard || c.BG.Ok() {
				g.ink = true
			}
		}
	}
	f.g[r] = g
	return g
}

// cells decodes one glyph line: endmarks come off, colour codes are applied.
func (f *fig) cells(b []byte) []grid.Cell {
	var rs []rune
	if f.latin1 {
		rs = make([]rune, len(b))
		for i, c := range b {
			rs[i] = rune(c)
		}
	} else {
		rs = []rune(string(b))
	}
	n := len(rs)
	for n > 0 && (rs[n-1] == ' ' || rs[n-1] == '\t') {
		n--
	}
	if n > 0 {
		for e := rs[n-1]; n > 0 && rs[n-1] == e; n-- {
		}
	}
	rs = rs[:n]
	out := make([]grid.Cell, 0, n)
	var pen grid.Cell
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if r == 0x1b && i+1 < len(rs) && rs[i+1] == '[' {
			j := i + 2
			for j < len(rs) && (rs[j] < 0x40 || rs[j] > 0x7e) {
				j++
			}
			if j < len(rs) && rs[j] == 'm' {
				ApplySGR(&pen, string(rs[i+2:j]))
			}
			i = j
			continue
		}
		c := pen
		c.R = r
		if r == f.hard && r != 0 { // often a control character such as DEL
			out = append(out, c)
			continue
		}
		switch grid.RuneWidth(r) {
		case 0:
			continue
		case 2:
			w := pen
			w.R = grid.Wide
			out = append(out, c, w)
			continue
		}
		out = append(out, c)
	}
	return out
}

// ApplySGR updates a cell's colours and attributes from the parameters of an
// ESC[…m sequence.
func ApplySGR(c *grid.Cell, s string) {
	p := strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == ':' })
	if len(p) == 0 {
		p = []string{"0"}
	}
	num := func(i int) int {
		if i < len(p) {
			n, _ := strconv.Atoi(p[i])
			return n
		}
		return 0
	}
	for i := 0; i < len(p); i++ {
		switch n := num(i); {
		case n == 0:
			c.FG, c.BG, c.A = 0, 0, 0
		case n == 1:
			c.A |= grid.Bold
		case n == 2:
			c.A |= grid.Dim
		case n == 3:
			c.A |= grid.Italic
		case n == 4:
			c.A |= grid.Underline
		case n == 5 || n == 6:
			c.A |= grid.Blink
		case n == 7:
			c.A |= grid.Reverse
		case n == 9:
			c.A |= grid.Strike
		case n == 22:
			c.A &^= grid.Bold | grid.Dim
		case n >= 23 && n <= 29:
			c.A &^= [...]grid.Attr{grid.Italic, grid.Underline, grid.Blink, 0, grid.Reverse, 0, grid.Strike}[n-23]
		case n >= 30 && n < 38:
			c.FG = col.ANSI16[n-30]
		case n >= 40 && n < 48:
			c.BG = col.ANSI16[n-40]
		case n >= 90 && n < 98:
			c.FG = col.ANSI16[n-82]
		case n >= 100 && n < 108:
			c.BG = col.ANSI16[n-92]
		case n == 39:
			c.FG = 0
		case n == 49:
			c.BG = 0
		case n == 38 || n == 48:
			var v col.C
			if num(i+1) == 5 {
				v = col.Xterm(uint8(num(i + 2)))
				i += 2
			} else if num(i+1) == 2 {
				v = col.RGB(uint8(num(i+2)), uint8(num(i+3)), uint8(num(i+4)))
				i += 4
			}
			if n == 38 {
				c.FG = v
			} else {
				c.BG = v
			}
		}
	}
}

func (f *fig) Info() *Info { return &f.info }

func (f *fig) Has(r rune) bool {
	g := f.glyph(r)
	return g != nil && (g.ink || r == ' ')
}

// smush merges two touching characters under the FIGlet rules; 0 means they
// may not overlap.
func (f *fig) smush(l, r rune, mode, pw, cw int) rune {
	if l == ' ' {
		return r
	}
	if r == ' ' {
		return l
	}
	if pw < 2 || cw < 2 || mode&smSmush == 0 {
		return 0
	}
	if mode&figRules == 0 { // universal smushing: the later letter wins
		if l == f.hard {
			return r
		}
		if r == f.hard || f.rtl {
			return l
		}
		return r
	}
	if mode&smHardblank != 0 && l == f.hard && r == f.hard {
		return l
	}
	if l == f.hard || r == f.hard {
		return 0
	}
	if mode&smEqual != 0 && l == r {
		return l
	}
	if mode&smLowline != 0 {
		if l == '_' && strings.ContainsRune(`|/\[]{}()<>`, r) {
			return r
		}
		if r == '_' && strings.ContainsRune(`|/\[]{}()<>`, l) {
			return l
		}
	}
	if mode&smHierarchy != 0 {
		a, b := figClass(l), figClass(r)
		if a > 0 && b > 0 && a != b {
			if a > b {
				return l
			}
			return r
		}
	}
	if mode&smPair != 0 {
		switch string(l) + string(r) {
		case "[]", "][", "{}", "}{", "()", ")(":
			return '|'
		}
	}
	if mode&smBigX != 0 {
		switch string(l) + string(r) {
		case `/\`:
			return '|'
		case `\/`:
			return 'Y'
		case "><":
			return 'X'
		}
	}
	return 0
}

func figClass(r rune) int {
	switch r {
	case '|':
		return 1
	case '/', '\\':
		return 2
	case '[', ']':
		return 3
	case '{', '}':
		return 4
	case '(', ')':
		return 5
	case '<', '>':
		return 6
	}
	return 0
}

// Line sets text the way figlet does, but remembers which letter drew each cell.
func (f *fig) Line(ls []Letter, o *Opts) *grid.Grid {
	mode := f.mode
	if o.Smush >= 0 {
		mode = o.Smush
	}
	rows := make([][]grid.Cell, f.h)
	n, pw := 0, 0
	add := func(l Letter) {
		g := f.glyph(l.R)
		if g == nil {
			return
		}
		amt := 0
		if mode&(smSmush|smKern) != 0 {
			amt = g.w
			for y := 0; y < f.h; y++ {
				gr := g.c[y*g.w : (y+1)*g.w]
				e := n - 1
				for e > 0 && rows[y][e].R == ' ' {
					e--
				}
				var c1, c2 rune
				if e >= 0 {
					c1 = rows[y][e].R
				} else {
					e = 0
				}
				s := 0
				for s < g.w && gr[s].R == ' ' {
					s++
				}
				if s < g.w {
					c2 = gr[s].R
				}
				a := s + n - 1 - e
				if n == 0 {
					a = s - 1
				}
				if c1 == 0 || c1 == ' ' {
					a++
				} else if c2 != 0 && f.smush(c1, c2, mode, pw, g.w) != 0 {
					a++
				}
				amt = min(amt, a)
			}
		}
		amt -= o.Gap
		if n == 0 {
			amt = min(amt, g.w)
			if amt < 0 {
				amt = 0
			}
		}
		for y := 0; y < f.h; y++ {
			gr := g.c[y*g.w : (y+1)*g.w]
			for amt < 0 && len(rows[y]) < n-amt {
				rows[y] = append(rows[y], grid.Cell{R: ' '})
			}
			for k := 0; k < amt && k < g.w; k++ {
				x := n - amt + k
				if x < 0 {
					continue
				}
				if x >= len(rows[y]) {
					break
				}
				d := &rows[y][x]
				m := f.smush(d.R, gr[k].R, mode, pw, g.w)
				if m == 0 { // forced overlap from a negative gap
					m = gr[k].R
				}
				if gr[k].R != ' ' && (m == gr[k].R || m != d.R) || d.R == ' ' {
					c := gr[k]
					c.R, c.L, c.W = m, l.L, l.W
					*d = c
				}
			}
			for k := max(amt, 0); k < g.w; k++ {
				c := gr[k]
				c.L, c.W = l.L, l.W
				rows[y] = append(rows[y], c)
			}
		}
		n = len(rows[0])
		pw = g.w
	}
	if f.rtl {
		for i := len(ls) - 1; i >= 0; i-- {
			add(ls[i])
		}
	} else {
		for _, l := range ls {
			add(l)
		}
	}
	g := grid.New(n, f.h)
	for y, row := range rows {
		copy(g.Row(y), row)
	}
	for i := range g.C {
		if r := g.C[i].R; r == ' ' || r == f.hard {
			g.C[i].R = 0
		}
	}
	return finishText(g, o)
}
