package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/art"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/deco"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/fx"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/paint"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pix"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/scene"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/term"
)

// The studio is a full-screen designer. Every setting is a list of choices, and
// a choice is nothing but command-line options, so whatever is on the screen can
// be had again by typing the line shown at the bottom.

type choice struct {
	label string
	args  []string
	note  string
	fill  *col.Gradient // shown as a swatch
}

type row struct {
	label  string
	opts   []string // the options this row speaks for; the first takes typed values
	list   func() []choice
	zero   string // what the row is called when nothing is chosen
	now    choice
	effect bool // enter, loop and exit share one option
	cache  []choice
}

func (r *row) choices() []choice {
	if r.cache == nil {
		r.cache = append([]choice{{label: r.zero}}, r.list()...)
	}
	return r.cache
}

// step moves n choices on from the present one.
func (r *row) step(n int) {
	cs := r.choices()
	at := 0
	for i, c := range cs {
		if c.label == r.now.label {
			at = i
		}
	}
	r.now = cs[((at+n)%len(cs)+len(cs))%len(cs)]
	if r.now.label == r.zero {
		r.now = choice{}
	}
}

func each(opt string, vs ...string) func() []choice {
	return func() (o []choice) {
		for _, v := range vs {
			o = append(o, choice{label: v, args: []string{spell(opt, v)}})
		}
		return o
	}
}

// spell writes an option the short way when there is one.
func spell(name, v string) string {
	o := findOpt(name, false)
	if v == "" || o.arg == "" {
		return "--" + name
	}
	return "--" + name + "=" + v
}

func gradientChoices(opt string) func() []choice {
	return func() (o []choice) {
		for _, g := range col.Gradients() {
			o = append(o, choice{label: g.Name, args: []string{spell(opt, g.Name)}, note: g.Group, fill: g})
		}
		return o
	}
}

func effectChoices(loop bool) func() []choice {
	return func() (o []choice) {
		for _, f := range fx.All() {
			if f.Loop() == loop {
				o = append(o, choice{label: f.Name, args: []string{f.Name}, note: f.About})
			}
		}
		return o
	}
}

// studioRows lists the settings, six to a column.
func studioRows() []*row {
	return []*row{
		{label: "Look", opts: []string{"look"}, zero: "none", list: func() (o []choice) {
			for _, l := range looks() {
				o = append(o, choice{label: l.Name, args: []string{spell("look", l.Name)}, note: l.About})
			}
			return o
		}},
		{label: "Font", opts: []string{"font"}, zero: "automatic", list: func() (o []choice) {
			seen := map[string]bool{}
			add := func(i *font.Info) {
				if !seen[i.ID] {
					seen[i.ID] = true
					o = append(o, choice{label: i.ID, args: []string{spell("font", i.ID)}, note: fmt.Sprintf("%s %d", i.Kind, i.Height)})
				}
			}
			for _, i := range font.Search([]string{"tag:pick"}) {
				add(i)
			}
			for _, i := range font.All() {
				add(i)
			}
			return o
		}},
		{label: "Size", opts: []string{"size", "rows"}, zero: "natural", list: each("size", "50%", "75%", "1.5", "2", "3", "4", "fit", "full")},
		{label: "Case", opts: []string{"case"}, zero: "as typed", list: each("case", font.Cases[1:]...)},
		{label: "Spacing", opts: []string{"gap"}, zero: "normal", list: each("gap", "-2", "-1", "1", "2", "3", "4", "6", "8")},
		{label: "Drawn", opts: []string{"mode"}, zero: "automatic", list: each("mode", modeNames()[1:]...)},

		{label: "Colour", opts: []string{"color"}, zero: "automatic", list: gradientChoices("color")},
		{label: "Pattern", opts: []string{"map", "angle"}, zero: "automatic", list: func() (o []choice) {
			for _, m := range paint.Maps {
				o = append(o, choice{label: m.Name, args: []string{spell("map", m.Name)}, note: m.About})
			}
			return o
		}},
		{label: "Per", opts: []string{"per"}, zero: "all", list: each("per", "letter", "word", "line")},
		{label: "Flow", opts: []string{"animate"}, zero: "still", list: each("animate", "0.1", "0.2", "0.35", "0.6", "1", "2", "-0.2", "-0.6")},
		{label: "Initials", opts: []string{"initials"}, zero: "like the rest", list: gradientChoices("initials")},
		{label: "Behind", opts: []string{"back"}, zero: "nothing", list: gradientChoices("back")},

		{label: "Shadow", opts: []string{"shadow"}, zero: "none", list: each("shadow", "1,1", "2,1", "3,1", "4,2", "-2,1", "2,1,░", "2,1,▒", "1,1,█")},
		{label: "Depth", opts: []string{"extrude"}, zero: "flat", list: each("extrude", "1", "2", "3", "4", "6", "8", "3,left", "5,left", "3,up", "4,straight")},
		{label: "Outline", opts: []string{"outline", "hollow"}, zero: "none", list: func() (o []choice) {
			for _, n := range []string{"rounded", "single", "heavy", "double"} {
				o = append(o, choice{label: n, args: []string{spell("outline", n)}})
			}
			for _, n := range []string{"rounded", "heavy", "double"} {
				o = append(o, choice{label: "hollow " + n, args: []string{"--hollow", spell("outline", n)}})
			}
			return o
		}},
		{label: "Glow", opts: []string{"glow"}, zero: "none", list: each("glow", "1", "2", "3", "4", "6")},
		{label: "Mirror", opts: []string{"reflect"}, zero: "none", list: each("reflect", "0.3", "0.5", "0.7", "1")},
		{label: "Frame", opts: []string{"box"}, zero: "none", list: each("box", deco.BoxOrder...)},

		{label: "Enter", zero: "none", effect: true, list: effectChoices(false)},
		{label: "Loop", zero: "none", effect: true, list: effectChoices(true)},
		{label: "Exit", zero: "none", effect: true, list: effectChoices(false)},
		{label: "Scene", opts: []string{"scene"}, zero: "none", list: func() (o []choice) {
			for _, d := range scene.All() {
				o = append(o, choice{label: d.Name, args: []string{spell("scene", d.Name)}, note: d.Group})
			}
			return o
		}},
		{label: "Speed", opts: []string{"speed"}, zero: "1", list: each("speed", "0.25", "0.5", "1.5", "2", "3", "5")},
		{label: "Picture", opts: []string{"with"}, zero: "none", list: func() (o []choice) {
			for _, p := range art.All() {
				o = append(o, choice{label: p.ID, args: []string{spell("with", p.ID)}, note: p.Group})
			}
			return o
		}},
	}
}

const perColumn = 6

type snap struct {
	text  string
	now   []choice
	extra []string
}

type studio struct {
	c       *ctx
	sc      *term.Screen
	rows    []*row
	text    []rune
	cursor  int
	at      int // 0 is the text, the settings count from 1
	extra   []string
	undo    []snap
	redo    []snap
	base    snap
	note    string
	noteEnd time.Time
	bare    bool // only the preview
	help    bool

	// the list that is open, if any
	open    bool
	filter  []rune
	items   []choice
	item    int
	top     int
	perPage int
	perCol  int
	before  choice

	// the question that is being asked, if any
	ask    string
	answer []rune
	done   func(string) string

	cl    *clip
	stage *grid.Grid
	err   error
	t     float64
	w, h  int // size of the preview
	stale bool
}

func (c *ctx) cmdStudio(args []string) error {
	if f, ok := c.in.(*os.File); !c.codes || !ok || !term.IsTTY(f) {
		return fmt.Errorf("the studio needs a terminal")
	}
	s := &studio{c: c, rows: studioRows(), text: []rune(strings.Join(args, " "))}
	if len(s.text) == 0 {
		s.text = []rune("Hello")
	}
	s.cursor = len(s.text)
	s.take(c.hits)
	s.base = s.snap()
	return s.run()
}

// take spreads options over the settings and keeps those that have none.
func (s *studio) take(hits []hit) {
	outline := false
next:
	for _, h := range hits {
		a := spell(h.o.name, h.v)
		if h.o.arg == "" && h.v == "off" {
			a = "--no-" + h.o.name
		}
		if h.o.name == "fx" {
			if sh, err := fx.ParseShow(h.v); err == nil {
				for i, f := range []*fx.Effect{sh.In, nil, sh.Out} {
					if i == 1 && len(sh.Loops) > 0 {
						var ns []string
						for _, l := range sh.Loops {
							ns = append(ns, l.Name)
						}
						n := strings.Join(ns, ",")
						s.row("Loop").now = choice{label: n, args: []string{n}}
					} else if f != nil {
						s.row([]string{"Enter", "", "Exit"}[i]).now = choice{label: f.Name, args: []string{f.Name}}
					}
				}
				continue
			}
		}
		for _, r := range s.rows {
			for _, n := range r.opts {
				if n != h.o.name {
					continue
				}
				switch {
				case n == "hollow":
					outline = true
					r.now = choice{label: "hollow rounded", args: []string{a}}
				case n == "outline" && outline:
					r.now = choice{label: "hollow " + h.v, args: []string{"--hollow", a}}
				default:
					l := h.v
					if l == "" {
						l = "on"
					}
					r.now = choice{label: l, args: []string{a}}
				}
				continue next
			}
		}
		s.extra = append(s.extra, a)
	}
}

func (s *studio) row(label string) *row {
	for _, r := range s.rows {
		if r.label == label {
			return r
		}
	}
	return nil
}

// args is the command line that makes what is on the screen, without the text.
func (s *studio) args() []string {
	var a, x []string
	for _, r := range s.rows {
		if r.effect {
			x = append(x, r.now.args...)
		} else {
			a = append(a, r.now.args...)
		}
	}
	if len(x) > 0 {
		if s.row("Exit").now.args != nil && s.row("Enter").now.args == nil { // an exit needs an entrance
			x = append([]string{s.row("Exit").now.args[0]}, x...)
		}
		a = append(a, spell("fx", strings.Join(x, ",")))
	}
	return append(a, s.extra...)
}

// command is the same as people would type it.
func (s *studio) command() string {
	var o []string
	for _, a := range s.args() {
		n, v, has := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if p := findOpt(n, false); p != nil && p.short != "" && has && !p.optional() {
			o = append(o, "-"+p.short, s.c.quote(v))
		} else {
			o = append(o, s.c.quote(a))
		}
	}
	return s.c.line(o, string(s.text))
}

func (s *studio) snap() snap {
	k := snap{text: string(s.text), extra: s.extra}
	for _, r := range s.rows {
		k.now = append(k.now, r.now)
	}
	return k
}

func (s *studio) restore(k snap) {
	s.text, s.extra = []rune(k.text), k.extra
	s.cursor = min(s.cursor, len(s.text))
	for i, r := range s.rows {
		r.now = k.now[i]
	}
	s.stale = true
}

func (k snap) same(o snap) bool {
	if k.text != o.text || len(k.extra) != len(o.extra) {
		return false
	}
	for i := range k.now {
		if k.now[i].label != o.now[i].label {
			return false
		}
	}
	return true
}

// changed remembers the state before an edit, so that it can be undone.
func (s *studio) changed() {
	s.stale = true
	n := s.snap()
	if n.same(s.base) {
		return
	}
	s.undo, s.redo = append(s.undo, s.base), nil
	if len(s.undo) > 500 {
		s.undo = s.undo[1:]
	}
	s.base = n
}

func (s *studio) say(f string, a ...any) {
	s.note, s.noteEnd = fmt.Sprintf(f, a...), time.Now().Add(4*time.Second)
}

// child is a context for what is being designed.
func (s *studio) child(more ...string) (*ctx, error) {
	d := *s.c
	d.set, d.taken = fresh(), 0
	hits, _, _, err := scan(append(s.args(), more...))
	if err == nil {
		err = d.set.apply(append(append([]hit{}, config().defaults...), hits...))
	}
	return &d, err
}

// build makes the preview anew.
func (s *studio) build() {
	s.stale = false
	d, err := s.child()
	if err == nil {
		d.w, d.h = s.w, s.h
		d.set.full, d.set.out, d.set.as = true, "", ""
		text := string(s.text)
		if strings.TrimSpace(text) == "" {
			text = " "
		}
		var p *piece
		if p, err = d.banner(text); err == nil {
			cl := d.clip(p, text)
			if d.set.scene != "" {
				cl = d.backdrop(cl, d.set.scene)
			}
			if s.cl == nil || !cl.moves() || s.cl.length > 0 || cl.length > 0 {
				s.t = 0
			}
			s.cl = cl
			w, h := cl.w, cl.h
			if w == 0 {
				w, h = s.w, s.h
			}
			s.stage = grid.New(max(w, 1), max(h, 1))
			if cl.resize != nil {
				cl.resize(s.stage.W, s.stage.H)
			}
		}
	}
	s.err = err
}

func (cl *clip) moves() bool { return !cl.still }

func (s *studio) run() error {
	sc, err := term.Open(s.c.enc())
	if err != nil {
		return err
	}
	defer sc.Close()
	s.sc = sc
	s.stale = true
	pace := newPace(s.c.rate())
	for {
		if sc.Resized() {
			s.stale = true
		}
		s.w, s.h = sc.W, sc.H
		if !s.bare {
			s.h = max(1, sc.H-s.panel())
		}
		if s.stale {
			s.build()
		}
		g := grid.New(sc.W, sc.H)
		s.draw(g, pace.dt)
		sc.Draw(g)
		tick := time.After(pace.wait())
		if s.cl == nil || s.cl.still { // nothing moves: wait for a key, but notice a new window size
			tick = time.After(200 * time.Millisecond)
		}
	keys:
		for {
			select {
			case <-sc.Quit:
				return nil
			case k := <-sc.Keys:
				if s.press(k) {
					sc.Close()
					return s.finish()
				}
				if len(sc.Keys) == 0 { // pasted text arrives in one go
					break keys
				}
			case <-tick:
				break keys
			}
		}
		s.t += pace.tick()
		if cl := s.cl; cl != nil && cl.length > 0 && s.t > cl.length+1.2 {
			s.t = 0
		}
	}
}

// finish leaves the result and the command in the scrollback.
func (s *studio) finish() error {
	if strings.TrimSpace(string(s.text)) == "" {
		s.c.gone = true
		return nil
	}
	d, err := s.child()
	if err != nil {
		return err
	}
	p, err := d.banner(string(s.text))
	if err != nil {
		return err
	}
	if err := d.print(p.at(0)); err != nil {
		return err
	}
	s.c.p("\n%s\n", s.c.ink(s.command(), inkGood))
	return nil
}

// ---- keys ------------------------------------------------------------------------------------

// press handles one key and reports whether the studio should close.
func (s *studio) press(k term.Key) bool {
	if k.Name == "ctrl-v" { // for windows that leave pasting to the programs in them
		for _, r := range strings.ReplaceAll(term.Paste(), "\r\n", "\n") {
			switch {
			case r == '\n':
				s.press(term.Key{Name: "newline"})
			case r == '\t':
				s.press(term.Key{R: ' '})
			case r > ' ' || r == ' ':
				s.press(term.Key{R: r})
			}
		}
		return false
	}
	switch {
	case s.ask != "":
		s.pressAsk(k)
		return false
	case s.open:
		s.pressList(k)
		return false
	}
	if s.help {
		s.help = false
		return false
	}
	n := len(s.rows)
	switch k.Name {
	case "ctrl-c", "ctrl-d", "ctrl-q":
		return true
	case "esc":
		if s.bare {
			s.bare, s.stale = false, true
			return false
		}
		return true
	case "ctrl-p":
		s.bare, s.stale = !s.bare, true
	case "ctrl-g", "f1":
		s.help = true
	case "ctrl-z":
		if m := len(s.undo); m > 0 {
			s.redo = append(s.redo, s.base)
			s.base, s.undo = s.undo[m-1], s.undo[:m-1]
			s.restore(s.base)
		} else {
			s.say("nothing to undo")
		}
	case "ctrl-y":
		if m := len(s.redo); m > 0 {
			s.undo = append(s.undo, s.base)
			s.base, s.redo = s.redo[m-1], s.redo[:m-1]
			s.restore(s.base)
		}
	case "ctrl-r":
		s.surprise()
	case "ctrl-n":
		for _, r := range s.rows {
			r.now = choice{}
		}
		s.extra = nil
		s.changed()
	case "ctrl-k":
		if term.Copy(s.command()) {
			s.say("the command is on the clipboard")
		} else {
			s.say("command sent to the clipboard, if this terminal allows it")
		}
	case "ctrl-s":
		s.question("Save as", s.fileName(), s.save)
	case "ctrl-l":
		s.question("Name of the look", "", s.keep)
	case "up":
		s.at = max(0, s.at-1)
	case "down":
		s.at = min(n, s.at+1)
	case "tab":
		if s.at = s.at + perColumn; s.at > n {
			s.at = (s.at-1)%perColumn + 1
		}
	case "shift-tab":
		if s.at = s.at - perColumn; s.at <= 0 {
			s.at += n
		}
	case "pgup", "home":
		if s.at == 0 {
			s.cursor = 0
		} else {
			s.at = 0
		}
	case "end":
		if s.at == 0 {
			s.cursor = len(s.text)
		}
	default:
		if s.at == 0 {
			s.pressText(k)
		} else {
			s.pressRow(k, s.rows[s.at-1])
		}
	}
	return false
}

func (s *studio) pressText(k term.Key) {
	switch {
	case k.R != 0:
		s.text = append(s.text[:s.cursor], append([]rune{k.R}, s.text[s.cursor:]...)...)
		s.cursor++
	case k.Name == "enter":
		s.at = 1
		return
	case k.Name == "alt-enter" || k.Name == "newline": // the second one comes with pasted text
		s.text = append(s.text[:s.cursor], append([]rune(`\n`), s.text[s.cursor:]...)...)
		s.cursor += 2
	case k.Name == "left":
		s.cursor = max(0, s.cursor-1)
		return
	case k.Name == "right":
		s.cursor = min(len(s.text), s.cursor+1)
		return
	case k.Name == "ctrl-a":
		s.cursor = 0
		return
	case k.Name == "ctrl-e":
		s.cursor = len(s.text)
		return
	case k.Name == "backspace" && s.cursor > 0:
		s.text = append(s.text[:s.cursor-1], s.text[s.cursor:]...)
		s.cursor--
	case k.Name == "delete" && s.cursor < len(s.text):
		s.text = append(s.text[:s.cursor], s.text[s.cursor+1:]...)
	case k.Name == "ctrl-u":
		s.text, s.cursor = append([]rune(nil), s.text[s.cursor:]...), 0
	case k.Name == "ctrl-w":
		i := s.cursor
		for i > 0 && s.text[i-1] == ' ' {
			i--
		}
		for i > 0 && s.text[i-1] != ' ' {
			i--
		}
		s.text, s.cursor = append(append([]rune(nil), s.text[:i]...), s.text[s.cursor:]...), i
	default:
		return
	}
	s.changed()
}

func (s *studio) pressRow(k term.Key, r *row) {
	switch {
	case k.Name == "right":
		r.step(1)
		s.changed()
	case k.Name == "left":
		r.step(-1)
		s.changed()
	case k.Name == "backspace" || k.Name == "delete":
		r.now = choice{}
		s.changed()
	case k.Name == "enter" || k.R == ' ':
		s.openList(r, "")
	case k.R > ' ':
		s.openList(r, string(k.R))
	}
}

// ---- lists --------------------------------------------------------------------------------------

func (s *studio) openList(r *row, filter string) {
	s.open, s.filter, s.before = true, []rune(filter), r.now
	s.refilter()
	if filter == "" {
		for i, c := range s.items {
			if c.label == r.now.label || r.now.label == "" && i == 0 {
				s.item = i
				break
			}
		}
	}
	s.top = 0
}

// refilter finds the choices that match what was typed. Typed values that are
// not in the list but make sense, such as red,gold, are offered first.
func (s *studio) refilter() {
	r := s.rows[s.at-1]
	q := strings.ToLower(strings.TrimSpace(string(s.filter)))
	s.items, s.item, s.top = nil, 0, 0
	if q == "" {
		s.items = r.choices()
		return
	}
	var first, rest []choice
	fonts := map[string]bool{}
	if r.label == "Font" { // fonts can be found by their traits as well
		for _, i := range font.Search(strings.Fields(q)) {
			fonts[i.ID] = true
		}
	}
	for _, c := range r.choices() {
		l := strings.ToLower(c.label)
		switch {
		case l == q:
			first = append([]choice{c}, first...)
		case strings.HasPrefix(l, q):
			first = append(first, c)
		case strings.Contains(l, q) || strings.Contains(strings.ToLower(c.note), q) || fonts[c.label]:
			rest = append(rest, c)
		}
	}
	s.items = append(first, rest...)
	if len(r.opts) > 0 && (len(first) == 0 || strings.ToLower(first[0].label) != q) {
		v := strings.TrimSpace(string(s.filter))
		hits, _, _, err := scan([]string{spell(r.opts[0], v)})
		if err == nil {
			t := fresh()
			if err = t.apply(hits); err == nil && r.label == "Font" {
				if _, err = font.Find(v); err == nil && len(s.items) > 0 { // a mere beginning of a name
					err = fmt.Errorf("already listed")
				}
			}
			if err == nil && r.label == "Picture" {
				_, err = art.Find(v)
			}
		}
		if err == nil {
			s.items = append([]choice{{label: v, args: []string{spell(r.opts[0], v)}, note: "as typed"}}, s.items...)
		}
	}
	s.show()
}

// show previews the highlighted choice.
func (s *studio) show() {
	r := s.rows[s.at-1]
	if s.item < len(s.items) {
		if r.now = s.items[s.item]; r.now.label == r.zero {
			r.now = choice{}
		}
	} else {
		r.now = s.before
	}
	s.stale = true
}

func (s *studio) pressList(k term.Key) {
	n := len(s.items)
	move := func(d int) {
		if n > 0 {
			s.item = max(0, min(n-1, s.item+d))
			s.show()
		}
	}
	switch {
	case k.Name == "esc" || k.Name == "ctrl-c":
		s.rows[s.at-1].now, s.open, s.stale = s.before, false, true
	case k.Name == "enter" || k.Name == "tab":
		s.open = false
		s.changed()
	case k.Name == "up":
		move(-1)
	case k.Name == "down":
		move(1)
	case k.Name == "left":
		move(-max(1, s.perCol))
	case k.Name == "right":
		move(max(1, s.perCol))
	case k.Name == "pgup":
		move(-max(1, s.perPage))
	case k.Name == "pgdn":
		move(max(1, s.perPage))
	case k.Name == "home":
		move(-n)
	case k.Name == "end":
		move(n)
	case k.Name == "backspace":
		if len(s.filter) > 0 {
			s.filter = s.filter[:len(s.filter)-1]
			s.refilter()
		} else {
			s.rows[s.at-1].now, s.open, s.stale = s.before, false, true
		}
	case k.Name == "ctrl-u":
		s.filter = nil
		s.refilter()
	case k.Name == "ctrl-r" && n > 0:
		s.item = dice.Intn(n)
		s.show()
	case k.R >= ' ':
		s.filter = append(s.filter, k.R)
		s.refilter()
	}
}

// ---- questions ------------------------------------------------------------------------------------

func (s *studio) question(q, answer string, done func(string) string) {
	s.ask, s.answer, s.done = q, []rune(answer), done
}

func (s *studio) pressAsk(k term.Key) {
	switch {
	case k.Name == "esc" || k.Name == "ctrl-c":
		s.ask = ""
	case k.Name == "enter":
		s.ask = ""
		if a := strings.TrimSpace(string(s.answer)); a != "" {
			s.say("%s", s.done(a))
		}
	case k.Name == "backspace":
		s.answer = s.answer[:max(0, len(s.answer)-1)]
	case k.Name == "ctrl-u":
		s.answer = nil
	case k.R >= ' ':
		s.answer = append(s.answer, k.R)
	}
}

// device matches names that belong to devices in Windows, whatever their ending.
var device = regexp.MustCompile(`^(con|prn|aux|nul|com\d|lpt\d)$`)

func (s *studio) fileName() string {
	n := strings.Trim(font.Slug(string(s.text)), "-")
	switch {
	case n == "":
		n = "spectre"
	case device.MatchString(n):
		n = "spectre-" + n
	}
	ext := ".png"
	if s.cl != nil && !s.cl.still {
		ext = ".gif"
	}
	return n[:min(len(n), 40)] + ext
}

// save writes the piece to a file; the ending decides the format.
func (s *studio) save(name string) string {
	if len(name) > 1 && name[0] == '~' && os.IsPathSeparator(name[1]) { // no shell does it for us here
		h := os.Getenv("HOME") // Git Bash has it too, and there it need not be the folder that Windows means
		if h == "" {
			h, _ = os.UserHomeDir()
		}
		if h != "" {
			name = filepath.Join(h, name[2:])
		}
	}
	if pix.FormatFor(name) == nil {
		return "what format is that? end the name with ." + strings.Join(formatNames(), " .")
	}
	if _, err := os.Stat(name); err == nil {
		return name + " exists already; choose another name"
	}
	d, err := s.child()
	if err == nil {
		d.set.out, d.set.quiet, d.set.full = name, true, false
		var p *piece
		if p, err = d.banner(string(s.text)); err == nil {
			err = d.show(d.clip(p, string(s.text)))
		}
	}
	if err != nil {
		return err.Error()
	}
	return "saved " + name
}

// keep stores the settings as a look of the user's own.
func (s *studio) keep(name string) string {
	name = font.Slug(name)
	if name == "" || name == "random" {
		return "a look needs a name"
	}
	a := s.args()
	if len(a) == 0 {
		return "nothing is set yet"
	}
	k := config()
	if k.path == "" {
		return "this system has no folder for settings; set SPECTRE_CONFIG to a file name"
	}
	if err := saveLook(k.path, name, a); err != nil {
		return err.Error()
	}
	var ls []Look
	for _, l := range k.looks {
		if l.Name != name {
			ls = append(ls, l)
		}
	}
	var q []string
	for _, x := range a {
		q = append(q, quote(x))
	}
	k.looks = append(ls, Look{Name: name, About: "yours", Args: strings.Join(q, " "), Own: true})
	s.row("Look").cache = nil
	return "kept; use it any time with: spectre -l " + name + " your text"
}

// surprise sets font, colours and ornament at random.
func (s *studio) surprise() {
	for _, r := range s.rows {
		if r.label != "Case" {
			r.now = choice{}
		}
	}
	s.extra = nil
	a := recipe(false)
	if dice.Intn(3) == 0 {
		all := fx.All()
		a = append(a, "-x", all[dice.Intn(len(all))].Name)
	}
	if hits, _, _, err := scan(a); err == nil {
		s.take(hits)
	}
	s.changed()
}

// ---- drawing ---------------------------------------------------------------------------------------

// panel is the number of rows the settings take up.
func (s *studio) panel() int { return s.lines() + 4 }

// lines is how many settings fit under one another.
func (s *studio) lines() int {
	cols := s.columns()
	n := (len(s.rows) + cols - 1) / cols
	return max(2, min(n, s.sc.H/2-4))
}

func (s *studio) columns() int { return max(1, min(4, s.sc.W/20)) }

var (
	inkPanel = col.Hex(0x14121f)
	inkBar   = col.Hex(0x3a3358)
	inkText  = col.Hex(0xe8e4ff)
	inkPick  = col.Hex(0x4a3a8a)
)

func (s *studio) draw(g *grid.Grid, dt float64) {
	y := g.H - s.panel()
	if s.bare {
		y = g.H
	}
	s.preview(g, y, dt)
	if s.help {
		s.drawHelp(g)
	}
	if s.bare {
		return
	}
	for i := max(0, y) * g.W; i < len(g.C); i++ {
		g.C[i] = grid.Cell{BG: inkPanel}
	}
	s.title(g, y)
	if s.open {
		s.drawList(g, y+1)
	} else {
		s.drawRows(g, y+1)
	}
	s.foot(g, g.H-2)
}

func (s *studio) preview(g *grid.Grid, h int, dt float64) {
	if s.err != nil {
		for i, l := range strings.Split(s.err.Error(), "\n") {
			g.Put(2, 1+i, l, inkBad)
		}
		return
	}
	if s.cl == nil {
		return
	}
	s.stage.Clear()
	s.cl.draw(s.stage, s.t, dt)
	st := s.stage
	x, y := (g.W-st.W)/2, (h-st.H)/2
	if st.W > g.W {
		x = 0
	}
	if st.H > h {
		y = 0
	}
	g.Blit(st, x, y)
}

// put writes without disturbing the background.
func put(g *grid.Grid, x, y int, t string, fg col.C, w int, a ...grid.Attr) int {
	if grid.StringWidth(t) > w {
		r := []rune(t)
		for len(r) > 0 && grid.StringWidth(string(r))+1 > w {
			r = r[:len(r)-1]
		}
		t = string(r) + "…"
		if w < 1 {
			return x
		}
	}
	return g.Put(x, y, t, fg, a...)
}

func (s *studio) title(g *grid.Grid, y int) {
	for x := 0; x < g.W; x++ {
		g.Put(x, y, "▔", inkBar)
	}
	name := " Spectre studio "
	house := s.c.house()
	for i, r := range name {
		g.Put(2+i, y, string(r), house.Clamp(float64(i)/float64(len(name))), grid.Bold)
	}
	st := s.stage
	if st != nil && s.err == nil && s.cl != nil && s.cl.w > 0 {
		b := fmt.Sprintf(" %d×%d ", st.W, st.H)
		if st.W > g.W || st.H > y {
			b = fmt.Sprintf(" %d×%d, larger than this window ", st.W, st.H)
		}
		g.Put(g.W-2-grid.StringWidth(b), y, b, inkSoft)
	}
}

func (s *studio) drawRows(g *grid.Grid, y int) {
	// the text, scrolled so that the cursor shows
	mark := inkSoft
	if s.at == 0 {
		mark = inkWarm
	}
	g.Put(2, y, "Text", mark, grid.Bold)
	room := g.W - 13
	from := 0
	for from < s.cursor && grid.StringWidth(string(s.text[from:s.cursor])) >= room {
		from++
	}
	x := 10
	for i := from; i <= len(s.text) && x < g.W-2; i++ {
		r := ' '
		if i < len(s.text) {
			r = s.text[i]
		}
		if s.at == 0 && i == s.cursor {
			g.SetBG(x, y, inkPick)
			g.SetBG(x+grid.RuneWidth(r)-1, y, inkPick)
		}
		x = g.Put(x, y, string(r), inkText)
	}
	cols, lines := s.columns(), s.lines()
	wide := g.W / cols
	col0 := 0
	if s.at > 0 { // keep the chosen setting in view when not all of them fit
		col0 = max(0, (s.at-1)/lines-cols+1)
	}
	for i, r := range s.rows {
		cx, cy := i/lines-col0, i%lines
		if cx < 0 || cx >= cols {
			continue
		}
		x, y := cx*wide+2, y+1+cy
		on := s.at == i+1
		if on {
			for k := x - 1; k < x+wide-2 && k < g.W; k++ {
				g.SetBG(k, y, inkPick)
			}
		}
		fg := inkSoft
		if on {
			fg = inkText
		}
		g.Put(x, y, r.label, fg)
		v, vi := r.now.label, inkName
		if v == "" {
			v, vi = r.zero, col.Hex(0x5c5878)
			if on {
				vi = inkSoft
			}
		}
		vx := x + 9
		if on {
			g.Put(vx-1, y, "‹", inkWarm)
		}
		end := put(g, vx, y, v, vi, wide-12)
		if on {
			g.Put(end, y, "›", inkWarm)
		}
	}
}

func (s *studio) drawList(g *grid.Grid, y int) {
	r := s.rows[s.at-1]
	x := g.Put(2, y, r.label, inkWarm, grid.Bold)
	x = g.Put(x+1, y, string(s.filter), inkText)
	g.SetBG(x, y, inkPick)
	if len(s.filter) == 0 {
		g.Put(x+2, y, "type to search", col.Hex(0x5c5878))
	}
	n := fmt.Sprintf("%d of %d", min(s.item+1, len(s.items)), len(s.items))
	g.Put(g.W-2-len(n), y, n, inkSoft)
	if len(s.items) == 0 {
		g.Put(4, y+1, "nothing matches", inkBad)
		return
	}
	lines := s.lines()
	wide := 26
	if s.items[0].fill != nil || len(s.items) > 1 && s.items[1].fill != nil {
		wide = 30
	}
	for _, c := range s.items[:min(len(s.items), 40)] {
		if len(c.note) > 14 { // descriptions want room
			wide = max(wide, min(g.W-2, 52))
		}
	}
	cols := max(1, (g.W-2)/wide)
	wide = (g.W - 2) / cols
	s.perCol, s.perPage = lines, lines*cols
	for s.item < s.top {
		s.top -= lines
	}
	for s.item >= s.top+lines*cols {
		s.top += lines
	}
	s.top = max(0, s.top)
	for i := 0; i < lines*cols && s.top+i < len(s.items); i++ {
		c := s.items[s.top+i]
		x, y := 2+i/lines*wide, y+1+i%lines
		on := s.top+i == s.item
		if on {
			for k := x - 1; k < x+wide-2; k++ {
				g.SetBG(k, y, inkPick)
			}
		}
		if c.fill != nil {
			for k := 0; k < 8; k++ {
				g.Put(x+k, y, "█", c.fill.Clamp((float64(k)+0.5)/8))
			}
			put(g, x+9, y, c.label, inkName, wide-11)
			continue
		}
		fg := inkName
		if c.label == r.zero {
			fg = inkSoft
		}
		e := put(g, x, y, c.label, fg, wide-3)
		if left := x + wide - 3 - e; c.note != "" && left > 6 {
			at := e + 1
			if len(c.note) <= 14 {
				at = max(at, x+wide-3-len(c.note))
			} else {
				at = max(at, x+15)
			}
			put(g, at, y, c.note, col.Hex(0x6c6888), x+wide-3-at)
		}
	}
}

func (s *studio) foot(g *grid.Grid, y int) {
	switch {
	case s.ask != "":
		x := g.Put(2, y, s.ask+" ", inkWarm, grid.Bold)
		x = g.Put(x, y, string(s.answer), inkText)
		g.SetBG(x, y, inkPick)
	case s.note != "" && time.Now().Before(s.noteEnd):
		put(g, 2, y, s.note, inkWarm, g.W-4)
	default:
		put(g, 2, y, s.command(), inkGood, g.W-4)
	}
	keys := "↑↓ choose  ←→ change  ⏎ list  ^R surprise  ^Z undo  ^S save  ^L keep look  ^K copy  ^P preview  ^G help  esc done"
	switch {
	case s.ask != "":
		keys = "⏎ go  esc never mind"
	case s.open:
		keys = "↑↓←→ look around  ⏎ take it  esc go back  ^R any  typing searches, or takes a value of your own"
	case s.at == 0:
		keys = "type your text  ↓ settings  ^R surprise  ^Z undo  ^S save  ^L keep look  ^K copy command  ^P preview  ^G help  esc done"
	}
	x := 2
	for i, p := range strings.Split(keys, "  ") {
		k, about, _ := strings.Cut(p, " ")
		if x+grid.StringWidth(p) > g.W-1 {
			break
		}
		if i == 0 && s.at == 0 && s.ask == "" && !s.open {
			x = g.Put(x, y+1, p, inkSoft) + 2
			continue
		}
		x = g.Put(x, y+1, k, inkText)
		x = g.Put(x+1, y+1, about, inkSoft) + 2
	}
}

func (s *studio) drawHelp(g *grid.Grid) {
	ls := []string{
		"The studio", "",
		"↑ ↓          move between the text and the settings",
		"tab          next column",
		"← →          change a setting; in the text, move the cursor",
		"enter        list everything there is; type to search it",
		"backspace    put a setting back to normal",
		"",
		"ctrl-r       surprise me",
		"ctrl-z / y   undo, redo",
		"ctrl-n       start afresh",
		"ctrl-p       only the preview; again to come back",
		"ctrl-s       save: png gif svg html txt ansi sh py go …",
		"ctrl-l       keep the settings as a look",
		"ctrl-k       copy the command",
		"esc          leave, printing the result and its command",
		"",
		`In the text, \n starts a new line and {red}…{/} colours a part.`,
		"",
		"any key goes back",
	}
	w := 0
	for _, l := range ls {
		w = max(w, grid.StringWidth(l))
	}
	x0, y0 := max(0, (g.W-w-6)/2), max(0, (g.H-len(ls)-2)/2)
	for y := y0; y < y0+len(ls)+2 && y < g.H; y++ {
		for x := x0; x < x0+w+6 && x < g.W; x++ {
			*g.At(x, y) = grid.Cell{R: ' ', BG: col.Hex(0x221e38)}
		}
	}
	for i, l := range ls {
		ink := inkText
		if i == 0 {
			ink = inkWarm
		}
		g.Put(x0+3, y0+1+i, l, ink)
	}
}
