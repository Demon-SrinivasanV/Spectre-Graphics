package font

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"math"
	"sort"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// MonoID is the bundled font that saved pictures use for ordinary characters.
const MonoID = "dejavu-sans-mono"

var (
	monoOnce sync.Once
	mono     *ttf
)

func monospace() *ttf {
	monoOnce.Do(func() {
		if i, err := Find(MonoID); err == nil && i.ID == MonoID {
			if f, err := i.Open(); err == nil {
				mono, _ = f.(*ttf)
			}
		}
	})
	return mono
}

// MonoFont cuts the given characters out of that font and returns them as a
// WOFF file, small enough to travel inside a picture. What the font lacks comes
// from the bitmap fonts, with a square for every pixel.
func MonoFont(chars []rune) ([]byte, error) {
	f := monospace()
	if f == nil {
		return nil, errors.New("the monospace font is missing from the archive")
	}
	t, err := f.subset(chars, "Spectre Mono", f.squares)
	if err != nil {
		return nil, err
	}
	return woff(t), nil
}

// Subset returns a TrueType file with only the given characters of a TrueType
// font, under another name and without the hinting programs.
func Subset(b []byte, chars []rune, name string) ([]byte, error) {
	f, err := parseTTF(b, 0)
	if err != nil {
		return nil, err
	}
	t, err := f.subset(chars, name, nil)
	if err != nil {
		return nil, err
	}
	return sfnt(t), nil
}

type table struct {
	tag  string
	data []byte
}

func be16(b []byte, v int) []byte { return append(b, byte(v>>8), byte(v)) }
func be32(b []byte, v uint32) []byte {
	return append(b, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
}

// squares draws a character from the bitmap fonts as an outline.
func (f *ttf) squares(r rune) (glyf []byte, advance int) {
	b, big := Bits(r)
	w := grid.RuneWidth(r) * 8
	if big && w == 8 { // a wide picture for a narrow cell
		for y, row := range b {
			n := uint16(0)
			for i := 0; i < 8; i++ {
				if row>>(14-2*i)&3 != 0 {
					n |= 1 << (15 - i)
				}
			}
			b[y] = n
		}
	}
	type box struct{ x, y, w, h int }
	var bs []box
	open := map[[2]int]int{} // the box that ended on the row above, by place and width
	for y, row := range b {
		next := map[[2]int]int{}
		for x := 0; x < w; x++ {
			if row>>(15-x)&1 == 0 {
				continue
			}
			n := x + 1
			for n < w && row>>(15-n)&1 != 0 {
				n++
			}
			k := [2]int{x, n - x}
			if i, ok := open[k]; ok {
				bs[i].h++
				next[k] = i
			} else {
				next[k] = len(bs)
				bs = append(bs, box{x, y, n - x, 1})
			}
			x = n
		}
		open = next
	}
	advance = f.advance(f.gid('0'))
	unit := float64(advance) / 8
	advance = advance * w / 8
	if len(bs) == 0 {
		return nil, advance
	}
	at := func(px int) int { return int(math.Round(float64(px) * unit)) }
	x0, y0, x1, y1 := 1<<15, 1<<15, -1<<15, -1<<15
	var ends, flags, xs, ys []byte
	px, py := 0, 0
	for i, q := range bs {
		l, t, r, d := at(q.x), at(13-q.y), at(q.x+q.w), at(13-q.y-q.h) // the baseline is below row 12
		x0, y0, x1, y1 = min(x0, l), min(y0, d), max(x1, r), max(y1, t)
		ends = be16(ends, 4*i+3)
		flags = append(flags, 1, 33, 17, 33) // clockwise; every other step is level or upright
		xs = be16(be16(be16(xs, l-px), r-l), l-r)
		ys = be16(be16(ys, t-py), d-t)
		px, py = l, d
	}
	glyf = be16(be16(be16(be16(be16(nil, len(bs)), x0), y0), x1), y1)
	glyf = append(append(append(append(append(glyf, ends...), 0, 0), flags...), xs...), ys...)
	return glyf, advance
}

// subset builds the tables of a smaller font. Characters that are missing come
// from other, if there is such a function.
func (f *ttf) subset(chars []rune, name string, other func(rune) ([]byte, int)) ([]table, error) {
	if f.cff != nil || len(f.tab["glyf"]) == 0 {
		return nil, errors.New("only TrueType outlines can be cut down")
	}
	if len(f.tab["head"]) < 54 || len(f.tab["hhea"]) < 36 || len(f.tab["maxp"]) < 32 || len(f.tab["OS/2"]) < 78 {
		return nil, errors.New("font lacks a table browsers insist on")
	}
	chars = append([]rune(nil), chars...)
	sort.Slice(chars, func(i, j int) bool { return chars[i] < chars[j] })
	// Glyph 0 stands for everything missing. Composite glyphs pull in their parts.
	gids, at := []int{0}, map[int]int{0: 0}
	need := func(g int) int {
		n, ok := at[g]
		if !ok {
			n = len(gids)
			at[g], gids = n, append(gids, g)
		}
		return n
	}
	type pair struct{ r, g int }
	var ps []pair
	type made struct {
		glyf    []byte
		advance int
	}
	extra := map[int]made{}
	for i, r := range chars {
		if i > 0 && r == chars[i-1] || r == 0xffff {
			continue
		}
		if g := f.gid(r); g != 0 {
			ps = append(ps, pair{int(r), need(g)})
		} else if other != nil {
			g = f.nGlyph + len(extra) // a number no glyph of the font has
			d, adv := other(r)
			extra[g] = made{d, adv}
			ps = append(ps, pair{int(r), need(g)})
		}
	}
	points, contours := 0, 0
	var glyf, loca, hmtx []byte
	for i := 0; i < len(gids); i++ { // grows while composites are followed
		if i > 0xfff0 {
			return nil, errors.New("too many glyphs")
		}
		loca = be32(loca, uint32(len(glyf)))
		if e, ok := extra[gids[i]]; ok {
			glyf = padded(append(glyf, e.glyf...))
			contours = max(contours, buf(e.glyf).u16(0))
			points = max(points, 4*contours)
			hmtx = be16(be16(hmtx, e.advance), buf(e.glyf).i16(2))
			continue
		}
		glyf = padded(append(glyf, f.plain(gids[i], need)...))
		m := f.tab["hmtx"]
		lsb := m.i16(4*gids[i] + 2)
		if gids[i] >= f.nHM {
			lsb = m.i16(4*f.nHM + 2*(gids[i]-f.nHM))
		}
		hmtx = be16(be16(hmtx, f.advance(gids[i])), lsb)
	}
	loca = be32(loca, uint32(len(glyf)))
	n := len(gids)

	head := append([]byte(nil), f.tab["head"][:54]...)
	binary.BigEndian.PutUint32(head[8:], 0)  // checksum, filled in by whoever writes the file
	binary.BigEndian.PutUint16(head[50:], 1) // long offsets
	hhea := append([]byte(nil), f.tab["hhea"][:36]...)
	binary.BigEndian.PutUint16(hhea[34:], uint16(n))
	maxp := append([]byte(nil), f.tab["maxp"][:32]...)
	binary.BigEndian.PutUint16(maxp[4:], uint16(n))
	binary.BigEndian.PutUint16(maxp[6:], uint16(max(points, f.tab["maxp"].u16(6))))
	binary.BigEndian.PutUint16(maxp[8:], uint16(max(contours, f.tab["maxp"].u16(8))))
	binary.BigEndian.PutUint16(maxp[14:], 2) // zones
	for i := 16; i < 28; i += 2 {            // limits of the hinting programs, which are gone
		binary.BigEndian.PutUint16(maxp[i:], 0)
	}
	os2 := append([]byte(nil), f.tab["OS/2"]...)
	if len(ps) > 0 {
		binary.BigEndian.PutUint16(os2[64:], uint16(min(ps[0].r, 0xffff)))
		binary.BigEndian.PutUint16(os2[66:], uint16(min(ps[len(ps)-1].r, 0xffff)))
	}

	// Character map: one segment for each run of neighbours. Format 4 is for the
	// basic plane, format 12 has everything.
	type seg struct{ a, z, d int }
	var ss, all []seg
	for _, p := range ps {
		if k := len(all) - 1; k >= 0 && all[k].z == p.r-1 && all[k].d == p.g-p.r {
			all[k].z = p.r
		} else {
			all = append(all, seg{p.r, p.r, p.g - p.r})
		}
	}
	for _, s := range all {
		if s.a < 0xffff {
			ss = append(ss, seg{s.a, min(s.z, 0xfffe), s.d & 0xffff})
		}
	}
	ss = append(ss, seg{0xffff, 0xffff, 1})
	pow, lg := 1, 0
	for pow*2 <= len(ss) {
		pow, lg = pow*2, lg+1
	}
	if 16+8*len(ss) > 0xffff {
		return nil, errors.New("too many characters")
	}
	cmap := be32(be16(be16(be16(be16(nil, 0), 2), 3), 1), 20)
	cmap = be32(be16(be16(cmap, 3), 10), uint32(20+16+8*len(ss)))
	for _, v := range []int{4, 16 + 8*len(ss), 0, 2 * len(ss), 2 * pow, lg, 2*len(ss) - 2*pow} {
		cmap = be16(cmap, v)
	}
	for _, s := range ss {
		cmap = be16(cmap, s.z)
	}
	cmap = be16(cmap, 0)
	for _, s := range ss {
		cmap = be16(cmap, s.a)
	}
	for _, s := range ss {
		cmap = be16(cmap, s.d)
	}
	for range ss {
		cmap = be16(cmap, 0)
	}
	cmap = be32(be32(be32(be16(be16(cmap, 12), 0), uint32(16+12*len(all))), 0), uint32(len(all)))
	for _, s := range all {
		cmap = be32(be32(be32(cmap, uint32(s.a)), uint32(s.z)), uint32(s.a+s.d))
	}

	// Names: who made it stays, what it is called changes.
	who := sfntString(f.tab["name"], 0)
	if !strings.HasPrefix(who, "Cut from ") {
		who = "Cut from " + f.name() + ". " + who
	}
	names := []struct {
		id int
		s  string
	}{{0, who}, {1, name}, {2, "Regular"}, {3, name}, {4, name}, {5, "Version 1"}, {6, "SpectreMono"}, {14, sfntString(f.tab["name"], 14)}}
	nt, text := be16(be16(be16(nil, 0), len(names)), 6+12*len(names)), []byte(nil)
	for _, e := range names {
		a := len(text)
		for _, u := range utf16.Encode([]rune(e.s)) {
			text = be16(text, int(u))
		}
		for _, v := range []int{3, 1, 0x409, e.id, len(text) - a, a} {
			nt = be16(nt, v)
		}
	}
	post := make([]byte, 32)
	copy(post, f.tab["post"])
	binary.BigEndian.PutUint32(post, 0x00030000) // no glyph names
	return []table{{"OS/2", os2}, {"cmap", cmap}, {"glyf", glyf}, {"head", head}, {"hhea", hhea}, {"hmtx", hmtx},
		{"loca", loca}, {"maxp", maxp}, {"name", append(nt, text...)}, {"post", post}}, nil
}

// plain copies the outline of a glyph without its hinting program and renumbers
// the parts of a composite.
func (f *ttf) plain(g int, need func(int) int) []byte {
	loca := f.tab["loca"]
	a, z := 2*loca.u16(2*g), 2*loca.u16(2*g+2)
	if f.longLoca != 0 {
		a, z = loca.u32(4*g), loca.u32(4*g+4)
	}
	b := f.tab["glyf"].sub(a, z-a)
	if len(b) < 12 {
		return nil
	}
	if n := b.i16(0); n >= 0 {
		p := 10 + 2*n
		rest := b.from(p + 2 + b.u16(p))
		if rest == nil {
			return nil
		}
		o := append([]byte(nil), b[:p]...)
		return append(append(o, 0, 0), rest...)
	}
	o := append([]byte(nil), b...)
	for p := 10; p+4 <= len(o); {
		fl := b.u16(p)
		binary.BigEndian.PutUint16(o[p:], uint16(fl&^0x100)) // no program follows
		binary.BigEndian.PutUint16(o[p+2:], uint16(need(b.u16(p+2))))
		p += 6
		if fl&1 != 0 {
			p += 2
		}
		switch {
		case fl&8 != 0:
			p += 2
		case fl&0x40 != 0:
			p += 4
		case fl&0x80 != 0:
			p += 8
		}
		if fl&0x20 == 0 {
			return o[:min(p, len(o))]
		}
	}
	return o
}

func checksum(b []byte) (s uint32) {
	for i := 0; i < len(b); i += 4 {
		var w [4]byte
		copy(w[:], b[i:])
		s += binary.BigEndian.Uint32(w[:])
	}
	return s
}

func padded(b []byte) []byte {
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

// sfnt joins tables, sorted by tag, into a TrueType file.
func sfnt(ts []table) []byte {
	pow, lg := 1, 0
	for pow*2 <= len(ts) {
		pow, lg = pow*2, lg+1
	}
	o := be32(nil, 0x00010000)
	for _, v := range []int{len(ts), 16 * pow, lg, 16 * (len(ts) - pow)} {
		o = be16(o, v)
	}
	at, head := 12+16*len(ts), 0
	for _, t := range ts {
		if t.tag == "head" {
			head = at
		}
		o = be32(be32(be32(append(o, t.tag...), checksum(t.data)), uint32(at)), uint32(len(t.data)))
		at += (len(t.data) + 3) &^ 3
	}
	for _, t := range ts {
		o = padded(append(o, t.data...))
	}
	binary.BigEndian.PutUint32(o[head+8:], 0xb1b0afba-checksum(o))
	return o
}

// woff packs the same tables the way web pages like them.
func woff(ts []table) []byte {
	full := sfnt(ts)
	for i, t := range ts { // take over the finished checksum
		if t.tag == "head" {
			at := binary.BigEndian.Uint32(full[12+16*i+8:])
			ts[i].data = full[at : int(at)+len(t.data)]
		}
	}
	var dir, body []byte
	at := 44 + 20*len(ts)
	for _, t := range ts {
		var z bytes.Buffer
		w, _ := zlib.NewWriterLevel(&z, zlib.BestCompression)
		w.Write(t.data)
		w.Close()
		d := z.Bytes()
		if len(d) >= len(t.data) {
			d = t.data
		}
		dir = append(dir, t.tag...)
		for _, v := range []int{at + len(body), len(d), len(t.data)} {
			dir = be32(dir, uint32(v))
		}
		dir = be32(dir, binary.BigEndian.Uint32(full[12+16*indexOf(ts, t.tag)+4:]))
		body = padded(append(body, d...))
	}
	o := append([]byte("wOFF"), 0, 1, 0, 0)
	o = be32(o, uint32(at+len(body)))
	o = be16(be16(o, len(ts)), 0)
	o = be32(o, uint32(len(full)))
	o = append(o, 0, 1, 0, 0)           // version of the font
	o = append(o, make([]byte, 5*4)...) // no metadata, no private data
	return append(append(o, dir...), body...)
}

func indexOf(ts []table, tag string) int {
	for i, t := range ts {
		if t.tag == tag {
			return i
		}
	}
	return 0
}
