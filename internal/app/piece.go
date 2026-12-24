package app

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/art"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/deco"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/paint"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/raster"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/scene"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/term"
)

const withGap = 3

// piece is something finished except for colour and ornament, which are added
// anew for every frame so that they can move.
type piece struct {
	s     *set
	base  *grid.Grid
	paint *paint.Paint // nil leaves the colours alone
	font  *font.Info
	with  *grid.Grid // a drawing to put next to it
	still *grid.Grid
}

// moves reports whether the piece looks different from one moment to the next.
func (p *piece) moves() bool { return p.s.flow != 0 && p.paint != nil }

// at returns the piece as it looks after t seconds. The result must not be
// changed when the piece stands still.
func (p *piece) at(t float64) *grid.Grid {
	if p.still != nil {
		return p.still
	}
	s := p.s
	g := p.base.Clone()
	if p.paint != nil {
		p.paint.Apply(g, t*s.speed)
	}
	c := col.C(0)
	if s.fill != nil {
		c = s.fill.At(0.5)
	}
	if s.extrude > 0 {
		g = deco.Extrude(g, s.extrude, s.extrudeX, s.extrudeY, 0)
	}
	if s.hollow {
		g = deco.Hollow(g, s.outline, 0)
	} else if s.outline != "" {
		g = deco.Outline(g, s.outline, c)
	}
	if s.shadow != nil {
		g = deco.Shadow(g, s.shadow[0], s.shadow[1], s.shadowInk, s.shadowCol)
	}
	if s.ripple > 0 {
		g = deco.Ripple(g, s.ripple, 26, t*s.flow*s.speed*4)
	}
	if s.glow > 0 {
		g = deco.Glow(g, s.glow, 1)
	}
	if p.with != nil {
		switch s.withAt {
		case "right":
			g = grid.Beside([]*grid.Grid{g, p.with}, withGap, false)
		case "above":
			g = grid.Stack([]*grid.Grid{p.with, g}, 1, 1)
		case "below":
			g = grid.Stack([]*grid.Grid{g, p.with}, 1, 1)
		default:
			g = grid.Beside([]*grid.Grid{p.with, g}, withGap, false)
		}
	}
	if s.reflect > 0 {
		g = deco.Reflect(g, s.reflect, 0)
	}
	if s.flipH {
		g = deco.FlipH(g)
	}
	if s.flipV {
		g = deco.FlipV(g)
	}
	if s.rotate != 0 {
		g = deco.Rotate(g, s.rotate, s.mode)
	}
	if s.box != "" {
		f := deco.Frame{Style: s.box, PadX: s.padX, PadY: s.padY, Title: s.title, Footer: s.footer, Fill: s.boxFill, Back: s.inside, Shift: t * s.flow * s.speed * 0.5}
		if !s.padSet {
			f.PadX = 1
		}
		if f.Fill == nil {
			if f.Fill = s.fill; p.paint != nil {
				f.Fill = p.paint.Fill
			}
		}
		if s.inside.Ok() { // letters keep whatever background they have
			g = g.Clone()
		}
		g = deco.Box(g, f)
	} else if s.padSet {
		g = g.Pad(s.padX, s.padY, s.padX, s.padY)
	}
	if s.margin > 0 {
		g = g.Pad(s.margin, (s.margin+1)/2, s.margin, (s.margin+1)/2)
	}
	if !p.moves() {
		p.still = g
	}
	return g
}

// dress prepares a drawing that may have colours of its own.
func (c *ctx) dress(g *grid.Grid, over map[int16]*paint.Mark) *piece {
	s := c.set
	own := false
	for i := range g.C {
		own = own || g.C[i].FG.Ok()
	}
	p := &piece{s: s, base: g}
	if s.fillText != "" {
		p.base = deco.Fill(p.base, s.fillText)
	}
	if s.wear > 0 {
		p.base = deco.Wear(p.base, s.wear, int(s.seed)+1)
	}
	fill := s.fill
	if fill == nil && !own && !s.noFill {
		fill = c.house()
	}
	if fill == nil && s.back == nil && s.attr == 0 && over == nil {
		return p
	}
	fill = c.legible(fill)
	for _, m := range over {
		if !m.Back.Ok() {
			m.Fill = c.legible(m.Fill)
		}
	}
	p.paint = &paint.Paint{Fill: fill, Map: s.paintMap, Per: s.per, Repeat: s.repeat, Shift: s.shift, Angle: s.angle, Speed: s.flow, Fine: s.fine,
		Tint: s.tint || own && s.fill != nil, Back: s.back, BackMap: s.backMap, BackAll: s.backAll, Attr: s.attr, Over: over}
	if s.box != "" && s.inside.Ok() {
		p.paint.Base = s.inside
	}
	return p
}

// legible keeps a built-in gradient clear of whatever is behind the letters.
// Colours that people picked themselves are left alone.
func (c *ctx) legible(g *col.Gradient) *col.Gradient {
	s := c.set
	if g == nil || g.Group == "custom" || s.back != nil || s.on == "any" {
		return g
	}
	light := term.Light()
	switch {
	case s.on == "light" || s.on == "dark":
		light = s.on == "light"
	case s.box != "" && s.inside.Ok():
		light = s.inside.Lab().L > 0.6
	case s.out != "" || s.as != "":
		light = s.bg.Ok() && s.bg.Lab().L > 0.6
	}
	if light {
		return g.Within(0, 0.72)
	}
	return g.Within(0.45, 1)
}

// house is the gradient used when none is asked for. It stays clear of both
// black and white, because terminals come in either.
func (c *ctx) house() *col.Gradient { return houseGrad }

var houseGrad = col.New(col.Hex(0xb06aff), col.Hex(0x7a7aff), col.Hex(0x3ab4f0), col.Hex(0x3ad8c0))

// letters turns what the user typed into numbered characters.
func (c *ctx) letters(text string) ([]font.Letter, map[int16]*paint.Mark, error) {
	s := c.set
	text = strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	text = strings.Map(func(r rune) rune { // pasted text may hide control characters
		switch {
		case r == '\n':
			return r
		case unicode.IsSpace(r):
			return ' '
		case r < 32 || r >= 0x7f && r < 0xa0 || unicode.Is(unicode.Cf, r) || r == unicode.ReplacementChar:
			return -1
		}
		return r
	}, strings.ReplaceAll(text, "\t", "    "))
	var rs []rune
	var over map[int16]*paint.Mark
	var err error
	if s.raw {
		rs = []rune(text)
	} else {
		text = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "    ").Replace(text)
		if rs, over, err = paint.Markup(text); err != nil {
			return nil, nil, err
		}
	}
	if s.kase != "" {
		t, _ := font.Case(string(rs), s.kase)
		if n := []rune(t); len(n) == len(rs) {
			rs = n
		} else { // ß and friends change length: go letter by letter
			for i, r := range rs {
				if u, _ := font.Case(string(r), s.kase); len([]rune(u)) == 1 {
					rs[i] = []rune(u)[0]
				}
			}
		}
	}
	ls := font.Number(rs)
	if s.chars != "" {
		if over, err = paint.ByChar(ls, s.chars, over); err != nil {
			return nil, nil, err
		}
	}
	if s.words != "" {
		if over, err = paint.ByWord(ls, s.words, over); err != nil {
			return nil, nil, err
		}
	}
	if s.initials != nil {
		over = paint.Initials(ls, s.initials, over)
	}
	return ls, over, nil
}

// typeface opens the fonts that were asked for.
func (c *ctx) typeface(ls []font.Letter, over map[int16]*paint.Mark) (font.Font, map[int16]font.Font, error) {
	s := c.set
	names := strings.Split(s.fonts, ",")
	var fs []font.Font
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if n == "auto" {
			f, err := c.autoFont(ls)
			if err != nil {
				return nil, nil, err
			}
			fs = append(fs, f)
			continue
		}
		var i *font.Info
		var err error
		if n == "random" {
			i = font.RandomPick(dice)
		} else if i, err = font.Find(n); err != nil {
			return nil, nil, err
		}
		f, err := i.Open()
		if err != nil {
			return nil, nil, err
		}
		fs = append(fs, f)
	}
	if len(fs) == 0 {
		return nil, nil, fmt.Errorf("--font: no name given")
	}
	mixed := paint.Fonts(over)
	if len(fs) > 1 {
		if mixed == nil {
			mixed = map[int16]font.Font{}
		}
		line := 0
		for _, l := range ls {
			n := int(l.L) - 1
			switch s.fontPer {
			case paint.Word:
				n = int(l.W) - 1
			case paint.Line:
				n = line
			}
			if l.R == '\n' {
				line++
			}
			if l.L > 0 && mixed[l.L] == nil {
				mixed[l.L] = fs[n%len(fs)]
			}
		}
	}
	return fs[0], mixed, nil
}

// autoFont picks the largest of a few good fonts in which the longest word fits.
func (c *ctx) autoFont(ls []font.Letter) (font.Font, error) {
	names := []string{"ansi-shadow", "calvin-s", "future", "term"}
	if c.ascii {
		names = []string{"standard", "small", "mini", "term"}
	}
	room := c.columns()
	var last font.Font
	for _, n := range names {
		i, err := font.Find(n)
		if err != nil {
			continue
		}
		f, err := i.Open()
		if err != nil {
			return nil, err
		}
		last = f
		if room <= 0 {
			break
		}
		t := font.Defaults()
		wide, start := 0, 0
		total := 0
		for k := 0; k <= len(ls); k++ {
			if k == len(ls) || ls[k].L == 0 {
				if k > start {
					w := f.Line(ls[start:k], &t.Opts).W
					wide = max(wide, w)
					total += w + 4
				}
				start = k + 1
			}
		}
		if wide <= room && total <= room*6 {
			break
		}
	}
	if last == nil {
		return nil, fmt.Errorf("the bundled fonts are missing")
	}
	return last, nil
}

// columns is how wide text may get; 0 = no limit.
func (c *ctx) columns() int {
	s := c.set
	w := s.width
	if w < 0 {
		if w = c.w; !c.tty && s.out == "" && s.as == "" {
			w = 0 // piped: leave it to whoever reads it
			if s.fit != "" {
				w = 80
			}
		}
	}
	if w > 0 && s.width < 0 { // leave room for ornament
		w -= 2*s.margin + s.extrude
		if s.shadow != nil {
			w -= max(s.shadow[0], -s.shadow[0])
		}
		if s.box != "" {
			w -= 4 + 2*s.padX
		}
		if s.outline != "" || s.hollow || s.glow > 0 {
			w -= 2 + 2*int(math.Ceil(s.glow))
		}
		w = max(w-c.taken, 8)
	}
	return w
}

func (c *ctx) opts() font.Text {
	s := c.set
	t := font.Defaults()
	t.Mode, t.Gap, t.Smush, t.Weight, t.Slant, t.Ink, t.Style = s.mode, s.gap, s.smush, s.weight, s.slant, s.ink, s.drawn
	if c.ascii && t.Mode == raster.Auto {
		t.Mode = raster.ASCII
	}
	t.Align, t.LineGap, t.Vertical = s.align, s.lineGap, s.vertical
	return t
}

// banner sets text in the chosen font and size.
func (c *ctx) banner(text string) (*piece, error) {
	ls, over, err := c.letters(text)
	if err != nil {
		return nil, err
	}
	if len(ls) > 20000 {
		return nil, fmt.Errorf("that is a lot of text (%d characters); big letters work best with a few words", len(ls))
	}
	var friend *grid.Grid
	if c.set.with != "" {
		if friend, err = c.companion(ls); err != nil {
			return nil, err
		}
		if a := c.set.withAt; a != "above" && a != "below" {
			d := *c
			d.taken = friend.W + withGap
			c = &d
		}
	}
	f, mixed, err := c.typeface(ls, over)
	if err != nil {
		return nil, err
	}
	g := c.fitted(ls, f, mixed)
	if !c.set.steady { // rows kept for descenders and accents that never came
		g = g.TrimV()
	}
	p := c.dress(g, over)
	p.font, p.with = f.Info(), friend
	return p, nil
}

// companion draws the picture that goes next to the text. It counts as one more
// letter, so that effects can handle it.
func (c *ctx) companion(ls []font.Letter) (*grid.Grid, error) {
	p, err := art.Find(c.set.with)
	if c.set.with == "random" {
		p, err = art.Random(dice), nil
	}
	if err != nil {
		return nil, err
	}
	z := art.Size{Mode: c.set.mode, Seed: 1}
	if c.set.seeded {
		z.Seed = c.set.seed
	}
	if c.ascii && z.Mode == raster.Auto {
		z.Mode = raster.ASCII
	}
	if p.Free {
		z.H = 12
	}
	g, err := p.Draw(z)
	if err != nil {
		return nil, err
	}
	g = g.Clone()
	l, w := int16(1), int16(1)
	for _, x := range ls {
		l, w = max(l, x.L+1), max(w, x.W+1)
	}
	for i := range g.C {
		if k := &g.C[i]; !k.Empty() {
			k.L, k.W, k.N = l, w, 1
		}
	}
	return g, nil
}

// fitted lays the letters out at the size asked for.
func (c *ctx) fitted(ls []font.Letter, f font.Font, mixed map[int16]font.Font) *grid.Grid {
	s := c.set
	t := c.opts()
	t.Mixed = mixed
	info := f.Info()
	scalable := info.Kind.Scalable()
	size := func(rows int, scale float64) {
		t.Rows, t.Scale = rows, 1
		if scale > 0 {
			t.Scale = scale
		}
		if rows > 0 && !scalable {
			t.Scale = float64(rows) / float64(max(1, info.Height))
		}
	}
	room := c.columns()
	if s.fit == "" {
		size(s.rows, s.size)
		t.Width = room
		return font.Set(ls, f, &t)
	}
	if room <= 0 {
		room = 80
	}
	high := 1 << 20
	if s.fit == "screen" {
		high = max(4, c.h-2-2*s.padY)
		if s.reflect > 0 {
			high = int(float64(high) / (1 + s.reflect))
		}
	}
	try := func(k int) *grid.Grid { // k-th step up in size
		if scalable {
			size(k, 0)
		} else {
			size(0, float64(k))
		}
		return font.Set(ls, f, &t)
	}
	fits := func(g *grid.Grid) bool { return g.W <= room && g.H <= high }
	best := try(1)
	if !fits(best) { // even the smallest is too much: shrink, or let it wrap
		if !scalable {
			for _, k := range []float64{0.75, 0.6, 0.5, 0.4, 0.3, 0.2} {
				size(0, k)
				if g := font.Set(ls, f, &t); fits(g) {
					return g
				}
			}
		}
		size(0, 0)
		t.Width = room
		return font.Set(ls, f, &t)
	}
	lo, hi := 1, 2
	for hi < 300 && fits(try(hi)) {
		lo, hi = hi, hi*2
	}
	for hi-lo > 1 {
		if m := (lo + hi) / 2; fits(try(m)) {
			lo = m
		} else {
			hi = m
		}
	}
	return try(lo)
}

// plain sets text in the terminal's own characters.
func (c *ctx) plain(text string, width int) (*grid.Grid, map[int16]*paint.Mark, error) {
	ls, over, err := c.letters(text)
	if err != nil {
		return nil, nil, err
	}
	return cells(ls, width, c.set.align), over, nil
}

// cells puts one letter in one cell, wrapping between words.
func cells(ls []font.Letter, width, align int) *grid.Grid {
	var rows [][]font.Letter
	var row []font.Letter
	w, gap := 0, -1 // gap is the last place to break the row
	wide := func(l []font.Letter) (n int) {
		for _, x := range l {
			n += grid.RuneWidth(x.R)
		}
		return n
	}
	for _, l := range ls {
		if l.R == '\n' {
			rows, row, w, gap = append(rows, row), nil, 0, -1
			continue
		}
		if l.R == ' ' {
			gap = len(row)
		}
		row = append(row, l)
		w += grid.RuneWidth(l.R)
		if width > 0 && w > width {
			cut := len(row) - 1
			next := cut
			if gap > 0 {
				cut, next = gap, gap+1
			}
			rows = append(rows, row[:cut:cut])
			row = append([]font.Letter(nil), row[min(next, len(row)):]...)
			w, gap = wide(row), -1
			for i, x := range row {
				if x.R == ' ' {
					gap = i
				}
			}
		}
	}
	rows = append(rows, row)
	n := 0
	for _, r := range rows {
		n = max(n, wide(r))
	}
	g := grid.New(n, len(rows))
	for y, r := range rows {
		x := 0
		if align > 0 {
			x = (n - wide(r)) * align / 2
		}
		for _, l := range r {
			k := grid.RuneWidth(l.R)
			if k == 0 {
				continue
			}
			if l.R != ' ' {
				if d := g.At(x, y); d != nil {
					*d = grid.Cell{R: l.R, L: l.L, W: l.W, N: int16(y + 1)}
					if k == 2 && x+1 < g.W {
						g.C[y*g.W+x+1] = grid.Cell{R: grid.Wide, L: l.L, W: l.W, N: int16(y + 1)}
					}
				}
			}
			x += k
		}
	}
	return g
}

// backdrop wraps a clip in a moving scene that fills the window.
func (c *ctx) backdrop(p *clip, name string) *clip {
	d := scene.Find(name)
	var sc scene.Scene
	inner := p.draw
	q := *p
	q.w, q.h, q.still, q.cycle = 0, 0, false, 0
	bw, bh := p.w, p.h
	if s := c.set; s.out != "" || s.as != "" { // a file has no window to fill
		q.w, q.h, q.after = max(80, bw+6), max(16, bh+6), nil
		if s.width > 0 {
			q.w = max(s.width, bw)
		}
	}
	q.resize = func(w, h int) {
		sc = scene.Start(d, w, h, scene.Opts{Density: c.set.density, Seed: c.set.seed, Chars: c.ascii, Text: c.set.preview})
	}
	over := grid.New(bw, bh)
	q.draw = func(g *grid.Grid, t, dt float64) {
		if sc == nil {
			q.resize(g.W, g.H)
		}
		sc.Frame(g, t, dt)
		over.Clear()
		inner(over, t, dt)
		// Dim the scene around the letters so they stay readable.
		ox, oy := (g.W-bw)/2, (g.H-bh)/2
		for y := 0; y < g.H; y++ {
			for x := 0; x < g.W; x++ {
				near := 9 // steps to the closest letter, counting a row as two
				for dy := -3; dy <= 3; dy++ {
					for dx := -6; dx <= 6; dx++ {
						if o := over.At(x-ox+dx, y-oy+dy); o != nil && !o.Empty() {
							near = min(near, max(2*dy, -2*dy, dx, -dx))
						}
					}
				}
				k := &g.C[y*g.W+x]
				f := 0.8
				if near <= 6 {
					f = 0.15 + 0.1*float64(near)
				}
				if near <= 2 && (k.R < 0x2580 || k.R > 0x259f) { // other characters would mix with the letters
					k.R = ' '
				}
				k.FG, k.BG = dim(k.FG, f), dim(k.BG, f)
			}
		}
		g.Blit(over, ox, oy)
	}
	return &q
}

func dim(c col.C, k float64) col.C {
	if !c.Ok() {
		return c
	}
	return c.Scale(k)
}
