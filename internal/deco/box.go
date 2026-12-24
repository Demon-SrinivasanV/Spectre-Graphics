package deco

import (
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// BoxStyle holds the characters of a frame: corners tl tr bl br, the four sides
// (which may be repeating patterns), and optionally the inner junctions.
type BoxStyle struct {
	Name                     string
	TL, TR, BL, BR           string
	Top, Bottom, Left, Right string
	Tees                     string // ┬ ┴ ├ ┤ ┼
}

// BoxOrder lists the frame styles in display order.
var BoxOrder = []string{"single", "rounded", "heavy", "double", "double-side", "double-top", "dashed", "dotted", "ascii", "stars", "hash",
	"block", "inner", "outer", "shade", "wave", "zigzag", "stitch", "corners", "brackets", "beads", "vines", "film", "window", "scroll", "hearts", "notes", "lines", "arrows", "chain", "hazard", "checker"}

// Boxes maps style names to frames.
var Boxes = map[string]BoxStyle{}

func init() {
	for _, l := range strings.Split(strings.TrimSpace(boxTable), "\n") {
		f := strings.Split(l, "\t")
		b := BoxStyle{Name: f[0], TL: f[1], TR: f[2], BL: f[3], BR: f[4], Top: f[5], Bottom: f[6], Left: f[7], Right: f[8]}
		if len(f) > 9 {
			b.Tees = f[9]
		}
		Boxes[b.Name] = b
	}
}

const boxTable = `
single	┌	┐	└	┘	─	─	│	│	┬┴├┤┼
rounded	╭	╮	╰	╯	─	─	│	│	┬┴├┤┼
heavy	┏	┓	┗	┛	━	━	┃	┃	┳┻┣┫╋
double	╔	╗	╚	╝	═	═	║	║	╦╩╠╣╬
double-side	╓	╖	╙	╜	─	─	║	║	╥╨╟╢╫
double-top	╒	╕	╘	╛	═	═	│	│	╤╧╞╡╪
dashed	┌	┐	└	┘	╌	╌	╎	╎	┬┴├┤┼
dotted	·	·	·	·	·	·	·	·
ascii	+	+	+	+	-	-	|	|	+++++
stars	*	*	*	*	*	*	*	*
hash	#	#	#	#	#	#	#	#
block	█	█	█	█	▀	▄	█	█
inner	▗	▖	▝	▘	▄	▀	▐	▌
outer	▛	▜	▙	▟	▀	▄	▌	▐
shade	░	░	░	░	░	░	░	░
wave	∿	∿	∿	∿	∿	∿	≀	≀
zigzag	◢	◣	◥	◤	▲	▼	◀	▶
stitch	┌	┐	└	┘	╶╴	╶╴	╎	╎
corners	┏━	━┓	┗━	━┛	 	 	 	 
brackets	⎡	⎤	⎣	⎦	 	 	⎢	⎥
beads	◯	◯	◯	◯	─◦	─◦	◦	◦
vines	❦	❧	❧	❦	~	~	§	§
film	▛	▜	▙	▟	▀▔	▄▁	▌	▐
window	╭	╮	╰	╯	─	─	│	│
scroll	╭	╮	╰	╯	~	~	(	)
hearts	♥	♥	♥	♥	─♥	─♥	♥	♥
notes	♪	♫	♫	♪	─♪	─♫	♪	♫
lines	 	 	 	 	▔	▁	 	 
arrows	↘	↙	↗	↖	→	←	↑	↓
chain	◉	◉	◉	◉	═╪	═╪	╫	╫
hazard	▞	▞	▞	▞	▞	▞	▞	▞
checker	▀	▀	▄	▄	▀▄	▄▀	█	█
`

// join returns the line character with arms up(1) down(2) left(4) right(8).
func (b BoxStyle) join(v int) rune {
	one := func(s string) rune { return []rune(s)[0] }
	t := []rune(b.Tees)
	if len(t) != 5 {
		t = []rune("┬┴├┤┼")
	}
	switch v {
	case 1, 2, 3:
		return one(b.Left)
	case 4, 8, 12:
		return one(b.Top)
	case 10:
		return one(b.TL)
	case 6:
		return one(b.TR)
	case 9:
		return one(b.BL)
	case 5:
		return one(b.BR)
	case 14:
		return t[0]
	case 13:
		return t[1]
	case 11:
		return t[2]
	case 7:
		return t[3]
	}
	return t[4]
}

// Frame describes a border to put around a piece.
type Frame struct {
	Style         string
	PadX, PadY    int
	Title, Footer string
	Fill          *col.Gradient
	Shift         float64 // moves the border colours, for animation
	Back          col.C   // colour inside the frame
	Width         int     // minimum outer width; 0 = hug the content
}

// Box draws the frame around g, centring it.
func Box(g *grid.Grid, f Frame) *grid.Grid {
	b, ok := Boxes[f.Style]
	if !ok {
		b = Boxes["rounded"]
	}
	in := max(g.W, max(grid.StringWidth(f.Title), grid.StringWidth(f.Footer))+2) + 2*f.PadX
	h := g.H + 2*f.PadY
	extra := 0
	if b.Name == "window" {
		extra = 2 // a title bar with three buttons
		in = max(in, 9+grid.StringWidth(f.Title))
	}
	in = max(in, f.Width-2)
	out := grid.New(in+2, h+2+extra)
	if f.Back.Ok() {
		e := 0 // the colour reaches under the frame, or the edge would look torn
		if b.Name == "inner" {
			e = 1
		}
		for y := e; y < out.H-e; y++ {
			for x := e; x < out.W-e; x++ {
				out.SetBG(x, y, f.Back)
			}
		}
	}
	per := float64(2*(out.W-1) + 4*(out.H-1))
	paint := func(x, y int) col.C {
		if f.Fill == nil {
			return 0
		}
		var d float64 // distance along the edge, clockwise from the top left
		switch {
		case y == 0:
			d = float64(x)
		case x == out.W-1:
			d = float64(out.W-1) + 2*float64(y)
		case y == out.H-1:
			d = float64(out.W-1) + 2*float64(out.H-1) + float64(out.W-1-x)
		default:
			d = 2*float64(out.W-1) + 2*float64(out.H-1) + 2*float64(out.H-1-y)
		}
		u := d / per
		if !f.Fill.Cyclic && !f.Fill.Hard { // meet in the same colour
			u *= 2
		}
		return f.Fill.At(u - f.Shift)
	}
	set := func(x, y int, r rune) {
		if r != ' ' {
			out.Set(x, y, r, paint(x, y))
		}
	}
	top, bot, left, right := []rune(b.Top), []rune(b.Bottom), []rune(b.Left), []rune(b.Right)
	tl, tr, bl, br := []rune(b.TL), []rune(b.TR), []rune(b.BL), []rune(b.BR)
	for x := 1; x < out.W-1; x++ {
		set(x, 0, top[(x-1)%len(top)])
		set(x, out.H-1, bot[(x-1)%len(bot)])
	}
	for y := 1; y < out.H-1; y++ {
		set(0, y, left[(y-1)%len(left)])
		set(out.W-1, y, right[(y-1)%len(right)])
	}
	for i, r := range tl {
		set(i, 0, r)
	}
	for i, r := range bl {
		set(i, out.H-1, r)
	}
	for i, r := range tr {
		set(out.W-len(tr)+i, 0, r)
	}
	for i, r := range br {
		set(out.W-len(br)+i, out.H-1, r)
	}
	if extra > 0 {
		for i, c := range []uint32{0xff5f57, 0xfebc2e, 0x28c840} {
			out.Set(2+2*i, 1, '●', col.Hex(c))
		}
		for x := 1; x < out.W-1; x++ {
			set(x, 2, '─')
		}
		set(0, 2, '├')
		set(out.W-1, 2, '┤')
		if f.Title != "" {
			out.Put(max(9, (out.W-grid.StringWidth(f.Title))/2), 1, f.Title, col.Hex(0xc8c8d0))
		}
	} else if f.Title != "" {
		x := max(1, (out.W-grid.StringWidth(f.Title)-2)/2)
		out.Put(x, 0, " "+f.Title+" ", paint(x, 0), grid.Bold)
	}
	if f.Footer != "" {
		x := max(1, out.W-grid.StringWidth(f.Footer)-4)
		out.Put(x, out.H-1, " "+f.Footer+" ", paint(x, out.H-1))
	}
	over(out, g, 1+(in-g.W)/2, 1+f.PadY+extra)
	return out
}
