package pix

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// Sauce is the record ANSI artists append to their files: who, when, how wide.
type Sauce struct {
	Title, Author, Group, Date, Font string
	Notes                            []string
	W, H                             int
	Ice                              bool // bright backgrounds instead of blinking
	Movie                            bool // meant to be watched, not just looked at
	kind, sub                        byte
}

// ReadSauce finds the record and returns it with the file's real contents.
func ReadSauce(b []byte) ([]byte, *Sauce) {
	n := len(b) - 128
	if n < 0 || string(b[n:n+5]) != "SAUCE" {
		return b, nil
	}
	r, le := b[n:], binary.LittleEndian
	text := func(p []byte) string {
		if i := bytes.IndexByte(p, 0); i >= 0 {
			p = p[:i]
		}
		var s strings.Builder
		for _, c := range p {
			s.WriteRune(font.CP437[c])
		}
		return strings.TrimSpace(grid.Clean(s.String()))
	}
	s := &Sauce{Title: text(r[7:42]), Author: text(r[42:62]), Group: text(r[62:82]), Date: text(r[82:90]), Font: text(r[106:128]), kind: r[94], sub: r[95]}
	if s.kind == 1 && s.sub <= 2 || s.kind == 6 {
		s.W, s.H = int(le.Uint16(r[96:])), int(le.Uint16(r[98:]))
	}
	if s.kind == 5 {
		s.W = int(s.sub) * 2
	}
	s.Ice = r[105]&1 != 0
	s.Movie = s.kind == 1 && s.sub == 2
	body := b[:n]
	if c := int(r[104]); c > 0 && n-c*64-5 >= 0 && string(b[n-c*64-5:n-c*64]) == "COMNT" {
		for i := 0; i < c; i++ {
			s.Notes = append(s.Notes, text(b[n-(c-i)*64:n-(c-i-1)*64]))
		}
		body = b[:n-c*64-5]
	}
	return bytes.TrimSuffix(body, []byte{0x1a}), s
}

// AddSauce appends a record describing an 80-column style text file.
func AddSauce(b []byte, title, author string, w, h int) []byte {
	n := len(b)
	b = append(b, 0x1a)
	r := make([]byte, 128)
	copy(r, "SAUCE00")
	field := func(at, size int, s string) {
		for i := 0; i < size; i++ {
			r[at+i] = ' '
		}
		for i, c := range []rune(s) {
			if i < size {
				r[at+i] = grid.ToASCII(c)
			}
		}
	}
	field(7, 35, title)
	field(42, 20, author)
	field(62, 20, "")
	field(82, 8, "")
	le := binary.LittleEndian
	le.PutUint32(r[90:], uint32(n))
	r[94], r[95] = 1, 1
	le.PutUint16(r[96:], uint16(w))
	le.PutUint16(r[98:], uint16(h))
	r[105] = 1 // backgrounds may be bright
	return append(b, r...)
}

// Reel replays a text-mode file the way a terminal would draw it.
type Reel struct {
	G       *grid.Grid // everything drawn so far
	Sauce   *Sauce
	Rows    int  // a screen this tall that scrolls; 0 = the page just grows
	Colours bool // the file sets colours
	Marks   []Mark

	b          []byte
	pos        int
	utf        bool
	ice        bool
	x, y       int
	sx, sy     int
	fg, bg     int // 0-7
	bold       bool
	blink, rev bool
	attr       grid.Attr
	fgc, bgc   col.C // colours beyond the basic ones

	main           *grid.Grid // the normal screen, while a program uses the other one
	mx, my         int
	top, bot       int // the rows that scroll, bot counted from the end
	nowrap         bool
	fits           bool // the page is as wide as its longest line
	lines0, lines1 bool // which of the two character sets draws lines
	second         bool // whether the second one is in use
	last           rune
}

// Mark says that by byte At, Secs seconds should have passed (recordings only).
type Mark struct {
	At   int
	Secs float64
}

// maxCells limits how large a page may grow.
const maxCells = 3 << 20

// NewReel prepares a file for playing. The name's extension settles formats
// that cannot be told from their contents. width 0 means the file's own width.
func NewReel(b []byte, name string, width int) (*Reel, error) {
	body, s := ReadSauce(b)
	ext := strings.ToLower(filepath.Ext(name))
	if s == nil && ext != ".bin" {
		body = grid.UTF8(body)
	}
	r := &Reel{Sauce: s, b: body, fg: 7}
	if s != nil {
		r.ice = s.Ice
		if width <= 0 {
			width = s.W
		}
		if s.Movie {
			r.Rows = 25
		}
	}
	done := func(g *grid.Grid, err error) (*Reel, error) {
		r.G, r.b, r.Colours = g, nil, true
		return r, err
	}
	switch {
	case bytes.HasPrefix(body, []byte("XBIN\x1a")):
		return done(readXBin(body))
	case len(body) > 9 && string(body[1:9]) == "TUNDRA24":
		return done(readTundra(body[9:], width))
	case ext == ".bin" || s != nil && s.kind == 5:
		if width <= 0 {
			width = 160
		}
		return done(readBin(body, width, font.VGA, true))
	case ext == ".adf" && len(body) > 4289:
		var pal [16]col.C
		for i := range pal {
			p := body[1+[16]int{0, 1, 2, 3, 4, 5, 20, 7, 56, 57, 58, 59, 60, 61, 62, 63}[i]*3:]
			pal[i] = col.RGB(p[0]<<2|p[0]>>4, p[1]<<2|p[1]>>4, p[2]<<2|p[2]>>4)
		}
		return done(readBin(body[4289:], 80, pal, true))
	case ext == ".cast" || bytes.HasPrefix(body, []byte(`{"version":`)) || bytes.HasPrefix(body, []byte(`{"version": `)):
		w, h, err := r.readCast(body)
		if err != nil {
			return nil, err
		}
		width, r.Rows, r.utf = w, h, true
	case ext == ".pcb" || bytes.Contains(body, []byte("@X0")) && !bytes.Contains(body, []byte("\x1b[")):
		r.b = fromPCB(body)
	}
	if i := bytes.IndexByte(r.b, 0x1a); i >= 0 && !r.utf { // end of file, to DOS
		r.b = r.b[:i]
	}
	if !r.utf {
		r.utf = utf8.Valid(r.b) && bytes.IndexFunc(r.b, func(c rune) bool { return c > 126 }) >= 0
	}
	if width <= 0 {
		width = 80
		if !bytes.Contains(r.b, []byte{0x1b}) || r.utf { // plain text: as wide as its longest line
			width, r.fits = 1, true
			for _, l := range strings.Split(string(r.b), "\n") {
				n := 0
				if r.utf {
					n = grid.StringWidth(stripCodes(strings.TrimRight(l, "\r")))
				} else {
					n = len(strings.TrimRight(l, "\r"))
				}
				width = max(width, n+strings.Count(l, "\t")*7)
			}
		}
	}
	r.G = grid.New(min(width, 2000), max(1, min(r.Rows, 500)))
	return r, nil
}

// OpenPage draws a whole file at once.
func OpenPage(b []byte, name string, width int) (*Reel, error) {
	r, err := NewReel(b, name, width)
	if err != nil {
		return nil, err
	}
	r.Rows = 0
	for r.Step(1 << 16) {
	}
	if r.b != nil {
		h := r.G.H
		for h > 1 {
			row := r.G.Row(h - 1)
			blank := true
			for i := range row {
				blank = blank && row[i].Empty()
			}
			if !blank {
				break
			}
			h--
		}
		r.G = r.G.Sub(0, 0, r.G.W, h)
	}
	return r, nil
}

// Len is the number of bytes to play and Pos how many have been played.
func (r *Reel) Len() int { return len(r.b) }

// Pos is how many bytes have been played.
func (r *Reel) Pos() int { return r.pos }

func stripCodes(s string) string {
	if !strings.Contains(s, "\x1b") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			for i += 2; i < len(s) && (s[i] < 0x40 || s[i] > 0x7e); i++ {
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// Step plays the next n bytes and reports whether any are left.
func (r *Reel) Step(n int) bool {
	end := min(len(r.b), r.pos+n)
	for r.pos < end {
		c := r.b[r.pos]
		switch {
		case c == 0x1b:
			r.escape()
			continue
		case c == '\r':
			r.x = 0
		case c == '\n':
			r.down()
			if r.Marks == nil { // recordings send CR LF; files may use LF alone
				r.x = 0
			}
		case c == '\t':
			r.x = min(r.G.W-1, r.x/8*8+8)
		case c == 8:
			r.x = max(0, r.x-1)
		case c == 7:
		case r.utf && (c == 0x0e || c == 0x0f):
			r.second = c == 0x0e
		case r.utf:
			v, k := utf8.DecodeRune(r.b[r.pos:])
			r.pos += k
			if v >= 32 {
				r.put(v)
			}
			continue
		default:
			r.put(font.CP437[c])
		}
		r.pos++
	}
	return r.pos < len(r.b)
}

func (r *Reel) down() {
	switch end := r.G.H - 1 - r.bot; {
	case r.Rows > 0 && r.y == end:
		r.roll(r.top, end, 1)
	case r.Rows == 0 || r.y < r.G.H-1:
		r.y++
	}
}

// roll moves the rows from top to end up by n, or down when n is negative.
func (r *Reel) roll(top, end, n int) {
	if top > end || top < 0 || end >= r.G.H {
		return
	}
	w := r.G.W
	a := r.G.C[top*w : (end+1)*w]
	k := min(max(n, -n), end-top+1) * w
	from, to := len(a)-k, len(a)
	if n > 0 {
		copy(a, a[k:])
	} else {
		copy(a[k:], a)
		from, to = 0, k
	}
	for i := from; i < to; i++ {
		a[i] = r.blank()
	}
}

// other switches between the normal screen and the one full-screen programs use.
func (r *Reel) other(on bool) {
	switch {
	case on && r.main == nil:
		r.main, r.mx, r.my = r.G, r.x, r.y
		r.G = grid.New(r.G.W, r.G.H)
	case !on && r.main != nil:
		r.G, r.x, r.y, r.main = r.main, r.mx, r.my, nil
	}
	r.top, r.bot = 0, 0
}

// decLines are the line characters terminals draw for ` to ~ on request.
var decLines = []rune("◆▒␉␌␍␊°±␤␋┘┐┌└┼⎺⎻─⎼⎽├┤┴┬│≤≥π≠£·")

func (r *Reel) grow(y int) bool {
	if r.Rows > 0 {
		return y < r.G.H
	}
	if (y+1)*r.G.W > maxCells {
		return false
	}
	for r.G.H <= y {
		r.G.C = append(r.G.C, make([]grid.Cell, r.G.W)...)
		r.G.H++
	}
	return true
}

func (r *Reel) put(v rune) {
	if r.utf && v >= '`' && v <= '~' && (r.second && r.lines1 || !r.second && r.lines0) {
		v = decLines[v-'`']
	}
	w := grid.RuneWidth(v)
	if w == 0 {
		return
	}
	r.last = v
	if r.nowrap && r.x+w > r.G.W {
		r.x = max(0, r.G.W-w)
	}
	if r.x+w > r.G.W {
		r.x = 0
		r.down()
	}
	if r.grow(r.y) && r.x+w <= r.G.W {
		c := grid.Cell{R: v, FG: r.fgc, BG: r.bgc, A: r.attr}
		if !c.FG.Ok() && (r.fg != 7 || r.bold) {
			c.FG = font.VGA[vga(r.fg)|map[bool]int{true: 8}[r.bold]]
		}
		if !c.BG.Ok() && (r.bg != 0 || r.blink && r.ice) {
			c.BG = font.VGA[vga(r.bg)|map[bool]int{true: 8}[r.blink && r.ice]]
		}
		if r.blink && !r.ice {
			c.A |= grid.Blink
		}
		if r.rev {
			if !c.FG.Ok() {
				c.FG = font.VGA[7]
			}
			if !c.BG.Ok() {
				c.BG = font.VGA[0]
			}
			c.FG, c.BG = c.BG, c.FG
		}
		r.G.C[r.y*r.G.W+r.x] = c
		if w == 2 {
			r.G.C[r.y*r.G.W+r.x+1] = grid.Cell{R: grid.Wide, BG: c.BG}
		}
	}
	r.x += w
	if !r.utf && !r.fits && r.x >= r.G.W { // DOS wrapped at once
		r.x = 0
		r.down()
	}
}

// blank is a cell that was wiped. Terminals leave the colour there that is set for behind
// the letters.
func (r *Reel) blank() (c grid.Cell) {
	if r.utf {
		if c.BG = r.bgc; !c.BG.Ok() && r.bg != 0 {
			c.BG = font.VGA[vga(r.bg)]
		}
	}
	return c
}

// vga turns ANSI colour order into PC attribute order.
func vga(i int) int { return i&2 | i>>2&1 | i&1<<2 }

func (r *Reel) escape() {
	b := r.b[r.pos:]
	if len(b) < 2 {
		r.pos = len(r.b)
		return
	}
	switch b[1] {
	case '[':
	case ']', 'P', '_', '^', 'X': // strings meant for the terminal itself: skip them
		for i := 2; i < len(b); i++ {
			if b[i] == 7 || b[i] == 0x1b {
				r.pos += i + 1
				if b[i] == 0x1b && i+1 < len(b) {
					r.pos++
				}
				return
			}
		}
		r.pos = len(r.b)
		return
	case '7':
		r.sx, r.sy = r.x, r.y
		r.pos += 2
		return
	case '8':
		r.x, r.y = r.sx, r.sy
		r.pos += 2
		return
	case '(', ')':
		if len(b) > 2 {
			if b[1] == '(' {
				r.lines0 = b[2] == '0'
			} else {
				r.lines1 = b[2] == '0'
			}
		}
		r.pos += 3
		return
	case 'D', 'E':
		if b[1] == 'E' {
			r.x = 0
		}
		r.down()
		r.pos += 2
		return
	case 'M': // one row up, scrolling at the top
		if r.y == r.top && r.Rows > 0 {
			r.roll(r.top, r.G.H-1-r.bot, -1)
		} else {
			r.y = max(0, r.y-1)
		}
		r.pos += 2
		return
	case 'c':
		for i := range r.G.C {
			r.G.C[i] = grid.Cell{}
		}
		r.x, r.y, r.top, r.bot, r.lines0, r.lines1, r.second = 0, 0, 0, 0, false, false, false
		r.sgr(nil)
		r.pos += 2
		return
	default:
		r.pos += 2
		return
	}
	i := 2
	for i < len(b) && (b[i] < 0x40 || b[i] > 0x7e) {
		i++
	}
	if i >= len(b) {
		r.pos = len(r.b)
		return
	}
	r.pos += i + 1
	arg := string(b[2:i])
	private := strings.HasPrefix(arg, "?")
	var p []int
	for _, s := range strings.FieldsFunc(strings.TrimLeft(arg, "?>=<"), func(c rune) bool { return c == ':' }) {
		for _, t := range strings.Split(s, ";") {
			n, _ := strconv.Atoi(strings.TrimSpace(t))
			p = append(p, max(0, min(n, 1<<16)))
		}
	}
	num := func(i, def int) int {
		if i < len(p) && p[i] > 0 {
			return p[i]
		}
		return def
	}
	g := r.G
	wipe := func(from, to int) {
		c := r.blank()
		if c.BG.Ok() {
			r.grow(r.y)
		}
		for i := max(0, from); i < min(to, len(g.C)); i++ {
			g.C[i] = c
		}
	}
	floor := 1 << 20
	if r.Rows > 0 {
		floor = g.H - 1
	}
	switch b[i] {
	case 'A':
		r.y = max(0, r.y-num(0, 1))
	case 'B', 'e':
		r.y = min(floor, r.y+num(0, 1))
	case 'C', 'a':
		r.x = min(g.W-1, r.x+num(0, 1))
	case 'D':
		r.x = max(0, min(r.x, g.W-1)-num(0, 1))
	case 'E':
		r.x, r.y = 0, min(floor, r.y+num(0, 1))
	case 'F':
		r.x, r.y = 0, max(0, r.y-num(0, 1))
	case 'G', '`':
		r.x = min(g.W, num(0, 1)) - 1
	case 'd':
		r.y = min(floor, num(0, 1)-1)
	case 'H', 'f':
		r.y, r.x = min(floor, num(0, 1)-1), min(g.W, num(1, 1))-1
	case 'J':
		at := r.y*g.W + r.x
		switch num(0, 0) {
		case 0:
			wipe(at, len(g.C))
		case 1:
			wipe(0, at+1)
		default:
			wipe(0, len(g.C))
			if !r.utf {
				r.x, r.y = 0, 0
			}
		}
	case 'K':
		at := r.y * g.W
		switch num(0, 0) {
		case 0:
			wipe(at+r.x, at+g.W)
		case 1:
			wipe(at, at+r.x+1)
		default:
			wipe(at, at+g.W)
		}
	case 'X':
		wipe(r.y*g.W+r.x, min(r.y*g.W+r.x+num(0, 1), (r.y+1)*g.W))
	case 'L', 'M', '@', 'P': // insert or delete lines or characters
		if r.y >= g.H {
			break
		}
		n := num(0, 1)
		if b[i] == 'L' || b[i] == 'M' {
			if b[i] == 'L' {
				n = -n
			}
			if end := g.H - 1 - r.bot; r.y >= r.top && r.y <= end {
				r.roll(r.y, end, n)
			}
			break
		}
		a := g.Row(r.y)[min(r.x, g.W):]
		n = min(n, len(a))
		if b[i] == '@' {
			copy(a[n:], a)
			wipe(r.y*g.W+r.x, r.y*g.W+r.x+n)
		} else {
			copy(a, a[n:])
			wipe((r.y+1)*g.W-n, (r.y+1)*g.W)
		}
	case 's':
		r.sx, r.sy = r.x, r.y
	case 'u':
		r.x, r.y = r.sx, r.sy
	case 'h', 'l':
		for _, v := range p {
			switch on := b[i] == 'h'; {
			case !private:
			case v == 33:
				r.ice = on
			case v == 7 && r.utf:
				r.nowrap = !on
			case (v == 47 || v == 1047 || v == 1049) && r.Rows > 0:
				r.other(on)
			}
		}
	case 'r':
		if r.Rows > 0 && !private {
			top, end := num(0, 1)-1, min(g.H, num(1, g.H))-1
			if top < end {
				r.top, r.bot = top, g.H-1-end
				r.x, r.y = 0, 0
			}
		}
	case 'S', 'T':
		if n := num(0, 1); r.Rows > 0 {
			if b[i] == 'T' {
				n = -n
			}
			r.roll(r.top, g.H-1-r.bot, n)
		}
	case 'b':
		if r.utf && r.last != 0 {
			for n := min(num(0, 1), g.W*g.H); n > 0; n-- {
				r.put(r.last)
			}
		}
	case 't': // PabloDraw's 24-bit colours
		if len(p) >= 4 {
			c := col.RGB(uint8(p[1]), uint8(p[2]), uint8(p[3]))
			if p[0] == 1 {
				r.fgc = c
			} else if p[0] == 0 {
				r.bgc = c
			}
			r.Colours = true
		}
	case 'm':
		r.sgr(p)
	}
}

func (r *Reel) sgr(p []int) {
	if len(p) == 0 {
		p = []int{0}
	}
	for i := 0; i < len(p); i++ {
		switch n := p[i]; {
		case n == 0:
			r.fg, r.bg, r.bold, r.blink, r.rev, r.attr, r.fgc, r.bgc = 7, 0, false, false, false, 0, 0, 0
		case n == 1:
			r.bold = true
			if r.utf {
				r.attr |= grid.Bold
			}
		case n == 2:
			r.attr |= grid.Dim
		case n == 3:
			r.attr |= grid.Italic
		case n == 4:
			r.attr |= grid.Underline
		case n == 5 || n == 6:
			r.blink = true
		case n == 7:
			r.rev = true
		case n == 9:
			r.attr |= grid.Strike
		case n == 21 || n == 22:
			r.bold = false
			r.attr &^= grid.Bold | grid.Dim
		case n == 23:
			r.attr &^= grid.Italic
		case n == 24:
			r.attr &^= grid.Underline
		case n == 25:
			r.blink = false
		case n == 27:
			r.rev = false
		case n == 29:
			r.attr &^= grid.Strike
		case n >= 30 && n <= 37:
			r.fg, r.fgc, r.Colours = n-30, 0, true
		case n == 39:
			r.fg, r.fgc = 7, 0
		case n >= 40 && n <= 47:
			r.bg, r.bgc, r.Colours = n-40, 0, true
		case n == 49:
			r.bg, r.bgc = 0, 0
		case n >= 90 && n <= 97:
			r.fgc, r.Colours = font.VGA[vga(n-90)|8], true
		case n >= 100 && n <= 107:
			r.bgc, r.Colours = font.VGA[vga(n-100)|8], true
		case (n == 38 || n == 48) && i+2 < len(p) && p[i+1] == 5:
			c := col.Xterm(uint8(p[i+2]))
			if n == 38 {
				r.fgc = c
			} else {
				r.bgc = c
			}
			i += 2
			r.Colours = true
		case (n == 38 || n == 48) && i+4 < len(p) && p[i+1] == 2:
			c := col.RGB(uint8(p[i+2]), uint8(p[i+3]), uint8(p[i+4]))
			if n == 38 {
				r.fgc = c
			} else {
				r.bgc = c
			}
			i += 4
			r.Colours = true
		}
	}
}

// readBin draws pairs of character and attribute bytes.
func readBin(b []byte, w int, pal [16]col.C, ice bool) (*grid.Grid, error) {
	if w <= 0 || w > 4000 || len(b) < 2 || len(b)/2 > maxCells {
		return nil, errShort
	}
	g := grid.New(w, (len(b)/2+w-1)/w)
	for i := 0; i+1 < len(b); i += 2 {
		a := b[i+1]
		c := grid.Cell{R: font.CP437[b[i]], FG: pal[a&15], BG: pal[a>>4]}
		if !ice {
			c.BG = pal[a>>4&7]
			if a&128 != 0 {
				c.A = grid.Blink
			}
		}
		g.C[i/2] = c
	}
	return g, nil
}

func readXBin(b []byte) (*grid.Grid, error) {
	if len(b) < 11 {
		return nil, errShort
	}
	le := binary.LittleEndian
	w, h, size, flags := int(le.Uint16(b[5:])), int(le.Uint16(b[7:])), int(b[9]), b[10]
	if w == 0 || h == 0 || w*h > maxCells {
		return nil, errors.New("bad size")
	}
	p := 11
	pal := font.VGA
	if flags&1 != 0 {
		if len(b) < p+48 {
			return nil, errShort
		}
		for i := range pal {
			q := b[p+i*3:]
			pal[i] = col.RGB(q[0]<<2|q[0]>>4&3, q[1]<<2|q[1]>>4&3, q[2]<<2|q[2]>>4&3)
		}
		p += 48
	}
	if flags&2 != 0 {
		p += size * 256
		if flags&16 != 0 {
			p += size * 256
		}
	}
	if p > len(b) {
		return nil, errShort
	}
	d := b[p:]
	if flags&4 != 0 { // run-length packed
		out := make([]byte, 0, w*h*2)
		for i := 0; i < len(d) && len(out) < w*h*2; {
			n, how := int(d[i]&63)+1, d[i]>>6
			i++
			var c, a byte
			if how&1 != 0 {
				if i >= len(d) {
					break
				}
				c = d[i]
				i++
			}
			if how&2 != 0 {
				if i >= len(d) {
					break
				}
				a = d[i]
				i++
			}
			for k := 0; k < n; k++ {
				if how&1 == 0 && i < len(d) {
					c = d[i]
					i++
				}
				if how&2 == 0 && i < len(d) {
					a = d[i]
					i++
				}
				out = append(out, c, a)
			}
		}
		d = out
	}
	if len(d) > w*h*2 {
		d = d[:w*h*2]
	}
	return readBin(d, w, pal, flags&8 != 0)
}

func readTundra(b []byte, w int) (*grid.Grid, error) {
	if w <= 0 {
		w = 80
	}
	r := &Reel{G: grid.New(min(w, 2000), 1), fg: 7}
	be := binary.BigEndian
	for i := 0; i < len(b); {
		switch c := b[i]; {
		case c == 1 && i+9 <= len(b):
			r.y, r.x = int(min(be.Uint32(b[i+1:]), 1<<20)), int(min(be.Uint32(b[i+5:]), 1<<16))
			i += 9
		case (c == 2 || c == 4) && i+6 <= len(b):
			v := col.RGB(b[i+3], b[i+4], b[i+5])
			if c == 2 {
				r.fgc = v
			} else {
				r.bgc = v
			}
			r.put(font.CP437[b[i+1]])
			i += 6
		case c == 6 && i+10 <= len(b):
			r.fgc, r.bgc = col.RGB(b[i+3], b[i+4], b[i+5]), col.RGB(b[i+7], b[i+8], b[i+9])
			r.put(font.CP437[b[i+1]])
			i += 10
		default:
			r.put(font.CP437[c])
			i++
		}
	}
	return r.G, nil
}

// fromPCB turns PCBoard's @X colour codes into escape codes.
func fromPCB(b []byte) []byte {
	hex := func(c byte) int { return strings.IndexByte("0123456789ABCDEF", bytes.ToUpper([]byte{c})[0]) }
	var out []byte
	for i := 0; i < len(b); i++ {
		if b[i] == '@' && i+3 < len(b) && (b[i+1] == 'X' || b[i+1] == 'x') && hex(b[i+2]) >= 0 && hex(b[i+3]) >= 0 {
			bg, f := hex(b[i+2]), hex(b[i+3])
			out = append(out, "\x1b[0"...)
			if f > 7 {
				out = append(out, ";1"...)
			}
			if bg > 7 {
				out = append(out, ";5"...)
			}
			out = append(out, ";3"...)
			out = strconv.AppendInt(out, int64(vga(f&7)), 10)
			out = append(out, ";4"...)
			out = strconv.AppendInt(out, int64(vga(bg&7)), 10)
			out = append(out, 'm')
			i += 3
			continue
		}
		if b[i] == '@' { // @CLS@, @PAUSE@ and friends
			if e := bytes.IndexByte(b[i+1:], '@'); e > 2 && e < 12 && len(bytes.Trim(b[i+1:i+1+e], "ABCDEFGHIJKLMNOPQRSTUVWXYZ:0123456789")) == 0 {
				i += e + 1
				continue
			}
		}
		out = append(out, b[i])
	}
	return out
}

// readCast unpacks an asciinema recording (versions 1 to 3).
func (r *Reel) readCast(b []byte) (w, h int, err error) {
	var head struct {
		Version       int
		Width, Height int
		Term          struct{ Cols, Rows int }
		Stdout        [][2]any
	}
	d := json.NewDecoder(bytes.NewReader(b))
	if err := d.Decode(&head); err != nil {
		return 0, 0, errors.New("not an asciinema recording")
	}
	w, h = max(head.Width, head.Term.Cols), max(head.Height, head.Term.Rows)
	if w <= 0 || h <= 0 || w > 1000 || h > 500 {
		w, h = 80, 24
	}
	r.b, r.Marks = nil, []Mark{}
	now := 0.0
	add := func(at float64, s string) {
		r.b = append(r.b, s...)
		r.Marks = append(r.Marks, Mark{len(r.b), at})
	}
	for _, e := range head.Stdout { // version 1
		at, _ := e[0].(float64)
		s, _ := e[1].(string)
		now += at
		add(now, s)
	}
	for {
		var e []any
		if d.Decode(&e) != nil {
			break
		}
		if len(e) < 3 {
			continue
		}
		at, _ := e[0].(float64)
		if head.Version >= 3 { // times count from the previous event
			now += at
		} else {
			now = at
		}
		if k, _ := e[1].(string); k == "o" {
			s, _ := e[2].(string)
			add(now, s)
		}
	}
	if len(r.Marks) == 0 {
		return 0, 0, errors.New("the recording is empty")
	}
	return w, h, nil
}
