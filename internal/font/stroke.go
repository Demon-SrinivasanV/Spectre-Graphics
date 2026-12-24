package font

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/raster"
)

// Strokes is a single-line vector font. Coordinates grow rightwards and down.
type Strokes struct {
	Name        string
	Top, Bottom int // vertical extent of a line of text
	G           map[rune]StrokeGlyph
}

// StrokeGlyph is a glyph's side bearings and pen paths.
type StrokeGlyph struct {
	L, R  int
	Paths [][][2]int
}

// ParseJHF reads a Hershey font in James Hurt's format. Glyphs follow ASCII order.
func ParseJHF(b []byte) (*Strokes, error) {
	f := &Strokes{G: map[rune]StrokeGlyph{}}
	b = bytes.ReplaceAll(b, []byte("\r"), nil)
	r := rune(32)
	for len(b) > 0 {
		if b[0] == '\n' {
			b = b[1:]
			continue
		}
		if len(b) < 10 {
			break
		}
		n, err := strconv.Atoi(strings.TrimSpace(string(b[5:8])))
		if err != nil || n < 1 {
			return nil, errors.New("not a Hershey JHF font")
		}
		b = b[8:]
		pt := make([]byte, 0, 2*n) // vertex data may wrap across lines
		for len(pt) < 2*n && len(b) > 0 {
			if b[0] != '\n' {
				pt = append(pt, b[0])
			}
			b = b[1:]
		}
		if len(pt) < 2 {
			break
		}
		g := StrokeGlyph{L: int(pt[0]) - 'R', R: int(pt[1]) - 'R'}
		var path [][2]int
		for i := 2; i+1 < len(pt); i += 2 {
			if pt[i] == ' ' && pt[i+1] == 'R' {
				if len(path) > 0 {
					g.Paths = append(g.Paths, path)
				}
				path = nil
				continue
			}
			path = append(path, [2]int{int(pt[i]) - 'R', int(pt[i+1]) - 'R'})
		}
		if len(path) > 0 {
			g.Paths = append(g.Paths, path)
		}
		f.G[r] = g
		r++
	}
	if len(f.G) < 10 {
		return nil, errors.New("not a Hershey JHF font")
	}
	f.extent()
	return f, nil
}

// ParseSVGFont reads the M/L-only SVG fonts used by engravers and plotters.
func ParseSVGFont(b []byte) (*Strokes, error) {
	f := &Strokes{G: map[rune]StrokeGlyph{}}
	num := func(s string) (float64, bool) {
		v, err := strconv.ParseFloat(s, 64)
		return v, err == nil && math.Abs(v) < 1e6
	}
	d := xml.NewDecoder(bytes.NewReader(b))
	d.Strict = false
	defAdv := 500.0
	for {
		t, err := d.Token()
		if err != nil {
			break
		}
		e, ok := t.(xml.StartElement)
		if !ok {
			continue
		}
		at := map[string]string{}
		for _, a := range e.Attr {
			at[a.Name.Local] = a.Value
		}
		adv := defAdv
		if v, ok := num(at["horiz-adv-x"]); ok {
			adv = v
		}
		switch e.Name.Local {
		case "font":
			defAdv = adv
		case "font-face":
			f.Name = at["font-family"]
		case "glyph":
			r, n := utf8.DecodeRuneInString(at["unicode"])
			if n == 0 || n != len(at["unicode"]) {
				continue
			}
			g := StrokeGlyph{R: int(adv / 10)}
			var path [][2]int
			fl := strings.Fields(at["d"])
			for i := 0; i+2 < len(fl); {
				if fl[i] != "M" && fl[i] != "L" {
					i++
					continue
				}
				x, ok1 := num(fl[i+1])
				y, ok2 := num(fl[i+2])
				if !ok1 || !ok2 {
					i += 3
					continue
				}
				if fl[i] == "M" && len(path) > 0 {
					g.Paths = append(g.Paths, path)
					path = nil
				}
				path = append(path, [2]int{int(math.Round(x / 10)), -int(math.Round(y / 10))})
				i += 3
			}
			if len(path) > 0 {
				g.Paths = append(g.Paths, path)
			}
			f.G[r] = g
		}
	}
	if len(f.G) < 10 {
		return nil, errors.New("not a stroke SVG font")
	}
	f.extent()
	return f, nil
}

func (f *Strokes) extent() {
	f.Top, f.Bottom = 1<<20, -1<<20
	for r, g := range f.G {
		if r > 126 || strings.ContainsRune("|()[]{}$/\\@", r) && len(f.G) > 60 {
			continue
		}
		for _, p := range g.Paths {
			for _, q := range p {
				f.Top, f.Bottom = min(f.Top, q[1]), max(f.Bottom, q[1])
			}
		}
	}
}

// Pack stores the font as delta-coded varints.
func (f *Strokes) Pack() []byte {
	rs := make([]rune, 0, len(f.G))
	for r := range f.G {
		rs = append(rs, r)
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i] < rs[j] })
	b := binary.AppendVarint(nil, int64(f.Top))
	b = binary.AppendVarint(b, int64(f.Bottom))
	b = binary.AppendUvarint(b, uint64(len(rs)))
	var pr rune
	for _, r := range rs {
		g := f.G[r]
		b = binary.AppendUvarint(b, uint64(r-pr))
		pr = r
		b = binary.AppendVarint(b, int64(g.L))
		b = binary.AppendVarint(b, int64(g.R))
		b = binary.AppendUvarint(b, uint64(len(g.Paths)))
		x, y := 0, 0
		for _, p := range g.Paths {
			b = binary.AppendUvarint(b, uint64(len(p)))
			for _, q := range p {
				b = binary.AppendVarint(b, int64(q[0]-x))
				b = binary.AppendVarint(b, int64(q[1]-y))
				x, y = q[0], q[1]
			}
		}
	}
	return b
}

func unpackStrokes(b []byte) (*Strokes, error) {
	r := bytes.NewReader(b)
	var bad error
	s := func() int {
		v, err := binary.ReadVarint(r)
		if err != nil {
			bad = errors.New("damaged stroke font entry")
		}
		return int(v)
	}
	u := func() int {
		v, err := binary.ReadUvarint(r)
		if err != nil || v > 1<<20 {
			bad = errors.New("damaged stroke font entry")
			return 0
		}
		return int(v)
	}
	f := &Strokes{G: map[rune]StrokeGlyph{}}
	f.Top, f.Bottom = s(), s()
	var c rune
	for n := u(); n > 0 && bad == nil; n-- {
		c += rune(u())
		g := StrokeGlyph{L: s(), R: s()}
		x, y := 0, 0
		for k := u(); k > 0 && bad == nil; k-- {
			var p [][2]int
			for m := u(); m > 0 && bad == nil; m-- {
				x += s()
				y += s()
				p = append(p, [2]int{x, y})
			}
			g.Paths = append(g.Paths, p)
		}
		f.G[c] = g
	}
	return f, bad
}

type stroke struct {
	info Info
	s    *Strokes
}

func newStroke(s *Strokes) *stroke {
	return &stroke{s: s, info: Info{Name: s.Name, Kind: Stroke, Height: vectorRows}}
}

func (f *stroke) Info() *Info { return &f.info }

func (f *stroke) Has(r rune) bool {
	g, ok := f.s.G[r]
	return ok && len(g.Paths) > 0 || r == ' '
}

// vectorRows is the line height of scalable fonts at size 1, unless the
// archive sets a taller one for letters with fine detail.
const vectorRows = 8

func scalableRows(o *Opts, mode raster.Mode, natural int) float64 {
	if o.Rows > 0 {
		return float64(o.Rows)
	}
	k := 1.0
	if coarse(mode) > 1 {
		k = 1.5
	}
	if natural <= 0 {
		natural = vectorRows
	}
	return math.Max(1, float64(natural)*o.Scale*k)
}

func (f *stroke) Line(ls []Letter, o *Opts) *grid.Grid {
	mode := o.Mode
	if mode == raster.Auto {
		mode = raster.Braille
		if o.Scale*o.Weight >= 2 || o.Rows >= 16 {
			mode = raster.Half
		}
	}
	cw, ch := mode.Cell()
	rows := scalableRows(o, mode, f.info.Height)
	// Work in units where a column is 1 wide and a row 2 tall, so circles stay round.
	pw, ph := 1/float64(cw), 2/float64(ch)
	pen := math.Max(math.Max(pw, ph)*0.62, rows*2/34) * o.Weight
	k := (rows*2 - 2*pen) / float64(max(1, f.s.Bottom-f.s.Top))
	if k <= 0 {
		k = rows * 2 / float64(max(1, f.s.Bottom-f.s.Top))
	}
	space := float64(f.s.Bottom-f.s.Top) / 2.4
	far := 80 * rows / math.Max(k, 1e-9) // only damaged files go further
	adv := func(r rune) float64 {
		g, ok := f.s.G[r]
		if !ok || r == ' ' && g.R-g.L <= 0 || math.Abs(float64(g.R-g.L)) > far {
			return space*k + float64(o.Gap)
		}
		return float64(g.R-g.L)*k + float64(o.Gap)
	}
	w := 2 * pen
	for _, l := range ls {
		w += adv(l.R)
	}
	m := raster.NewMask(int(math.Ceil(w*float64(cw))), int(math.Round(rows*float64(ch))))
	x := pen
	for _, l := range ls {
		g := f.s.G[l.R]
		tx := func(q [2]int) (float64, float64) {
			return x + float64(q[0]-g.L)*k, pen + float64(q[1]-f.s.Top)*k
		}
		for _, p := range g.Paths {
			for _, q := range p {
				if math.Abs(float64(q[0]-g.L)) > far || math.Abs(float64(q[1]-f.s.Top)) > far {
					p = nil
					break
				}
			}
			if len(p) == 0 {
				continue
			}
			x0, y0 := tx(p[0])
			if len(p) == 1 {
				segment(m, x0, y0, x0, y0, pen, pw, ph, l.L)
			}
			for _, q := range p[1:] {
				x1, y1 := tx(q)
				segment(m, x0, y0, x1, y1, pen, pw, ph, l.L)
				x0, y0 = x1, y1
			}
		}
		x += adv(l.R)
	}
	oo := *o
	oo.Weight = 1
	return finishMask(m, mode, ls, &oo)
}

// segment draws a round-capped line of radius r into the mask.
func segment(m *raster.Mask, x0, y0, x1, y1, r, pw, ph float64, own int16) {
	dx, dy := x1-x0, y1-y0
	ll := dx*dx + dy*dy
	soft := (pw + ph) / 4
	px0 := max(0, int((math.Min(x0, x1)-r-soft)/pw))
	px1 := min(m.W-1, int((math.Max(x0, x1)+r+soft)/pw))
	py0 := max(0, int((math.Min(y0, y1)-r-soft)/ph))
	py1 := min(m.H-1, int((math.Max(y0, y1)+r+soft)/ph))
	for py := py0; py <= py1; py++ {
		cy := (float64(py) + .5) * ph
		for px := px0; px <= px1; px++ {
			cx := (float64(px) + .5) * pw
			t := 0.0
			if ll > 0 {
				t = math.Max(0, math.Min(1, ((cx-x0)*dx+(cy-y0)*dy)/ll))
			}
			d := math.Hypot(cx-x0-t*dx, cy-y0-t*dy)
			if a := (r-d)/(2*soft) + .5; a > 0 {
				m.Plot(px, py, uint8(math.Min(1, a)*255), own)
			}
		}
	}
}
