// Package art serves the gallery: the drawings of the original program, new
// line art, pictures computed on the fly, pixel sprites and system logos, all
// in colour.
package art

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pack"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/paint"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
)

// Size asks for a picture of a certain size; zero values mean natural size.
type Size struct {
	W, H  int     // fit inside this many columns and rows
	Scale float64 // or scale by this factor
	Mode  raster.Mode
	Seed  int64
}

// Piece is one work in the gallery.
type Piece struct {
	ID, Title, Group string
	By               string // who drew it, when that is known
	Kind             string // drawing, sprite, logo or computed
	Free             bool   // redraws itself at any size
	draw             func(z Size) (*grid.Grid, error)
}

// Draw renders the piece.
func (p *Piece) Draw(z Size) (*grid.Grid, error) { return p.draw(z) }

var (
	once   sync.Once
	pieces []*Piece
	index  map[string]*Piece
)

// All lists the gallery in display order.
func All() []*Piece {
	once.Do(func() {
		p, err := font.Archive()
		if err == nil {
			for i := range p.Entries {
				e := &p.Entries[i]
				switch e.NS {
				case 'a':
					if d, err := p.Read(e); err == nil {
						pieces = append(pieces, drawing(e.ID, d))
					}
				case 's':
					pieces = append(pieces, sprite(p, e))
				case 'l':
					pieces = append(pieces, logo(p, e))
				}
			}
		}
		pieces = append(pieces, computed()...)
		rank := map[string]int{"originals": -3, "ghosts": -2}
		kinds := map[string]int{"drawing": 0, "computed": 1, "sprite": 2, "logo": 3}
		sort.SliceStable(pieces, func(i, j int) bool {
			a, b := pieces[i], pieces[j]
			if kinds[a.Kind] != kinds[b.Kind] {
				return kinds[a.Kind] < kinds[b.Kind]
			}
			if rank[a.Group] != rank[b.Group] {
				return rank[a.Group] < rank[b.Group]
			}
			if a.Group != b.Group {
				return a.Group < b.Group
			}
			return a.ID < b.ID
		})
		index = map[string]*Piece{}
		for _, q := range pieces {
			index[q.Kind+":"+q.ID] = q
			if _, dup := index[q.ID]; !dup {
				index[q.ID] = q
			}
		}
	})
	return pieces
}

// Find looks a piece up by id ("rocket", "logo:debian") or loose name.
func Find(q string) (*Piece, error) {
	All()
	q = strings.ToLower(q)
	if p := index[q]; p != nil {
		return p, nil
	}
	id := font.Slug(strings.NewReplacer("logo:", "", "sprite:", "", "drawing:", "", "computed:", "").Replace(q))
	if p := index[id]; p != nil {
		return p, nil
	}
	for _, p := range pieces {
		if font.Slug(p.Title) == id {
			return p, nil
		}
	}
	for _, p := range pieces {
		if id != "" && strings.HasPrefix(p.ID, id) {
			return p, nil
		}
	}
	ids := make([]string, len(pieces))
	for i, p := range pieces {
		ids[i] = p.ID
	}
	if m := col.Suggest(id, ids); m != "" {
		return nil, fmt.Errorf("no art called %q (did you mean %q?)", q, m)
	}
	return nil, fmt.Errorf("no art called %q; run \"spectre art\" to browse the gallery", q)
}

// Search returns pieces whose id, title, group or kind contain every word.
func Search(words []string) []*Piece {
	var o []*Piece
next:
	for _, p := range All() {
		for _, w := range words {
			w = strings.TrimSuffix(strings.TrimPrefix(strings.ToLower(w), "tag:"), ":")
			if !strings.Contains(p.ID, w) && !strings.Contains(strings.ToLower(p.Title), w) && p.Group != w && p.Kind != w && p.Kind+"s" != w {
				continue next
			}
		}
		o = append(o, p)
	}
	return o
}

// Random picks a piece, favouring drawings and computed pictures over the many
// sprites and logos.
func Random(r *rand.Rand) *Piece {
	a := All()
	by := map[string][]*Piece{}
	for _, p := range a {
		by[p.Kind] = append(by[p.Kind], p)
	}
	k := []string{"drawing", "drawing", "drawing", "computed", "computed", "sprite", "sprite", "logo"}[r.Intn(8)]
	if len(by[k]) == 0 {
		return a[r.Intn(len(a))]
	}
	return by[k][r.Intn(len(by[k]))]
}

// ---- drawings -----------------------------------------------------------------

// Parse builds a piece from the text of an .art file.
func Parse(id string, b []byte) *Piece { return drawing(id, b) }

// drawing parses an .art file: "key: value" lines, paint commands, a line of
// three dashes, then the art itself.
func drawing(id string, b []byte) *Piece {
	head, body, _ := bytes.Cut(b, []byte("---\n"))
	p := &Piece{ID: id, Title: id, Group: "misc", Kind: "drawing"}
	var cmds []string
	for _, ln := range strings.Split(string(head), "\n") {
		k, v, ok := strings.Cut(ln, ":")
		switch {
		case ok && k == "title":
			p.Title = strings.TrimSpace(v)
		case ok && k == "group":
			p.Group = strings.TrimSpace(v)
		case ok && k == "by":
			p.By = strings.TrimSpace(v)
		case strings.TrimSpace(ln) != "" && ln[0] != '#':
			cmds = append(cmds, ln)
		}
	}
	p.draw = func(z Size) (*grid.Grid, error) {
		g := grid.FromText(string(body))
		for _, c := range cmds {
			if err := Colour(g, c); err != nil {
				return nil, fmt.Errorf("%s: %w", id, err)
			}
		}
		return fit(g, z), nil
	}
	return p
}

// fit resizes finished art to the requested size.
func fit(g *grid.Grid, z Size) *grid.Grid {
	s := z.Scale
	if s == 0 {
		s = 1
		if z.W > 0 || z.H > 0 {
			s = 100
			if z.W > 0 {
				s = min(s, float64(z.W)/float64(g.W))
			}
			if z.H > 0 {
				s = min(s, float64(z.H)/float64(g.H))
			}
			if s >= 1 { // stay crisp: whole multiples only
				s = float64(int(s))
			}
		}
	}
	if s == 1 && z.Mode == raster.Auto {
		return g
	}
	if z.Mode == raster.Auto && s != float64(int(s)) {
		return redraw(g, s)
	}
	return font.Resize(g, s, z.Mode)
}

// redraw brings line art to any size. The lines become braille, each cell
// keeping its dominant colour, on whatever lay behind them.
func redraw(g *grid.Grid, s float64) *grid.Grid {
	for i := range g.C {
		if g.C[i].R >= 0x2580 && g.C[i].R < 0x25a0 { // made of blocks: treat it as a picture
			return font.Resize(g, s, raster.Auto)
		}
	}
	w, h := max(1, int(float64(g.W)*s+0.5)), max(1, int(float64(g.H)*s+0.5))
	m := font.Sketch(g, w*2, h*4, false)
	top := uint8(0) // art made of dots leaves little ink per pixel
	for _, a := range m.A {
		top = max(top, a)
	}
	n := raster.Encode(m, raster.Braille, raster.Options{Threshold: max(1, min(44, top/2))})
	for y := 0; y < n.H; y++ {
		for x := 0; x < n.W; x++ {
			c := &n.C[y*n.W+x]
			x0, x1 := x*g.W/w, max(x*g.W/w+1, (x+1)*g.W/w)
			y0, y1 := y*g.H/h, max(y*g.H/h+1, (y+1)*g.H/h)
			var back [3]int
			filled, cells := 0, 0
			for j := y0; j < y1 && j < g.H; j++ {
				for i := x0; i < x1 && i < g.W; i++ {
					cells++
					if b := g.C[j*g.W+i].BG; b.Ok() {
						r, gr, bl := b.RGB()
						back[0], back[1], back[2], filled = back[0]+int(r), back[1]+int(gr), back[2]+int(bl), filled+1
					}
				}
			}
			if filled > 0 && 2*filled >= cells {
				c.BG = col.RGB(uint8(back[0]/filled), uint8(back[1]/filled), uint8(back[2]/filled))
			}
			if c.R == 0 {
				continue
			}
			best := -1.0
			for j := y0; j < y1 && j < g.H; j++ {
				for i := x0; i < x1 && i < g.W; i++ {
					if q := &g.C[j*g.W+i]; q.R > ' ' {
						if d := paint.Density(q.R); d > best {
							best, c.FG = d, q.FG
						}
					}
				}
			}
			if best < 0 { // borrow from the nearest coloured neighbour
				for r := 1; r < 4 && !c.FG.Ok(); r++ {
					for j := y0 - r; j <= y1+r; j++ {
						for i := x0 - r; i <= x1+r; i++ {
							if q := g.At(i, j); q != nil && q.R > ' ' && q.FG.Ok() {
								c.FG = q.FG
							}
						}
					}
				}
			}
		}
	}
	return n
}

// Colour runs one paint command on g:
//
//	base PAINT [MAP]              everything
//	rect X Y W H PAINT [MAP]      a rectangle
//	oval X Y RX RY PAINT [MAP]    an ellipse around X,Y
//	poly X,Y X,Y X,Y… PAINT [MAP] a polygon
//	chars "abc" PAINT             certain characters anywhere
//	charsin X Y W H "abc" PAINT   certain characters inside a rectangle
//	text X Y W PAINT              a run of W characters
//	on COMMAND …                  like the rest, but sets the background
//	body PAINT [MAP]              fills the inside of line art, closing small gaps
//	fill COMMAND …                like on, but only inside the body
//
// PAINT is a colour or gradient; MAP is one of the paint maps, stretched over
// the area being coloured.
func Colour(g *grid.Grid, cmd string) error {
	f := fields(cmd)
	if len(f) < 2 {
		return fmt.Errorf("bad paint command %q", cmd)
	}
	back, body := false, false
	if f[0] == "on" || f[0] == "fill" {
		back, body = true, f[0] == "fill"
		f = f[1:]
	}
	op := f[0]
	f = f[1:]
	var nums []float64
	take := func(n int) error {
		if len(f) < n {
			return fmt.Errorf("%q needs %d numbers", cmd, n)
		}
		for _, s := range f[:n] {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return fmt.Errorf("%q: %q is not a number", cmd, s)
			}
			nums = append(nums, v)
		}
		f = f[n:]
		return nil
	}
	var in func(x, y int) bool
	set := ""
	switch op {
	case "base":
		in = func(x, y int) bool { return true }
	case "body":
		back = true
		m := inside(g)
		in = func(x, y int) bool { return m[y*g.W+x] }
	case "rect", "charsin":
		if err := take(4); err != nil {
			return err
		}
		in = func(x, y int) bool {
			return float64(x) >= nums[0] && float64(y) >= nums[1] && float64(x) < nums[0]+nums[2] && float64(y) < nums[1]+nums[3]
		}
	case "text":
		if err := take(3); err != nil {
			return err
		}
		in = func(x, y int) bool {
			return float64(y) == nums[1] && float64(x) >= nums[0] && float64(x) < nums[0]+nums[2]
		}
	case "oval":
		if err := take(4); err != nil {
			return err
		}
		in = func(x, y int) bool {
			dx, dy := (float64(x)-nums[0])/(nums[2]+0.25), (float64(y)-nums[1])/(nums[3]+0.25)
			return dx*dx+dy*dy <= 1
		}
	case "poly":
		for len(f) > 0 && strings.Contains(f[0], ",") && !strings.ContainsAny(f[0], "#abcdefghijklmnopqrstuvwxyz") {
			a, b, _ := strings.Cut(f[0], ",")
			x, e1 := strconv.ParseFloat(a, 64)
			y, e2 := strconv.ParseFloat(b, 64)
			if e1 != nil || e2 != nil {
				return fmt.Errorf("bad point %q", f[0])
			}
			nums = append(nums, x, y)
			f = f[1:]
		}
		in = func(x, y int) bool {
			px, py, n, ok := float64(x), float64(y), len(nums)/2, false
			for i, j := 0, n-1; i < n; j, i = i, i+1 {
				xi, yi, xj, yj := nums[2*i], nums[2*i+1], nums[2*j], nums[2*j+1]
				if (yi > py) != (yj > py) && px < (xj-xi)*(py-yi)/(yj-yi)+xi {
					ok = !ok
				}
			}
			return ok
		}
	case "chars":
		in = func(x, y int) bool { return true }
	default:
		return fmt.Errorf("unknown paint command %q", op)
	}
	if op == "chars" || op == "charsin" {
		if len(f) < 1 {
			return errors.New("chars needs a quoted set")
		}
		set = f[0]
		f = f[1:]
	}
	if len(f) < 1 {
		return fmt.Errorf("%q has no colour", cmd)
	}
	gr, err := col.ParseGradient(f[0])
	if err != nil {
		return err
	}
	p := paint.Paint{Fill: gr}
	if len(f) > 1 {
		if p.Map = paint.ByName(f[1]); p.Map == nil {
			return fmt.Errorf("unknown map %q", f[1])
		}
	}
	// Colour a copy that holds only the chosen cells, then copy the result back.
	t := grid.New(g.W, g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			c := g.C[y*g.W+x]
			if (c.Empty() && !back) || body && !c.BG.Ok() || !in(x, y) || set != "" && !strings.ContainsRune(set, c.R) {
				continue
			}
			c.FG, c.BG = 0, 0
			if back {
				c.R = '█'
			}
			t.C[y*g.W+x] = c
		}
	}
	p.Apply(t, 0)
	for i := range t.C {
		if t.C[i].FG.Ok() {
			if back {
				g.C[i].BG = t.C[i].FG
				if g.C[i].R == 0 {
					g.C[i].R = ' '
				}
			} else {
				g.C[i].FG = t.C[i].FG
			}
		}
	}
	return nil
}

// inside marks every cell that cannot be reached from the edge of the canvas
// without crossing a line. Gaps of one or two characters count as closed.
func inside(g *grid.Grid) []bool {
	w, h := g.W+6, g.H+4
	shut, out := make([]bool, w*h), make([]bool, w*h)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			if !g.C[y*g.W+x].Empty() {
				i := (y+2)*w + x + 3
				shut[i-1], shut[i], shut[i+1] = true, true, true
			}
		}
	}
	todo := []int{0}
	out[0] = true
	for len(todo) > 0 {
		i := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		x := i % w
		for _, j := range [4]int{i - 1, i + 1, i - w, i + w} {
			if j < 0 || j >= w*h || (j == i-1 && x == 0) || (j == i+1 && x == w-1) || shut[j] || out[j] {
				continue
			}
			out[j] = true
			todo = append(todo, j)
		}
	}
	m := make([]bool, g.W*g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			i := (y+2)*w + x + 3
			ink := !g.C[y*g.W+x].Empty()
			m[y*g.W+x] = ink || !out[i] && !out[i-1] && !out[i+1]
		}
	}
	return m
}

// fields splits on spaces but keeps "quoted parts" whole.
func fields(s string) []string {
	var o []string
	for s = strings.TrimSpace(s); s != ""; s = strings.TrimSpace(s) {
		if s[0] == '"' {
			if e := strings.IndexByte(s[1:], '"'); e >= 0 {
				o = append(o, s[1:1+e])
				s = s[e+2:]
				continue
			}
		}
		e := strings.IndexByte(s, ' ')
		if e < 0 {
			e = len(s)
		}
		o = append(o, s[:e])
		s = s[e:]
	}
	return o
}

// ---- pixel sprites --------------------------------------------------------------

// Pixels is a small picture with transparent holes (unset colours).
type Pixels struct {
	W, H int
	P    []col.C
}

func unpackSprite(d []byte) (*Pixels, error) {
	if len(d) < 3 || len(d) != 3+int(d[2])*3+int(d[0])*int(d[1]) {
		return nil, errors.New("damaged sprite")
	}
	s := &Pixels{W: int(d[0]), H: int(d[1])}
	n := int(d[2])
	for _, i := range d[3+3*n:] {
		var c col.C
		if i > 0 && int(i) <= n {
			q := d[3+3*(int(i)-1):]
			c = col.RGB(q[0], q[1], q[2])
		}
		s.P = append(s.P, c)
	}
	return s, nil
}

// Grid draws the pixels with half blocks, k screen pixels per picture pixel.
func (s *Pixels) Grid(k int) *grid.Grid {
	k = max(1, k)
	at := func(x, y int) col.C {
		x, y = x/k, y/k
		if x >= s.W || y >= s.H {
			return 0
		}
		return s.P[y*s.W+x]
	}
	g := grid.New(s.W*k, (s.H*k+1)/2)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			u, d := at(x, 2*y), at(x, 2*y+1)
			c := &g.C[y*g.W+x]
			switch {
			case u.Ok() && d.Ok():
				c.R, c.FG, c.BG = '▀', u, d
			case u.Ok():
				c.R, c.FG = '▀', u
			case d.Ok():
				c.R, c.FG = '▄', d
			}
		}
	}
	return g
}

func sprite(p *pack.Pack, e *pack.Entry) *Piece {
	t := strings.ReplaceAll(e.ID, "-", " ")
	return &Piece{ID: e.ID, Title: t, Group: e.Meta, Kind: "sprite", draw: func(z Size) (*grid.Grid, error) {
		d, err := p.Read(e)
		if err != nil {
			return nil, err
		}
		s, err := unpackSprite(d)
		if err != nil {
			return nil, err
		}
		k := 1
		switch {
		case z.Scale > 0:
			if z.Scale < 1 {
				return font.Resize(s.Grid(1), z.Scale, raster.Auto), nil
			}
			k = int(z.Scale + 0.5)
		case z.W > 0 || z.H > 0:
			k = 100
			if z.W > 0 {
				k = min(k, z.W/s.W)
			}
			if z.H > 0 {
				k = min(k, z.H*2/s.H)
			}
			if k < 1 {
				return fit(s.Grid(1), z), nil
			}
		}
		return s.Grid(k), nil
	}}
}

// ---- system logos ---------------------------------------------------------------

var logoCols = map[string]col.C{
	"black": col.Hex(0x4a4a4a), "red": col.Hex(0xe5484d), "green": col.Hex(0x3fbf5f), "yellow": col.Hex(0xe5c04b), "blue": col.Hex(0x4a8ef0),
	"magenta": col.Hex(0xc860d8), "cyan": col.Hex(0x38c6d9), "white": col.Hex(0xe8e8e8), "default": col.Hex(0xc8c8c8),
	"light_black": col.Hex(0x808080), "light_red": col.Hex(0xff7b72), "light_green": col.Hex(0x7ee787), "light_yellow": col.Hex(0xffe066),
	"light_blue": col.Hex(0x79b8ff), "light_magenta": col.Hex(0xe39ff6), "light_cyan": col.Hex(0x76e4f7), "light_white": col.Hex(0xffffff),
}

func logo(p *pack.Pack, e *pack.Entry) *Piece {
	name, spec, _ := strings.Cut(e.Meta, "\x1f")
	if name == "" {
		name = e.ID
	}
	return &Piece{ID: e.ID, Title: name, Group: "systems", Kind: "logo", draw: func(z Size) (*grid.Grid, error) {
		d, err := p.Read(e)
		if err != nil {
			return nil, err
		}
		var cs []col.C
		for _, s := range strings.Split(spec, ",") {
			c, ok := logoCols[s]
			switch {
			case ok:
			case strings.HasPrefix(s, "x"):
				n, _ := strconv.Atoi(s[1:])
				c = col.Xterm(uint8(n))
			case strings.HasPrefix(s, "r"):
				var r, g, b int
				fmt.Sscanf(s[1:], "%d;%d;%d", &r, &g, &b)
				c = col.RGB(uint8(r), uint8(g), uint8(b))
			default:
				c = logoCols["default"]
			}
			cs = append(cs, c)
		}
		var rows [][]grid.Cell
		w := 0
		cur := cs[0]
		for _, ln := range strings.Split(string(d), "\n") {
			var row []grid.Cell
			rs := []rune(ln)
			for i := 0; i < len(rs); i++ {
				if rs[i] == '$' && i+1 < len(rs) {
					if n := rs[i+1]; n >= '1' && n <= '9' {
						if int(n-'1') < len(cs) {
							cur = cs[n-'1']
						}
						i++
						continue
					} else if n == '$' {
						i++
					}
				}
				k := grid.RuneWidth(rs[i])
				if k == 0 {
					continue
				}
				row = append(row, grid.Cell{R: rs[i], FG: cur})
				if k == 2 {
					row = append(row, grid.Cell{R: grid.Wide, FG: cur})
				}
			}
			rows = append(rows, row)
			w = max(w, len(row))
		}
		g := grid.New(w, len(rows))
		for y, row := range rows {
			copy(g.Row(y), row)
		}
		return fit(g.Trim(), z), nil
	}}
}
