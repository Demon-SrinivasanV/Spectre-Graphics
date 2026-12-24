package pix

import (
	"bytes"
	"encoding/xml"
	"image/color"
	"io"
	"math"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// player shows a saved SVG the way a browser does, as far as our files need it.
type player struct {
	t      *testing.T
	file   []byte
	total  float64            // seconds of the loop
	until  map[string]float64 // keyframes of visibility: the share that is seen
	spans  map[string][2]string
	tracks map[string][]key
}

func number(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func colour(t *testing.T, s string) col.C {
	t.Helper()
	if len(s) == 4 {
		s = "#" + strings.Repeat(s[1:2], 2) + strings.Repeat(s[2:3], 2) + strings.Repeat(s[3:4], 2)
	}
	v, err := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if err != nil || len(s) != 7 {
		t.Fatalf("colour %q", s)
	}
	return col.Hex(uint32(v))
}

func newPlayer(t *testing.T, file []byte) *player {
	t.Helper()
	p := &player{t: t, file: file, until: map[string]float64{}, spans: map[string][2]string{}, tracks: map[string][]key{}}
	css := string(file)
	if m := regexp.MustCompile(`\.v\{visibility:hidden;animation:([\d.]+)s steps\(1\) infinite\}`).FindStringSubmatch(css); m != nil {
		p.total = number(t, m[1])
	}
	for _, m := range regexp.MustCompile(`@keyframes (k\d+)\{0%\{visibility:visible\}([\d.]+)%\{visibility:hidden\}\}`).FindAllStringSubmatch(css, -1) {
		p.until[m[1]] = number(t, m[2])
	}
	for _, m := range regexp.MustCompile(`\.(v\d+)\{animation-name:(k\d+);animation-delay:(-?[\d.]+)s\}`).FindAllStringSubmatch(css, -1) {
		p.spans[m[1]] = [2]string{m[2], m[3]}
	}
	step := regexp.MustCompile(`([\d.]+)%\{color:(#\w+)\}`)
	for _, m := range regexp.MustCompile(`@keyframes (t\d+)\{0%,to\{color:(#\w+)\}((?:[\d.]+%\{color:#\w+\})*)\}`).FindAllStringSubmatch(css, -1) {
		ks := []key{{0, colour(t, m[2])}}
		for _, s := range step.FindAllStringSubmatch(m[3], -1) {
			ks = append(ks, key{number(t, s[1]), colour(t, s[2])})
		}
		p.tracks[m[1]] = append(ks, key{100, ks[0].c})
	}
	return p
}

// seen tells whether something of these classes is visible after s seconds.
func (p *player) seen(class string, s float64) bool {
	c := strings.Fields(class)
	if len(c) < 2 || c[0] != "v" {
		return true
	}
	v, ok := p.spans[c[1]]
	if !ok {
		p.t.Fatalf("class %q has no rule", c[1])
	}
	at := math.Mod(s-number(p.t, v[1]), p.total) / p.total * 100
	return at < p.until[v[0]]
}

func (p *player) track(name string, s, total float64) col.C {
	ks := p.tracks[name]
	if len(ks) == 0 {
		p.t.Fatalf("colour animation %q has no rule", name)
	}
	at := s / total * 100
	for i := 1; ; i++ {
		if at <= ks[i].at {
			a, b, k := ks[i-1], ks[i], 0.0
			if b.at > a.at {
				k = (at - a.at) / (b.at - a.at)
			}
			r0, g0, b0 := a.c.RGB()
			r1, g1, b1 := b.c.RGB()
			mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*k + 0.5) }
			return col.RGB(mix(r0, r1), mix(g0, g1), mix(b0, b1))
		}
	}
}

// view is what there is to see: colours by pixel, and letters by cell.
type view struct {
	w, h    int
	px      []col.C
	letters map[[2]int]rune
	inks    map[[2]int]col.C
}

var steps = regexp.MustCompile(`([Mm])(-?\d+)(?: ?)(-?\d+)h([\d.]+)v([\d.]+)h-[\d.]+z`)

func (p *player) show(s, total float64, w, h int) *view {
	o := &view{w: w, h: h, px: make([]col.C, w*h), letters: map[[2]int]rune{}, inks: map[[2]int]col.C{}}
	type level struct {
		seen bool
		ink  col.C
		text []string
	}
	stack := []level{{seen: true}}
	d := xml.NewDecoder(bytes.NewReader(p.file))
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return o
		}
		if err != nil {
			p.t.Fatal(err)
		}
		switch e := tok.(type) {
		case xml.StartElement:
			v := stack[len(stack)-1]
			v.text = nil
			at := map[string]string{}
			for _, a := range e.Attr {
				at[a.Name.Local] = a.Value
			}
			v.seen = v.seen && p.seen(at["class"], s)
			if at["color"] != "" {
				v.ink = colour(p.t, at["color"])
			}
			for _, c := range strings.Fields(at["class"]) {
				if c[0] == 't' {
					v.ink = p.track(c, s, total)
				}
			}
			switch e.Name.Local {
			case "text":
				v.text = []string{at["x"], at["y"]}
			case "path":
				x, y := 0, 0
				for _, m := range steps.FindAllStringSubmatch(at["d"], -1) {
					if m[1] == "M" {
						x, y = 0, 0
					}
					x, y = x+int(number(p.t, m[2])), y+int(number(p.t, m[3]))
					for j := 0; v.seen && j < int(number(p.t, m[5])); j++ {
						for i := 0; i < int(number(p.t, m[4])); i++ {
							if x+i < w && y+j < h {
								o.px[(y+j)*w+x+i] = v.ink
							}
						}
					}
				}
			}
			stack = append(stack, v)
		case xml.CharData:
			v := stack[len(stack)-1]
			if v.text == nil || !v.seen {
				break
			}
			xs, ys := strings.Fields(v.text[0]), strings.Fields(v.text[1])
			for i, r := range []rune(string(e)) {
				k := [2]int{int(number(p.t, xs[i])), int(number(p.t, ys[min(i, len(ys)-1)]))}
				if was, ok := o.letters[k]; ok {
					p.t.Errorf("%q and %q in one place", was, r)
				}
				o.letters[k], o.inks[k] = r, v.ink
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
}

func far(a, b col.C) bool {
	r0, g0, b0 := a.RGB()
	r1, g1, b1 := b.RGB()
	return abs(int(r0)-int(r1)) > 4 || abs(int(g0)-int(g1)) > 4 || abs(int(b0)-int(b1)) > 4
}

// A saved film has to show every frame at its time, with every letter and block
// in its place and colour.
func TestSVG(t *testing.T) {
	for seed := int64(1); seed <= 6; seed++ {
		rnd := rand.New(rand.NewSource(seed))
		const w, h = 26, 7
		frames := []int{1, 2, 3, 5, 8, 12}[seed-1]
		signs := []rune("AbcXYZ019<&>\"'é#  ─│┌┘█▓▒░▀▄▌▐▚▟")
		ink := func() col.C { return col.HSV(float64(rnd.Intn(24))/24, 0.8, 0.9) }
		var fs []*grid.Grid
		kind := make([]int, w*h) // 0 stays, 1 changes its colour, 2 changes altogether
		for i := range kind {
			kind[i] = rnd.Intn(3)
		}
		for f := 0; f < frames; f++ {
			g := grid.New(w, h)
			for i := range g.C {
				c := &g.C[i]
				if f > 0 {
					*c = fs[f-1].C[i]
				}
				if f == 0 || kind[i] == 2 && rnd.Intn(3) == 0 {
					*c = grid.Cell{R: signs[rnd.Intn(len(signs))], FG: ink()}
					if rnd.Intn(4) == 0 {
						c.BG = ink()
					}
				}
				if kind[i] == 1 && rnd.Intn(2) == 0 {
					c.FG = ink()
				}
			}
			g.Put(3, 3, "日本", ink())
			fs = append(fs, g)
		}
		s := &Shot{Frames: fs, Look: Look{Pad: 5, FG: col.Hex(0xc8ccd8), BG: col.Hex(0x101018), Round: 4}, Title: `<"&">`}
		total := 0.0
		for range fs {
			s.Delay = append(s.Delay, 0.05+float64(rnd.Intn(4))*0.05)
			total += s.Delay[len(s.Delay)-1]
		}
		file := save(t, "svg", s)
		if n := bytes.Count(file, []byte("http")); n != 1 || bytes.Contains(file, []byte("<script")) {
			t.Fatalf("the file points to %d other places, or carries a script", n-1)
		}
		p := newPlayer(t, file)
		at := 0.0
		for f, g := range fs {
			pw, ph := s.Look.Size(w, h)
			got, want := p.show(at+0.002, total, pw, ph), s.Look.Image(g)
			at += s.Delay[f]
			letters := 0
			for i := range g.C {
				m, x, y := s.Look.mark(g, i), i%w*CellW+5, i/w*CellH+5
				if g.C[i].R == grid.Wide {
					continue
				}
				if k := [2]int{x, y + 13}; m.r != 0 && m.r < 0x2500 || m.wide {
					letters++
					if got.letters[k] != m.r || far(got.inks[k], m.fg) {
						t.Fatalf("seed %d, frame %d, cell %d: %q in %s, want %q in %s", seed, f, i, got.letters[k], hex(got.inks[k]), m.r, hex(m.fg))
					}
					if m.wide {
						continue
					}
					x, y = x+CellW-1, y+CellH-1 // the corner shows the background
				}
				for ; y < i/w*CellH+5+CellH; y++ {
					for x := x; x < i%w*CellW+5+CellW; x++ {
						c, v := got.px[y*pw+x], want.At(x, y).(color.NRGBA)
						if !c.Ok() {
							c = s.Look.BG
						}
						if far(c, col.RGB(v.R, v.G, v.B)) {
							t.Fatalf("seed %d, frame %d, cell %d (%q), pixel %d,%d: %s, want %v", seed, f, i, m.r, x, y, hex(c), v)
						}
					}
				}
			}
			if letters != len(got.letters) {
				t.Errorf("seed %d, frame %d: %d letters, want %d", seed, f, len(got.letters), letters)
			}
		}
	}
}
