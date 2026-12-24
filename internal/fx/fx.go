// Package fx brings finished text and art to life. An effect takes the piece as
// it looks at this moment and draws it, moved, lit or half assembled, onto a
// canvas. Entrances run once from nothing to the finished piece (or backwards,
// as exits); loops go on for as long as you like and can be stacked.
package fx

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/paint"
)

// Effect is one animation.
type Effect struct {
	Name, About string
	Secs        float64 // natural length of an entrance; 0 for loops
	Room        int     // rows of free space it likes above and below; -1 = as many as the piece has
	f           func(e *Env, t, p float64)
}

// Loop reports whether the effect has no natural end.
func (f *Effect) Loop() bool { return f.Secs == 0 }

type rect struct{ x0, y0, x1, y1 int } // x1, y1 are one past the end

func (r rect) mid() (float64, float64) {
	return float64(r.x0+r.x1) / 2, float64(r.y0+r.y1) / 2
}

// Env is the stage an effect works on. Src and Dst both cover the whole canvas.
type Env struct {
	W, H     int
	X, Y     int // the piece's top left corner
	PW, PH   int // and its size
	Src, Dst *grid.Grid
	Grad     *col.Gradient // accent colours, nil for the effect's own
	Seed     int
	Chars    bool // plain ASCII only
	letter   []rect
	last     int // highest letter number
}

// NewEnv prepares a w×h canvas for a piece sitting at x,y.
func NewEnv(piece *grid.Grid, w, h, x, y int) *Env {
	e := &Env{W: w, H: h, X: x, Y: y, PW: max(piece.W, 1), PH: max(piece.H, 1)}
	for i := range piece.C {
		e.last = max(e.last, int(piece.C[i].L))
	}
	art := e.last == 0
	if art {
		e.last = (piece.W + 5) / 6
	}
	e.letter = make([]rect, e.last+1)
	for i := range e.letter {
		e.letter[i] = rect{1 << 30, 1 << 30, -1, -1}
	}
	for i, c := range piece.C {
		if c.Empty() {
			continue
		}
		cx, cy, l := i%piece.W, i/piece.W, int(c.L)
		if art {
			l = cx/6 + 1
		}
		if l < 1 {
			continue
		}
		r := &e.letter[l]
		r.x0, r.y0, r.x1, r.y1 = min(r.x0, cx+x), min(r.y0, cy+y), max(r.x1, cx+x+1), max(r.y1, cy+y+1)
	}
	for i := range e.letter {
		if e.letter[i].x1 < 0 {
			e.letter[i] = rect{x, y, x + 1, y + 1}
		}
	}
	return e
}

// Letters is the number of letters on stage.
func (e *Env) Letters() int { return e.last }

// Draw runs the effect: t is seconds, p the progress of an entrance.
func (f *Effect) Draw(e *Env, t, p float64) { f.f(e, t, p) }

// ---- helpers -----------------------------------------------------------------------

// each visits every visible cell. l is the letter it belongs to; for art, slices
// six columns wide stand in for letters.
func (e *Env) each(f func(x, y, l int, c grid.Cell)) {
	for y := 0; y < e.H; y++ {
		for x := 0; x < e.W; x++ {
			c := e.Src.C[y*e.W+x]
			if c.Empty() || c.R == grid.Wide {
				continue
			}
			l := int(c.L)
			if l < 1 || l > e.last {
				l = min(e.last, max(1, (x-e.X)/6+1))
			}
			f(x, y, l, c)
		}
	}
}

func (e *Env) put(x, y int, c grid.Cell) {
	if x < 0 || y < 0 || x >= e.W || y >= e.H || c.Empty() {
		return
	}
	d := &e.Dst.C[y*e.W+x]
	if !c.BG.Ok() {
		c.BG = d.BG
	}
	*d = c
	if x+1 < e.W && grid.RuneWidth(c.R) == 2 {
		e.Dst.C[y*e.W+x+1] = grid.Cell{R: grid.Wide, BG: c.BG}
	}
}

// under draws only where nothing has been drawn yet.
func (e *Env) under(x, y int, c grid.Cell) {
	if x >= 0 && y >= 0 && x < e.W && y < e.H && e.Dst.C[y*e.W+x].R == 0 {
		e.put(x, y, c)
	}
}

func (e *Env) at(x, y float64) grid.Cell {
	if c := e.Src.At(int(math.Floor(x)), int(math.Floor(y))); c != nil && c.R != grid.Wide {
		return *c
	}
	return grid.Cell{}
}

func (e *Env) mid() (float64, float64) {
	return float64(e.X) + float64(e.PW)/2, float64(e.Y) + float64(e.PH)/2
}

// u and v are positions across and down the piece, 0..1.
func (e *Env) u(x int) float64 { return clamp((float64(x-e.X) + 0.5) / float64(e.PW)) }
func (e *Env) v(y int) float64 { return clamp((float64(y-e.Y) + 0.5) / float64(e.PH)) }

func (e *Env) rnd(x, y, salt int) float64 { return hash(x*31+salt*7+e.Seed, y*17+salt) }

func (e *Env) grad(s string) *col.Gradient {
	if e.Grad != nil {
		return e.Grad
	}
	if g := col.Get(s); g != nil {
		return g
	}
	g, ok := cache[s]
	if !ok {
		g, _ = col.ParseGradient(s)
		cache[s] = g
	}
	return g
}

var cache = map[string]*col.Gradient{}

// glyph picks a changing random character.
func (e *Env) glyph(set string, x, y int, t float64) rune {
	r := []rune(set)
	if e.Chars {
		r = []rune("#$%&*+=?@ABCDEFGHKMNPRSTWXZ0123456789<>/\\|")
	}
	return r[int(e.rnd(x, y, int(t*14)+3)*float64(len(r)))%len(r)]
}

// alt picks a character that suits the terminal.
func (e *Env) alt(uni, ascii rune) rune {
	if e.Chars {
		return ascii
	}
	return uni
}

const (
	secret   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789#$%&@*+=<>?/\\|░▒▓█▀▄▌▐ΔΣΨΩλπ"
	katakana = "ｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄﾅﾆﾇﾈﾉﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓﾔﾕﾖﾗﾘﾙﾚﾛﾜﾝ0123456789Z:.=*+-<>"
)

func fg(c grid.Cell) col.C {
	if c.FG.Ok() {
		return c.FG
	}
	return col.Hex(0xc8ccd8)
}

// lit scales a cell's brightness; above 1 it heads for white.
func lit(c grid.Cell, k float64) grid.Cell {
	f := func(v col.C) col.C {
		if !v.Ok() {
			return v
		}
		if k > 1 {
			return col.Lerp(v, col.Hex(0xffffff), min(1, k-1))
		}
		return v.Scale(math.Max(k, 0))
	}
	c.FG, c.BG = f(fg(c)), f(c.BG)
	return c
}

// tint blends a cell towards a colour.
func tint(c grid.Cell, to col.C, k float64) grid.Cell {
	c.FG = col.Lerp(fg(c), to, clamp(k))
	if c.BG.Ok() {
		c.BG = col.Lerp(c.BG, to, clamp(k))
	}
	return c
}

// melt shows a cell k of the way there: a denser and denser shade, then itself.
func (e *Env) melt(c grid.Cell, k float64) grid.Cell {
	if k >= 1 {
		return c
	}
	if k <= 0 {
		return grid.Cell{}
	}
	s := []rune("·░▒▓")
	if e.Chars {
		s = []rune(".:+#")
	}
	c.R, c.BG = s[min(3, int(k*4))], 0
	return c
}

func clamp(v float64) float64 {
	if !(v > 0) { // also true for NaN
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// part is the progress of something that starts at a and lasts d.
func part(p, a, d float64) float64 { return clamp((p - a) / math.Max(d, 1e-9)) }

func smooth(v float64) float64 { v = clamp(v); return v * v * (3 - 2*v) }
func out(v float64) float64    { v = 1 - clamp(v); return 1 - v*v*v }
func in(v float64) float64     { v = clamp(v); return v * v * v }
func back(v float64) float64 { // overshoots, then settles
	v = clamp(v) - 1
	return 1 + 2.7*v*v*v + 1.7*v*v
}
func bounce(v float64) float64 {
	v = clamp(v)
	switch {
	case v < 1/2.75:
		return 7.5625 * v * v
	case v < 2/2.75:
		v -= 1.5 / 2.75
		return 7.5625*v*v + 0.75
	case v < 2.5/2.75:
		v -= 2.25 / 2.75
		return 7.5625*v*v + 0.9375
	}
	v -= 2.625 / 2.75
	return 7.5625*v*v + 0.984375
}
func frac(v float64) float64 { return v - math.Floor(v) }
func rnd(v float64) int      { return int(math.Round(v)) }
func hash(a, b int) float64 {
	h := uint32(a)*374761393 + uint32(b)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64((h^h>>16)&0xffffff) / 0x1000000
}

var hx = col.Hex
var noise, fbm = paint.Noise, paint.FBM

// ---- catalogue ----------------------------------------------------------------------

// All lists the effects, entrances first, each half in alphabetical order.
func All() []*Effect { return list }

var list = func() []*Effect {
	var a, b []*Effect
	for i := range entrances {
		a = append(a, &entrances[i])
	}
	for i := range loops {
		b = append(b, &loops[i])
	}
	for _, l := range [][]*Effect{a, b} {
		sort.Slice(l, func(i, j int) bool { return l[i].Name < l[j].Name })
	}
	return append(a, b...)
}()

// Find returns an effect by name or explains what went wrong.
func Find(name string) (*Effect, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	var names []string
	for _, f := range list {
		if f.Name == n {
			return f, nil
		}
		names = append(names, f.Name)
	}
	if m := col.Suggest(n, names); m != "" {
		return nil, fmt.Errorf("no effect called %q (did you mean %q?)", name, m)
	}
	return nil, fmt.Errorf("no effect called %q; run \"spectre fx\" to see them all", name)
}

// ---- shows --------------------------------------------------------------------------

// Show strings effects together: an entrance, any number of loops, an exit.
type Show struct {
	In, Out           *Effect
	Loops             []*Effect
	InSecs, OutSecs   float64 // 0 = the effect's own length
	Hold              float64 // seconds between entrance and exit; 0 = for ever when nothing else ends it
	Speed             float64 // 1 = normal
	Grad              *col.Gradient
	Chars             bool
	piece, tmp1, tmp2 *grid.Grid
	env               *Env
}

// ParseShow reads a list such as "decrypt", "wave,shine" or "type,neon,burn":
// the first entrance opens, a second one closes, loops run throughout.
func ParseShow(s string) (*Show, error) {
	sh := &Show{Speed: 1}
	for _, n := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '+' || r == ' ' }) {
		f, err := Find(n)
		if err != nil {
			return nil, err
		}
		switch {
		case f.Loop():
			sh.Loops = append(sh.Loops, f)
		case sh.In == nil:
			sh.In = f
		case sh.Out == nil:
			sh.Out = f
		default:
			return nil, fmt.Errorf("%q: an entrance and an exit are already set", n)
		}
	}
	if sh.In == nil && len(sh.Loops) == 0 {
		return nil, fmt.Errorf("no effect given")
	}
	return sh, nil
}

func (s *Show) speed() float64 {
	if s.Speed <= 0 {
		return 1
	}
	return s.Speed
}

func length(f *Effect, own float64) float64 {
	if f == nil {
		return 0
	}
	if own > 0 {
		return own
	}
	return f.Secs
}

// Length is how long the show runs, or 0 if it never ends.
func (s *Show) Length() float64 {
	if s.Hold <= 0 && len(s.Loops) > 0 && s.Out == nil {
		return 0
	}
	hold := s.Hold
	if hold <= 0 && s.Out != nil {
		hold = 1.6
	}
	return (length(s.In, s.InSecs)+length(s.Out, s.OutSecs))/s.speed() + hold
}

// Room is the free space above and below a piece of h rows that the effects
// would like.
func (s *Show) Room(h int) (n int) {
	for _, f := range append([]*Effect{s.In, s.Out}, s.Loops...) {
		if f != nil && f.Room < 0 {
			n = max(n, h)
		} else if f != nil {
			n = max(n, f.Room)
		}
	}
	return n
}

// Frame draws moment t of the show onto dst, with the piece's corner at x,y.
// piece must keep its size from frame to frame; its colours may change.
func (s *Show) Frame(dst, piece *grid.Grid, x, y int, t float64) {
	if s.env == nil || s.env.W != dst.W || s.env.H != dst.H || s.env.PW != max(piece.W, 1) || s.env.PH != max(piece.H, 1) || s.env.X != x || s.env.Y != y {
		s.env = NewEnv(piece, dst.W, dst.H, x, y)
		s.env.Grad, s.env.Chars = s.Grad, s.Chars
		s.piece, s.tmp1, s.tmp2 = grid.New(dst.W, dst.H), grid.New(dst.W, dst.H), grid.New(dst.W, dst.H)
	}
	e := s.env
	src := s.piece
	src.Clear()
	src.Blit(piece, x, y)
	end := s.Length()
	in, hold := length(s.In, s.InSecs)/s.speed(), 0.0
	if s.Out != nil {
		hold = end - length(s.Out, s.OutSecs)/s.speed()
	}
	run := append([]*Effect(nil), s.Loops...)
	p := 0.0
	switch {
	case s.In != nil && t < in:
		run, p = append(run, s.In), t/in
	case s.Out != nil && t >= hold:
		run, p = append(run, s.Out), clamp(1-(t-hold)/math.Max(end-hold, 1e-9))
	}
	if len(run) > 0 && !run[len(run)-1].Loop() && p <= 0 || end > 0 && s.Out != nil && t >= end {
		return // not there yet, or gone
	}
	next := s.tmp1
	for i, f := range run {
		e.Src, e.Dst = src, next
		if i == len(run)-1 {
			e.Dst = dst
		} else {
			next.Clear()
		}
		f.f(e, t*s.speed(), p)
		src = next
		if next = s.tmp2; i%2 == 1 {
			next = s.tmp1
		}
	}
	if len(run) == 0 {
		dst.Blit(src, 0, 0)
	}
}
