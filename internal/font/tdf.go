package font

import (
	"errors"
	"strings"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// CP437 maps IBM PC character codes to Unicode.
var CP437 = [256]rune{}

func init() {
	const lo = " ☺☻♥♦♣♠•◘○◙♂♀♪♫☼►◄↕‼¶§▬↨↑↓→←∟↔▲▼"
	const hi = "⌂ÇüéâäàåçêëèïîìÄÅÉæÆôöòûùÿÖÜ¢£¥₧ƒáíóúñÑªº¿⌐¬½¼¡«»░▒▓│┤╡╢╖╕╣║╗╝╜╛┐└┴┬├─┼╞╟╚╔╩╦╠═╬╧╨╤╥╙╘╒╓╫╪┘┌█▄▌▐▀αßΓπΣσµτΦΘΩδ∞φε∩≡±≥≤⌠⌡÷≈°∙·√ⁿ²■ "
	i := 0
	for _, r := range lo {
		CP437[i] = r
		i++
	}
	for ; i < 127; i++ {
		CP437[i] = rune(i)
	}
	for _, r := range hi {
		CP437[i] = r
		i++
	}
}

// VGA is the text-mode palette in PC attribute order.
var VGA = [16]col.C{}

func init() {
	for i := range VGA {
		VGA[i] = col.ANSI16[[...]int{0, 4, 2, 6, 1, 5, 3, 7}[i&7]+i&8]
	}
}

const tdfMagic = "\x13TheDraw FONTS file\x1a"

// TheDraw font types.
const (
	tdfOutline = 0
	tdfBlock   = 1
	tdfColor   = 2
)

// RawTDF is a TheDraw font as stored: character codes and attributes, before
// they become cells. The archive builder works on this form.
type RawTDF struct {
	Name    string
	Type    int
	Spacing int
	Map     [94]uint8 // glyph number for '!'…'~', 0xff = none
	Glyphs  []RawGlyph
}

// RawGlyph is one w×h glyph; code 0 marks cells the font never touches.
type RawGlyph struct {
	W, H int
	Ch   []byte
	At   []byte
}

// ParseTDF reads every font in a TheDraw file; most files bundle several.
func ParseTDF(b []byte) ([]*RawTDF, error) {
	if len(b) < 20 || string(b[:20]) != tdfMagic {
		return nil, errors.New("not a TheDraw font file")
	}
	var out []*RawTDF
	p := 20
	for p+213 <= len(b) && b[p] == 0x55 && b[p+1] == 0xaa && b[p+2] == 0 && b[p+3] == 0xff {
		n := min(int(b[p+4]), 12)
		f := &RawTDF{Name: strings.TrimSpace(strings.TrimRight(string(b[p+5:p+5+n]), "\x00")), Type: int(b[p+21]), Spacing: int(b[p+22])}
		size := int(b[p+23]) | int(b[p+24])<<8
		tab, data := b[p+25:p+213], b[p+213:]
		if size < len(data) {
			data = data[:size]
		}
		seen := map[int]uint8{}
		for i := 0; i < 94; i++ {
			f.Map[i] = 0xff
			off := int(tab[2*i]) | int(tab[2*i+1])<<8
			if off == 0xffff || off+2 >= len(data) {
				continue
			}
			k, ok := seen[off]
			if !ok {
				k = uint8(len(f.Glyphs))
				seen[off] = k
				f.Glyphs = append(f.Glyphs, rawGlyph(data[off:], f.Type))
			}
			f.Map[i] = k
		}
		if len(f.Glyphs) > 0 {
			out = append(out, f)
		}
		p += 213 + size
	}
	if len(out) == 0 {
		return nil, errors.New("TheDraw file holds no usable fonts")
	}
	return out, nil
}

func rawGlyph(d []byte, typ int) RawGlyph {
	type cell struct {
		x, y int
		c, a byte
	}
	var cs []cell
	w, h := int(d[0]), int(d[1])
	x, y := 0, 0
	for i := 2; i < len(d) && d[i] != 0; i++ {
		c := d[i]
		if c == '\r' {
			x = 0
			y++
			continue
		}
		a := byte(7)
		if typ == tdfColor {
			if i++; i >= len(d) {
				break
			}
			a = d[i]
		}
		if x < 200 && y < 60 {
			cs = append(cs, cell{x, y, c, a})
			w, h = max(w, x+1), max(h, y+1)
		}
		x++
	}
	w, h = min(w, 200), min(h, 60)
	g := RawGlyph{W: w, H: h, Ch: make([]byte, w*h), At: make([]byte, w*h)}
	for _, c := range cs {
		g.Ch[c.y*w+c.x], g.At[c.y*w+c.x] = c.c, c.a
	}
	return g
}

// Pack stores the font with characters and attributes in separate planes,
// which compresses far better than the interleaved original.
func (f *RawTDF) Pack() []byte {
	b := []byte{byte(f.Type), byte(f.Spacing), byte(len(f.Glyphs))}
	b = append(b, f.Map[:]...)
	for _, g := range f.Glyphs {
		b = append(b, byte(g.W), byte(g.H))
	}
	for _, g := range f.Glyphs {
		b = append(b, g.Ch...)
	}
	if f.Type == tdfColor {
		for _, g := range f.Glyphs {
			b = append(b, g.At...)
		}
	}
	return b
}

func unpackTDF(b []byte) (*RawTDF, error) {
	bad := errors.New("damaged TheDraw entry")
	if len(b) < 97 {
		return nil, bad
	}
	f := &RawTDF{Type: int(b[0]), Spacing: int(b[1])}
	n := int(b[2])
	copy(f.Map[:], b[3:97])
	b = b[97:]
	if len(b) < 2*n {
		return nil, bad
	}
	total := 0
	for i := 0; i < n; i++ {
		g := RawGlyph{W: int(b[2*i]), H: int(b[2*i+1])}
		total += g.W * g.H
		f.Glyphs = append(f.Glyphs, g)
	}
	b = b[2*n:]
	if len(b) < total {
		return nil, bad
	}
	ch, at := b[:total], b[total:]
	for i := range f.Glyphs {
		g := &f.Glyphs[i]
		k := g.W * g.H
		g.Ch, ch = ch[:k], ch[k:]
		if len(at) >= k {
			g.At, at = at[:k], at[k:]
		}
	}
	return f, nil
}

// Outline fonts store abstract line codes A-Q; each of the 19 styles maps them
// to real characters. Styles 0-15 choose single or double lines for the outer
// horizontal (1), inner horizontal (2), left (4) and right (8) strokes.
var outlineSets = [19]string{
	"──││┌┐┌┐└┘└┘┤├", "═─││╒╕┌┐╘╛└┘╡├", "─═││┌┐╒╕└┘╘╛┤╞", "══││╒╕╒╕╘╛╘╛╡╞",
	"──║│╓┐┌╖└╜╙┘╢├", "═─║│╔╕┌╖╘╝╙┘╣├", "─═║│╓┐╒╗└╜╚╛╢╞", "══║│╔╕╒╗╘╝╚╛╣╞",
	"──│║┌╖╓┐╙┘└╜┤╟", "═─│║╒╗╓┐╚╛└╜╡╟", "─═│║┌╖╔╕╙┘╘╝┤╠", "══│║╒╗╔╕╚╛╘╝╡╠",
	"──║║╓╖╓╖╙╜╙╜╢╟", "═─║║╔╗╓╖╚╝╙╜╣╟", "─═║║╓╖╔╗╙╜╚╝╢╠", "══║║╔╗╔╗╚╝╚╝╣╠",
	"▄▄██▄▄▄▄██████", "▀▀██████▀▀▀▀██", "▀▄▐▌▐▌▄▄▀▀▐▌██",
}

type tdf struct {
	info  Info
	raw   *RawTDF
	space int
	g     map[int]*figGlyph
	h     int
}

func newTDF(r *RawTDF) *tdf {
	f := &tdf{raw: r, g: map[int]*figGlyph{}}
	sum := 0
	for _, g := range r.Glyphs {
		sum += g.W
		f.h = max(f.h, g.H)
	}
	f.space = max(2, sum/len(r.Glyphs)/2)
	f.info = Info{Name: r.Name, Kind: TDF, Height: f.h}
	return f
}

func (f *tdf) Info() *Info { return &f.info }

func (f *tdf) index(r rune) int {
	if r < '!' || r > '~' || f.raw.Map[r-'!'] == 0xff {
		return -1
	}
	return int(f.raw.Map[r-'!'])
}

func (f *tdf) Has(r rune) bool {
	if r == ' ' {
		return true
	}
	i := f.index(r)
	if i < 0 || i >= len(f.raw.Glyphs) {
		return false
	}
	g := &f.raw.Glyphs[i]
	for k, c := range g.Ch {
		if c > ' ' && c != 0xff || k < len(g.At) && g.At[k]&0x70 != 0 {
			return true
		}
	}
	return false
}

func (f *tdf) glyph(i, style int) *figGlyph {
	key := i<<8 | style
	if g, ok := f.g[key]; ok {
		return g
	}
	s := &f.raw.Glyphs[i]
	g := &figGlyph{w: s.W, c: make([]grid.Cell, s.W*f.h)}
	var set []rune
	if f.raw.Type == tdfOutline {
		set = []rune(outlineSets[style%len(outlineSets)])
	}
	for k, c := range s.Ch {
		if c == 0 {
			continue
		}
		d := &g.c[k]
		switch {
		case f.raw.Type == tdfOutline:
			if c >= 'A' && int(c-'A') < len(set) {
				d.R = set[c-'A']
			}
		case c == 0xff || f.raw.Type == tdfBlock && c == '&':
		case c < 32 && strings.IndexByte("\x07\x08\x09\x0a\x1b", c) >= 0:
		default:
			d.R = CP437[c]
		}
		if d.R == ' ' {
			d.R = 0
		}
		if f.raw.Type == tdfColor && k < len(s.At) {
			a := s.At[k]
			if d.R != 0 {
				d.FG = VGA[a&15]
			}
			if bg := a >> 4 & 7; bg != 0 {
				d.BG = VGA[bg]
			}
		}
	}
	f.g[key] = g
	return g
}

func (f *tdf) Line(ls []Letter, o *Opts) *grid.Grid {
	gap := f.raw.Spacing + o.Gap
	w := 0
	for i, l := range ls {
		if l.R == ' ' {
			w += f.space
		} else if k := f.index(l.R); k >= 0 {
			w += f.raw.Glyphs[k].W
		} else {
			continue
		}
		if i < len(ls)-1 {
			w += gap
		}
	}
	g := grid.New(max(w, 0), f.h)
	x := 0
	for _, l := range ls {
		if l.R == ' ' {
			x += f.space + gap
			continue
		}
		k := f.index(l.R)
		if k < 0 {
			continue
		}
		gl := f.glyph(k, o.Style)
		for y := 0; y < f.h && (y+1)*gl.w <= len(gl.c); y++ {
			for i := 0; i < gl.w; i++ {
				c := gl.c[y*gl.w+i]
				d := g.At(x+i, y)
				if d == nil || c.R == 0 && !c.BG.Ok() && d.L != 0 {
					continue
				}
				c.L, c.W = l.L, l.W
				*d = c
			}
		}
		x += gl.w + gap
	}
	return finishText(g, o)
}
