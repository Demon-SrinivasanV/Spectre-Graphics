package font

import (
	"strings"
	"unicode"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
)

// Text controls how a whole passage is set.
type Text struct {
	Opts
	Width    int            // wrap at this many columns; 0 = never
	Align    int            // 0 left, 1 centre, 2 right
	LineGap  int            // extra rows between lines (negative overlaps)
	Vertical bool           // one letter per line
	Mixed    map[int16]Font // letters set in a different font
}

// Defaults returns the settings every command starts from.
func Defaults() Text { return Text{Opts: Opts{Scale: 1, Smush: -1, Weight: 1}} }

// Number turns text into letters. Visible characters are numbered from 1 so
// per-letter colours skip spaces; words are numbered the same way.
func Number(s []rune) []Letter {
	out := make([]Letter, len(s))
	var l, w int16
	in := false
	for i, r := range s {
		if r == '\n' || unicode.IsSpace(r) {
			in = false
			if r != '\n' {
				r = ' '
			}
			out[i] = Letter{R: r}
			continue
		}
		if !in {
			w++
			in = true
		}
		l++
		out[i] = Letter{R: r, L: l, W: w}
	}
	return out
}

// Set lays out letters in f. Characters the font lacks fall back to the other
// case, then to an unaccented form, and finally to a drawing of the same height
// made from GNU Unifont, so nothing silently disappears.
func Set(ls []Letter, f Font, t *Text) *grid.Grid {
	var paras [][]Letter
	cur := []Letter{}
	for _, l := range ls {
		if l.R == '\n' {
			paras = append(paras, cur)
			cur = []Letter{}
			continue
		}
		cur = append(cur, l)
	}
	paras = append(paras, cur)
	if t.Vertical {
		var v [][]Letter
		for _, p := range paras {
			for i := range p {
				v = append(v, p[i:i+1])
			}
		}
		paras = v
	}
	s := &setter{f: f, t: t}
	var rows []*grid.Grid
	for _, p := range paras {
		for _, ln := range s.wrap(p) {
			g := s.line(ln)
			if g.H == 0 {
				g = grid.New(0, s.height())
			}
			rows = append(rows, g)
		}
	}
	for n, g := range rows {
		for i := range g.C {
			if g.C[i].L != 0 {
				g.C[i].N = int16(n + 1)
			}
		}
	}
	return grid.Stack(rows, t.LineGap, t.Align)
}

type setter struct {
	f Font
	t *Text
	h int
}

func (s *setter) height() int {
	if s.h == 0 {
		s.h = max(1, s.f.Line([]Letter{{R: 'H', L: 1, W: 1}}, &s.t.Opts).H)
	}
	return s.h
}

// line sets one line, switching to the fallback font where needed.
func (s *setter) line(ls []Letter) *grid.Grid {
	var parts []*grid.Grid
	var run []Letter
	f := s.f
	flush := func() {
		if len(run) > 0 {
			parts = append(parts, f.Line(run, &s.t.Opts))
			run = nil
		}
	}
	for _, l := range ls {
		want := s.f
		if m := s.t.Mixed[l.L]; m != nil {
			want = m
		} else if l.L == 0 {
			want = f // spaces stay with their neighbours
		}
		if want != f {
			flush()
			f = want
		}
		if r, ok := Resolve(f, l.R); ok {
			l.R = r
			run = append(run, l)
			continue
		}
		flush()
		parts = append(parts, s.fallback(l))
	}
	flush()
	switch len(parts) {
	case 0:
		return grid.New(0, 0)
	case 1:
		return parts[0]
	}
	return grid.Beside(parts, max(0, 1+s.t.Gap), false)
}

func (s *setter) fallback(l Letter) *grid.Grid {
	u := unifont()
	h := s.height()
	if h < 5 { // too small to draw: a plain character reads better
		g := grid.New(max(1, grid.RuneWidth(l.R)), h)
		g.Put(0, h/2, string(l.R), 0)
		for i := range g.C {
			g.C[i].L, g.C[i].W = l.L, l.W
		}
		return g
	}
	n := s.f.Info()
	mode := s.t.Mode
	if mode == raster.Auto {
		switch {
		case n.Kind == FIG && n.Flags&IsUnicode == 0:
			mode = raster.ASCII
		case h < 6:
			mode = raster.Quad
		default:
			mode = raster.Half
		}
	}
	if !u.Has(l.R) {
		l.R = 0xfffd
	}
	o := s.t.Opts
	o.Rows, o.Mode, o.Gap, o.Scale = h, mode, 0, 1
	g := u.Line([]Letter{l}, &o)
	x, _, w, _ := g.Bounds()
	return g.Sub(x, 0, max(w, 1), g.H)
}

// wrap breaks a paragraph into lines that fit t.Width.
func (s *setter) wrap(p []Letter) [][]Letter {
	if s.t.Width <= 0 || len(p) == 0 || s.t.Vertical {
		return [][]Letter{p}
	}
	fits := func(l []Letter) bool { return s.line(l).W <= s.t.Width }
	if fits(p) {
		return [][]Letter{p}
	}
	var words [][]Letter
	st := 0
	for i := 0; i <= len(p); i++ {
		if i == len(p) || p[i].R == ' ' {
			if i > st {
				words = append(words, p[st:i])
			}
			st = i + 1
		}
	}
	var out [][]Letter
	var cur []Letter
	for _, w := range words {
		try := append(append([]Letter{}, cur...), Letter{R: ' '})
		if len(cur) == 0 {
			try = nil
		}
		try = append(try, w...)
		if fits(try) {
			cur = try
			continue
		}
		if len(cur) > 0 {
			out = append(out, cur)
		}
		cur = append([]Letter{}, w...)
		for !fits(cur) && len(cur) > 1 { // a single word wider than the terminal
			n := 1
			for n < len(cur) && fits(cur[:n+1]) {
				n++
			}
			out = append(out, cur[:n])
			cur = cur[n:]
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// Case applies a letter-case transformation by name.
func Case(s, how string) (string, bool) {
	switch strings.ToLower(how) {
	case "", "keep", "as-is", "sensitive":
		return s, true
	case "upper", "up", "caps":
		return strings.ToUpper(s), true
	case "lower", "low":
		return strings.ToLower(s), true
	case "swap", "invert":
		return strings.Map(func(r rune) rune {
			if unicode.IsUpper(r) {
				return unicode.ToLower(r)
			}
			return unicode.ToUpper(r)
		}, s), true
	case "title", "capital", "capitalize":
		st := true
		return strings.Map(func(r rune) rune {
			if !unicode.IsLetter(r) && r != '\'' {
				st = true
				return r
			}
			if st {
				st = false
				return unicode.ToUpper(r)
			}
			return unicode.ToLower(r)
		}, s), true
	case "sentence":
		st := true
		return strings.Map(func(r rune) rune {
			if strings.ContainsRune(".!?\n", r) {
				st = true
				return r
			}
			if st && unicode.IsLetter(r) {
				st = false
				return unicode.ToUpper(r)
			}
			return unicode.ToLower(r)
		}, s), true
	case "alternate", "mock", "sponge":
		up := false
		return strings.Map(func(r rune) rune {
			if !unicode.IsLetter(r) {
				return r
			}
			up = !up
			if up {
				return unicode.ToLower(r)
			}
			return unicode.ToUpper(r)
		}, s), true
	}
	return s, false
}

// Cases lists the names Case accepts.
var Cases = []string{"keep", "upper", "lower", "title", "sentence", "swap", "alternate"}
