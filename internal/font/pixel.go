package font

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/raster"
)

// Bitmap is a bitmap font held in memory.
type Bitmap struct {
	Name   string
	H, Asc int
	G      map[rune]BitGlyph
}

// BitGlyph is one bitmap glyph. X,Y place its corner inside the character
// cell; Bits holds rows of (W+7)/8 bytes, most significant bit leftmost.
type BitGlyph struct {
	Adv, W, H, X, Y int
	Bits            []byte
}

func (g *BitGlyph) on(x, y int) bool {
	return g.Bits[y*((g.W+7)/8)+x/8]>>(7-x%8)&1 != 0
}

// Pack stores the font compactly: metrics first, then all bitmaps.
func (f *Bitmap) Pack() []byte {
	rs := make([]rune, 0, len(f.G))
	for r := range f.G {
		rs = append(rs, r)
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i] < rs[j] })
	b := binary.AppendUvarint(nil, uint64(f.H))
	b = binary.AppendVarint(b, int64(f.Asc))
	b = binary.AppendUvarint(b, uint64(len(rs)))
	var prev rune
	for _, r := range rs {
		g := f.G[r]
		b = binary.AppendUvarint(b, uint64(r-prev))
		b = append(b, byte(g.Adv), byte(g.W), byte(g.H), byte(int8(g.X)), byte(int8(g.Y)))
		prev = r
	}
	for _, r := range rs {
		b = append(b, f.G[r].Bits...)
	}
	return b
}

func unpackBitmap(b []byte) (*Bitmap, error) {
	bad := errors.New("damaged bitmap font entry")
	r := bytes.NewReader(b)
	h, _ := binary.ReadUvarint(r)
	a, _ := binary.ReadVarint(r)
	n, err := binary.ReadUvarint(r)
	if err != nil || n > 1<<20 {
		return nil, bad
	}
	f := &Bitmap{H: int(h), Asc: int(a), G: make(map[rune]BitGlyph, n)}
	type hd struct {
		r rune
		g BitGlyph
	}
	hs := make([]hd, n)
	var c rune
	var m [5]byte
	for i := range hs {
		d, err := binary.ReadUvarint(r)
		if err != nil {
			return nil, bad
		}
		if _, err := io.ReadFull(r, m[:]); err != nil {
			return nil, bad
		}
		c += rune(d)
		hs[i] = hd{c, BitGlyph{Adv: int(m[0]), W: int(m[1]), H: int(m[2]), X: int(int8(m[3])), Y: int(int8(m[4]))}}
	}
	b = b[len(b)-r.Len():]
	for _, q := range hs {
		k := (q.g.W + 7) / 8 * q.g.H
		if k > len(b) {
			return nil, bad
		}
		q.g.Bits, b = b[:k], b[k:]
		f.G[q.r] = q.g
	}
	return f, nil
}

func gunzip(b []byte) []byte {
	if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b {
		if z, err := gzip.NewReader(bytes.NewReader(b)); err == nil {
			if d, err := io.ReadAll(io.LimitReader(z, 128<<20)); err == nil {
				return d
			}
		}
	}
	return b
}

// ParseBDF reads an X11 BDF font.
func ParseBDF(b []byte) (*Bitmap, error) {
	f := &Bitmap{G: map[rune]BitGlyph{}}
	sc := bufio.NewScanner(bytes.NewReader(gunzip(b)))
	sc.Buffer(nil, 1<<20)
	var bbW, bbH, bbY, asc, desc int
	var enc rune = -1
	var g BitGlyph
	var oy, rows int
	inBits := false
	for sc.Scan() {
		ln := strings.TrimSpace(sc.Text())
		if inBits {
			if ln == "ENDCHAR" {
				inBits = false
				if enc >= 0 {
					g.H = rows
					g.Y = oy // fixed up below, once the ascent is known
					f.G[enc] = g
				}
				continue
			}
			d, err := hex.DecodeString(ln)
			if err != nil || rows >= 1024 {
				return nil, errors.New("bad bitmap row in BDF font")
			}
			n := (g.W + 7) / 8
			for len(d) < n {
				d = append(d, 0)
			}
			g.Bits = append(g.Bits, d[:n]...)
			rows++
			continue
		}
		p := strings.Fields(ln)
		if len(p) == 0 {
			continue
		}
		num := func(i int) int { // sizes and distances, in pixels
			if i < len(p) {
				if v, _ := strconv.Atoi(p[i]); v >= -1024 && v <= 1024 {
					return v
				}
			}
			return 0
		}
		switch p[0] {
		case "FAMILY_NAME":
			f.Name = strings.Trim(ln[len("FAMILY_NAME"):], " \"")
		case "FONTBOUNDINGBOX":
			bbW, bbH, bbY = num(1), num(2), num(4)
		case "FONT_ASCENT":
			asc = num(1)
		case "FONT_DESCENT":
			desc = num(1)
		case "STARTCHAR":
			g, enc, rows = BitGlyph{Adv: bbW}, -1, 0
		case "ENCODING":
			enc = -1
			if v, err := strconv.Atoi(p[min(1, len(p)-1)]); err == nil && v <= 0x10ffff {
				enc = rune(v)
			}
		case "DWIDTH":
			g.Adv = num(1)
		case "BBX":
			g.W, g.H, g.X = max(0, num(1)), max(0, num(2)), num(3)
			oy = num(4) + num(2)
		case "BITMAP":
			inBits = true
		}
	}
	if len(f.G) == 0 {
		return nil, errors.New("BDF font has no characters")
	}
	if asc+desc <= 0 {
		asc, desc = bbH+bbY, -bbY
	}
	if asc+desc <= 0 {
		return nil, errors.New("BDF font does not say how tall it is")
	}
	f.H, f.Asc = asc+desc, asc
	for r, g := range f.G {
		g.Y = asc - g.Y
		f.G[r] = g
	}
	return f, nil
}

// ParseHex reads the GNU Unifont .hex format.
func ParseHex(b []byte) (*Bitmap, error) {
	f := &Bitmap{H: 16, Asc: 14, G: map[rune]BitGlyph{}}
	sc := bufio.NewScanner(bytes.NewReader(gunzip(b)))
	for sc.Scan() {
		ln := strings.TrimSpace(sc.Text())
		i := strings.IndexByte(ln, ':')
		if i < 1 {
			continue
		}
		c, err := strconv.ParseInt(ln[:i], 16, 32)
		if err != nil {
			continue
		}
		d, err := hex.DecodeString(ln[i+1:])
		if err != nil {
			continue
		}
		w, h := 8, 16
		switch len(d) {
		case 8:
			h = 8
		case 16:
		case 32:
			w = 16
		default:
			continue
		}
		if h == 8 {
			f.H, f.Asc = 8, 7
		}
		f.G[rune(c)] = BitGlyph{Adv: w, W: w, H: h, Bits: d}
	}
	if len(f.G) == 0 {
		return nil, errors.New("HEX font has no characters")
	}
	return f, nil
}

// ParsePSF reads Linux console fonts, versions 1 and 2, gzipped or not.
func ParsePSF(b []byte) (*Bitmap, error) {
	b = gunzip(b)
	f := &Bitmap{G: map[rune]BitGlyph{}}
	var n, size, w, h, off int
	var uni, v2 bool
	switch {
	case len(b) > 4 && b[0] == 0x36 && b[1] == 0x04:
		n, size, w, h, off = 256, int(b[3]), 8, int(b[3]), 4
		if b[2]&1 != 0 {
			n = 512
		}
		uni = b[2]&6 != 0
	case len(b) > 32 && binary.LittleEndian.Uint32(b) == 0x864ab572:
		u := func(i int) int { return int(binary.LittleEndian.Uint32(b[i:])) }
		off, n, size, h, w = u(8), u(16), u(20), u(24), u(28)
		uni, v2 = u(12)&1 != 0, true
	default:
		return nil, errors.New("not a PSF console font")
	}
	if n <= 0 || n > 1<<16 || size <= 0 || size > 1<<14 || w <= 0 || w > 1<<10 || h <= 0 || h > 1<<10 || off < 0 || off > len(b) || n*size > len(b)-off || (w+7)/8*h > size {
		return nil, errors.New("damaged PSF font")
	}
	f.H, f.Asc = h, h*4/5
	gl := func(i int) BitGlyph { return BitGlyph{Adv: w, W: w, H: h, Bits: b[off+i*size : off+(i+1)*size]} }
	if !uni {
		for i := 0; i < min(n, 256); i++ {
			f.G[CP437[i]] = gl(i)
		}
		return f, nil
	}
	t := b[off+n*size:]
	for i := 0; i < n && len(t) > 0; {
		if v2 {
			if t[0] == 0xff {
				i++
				t = t[1:]
				continue
			}
			if t[0] == 0xfe { // combining sequences: skip to the end of the entry
				for len(t) > 0 && t[0] != 0xff {
					t = t[1:]
				}
				continue
			}
			r, k := utf8.DecodeRune(t)
			f.G[r] = gl(i)
			t = t[k:]
			continue
		}
		if len(t) < 2 {
			break
		}
		r := rune(t[0]) | rune(t[1])<<8
		t = t[2:]
		switch r {
		case 0xffff:
			i++
		case 0xfffe:
			for len(t) >= 2 && !(t[0] == 0xff && t[1] == 0xff) {
				t = t[2:]
			}
		default:
			f.G[r] = gl(i)
		}
	}
	return f, nil
}

type pixel struct {
	info Info
	bm   *Bitmap
	page func(r rune) (BitGlyph, bool) // extra glyphs loaded on demand
}

func newPixel(b *Bitmap) *pixel {
	return &pixel{bm: b, info: Info{Name: b.Name, Kind: Pixel, Height: b.H}}
}

func (f *pixel) Info() *Info { return &f.info }

func (f *pixel) glyph(r rune) (BitGlyph, bool) {
	g, ok := f.bm.G[r]
	if !ok && f.page != nil {
		return f.page(r)
	}
	return g, ok
}

func (f *pixel) Has(r rune) bool {
	if r == ' ' {
		return true
	}
	g, ok := f.glyph(r)
	if !ok {
		return false
	}
	for _, b := range g.Bits {
		if b != 0 {
			return true
		}
	}
	return false
}

// coarse is how much a drawing mode must be enlarged before one font pixel
// covers at least one of its own pixels.
func coarse(m raster.Mode) float64 {
	if m == raster.Full || m >= raster.Ink {
		return 2
	}
	return 1
}

func (f *pixel) Line(ls []Letter, o *Opts) *grid.Grid {
	w := 0
	for _, l := range ls {
		g, ok := f.glyph(l.R)
		if !ok && l.R == ' ' {
			g.Adv = max(2, f.bm.H/3)
		}
		w += g.Adv + o.Gap
	}
	bold := int(math.Round((o.Weight - 1) * 1.01))
	m := raster.NewMask(max(w-o.Gap+max(bold, 0), 0), f.bm.H)
	x := 0
	for _, l := range ls {
		g, ok := f.glyph(l.R)
		if !ok {
			if l.R == ' ' {
				x += max(2, f.bm.H/3) + o.Gap
			}
			continue
		}
		for j := 0; j < g.H; j++ {
			for i := 0; i < g.W; i++ {
				if g.on(i, j) {
					for k := 0; k <= max(bold, 0); k++ {
						m.Plot(x+g.X+i+k, g.Y+j, 255, l.L)
					}
				}
			}
		}
		x += g.Adv + o.Gap
	}
	s, mode := o.Scale, o.Mode
	k := 1.0
	if mode != raster.Auto {
		k = coarse(mode)
	}
	if o.Rows > 0 {
		s, k = float64(o.Rows)*2/float64(f.bm.H), 1
	}
	if mode == raster.Auto {
		mode = raster.Half
		if s < 1 {
			mode = raster.Braille
		}
	}
	cw, ch := mode.Cell()
	m = m.Scale(int(math.Round(float64(m.W)*s*k*float64(cw))), int(math.Round(float64(m.H)*s*k*float64(ch)/2)))
	return finishMask(m, mode, ls, o)
}
