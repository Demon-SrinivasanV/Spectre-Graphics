// Command docs makes the pictures of the README and the catalogue: a page each for
// all fonts, all art and everything that moves. All of it is output of Spectre
// Graphics itself, saved as SVG: real characters that stay sharp at any size.
//
//	go run ./tools/docs               everything
//	go run ./tools/docs hero colour   only pictures whose name begins like this
//
// It also fills in the text samples of the README. A sample is a code block below
// a comment that holds the command, or a word and the fonts to show it in:
//
//	<!-- $ spectre -f slant Hello -->
//	<!-- fonts Hello: slant doom ogre -->
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/app"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/pix"
)

// The README is about 830 pixels wide, a cell of a picture 8.
const (
	wide  = 128 // columns of a sheet with large pieces
	full  = 100 // columns of a picture that has the whole width
	half  = 50
	third = 40
)

const packed = -1 // see lay

var (
	dir  = flag.String("out", "docs", "folder for the pictures")
	page = flag.String("readme", "README.md", "file whose text samples to fill in")
)

var (
	soft  = col.Hex(0x8a88a8)
	paper = col.Hex(0x0d0d14)
)

// picture is one file.
type picture struct {
	name string
	make func() (*pix.Shot, error)
	bar  bool // draw a title bar behind the first row
	seam bool // the end does not lead back to the beginning: fade over it
	thin int  // save space: see pix.Look.Rough
	tall int  // least height inside the window, for pictures that stand side by side
}

var pictures []*picture

func add(name string, make func() (*pix.Shot, error)) *picture {
	p := &picture{name: name, make: make}
	pictures = append(pictures, p)
	return p
}

func main() {
	log.SetFlags(0)
	flag.Parse()
	list()
	pages := catalogue()
	want := func(name string) bool {
		for _, a := range flag.Args() {
			if strings.HasPrefix(name, a) {
				return true
			}
		}
		return flag.NArg() == 0
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	total, n, bad := 0, 0, 0
	gate := make(chan bool, max(1, min(4, runtime.NumCPU()/2)))
	for _, p := range pictures {
		if !want(p.name) {
			continue
		}
		s, err := p.make() // one at a time: the program keeps state while it runs
		if err != nil {
			log.Printf("%s: %v", p.name, err)
			bad++
			continue
		}
		wg.Add(1)
		gate <- true
		go func(p *picture) {
			defer func() { <-gate; wg.Done() }()
			b, err := p.svg(s)
			if err == nil {
				f := filepath.Join(*dir, p.name+".svg")
				os.MkdirAll(filepath.Dir(f), 0o755)
				err = os.WriteFile(f, b, 0o644)
			}
			if err != nil {
				log.Fatalf("%s: %v", p.name, err)
			}
			mu.Lock()
			defer mu.Unlock()
			total, n = total+len(b), n+1
			fmt.Printf("%-28s %3d×%-3d %4d frames %6d kB\n", p.name, s.Frames[0].W, s.Frames[0].H, len(s.Frames), len(b)/1000)
		}(p)
	}
	wg.Wait()
	fmt.Printf("%d pictures, %.1f MB\n", n, float64(total)/1e6)
	if bad > 0 {
		log.Fatalf("%d could not be made", bad)
	}
	if flag.NArg() == 0 {
		for _, p := range pages {
			if err := os.WriteFile(filepath.Join(*dir, p.name), []byte(p.String()), 0o644); err != nil {
				log.Fatal(err)
			}
		}
		if err := samples(*page); err != nil {
			log.Fatal(err)
		}
	}
}

// ---- pictures ------------------------------------------------------------------------

func (p *picture) svg(s *pix.Shot) ([]byte, error) {
	s.Look = pix.Look{Scale: 1, Pad: 8, Round: 8, FG: col.Hex(0xd8d8e8), BG: paper, Rough: p.thin}
	var b bytes.Buffer
	if err := pix.FormatFor("svg").Write(&b, s); err != nil {
		return nil, err
	}
	w, h := s.Look.Size(s.Frames[0].W, s.Frames[0].H)
	o := b.Bytes()
	const plate = `rx="8" fill="#0d0d14"/>` + "\n"
	i := bytes.Index(o, []byte(plate))
	if i < 0 {
		return nil, fmt.Errorf("the plate is missing")
	}
	i += len(plate)
	var in, end string
	if p.bar {
		in = fmt.Sprintf(`<path fill="#1a1a28" d="M0 31V8a8 8 0 0 1 8-8h%da8 8 0 0 1 8 8v23z"/>`+"\n", w-16)
	}
	if p.seam {
		end = fmt.Sprintf(`<style>@keyframes seam{0%%,to{opacity:1}6%%,94%%{opacity:0}}.seam{opacity:0;animation:seam %ss linear infinite}</style>`+
			`<path class="seam" fill="#0d0d14" d="M1 32h%dv%dH1z"/>`+"\n", trim(length(s)), w-2, h-40)
	}
	end += fmt.Sprintf(`<rect x=".5" y=".5" width="%d" height="%d" rx="7.5" fill="none" stroke="#2c2c40"/>`+"\n</svg>\n", w-1, h-1)
	o = append(append(append([]byte{}, o[:i]...), in...), o[i:]...)
	return append(bytes.TrimSuffix(o, []byte("</svg>\n")), end...), nil
}

func trim(v float64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.3f", v), "0"), ".")
}

func length(s *pix.Shot) (t float64) {
	for _, d := range s.Delay {
		t += d
	}
	return t
}

// at is the frame shown at time t. Something shorter rests on its last frame.
func at(s *pix.Shot, t float64) *grid.Grid {
	for i, d := range s.Delay {
		if t -= d; t < -1e-9 {
			return s.Frames[i]
		}
	}
	return s.Frames[len(s.Frames)-1]
}

// film runs a command line and returns what it shows.
func film(line string) (*pix.Shot, error) {
	w := words(line)
	if len(w) == 0 || w[0] != "spectre" {
		return nil, fmt.Errorf("%q is not a command line of ours", line)
	}
	s, err := app.Film(full, 40, strings.NewReader(""), w[1:])
	if err != nil {
		return nil, fmt.Errorf("%s: %v", line, err)
	}
	return s, nil
}

// words splits a line like a shell, as far as we need it.
func words(line string) (o []string) {
	var w strings.Builder
	in, open := rune(0), false
	for _, r := range line {
		switch {
		case in != 0 && r == in:
			in = 0
		case in != 0:
			w.WriteRune(r)
		case r == '"' || r == '\'':
			in, open = r, true
		case r == ' ':
			if open {
				o = append(o, w.String())
			}
			w.Reset()
			open = false
		default:
			w.WriteRune(r)
			open = true
		}
	}
	if open {
		o = append(o, w.String())
	}
	return o
}

// title writes a command line into the title bar.
func title(g *grid.Grid, line string) {
	for i, c := range []uint32{0xff5f57, 0xfebc2e, 0x28c840} {
		g.Set(2*i, 0, '●', col.Hex(c))
	}
	x := 7
	for i, w := range strings.SplitAfter(line, " ") {
		c := col.Hex(0xe8e8f4)
		switch {
		case i == 0 && strings.TrimSpace(w) == "spectre":
			c = col.Hex(0xc8a8ff)
		case strings.HasPrefix(w, "-"):
			c = col.Hex(0x8ad8ff)
		}
		x = g.Put(x, 0, w, c)
	}
}

// window puts a film into a window of w columns with a title. h is the height of
// the inside; 0 is as high as the film.
func window(line string, w, h int, s *pix.Shot) *pix.Shot {
	if h == 0 {
		h = s.Frames[0].H
	}
	o := &pix.Shot{Title: line, Delay: s.Delay}
	for _, f := range s.Frames {
		g := grid.New(w, h+3)
		title(g, line)
		g.Blit(f, (w-f.W)/2, 2+(h-f.H)/2)
		o.Frames = append(o.Frames, g)
	}
	return o
}

// shot adds a window with one command. The title shows line; more holds options
// that only fix the size, the length and what is left to chance.
func shot(name string, w, h int, line, more string) *picture {
	p := add(name, nil)
	p.bar = true
	p.make = func() (*pix.Shot, error) {
		s, err := film(line + " " + more)
		if err != nil {
			return nil, err
		}
		if f := s.Frames[0]; f.W > w || h > 0 && f.H > h {
			return nil, fmt.Errorf("%d×%d does not fit into %d×%d", f.W, f.H, w, h)
		}
		if n := 7 + grid.StringWidth(line); n > w {
			return nil, fmt.Errorf("the title needs %d columns", n)
		}
		return window(line, w, h, s), nil
	}
	return p
}

// tile is one thing on a sheet.
type tile struct {
	label string
	line  string // the command that makes it
}

type box struct {
	tile
	s     *pix.Shot
	w, h  int
	x, y  int
	under int // row of the label
}

// lay films the tiles and finds a place for each on a sheet w columns wide, per
// in a row. 0 sets them like the words of a text, as many in a row as there is
// room for; packed does the same in the order of their height. It returns the
// height of the sheet as well.
func lay(w, per int, more string, tiles []tile) (bs []*box, high int, err error) {
	var bad []string
	for _, t := range tiles {
		s, err := film(t.line + more)
		if err != nil {
			bad = append(bad, err.Error())
			continue
		}
		b := &box{tile: t, s: s, w: s.Frames[0].W, h: s.Frames[0].H}
		if b.w = max(b.w, grid.StringWidth(t.label)); b.w > w/max(1, per) {
			bad = append(bad, fmt.Sprintf("%s is %d columns wide", t.line, b.w))
			continue
		}
		bs = append(bs, b)
	}
	if bad != nil {
		return nil, 0, fmt.Errorf("%s", strings.Join(bad, "; "))
	}
	if per == packed {
		sort.SliceStable(bs, func(i, j int) bool { return bs[i].h < bs[j].h })
		per = 0
	}
	y := 0
	for i := 0; i < len(bs); {
		n, sum, h, label := 0, 0, 0, 0
		for i+n < len(bs) && (n < per || per == 0 && sum+bs[i+n].w+3*n <= w) {
			b := bs[i+n]
			sum, h, n = sum+b.w, max(h, b.h), n+1
			if b.label != "" {
				label = 1
			}
		}
		gap := float64(w-sum) / float64(n)
		x := gap / 2
		for k, b := range bs[i : i+n] {
			b.x, b.y = int(x), y+(h-b.h+1)/2
			if per > 0 { // columns of the same width
				b.x = k*w/per + (w/per-b.w)/2
			}
			x += float64(b.w) + gap
			b.under = y + h
		}
		y += h + label + 1
		i += n
	}
	return bs, max(1, y-1), nil
}

// draw paints a sheet as it looks at the time t.
func draw(w, h int, bs []*box, t float64) *grid.Grid {
	g := grid.New(w, h)
	for _, b := range bs {
		f := at(b.s, t)
		g.Blit(f, b.x+(b.w-f.W)/2, b.y)
		if b.label != "" {
			g.Put(b.x+(b.w-grid.StringWidth(b.label))/2, b.under, b.label, soft)
		}
	}
	return g
}

// sheet adds a picture with many small ones; see lay. secs 0 is a still picture.
func sheet(name string, w, per int, line string, secs, fps float64, tiles []tile) *picture {
	p := add(name, nil)
	p.bar = line != ""
	p.make = func() (*pix.Shot, error) {
		more, n := "", int(math.Round(secs*fps))
		if n == 0 {
			more = " --still"
		}
		bs, h, err := lay(w, per, more, tiles)
		if err != nil {
			return nil, err
		}
		o := &pix.Shot{Title: line}
		for i := 0; i < n; i++ {
			o.Frames, o.Delay = append(o.Frames, draw(w, h, bs, float64(i)/fps)), append(o.Delay, 1/fps)
		}
		if n == 0 {
			o.Frames = []*grid.Grid{draw(w, h, bs, 0)}
		}
		if line != "" {
			o = window(line, w, max(h, p.tall), o)
		}
		return o, nil
	}
	return p
}

// ---- text samples --------------------------------------------------------------------

var sample = regexp.MustCompile("(?s)<!-- (\\$ spectre|fonts) ([^\n]*?) -->\n```text\n.*?```\n")

// samples runs the commands in the comments of a page and puts what they print
// into the code blocks below them.
func samples(name string) error {
	b, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	n := 0
	o := sample.ReplaceAllFunc(b, func(m []byte) []byte {
		f := sample.FindSubmatch(m)
		t, e := run(string(f[1]), string(f[2]))
		if e != nil && err == nil {
			err = fmt.Errorf("%s: %v", f[2], e)
		}
		n++
		return []byte(fmt.Sprintf("<!-- %s %s -->\n```text\n%s\n```\n", f[1], f[2], t))
	})
	if err != nil {
		return err
	}
	fmt.Printf("%d text samples in %s\n", n, name)
	if bytes.Equal(b, o) {
		return nil
	}
	return os.WriteFile(name, o, 0o644)
}

// run returns the text of a sample.
func run(kind, line string) (string, error) {
	if kind != "fonts" {
		t, err := app.Render(full, 40, strings.NewReader(""), append(words(line), "--depth", "mono"))
		return tidy(string(t)), err
	}
	word, fonts, _ := strings.Cut(line, ": ")
	var ts []tile
	for _, f := range strings.Fields(fonts) {
		ts = append(ts, tile{f, "spectre --width 0 -f " + f + " \"" + word + "\""})
	}
	return text(full, ts)
}

// text sets tiles side by side like sheet does, but as plain text.
func text(w int, ts []tile) (string, error) {
	bs, h, err := lay(w, 0, " --depth mono", ts)
	if err != nil {
		return "", err
	}
	return tidy(draw(w, h, bs, 0).String()), nil
}

// tidy takes away the blanks at the ends of lines and the empty lines around.
func tidy(s string) string {
	l := strings.Split(s, "\n")
	for i := range l {
		l[i] = strings.TrimRight(l[i], " ")
	}
	return strings.Trim(strings.Join(l, "\n"), "\n")
}
