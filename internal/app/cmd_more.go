package app

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/art"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/fx"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/paint"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pix"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/scene"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/spin"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/style"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/term"
)

// ---- colours -------------------------------------------------------------------------------

func bar(f *col.Gradient, w int) *grid.Grid {
	g := grid.New(w, 1)
	for x := range g.C {
		k := float64(x) / float64(max(1, w-1))
		if f.Hard {
			k = float64(x) / float64(w)
		}
		g.C[x] = grid.Cell{R: '█', FG: f.Clamp(k)}
	}
	return g
}

func (c *ctx) cmdColors(args []string) error {
	if c.set.list {
		for _, g := range col.Gradients() {
			c.p("%s\n", g.Name)
		}
		return nil
	}
	if len(args) > 0 { // show what a paint looks like
		g, err := col.ParseGradient(strings.Join(args, ","))
		if err == nil {
			w := max(10, min(c.w, 100)-2)
			if err := c.print(grid.Stack([]*grid.Grid{bar(g, w), bar(g, w)}, 0, 0)); err != nil {
				return err
			}
			for _, s := range g.Stops {
				r, gg, b := s.RGB()
				l := s.Lab()
				c.p("%s %s\n", c.ink("██", s), c.ink(fmt.Sprintf("%s  rgb(%d, %d, %d)  brightness %.0f%%", s, r, gg, b, l.L*100), inkSoft))
			}
			return nil
		}
		var hits []*col.Gradient
		for _, g := range col.Gradients() {
			if strings.Contains(g.Name, args[0]) || g.Group == args[0] {
				hits = append(hits, g)
			}
		}
		if len(hits) == 0 {
			return err
		}
		return c.swatches(hits)
	}
	c.heading("Gradients", plural(len(col.Gradients()), "gradient")+"; use one with -c NAME, turn it round with NAME:reverse")
	if err := c.swatches(col.Gradients()); err != nil {
		return err
	}
	c.p("\n")
	c.heading("Colours", "names, or #f80, rgb(…), hsl(…), oklch(…), or a number from the 256-colour palette")
	x := 0
	for _, n := range col.Names() {
		v, _ := col.Parse(n)
		if x+25 > c.w {
			c.p("\n")
			x = 0
		}
		c.p("%s %s", c.ink("██", v), c.ink(pad(n, 22), inkSoft))
		x += 25
	}
	c.p("\n\n")
	c.hint("make your own: -c red,gold,#08f   bands instead of a blend: -c red,white:hard   preview: spectre colors red,gold")
	return nil
}

func (c *ctx) swatches(gs []*col.Gradient) error {
	group := ""
	w := max(8, min(26, (c.w-4)/3-18))
	per := max(1, (c.w-2)/(w+18))
	var row []*grid.Grid
	flush := func() error {
		if len(row) == 0 {
			return nil
		}
		err := c.print(grid.Beside(row, 2, false).Pad(2, 0, 0, 0))
		row = nil
		return err
	}
	for _, g := range gs {
		if g.Group != group {
			if err := flush(); err != nil {
				return err
			}
			group = g.Group
			c.p("%s\n", c.ink(group, inkWarm))
		}
		k := grid.New(w+16, 1)
		k.Blit(bar(g, w), 0, 0)
		k.Put(w+1, 0, g.Name, inkSoft)
		row = append(row, k)
		if len(row) == per {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	return flush()
}

func (c *ctx) cmdMaps(args []string) error {
	if c.set.list {
		for _, n := range paint.Names() {
			c.p("%s\n", n)
		}
		return nil
	}
	text := strings.Join(args, " ")
	if text == "" {
		text = "Colour"
	}
	if c.set.fill == nil {
		c.set.fill = col.Get("rainbow")
	}
	var row []*grid.Grid
	w := 0
	for i := range paint.Maps {
		m := &paint.Maps[i]
		d, s := *c, *c.set
		s.paintMap = m
		if m.Name == "angle" && s.angle == 0 {
			s.angle = 60
		}
		d.set = &s
		p, err := d.banner(text)
		if err != nil {
			return err
		}
		g := p.at(1.3)
		k := grid.New(max(g.W, len(m.Name)+3+len(m.About)), g.H+2)
		x := k.Put(0, 0, m.Name, inkName, grid.Bold)
		k.Put(x+1, 0, m.About, inkSoft)
		k.Blit(g, 0, 1)
		if w > 0 && w+k.W+3 > c.w {
			if err := c.print(grid.Beside(row, 3, false)); err != nil {
				return err
			}
			row, w = nil, 0
		}
		row = append(row, k)
		w += k.W + 3
	}
	return c.print(grid.Beside(row, 3, false))
}

func (c *ctx) cmdLooks(args []string) error {
	if c.set.list {
		for _, l := range looks() {
			c.p("%s\n", l.Name)
		}
		return nil
	}
	ls := looks()
	if len(args) > 0 {
		if l, err := findLook(args[0]); err == nil {
			ls, args = []Look{l}, args[1:]
		}
	}
	text := strings.Join(args, " ")
	for _, l := range ls {
		t := text
		if t == "" {
			t = strings.ToUpper(l.Name[:1]) + l.Name[1:]
		}
		c.p("%s  %s\n%s\n", c.ink(l.Name, inkName, grid.Bold), c.ink(l.About, inkSoft), c.ink("  "+l.Args, col.Hex(0x5a5878)))
		s := fresh()
		hits, _, _, err := scan([]string{"--look", l.Name})
		if err == nil {
			err = s.apply(hits)
		}
		if err != nil {
			return err
		}
		d := *c
		s.show = nil
		d.set = s
		p, err := d.banner(t)
		if err != nil {
			return err
		}
		if err := d.print(p.at(1.5)); err != nil {
			return err
		}
		c.p("\n")
	}
	c.hint("use one with: spectre -l NAME your text   save your own in the studio, or in %s", config().path)
	return nil
}

// ---- surprises -------------------------------------------------------------------------------

// recipe makes up a combination that is likely to look good.
func recipe(plain bool) []string {
	f := font.RandomPick(dice)
	a := []string{"-f", f.ID}
	if f.Flags&font.IsColor == 0 || dice.Intn(3) == 0 {
		g := col.Random(dice)
		a = append(a, "-c", g.Name)
		maps := []string{"horizontal", "vertical", "vertical", "diagonal", "diagonal", "radial", "wave", "noise", "plasma", "marble", "bevel", "letter", "spiral", "conic", "zigzag"}
		m := maps[dice.Intn(len(maps))]
		a = append(a, "-m", m)
		if m == "vertical" && dice.Intn(3) == 0 {
			a = append(a, "-p", "letter")
		}
		if dice.Intn(3) == 0 {
			a = append(a, "-a")
		}
	}
	if plain {
		return a
	}
	big := f.Flags&(font.Is3D|font.IsShadow|font.IsColor) == 0
	switch n := dice.Intn(9); {
	case n == 0 && big:
		a = append(a, "--shadow")
	case n == 1 && big:
		a = append(a, "--extrude=3")
	case n == 2 && big:
		a = append(a, "--outline")
	case n == 3:
		a = append(a, "--reflect")
	case n == 4:
		a = append(a, "--glow")
	case n == 5:
		a = append(a, "--box=rounded", "--pad=2,1")
	}
	return a
}

func (c *ctx) cmdRandom(args []string) error {
	text := strings.Join(args, " ")
	if text == "" {
		switch dice.Intn(4) {
		case 0:
			return c.cmdArt([]string{"random"})
		case 1:
			if c.codes {
				return c.cmdPlay([]string{"random"})
			}
		}
		words := []string{"Hello", "Spectre", "Boo!", "Wow", "Ghost", "Dream", "Magic", "Neon", "Pixel", "Friday"}
		text = words[dice.Intn(len(words))]
	}
	r := recipe(false)
	if c.codes && c.set.show == nil && dice.Intn(2) == 0 {
		all := fx.All()
		r = append(r, "-x", all[dice.Intn(len(all))].Name)
	}
	hits, _, _, err := scan(r)
	if err != nil {
		return err
	}
	keep := *c.set
	if err := c.set.apply(hits); err != nil {
		return err
	}
	c.set.out, c.set.as, c.set.quiet = keep.out, keep.as, keep.quiet
	p, err := c.banner(text)
	if err != nil {
		return err
	}
	if err := c.show(c.clip(p, text)); err != nil {
		return err
	}
	var q []string
	for _, a := range r {
		q = append(q, c.quote(a))
	}
	c.hint("%s", c.line(q, text))
	return nil
}

func (c *ctx) cmdDemo(args []string) error {
	if !c.codes {
		return fmt.Errorf("the demo needs a terminal")
	}
	name := strings.Join(args, " ")
	if name == "" {
		name = "Spectre"
	}
	type step struct {
		args []string
		text string
		secs float64
	}
	steps := []step{
		{split("--scene starfield -l ghost --with computed:spectre -x fade"), name, 6},
		{split("-l synthwave -x shine"), "Synthwave", 5},
		{split("-l inferno"), "Inferno", 4},
		{split("-l chrome -x sweep,burn"), "Chrome", 0},
		{split("-f press-start-2p -l arcade -x hop"), "Arcade", 5},
		{split("--scene matrix -f ansi-regular -c matrix -x decrypt"), "Matrix", 6},
		{split("-l candy -x wave-letters"), "Candy", 5},
		{split("-f tdf:bleach -x beams"), "bleach", 0},
		{split("-l gold -x laser"), "Gold", 0},
		{split("--scene starfield -l glacier -x zoom"), "Deep Space", 5},
		{split("-f bungee-shade -c miami -x fireworks,shatter"), "Party", 0},
		{split("-l glitch"), "Glitch", 5},
		{split("-l ghost -x ghost,black-hole"), "The End", 0},
	}
	scenes := []string{"donut", "spectre", "aquarium", "tesseract", "train"}
	type show struct {
		step
		scene string
	}
	var all []show
	for i, s := range steps {
		if i == 0 && len(args) == 0 { // nobody to greet: open with the logo
			all = append(all, show{scene: "logo", step: step{secs: 6}})
			continue
		}
		all = append(all, show{step: s})
		if i%3 == 2 && i/3 < len(scenes) {
			all = append(all, show{scene: scenes[i/3], step: step{secs: 6}})
		}
	}
	c.auto = true
	c.set.shuffle = true
	var fail error
	return firstErr(c.playFull(len(all), func(i int) *clip {
		s := all[i]
		if s.scene != "" {
			cl, _ := c.sceneClip(*scene.Find(s.scene))
			cl.length = s.secs
			return cl
		}
		d := *c
		d.set = fresh()
		hits, _, _, err := scan(s.args)
		if err == nil {
			err = d.set.apply(hits)
		}
		var p *piece
		if err == nil {
			d.set.full = true
			p, err = d.banner(s.text)
		}
		if err != nil {
			fail = err
			return stillClip(grid.New(1, 1), "")
		}
		cl := d.clip(p, s.text)
		if d.set.scene != "" {
			cl = d.backdrop(cl, d.set.scene)
		}
		if s.secs > 0 {
			cl.length = s.secs
		} else {
			cl.length += 1.2
		}
		return cl
	}), fail)
}

// ---- information --------------------------------------------------------------------------------

func (c *ctx) cmdInfo(args []string) error {
	if len(args) == 0 {
		c.heading("Spectre Graphics "+Version, "")
		row := func(n int, what, how string) {
			c.p("  %s %s %s\n", c.ink(fmt.Sprintf("%5d", n), inkWarm), c.ink(pad(what, 26), inkName), c.ink(how, inkSoft))
		}
		row(len(font.All()), "fonts", "spectre fonts")
		row(len(art.All()), "drawings, sprites, logos", "spectre art")
		row(len(scene.All()), "moving scenes", "spectre play")
		row(len(fx.All()), "text effects", "spectre fx")
		row(len(style.All()), "Unicode text styles", "spectre styles")
		row(len(col.Gradients()), "gradients", "spectre colors")
		row(len(paint.Maps), "colour patterns", "spectre maps")
		row(len(spin.All()), "spinners", "spectre spin")
		row(len(looks()), "ready-made looks", "spectre looks")
		row(len(pix.Formats()), "file formats to save as", "spectre help files")
		return nil
	}
	all := len(args) > 1 && args[len(args)-1] == "notes"
	if all {
		args = args[:len(args)-1]
	}
	q := strings.Join(args, " ")
	row := func(k, v string) {
		if v != "" {
			c.p("  %s %s\n", c.ink(pad(k, 12), inkSoft), c.ink(v, inkName))
		}
	}
	any := false
	if i, err := font.Find(q); err == nil {
		any = true
		f, err := i.Open()
		if err != nil {
			return err
		}
		c.heading(i.ID, "font")
		row("name", grid.Clean(i.Name))
		row("technology", i.Kind.String())
		row("height", map[bool]string{true: fmt.Sprintf("any; %d rows unless you say otherwise", i.Height), false: fmt.Sprintf("%d rows, scales with --size", i.Height)}[i.Kind.Scalable()])
		row("case", map[string]string{"Aa": "capitals and lowercase", "AA": "lowercase repeats the capitals", "A-": "capitals only", "-a": "lowercase only"}[i.Case()])
		row("collection", grid.Clean(i.Source))
		row("traits", strings.Join(i.Tags(), " "))
		row("file", i.Path)
		row("characters", coverage(f))
		c.p("\n")
		s := *c.set
		s.raw = true
		d := *c
		d.set = &s
		for _, l := range []string{"ABCDEFGHIJKLM", "NOPQRSTUVWXYZ", "abcdefghijklm", "nopqrstuvwxyz", "0123456789", "!?&@#$%()+-=:;,."} {
			has := false
			for _, r := range l {
				has = has || f.Has(r)
			}
			if has {
				if err := d.fontSample2(i, l); err != nil {
					return err
				}
			}
		}
		if n := font.Notes(f); n != "" {
			ln := strings.Split(n, "\n")
			c.p("\n%s\n", c.ink("Notes by its makers", inkTitle))
			for k, l := range ln {
				if k == 15 && len(ln) > 18 && !all {
					c.p("  %s\n", c.ink(fmt.Sprintf("… %d more lines: spectre info %s notes", len(ln)-k, i.ID), inkSoft))
					break
				}
				c.p("  %s\n", l)
			}
		}
	}
	if p, err := art.Find(q); err == nil {
		any = true
		c.heading(p.ID, p.Kind)
		row("title", p.Title)
		row("group", p.Group)
		row("by", p.By)
		row("size", map[bool]string{true: "redraws itself at any size", false: "fixed; --size enlarges it"}[p.Free])
	}
	if d := scene.Find(q); d != nil {
		any = true
		c.heading(d.Name, "scene, "+d.Group)
		row("about", d.About)
	}
	for _, e := range fx.All() {
		if e.Name == q {
			any = true
			c.heading(e.Name, map[bool]string{true: "effect, loop", false: "effect, entrance and exit"}[e.Loop()])
			row("about", e.About)
		}
	}
	if s := style.Find(q); s != nil {
		any = true
		c.heading(s.Name, "text style, "+s.Group)
		row("about", s.About)
		row("example", s.F("Spectre 123"))
	}
	if g := col.Get(q); g != nil {
		any = true
		c.heading(g.Name, "gradient, "+g.Group)
		if err := c.print(bar(g, min(60, c.w-2)).Pad(2, 0, 0, 0)); err != nil {
			return err
		}
	}
	if !any {
		return fmt.Errorf("nothing here is called %q", q)
	}
	return nil
}

func (c *ctx) fontSample2(i *font.Info, text string) error {
	s := *c.set
	s.fonts = i.ID
	if i.Path != "" {
		s.fonts = i.Path
	}
	d := *c
	d.set = &s
	p, err := d.banner(text)
	if err != nil {
		return err
	}
	return d.print(p.at(0))
}

// coverage says which scripts a font can write.
func coverage(f font.Font) string {
	var o []string
	n := 0
	for r := rune(33); r < 0x3000; r++ {
		if f.Has(r) {
			n++
		}
	}
	for _, s := range []struct {
		name string
		t    *unicode.RangeTable
		lo   rune
		hi   rune
	}{{"Latin", unicode.Latin, 0, 0x250}, {"Greek", unicode.Greek, 0x370, 0x400}, {"Cyrillic", unicode.Cyrillic, 0x400, 0x530}, {"Hebrew", unicode.Hebrew, 0x590, 0x600},
		{"Arabic", unicode.Arabic, 0x600, 0x700}, {"Runic", unicode.Runic, 0x16a0, 0x1700}, {"Braille", unicode.Braille, 0x2800, 0x2900}} {
		k := 0
		for r := s.lo; r < s.hi; r++ {
			if unicode.Is(s.t, r) && f.Has(r) {
				k++
			}
		}
		if k > 0 {
			o = append(o, fmt.Sprintf("%s %d", s.name, k))
		}
	}
	return fmt.Sprintf("%d (%s)", n, strings.Join(o, ", "))
}

func (c *ctx) cmdCredits([]string) error {
	p, err := font.Archive()
	if err != nil {
		return err
	}
	for i := range p.Entries {
		if e := &p.Entries[i]; e.NS == 'd' && e.ID == "credits" {
			b, err := p.Read(e)
			if err != nil {
				return err
			}
			c.p("%s\n", strings.TrimRight(string(b), "\n"))
		}
	}
	return nil
}

func (c *ctx) cmdVersion([]string) error {
	c.p("Spectre Graphics %s (%s/%s)\n", Version, runtime.GOOS, runtime.GOARCH)
	return nil
}

func (c *ctx) cmdConfig(args []string) error {
	cfg := config()
	if cfg.path == "" {
		return errors.New("this system has no folder for settings; set SPECTRE_CONFIG to a file name")
	}
	if len(args) == 0 {
		text, err := readConfig(cfg.path)
		c.heading(cfg.path, "")
		if err == nil && text == "" {
			c.p("%s\n", c.ink("does not exist yet; everything is at its default", inkSoft))
		} else if err == nil {
			c.p("%s\n", text)
		} else {
			return err
		}
		c.hint("spectre config set font slant · spectre config set color sunset · spectre config unset font")
		return nil
	}
	switch args[0] {
	case "path":
		c.p("%s\n", cfg.path)
		return nil
	case "set":
		if len(args) < 2 {
			return fmt.Errorf("spectre config set OPTION VALUE")
		}
		v := strings.Join(args[2:], " ")
		a := "--" + strings.TrimLeft(args[1], "-")
		if len(args) > 2 {
			a += "=" + v
		}
		hits, _, _, err := scan([]string{a})
		if err == nil {
			err = fresh().apply(hits)
		}
		if err != nil {
			return err
		}
		return editConfig(cfg.path, hits[0].o.name, hits[0].v, false)
	case "unset":
		if len(args) != 2 {
			return fmt.Errorf("spectre config unset OPTION")
		}
		return editConfig(cfg.path, strings.TrimLeft(args[1], "-"), "", true)
	}
	return fmt.Errorf("config knows set, unset and path, not %q", args[0])
}

// editConfig changes one default, leaving the rest of the file as it is.
func editConfig(path, name, value string, drop bool) error {
	text, err := readConfig(path)
	if err != nil {
		return err
	}
	line := name
	if value != "" {
		line += " = " + value
	}
	var out []string
	done, inLook := drop, false
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") && !inLook {
			inLook = true
			if !done {
				for len(out) > 0 && out[len(out)-1] == "" {
					out = out[:len(out)-1]
				}
				out, done = append(out, line, ""), true
			}
		}
		k, _, _ := strings.Cut(t, "=")
		if !inLook && strings.TrimLeft(strings.TrimSpace(k), "-") == name {
			if !done {
				out, done = append(out, line), true
			}
			continue
		}
		if l != "" || len(out) > 0 {
			out = append(out, l)
		}
	}
	if !done {
		out = append(out, line)
	}
	return writeConfig(path, strings.Join(out, "\n")+"\n")
}

// saveLook adds or replaces a look in the settings file.
func saveLook(path, name string, args []string) error {
	text, err := readConfig(path)
	if err != nil {
		return err
	}
	var out []string
	skip := false
	for _, l := range strings.Split(text, "\n") {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "[") {
			skip = strings.EqualFold(strings.Trim(t, "[] "), name)
		}
		if !skip && (l != "" || len(out) > 0) {
			out = append(out, l)
		}
	}
	hits, _, _, err := scan(args)
	if err != nil {
		return err
	}
	out = append(out, "", "["+name+"]")
	for _, h := range hits {
		l := h.o.name
		if h.v != "" {
			l += " = " + h.v
		}
		out = append(out, l)
	}
	return writeConfig(path, strings.TrimLeft(strings.Join(out, "\n"), "\n")+"\n")
}

// readConfig returns the settings file without its last line end, or nothing if there is
// no such file yet.
func readConfig(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	return strings.TrimRight(strings.ReplaceAll(string(grid.UTF8(b)), "\r\n", "\n"), "\n"), nil
}

func writeConfig(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if old, _ := os.ReadFile(path); bytes.Contains(old, []byte("\r\n")) { // lines end as they did
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	return replace(path, false, func(w io.Writer) error {
		_, err := io.WriteString(w, text)
		return err
	})
}

// cmdDoctor shows what this terminal can do, in a form people can judge by eye.
func (c *ctx) cmdDoctor([]string) error {
	c.heading("Terminal", "")
	row := func(k, v string) { c.p("  %s %s\n", c.ink(pad(k, 12), inkSoft), c.ink(v, inkName)) }
	row("size", fmt.Sprintf("%d×%d", c.w, c.h))
	row("colours", map[col.Depth]string{col.Mono: "none", col.C16: "16", col.C256: "256", col.True: "16 million"}[c.depth]+"  (change with --depth or SPECTRE_COLOR)")
	row("characters", map[bool]string{true: "ASCII only", false: "Unicode"}[c.ascii]+"  (change with --ascii or SPECTRE_CHARSET)")
	if p := pix.Protocol(); p != "" {
		row("pictures", p+"  (spectre image --hd)")
	}
	switch {
	case c.codes:
	case !c.tty:
		row("movement", "none, since the output goes into a file or to another program")
	case os.Getenv("TERM") == "dumb":
		row("movement", "none, because of TERM=dumb")
	default:
		row("movement", "none; this window does not understand escape codes. Windows Terminal does")
	}
	var env []string
	for _, k := range []string{"TERM", "COLORTERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION", "LANG", "LC_ALL", "NO_COLOR", "FORCE_COLOR", "TMUX", "WT_SESSION", "MSYSTEM", "ConEmuANSI"} {
		if v := os.Getenv(k); v != "" {
			if k == "TMUX" || k == "WT_SESSION" {
				v = "yes"
			}
			env = append(env, k+"="+grid.Clean(v))
		}
	}
	row("environment", strings.Join(env, " "))
	c.p("\n")
	c.heading("Colour", "should be a smooth ramp; steps mean fewer colours")
	w := max(10, min(c.w-4, 90))
	for _, n := range []string{"spectrum", "grayscale"} {
		if g := col.Get(n); g != nil {
			if err := c.print(bar(g, w).Pad(2, 0, 0, 0)); err != nil {
				return err
			}
		}
	}
	if c.ascii {
		return nil
	}
	c.p("\n")
	c.heading("Characters", "each line should show clean shapes between the bars, not boxes or question marks")
	for _, l := range [][3]string{
		{"blocks", "▀▄█▌▐ ░▒▓ ▁▂▃▄▅▆▇█", "everything relies on these"},
		{"quadrants", "▖▗▘▙▚▛▜▝▞▟", "--mode quad"},
		{"sextants", "🬀🬁🬂🬃🬄🬅🬆🬇🬈🬉🬊🬋", "--mode sextant (Unicode 13)"},
		{"octants", "𜴀𜴁𜴂𜴃𜴄𜴅𜴆𜴇𜴈𜴉", "--mode octant (Unicode 16, still rare)"},
		{"braille", "⠁⠃⠇⡇⣇⣧⣷⣿", "--mode braille"},
		{"lines", "┌─┬─┐ ╔═╦═╗ ╭─╮ ╱╲╳", "frames"},
		{"wide", "日本語 한국어", "each takes two columns"},
	} {
		c.p("  %s |%s|  %s\n", c.ink(pad(l[0], 12), inkSoft), c.ink(l[1], inkName), c.ink(l[2], inkSoft))
	}
	return nil
}

// ---- spinners -----------------------------------------------------------------------------------

func (c *ctx) cmdSpin(args []string) error {
	s := c.set
	cmd := []string(nil)
	if c.dash >= 0 {
		cmd, args = args[c.dash:], args[:c.dash]
	}
	if len(args) == 0 && cmd == nil {
		if s.list || !c.codes && c.saved == nil {
			for _, sp := range spin.All() {
				c.p("%s\n", sp.Name)
			}
			return nil
		}
		return c.spinWall()
	}
	name := "ghost"
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	sp := spin.Find(name)
	if sp == nil {
		if m := spin.Suggest(name); m != "" {
			return fmt.Errorf("no spinner called %q (did you mean %q?)", name, m)
		}
		return fmt.Errorf("no spinner called %q; \"spectre spin\" shows them all", name)
	}
	if c.ascii && !sp.ASCII() {
		if p := spin.Find("ascii-ghost"); p != nil {
			sp = p
		}
	}
	label := strings.Join(args, " ")
	if s.preview != "" {
		label = s.preview
	}
	if cmd == nil {
		if label == "" {
			label = sp.Name
		}
		return c.spinFor(sp, label, nil, nil)
	}
	if label == "" {
		label = strings.Join(cmd, " ")
	}
	label = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, label)
	// The command's output is held back so it does not fight with the animation.
	x := exec.Command(filepath.FromSlash(cmd[0]), cmd[1:]...)
	var buf bytes.Buffer
	x.Stdin, x.Stdout, x.Stderr = os.Stdin, &buf, &buf
	if !c.codes { // someone is collecting the output: stay out of the way
		x.Stdout, x.Stderr = c.out, c.err
		if f, ok := c.out.(*sink); ok {
			x.Stdout = f.f
		}
	}
	defer term.Lend()()
	if err := x.Start(); err != nil {
		return cannotStart(cmd[0], err)
	}
	done := make(chan error, 1)
	go func() { done <- x.Wait() }()
	begin := time.Now()
	if term.IsTTY(os.Stderr) && c.codes {
		if err := c.spinFor(sp, label, x.Process, done); err != nil {
			var ee *exec.ExitError
			if !errors.As(err, &ee) {
				return err
			}
			c.code = max(1, ee.ExitCode())
		}
	} else if err := <-done; err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return err
		}
		c.code = max(1, ee.ExitCode())
	}
	if c.codes && !s.quiet {
		mark, ink := "✓", inkGood
		if c.code != 0 {
			mark, ink = "✗", inkBad
		}
		to := c.out
		if c.saved != nil { // the file is for what the command printed
			to = c.err
		}
		fmt.Fprintf(to, "%s %s %s\n", c.ink(mark, ink, grid.Bold), label, c.ink(fmt.Sprintf("%.1fs", time.Since(begin).Seconds()), inkSoft))
	}
	_, err := c.out.Write(term.Legible(buf.Bytes()))
	return err
}

// cannotStart says what to do about a command that does not start.
func cannotStart(name string, err error) error {
	ext := strings.ToLower(filepath.Ext(name))
	st, missing := os.Stat(name)
	here := missing == nil && st.Mode().IsRegular()
	switch {
	case runtime.GOOS == "windows" && ext == ".ps1":
		return fmt.Errorf("%s needs PowerShell; write \"powershell -File %[1]s\" after the two dashes", name)
	case runtime.GOOS == "windows" && here && !strings.Contains(" .exe .com .bat .cmd ", " "+ext+" "):
		return fmt.Errorf("Windows does not start %s by itself; write what runs it as well, such as \"sh %[1]s\" for a shell script", name)
	case errors.Is(err, exec.ErrDot), errors.Is(err, exec.ErrNotFound) && here && !strings.Contains(name, "/"):
		return fmt.Errorf("to run %s from this folder, write ./%[1]s", name)
	case !errors.Is(err, exec.ErrNotFound):
		return err
	case runtime.GOOS == "windows" && strings.Contains(" assoc call cd copy date del dir echo erase for if md mkdir mklink move rd ren rename rmdir set start time title type ver vol ", " "+strings.ToLower(name)+" "):
		return fmt.Errorf("%s is a part of cmd; write \"cmd /c %[1]s\" after the two dashes", name)
	}
	return fmt.Errorf("there is no program called %q", name)
}

// spinFor turns a spinner until the channel delivers how the process ended, or until a key
// is pressed when there is no process.
func (c *ctx) spinFor(sp *spin.Spinner, label string, ps *os.Process, done chan error) error {
	fill := c.set.fill
	if fill == nil {
		fill = c.house()
	}
	begin := time.Now()
	line := func() string {
		d := time.Duration(float64(time.Since(begin)) * c.set.speed)
		f := pad(sp.At(d), sp.Width)
		t := time.Since(begin).Seconds()
		at := hms(time.Since(begin))
		w, _ := term.Size() // a line that wraps would leave a trail of itself
		return "\r" + c.ink(f, fill.At(t*0.4)) + " " + cut(label, w-sp.Width-len(at)-3) + " " + c.ink(at, inkSoft) + "\x1b[K"
	}
	if done == nil {
		if c.saved != nil {
			return c.show(spinLoop(sp, label, fill, c.set.speed))
		}
		if !c.codes {
			c.p("%s %s\n", sp.At(0), label)
			return nil
		}
		w := sp.Width + grid.StringWidth(label) + 9
		cl := &clip{w: max(1, min(w, c.w)), h: 1, length: c.set.secs}
		cl.draw = func(g *grid.Grid, t, _ float64) {
			d := time.Duration(t * c.set.speed * float64(time.Second))
			x := g.Put(0, 0, pad(sp.At(d), sp.Width), fill.At(t*0.4))
			g.Put(max(x, sp.Width)+1, 0, label, 0)
		}
		return c.playInline(cl)
	}
	stop, stops := make(chan os.Signal, 1), 0
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)
	fmt.Fprint(c.err, "\x1b[?25l\x1b[?7l")
	defer fmt.Fprint(c.err, "\r\x1b[K\x1b[?7h\x1b[?25h")
	tick := time.NewTicker(max(16*time.Millisecond, min(sp.Step, 80*time.Millisecond)))
	defer tick.Stop()
	for {
		term.Init() // the command may have told the console to ignore escape codes
		fmt.Fprint(c.err, line())
		select {
		case err := <-done:
			if err == nil && stops > 0 {
				err = errors.New("interrupted")
			}
			return err
		case sig := <-stop:
			// Ctrl-C reaches the command as well, and it may have things to finish. Whoever
			// presses it three times has waited long enough.
			if stops++; sig != os.Interrupt {
				ps.Signal(sig)
			} else if stops > 2 {
				ps.Kill()
				return errors.New("interrupted")
			}
		case <-tick.C:
		}
	}
}

// spinLoop is a spinner to save: it shows every frame for just as long as it
// should, and ends where it began, the colours too.
func spinLoop(sp *spin.Spinner, label string, fill *col.Gradient, speed float64) *clip {
	step := sp.Step.Seconds() / speed
	n := len(sp.Frames)
	n *= max(1, int(math.Round(2.5/(step*float64(n)))))
	rounds := 2.0 // there and back
	if fill.Cyclic || fill.Hard {
		rounds = 1
	}
	cl := &clip{title: sp.Name, w: sp.Width + 1 + grid.StringWidth(label), h: 1, cycle: step * float64(n)}
	cl.draw = func(g *grid.Grid, t, _ float64) {
		i := int(t / step)
		g.Put(0, 0, sp.Frames[i%len(sp.Frames)], fill.At(rounds*float64(i%n)/float64(n)))
		g.Put(sp.Width+1, 0, label, 0)
	}
	cl.delay = func(i int) (float64, bool) { return step, i < n }
	return cl
}

func (c *ctx) spinWall() error {
	all := spin.All()
	cell := 0
	for _, s := range all {
		cell = max(cell, min(len(s.Name), 18)+min(s.Width, 14)+3)
	}
	page, per := 0, 1
	var w, h int
	fill := c.set.fill
	if fill == nil {
		fill = col.Get("neon-rainbow")
	}
	cl := &clip{title: "spinners"}
	foot := 3
	if c.saved != nil { // all of them on one sheet
		foot, cl.w = 1, 4*cell
		if c.set.width > 0 {
			cl.w = max(cell, c.set.width)
		}
		cl.h = foot + (len(all)+cl.w/cell-1)/(cl.w/cell)
	}
	cl.resize = func(a, b int) { w, h = a, b }
	cl.draw = func(g *grid.Grid, t, _ float64) {
		cols, rows := max(1, w/cell), max(1, h-foot)
		per = cols * rows
		pages := (len(all) + per - 1) / per
		page = (page%pages + pages) % pages
		for i := 0; i < per && page*per+i < len(all); i++ {
			s := all[page*per+i]
			x, y := i/rows*cell, i%rows+1
			g.Put(x+1, y, s.At(time.Duration(t*float64(time.Second))), fill.At(float64(i)*0.037+t*0.1))
			g.Put(x+2+min(s.Width, 14), y, s.Name[:min(len(s.Name), 18)], inkSoft)
		}
		if foot > 1 {
			g.Put(1, h-1, fmt.Sprintf("%s · page %d of %d, ← → to turn · q quits · spectre spin NAME -- command", plural(len(all), "spinner"), page+1, pages), inkSoft)
		}
	}
	if c.saved != nil {
		return c.show(cl)
	}
	cl.key = func(k term.Key) bool {
		switch {
		case k.Name == "right" || k.Name == "pgdn" || k.R == ' ' || k.R == 'n':
			page++
		case k.Name == "left" || k.Name == "pgup" || k.R == 'p':
			page--
		default:
			return false
		}
		return true
	}
	return c.playFull(1, func(int) *clip { return cl })
}

// ---- colouring other programs' output ---------------------------------------------------------------

func (c *ctx) cmdPaint(args []string) error {
	s := c.set
	if len(args) > 0 {
		if b, err := os.ReadFile(args[0]); err == nil {
			c.in = bytes.NewReader(b)
		} else {
			c.in = strings.NewReader(strings.Join(args, " "))
		}
	} else if f, ok := c.in.(*os.File); ok && term.IsTTY(f) {
		return fmt.Errorf("pipe something in: ls -l | spectre paint -c sunset")
	}
	if s.fill == nil {
		s.fill = col.Get("rainbow")
	}
	if c.depth == col.Mono && s.depth < 0 && os.Getenv("NO_COLOR") == "" {
		if c.depth = term.Claimed(); c.depth == col.Mono { // colouring is the whole point
			c.depth = col.True
		}
	}
	if s.paintMap == nil {
		s.paintMap = paint.ByName("diagonal")
	}
	flows := s.paintMap.Name == "diagonal" || s.paintMap.Name == "horizontal" || s.paintMap.Name == "row"
	if s.stream || flows && !s.full && s.flow == 0 && s.out == "" && s.per == paint.All && s.repeat == 0 {
		return c.paintLines()
	}
	b, err := c.input([]string{"-"})
	if err != nil {
		return err
	}
	r, err := pix.OpenPage([]byte(b), "input.ansi", 0)
	if err != nil {
		return err
	}
	for i := range r.G.C {
		r.G.C[i].FG, r.G.C[i].BG = 0, 0
	}
	n := int16(0)
	word := int16(0)
	for y := 0; y < r.G.H; y++ {
		gap := true
		for x := range r.G.Row(y) {
			k := &r.G.Row(y)[x]
			if k.Empty() || k.R == ' ' {
				gap = true
				continue
			}
			if gap {
				word++
			}
			gap = false
			n++
			k.L, k.W, k.N = n&0x7fff, word&0x7fff, int16(y+1)
		}
	}
	return c.show(c.clip(c.dress(r.G, nil), "paint"))
}

// paintLines colours text as it arrives, so it can sit behind a running program.
func (c *ctx) paintLines() error {
	s := c.set
	rd := bufio.NewReaderSize(c.in, 1<<16)
	w := bufio.NewWriter(c.out)
	defer w.Flush()
	span, fill := float64(max(20, c.w)), c.legible(s.fill)
	e := c.enc()
	e.NoAttr = false
	// A mark at the beginning tells the encoding.
	if b, _ := rd.Peek(1); len(b) > 0 && b[0] >= 0xef {
		if b, _ = rd.Peek(3); string(b) == "\xef\xbb\xbf" {
			rd.Discard(3)
		} else if b[0] >= 0xfe {
			all, err := io.ReadAll(rd)
			if err != nil {
				return err
			}
			rd = bufio.NewReader(bytes.NewReader(grid.UTF8(all)))
		}
	}
	for y := 0; ; y++ {
		line, err := rd.ReadString('\n')
		if line != "" {
			line = strings.TrimRight(line, "\r\n")
			r, e2 := pix.OpenPage([]byte(line), "x.ansi", 0)
			if e2 != nil {
				return e2
			}
			g := r.G
			for x := range g.C {
				if g.C[x].R <= ' ' {
					continue
				}
				k := 0.0
				switch s.paintMap.Name {
				case "horizontal":
					k = float64(x) / span
				case "row":
					k = float64(y) * 0.12
				default:
					k = (float64(x) + 2*float64(y)) / span
				}
				g.C[x].FG, g.C[x].A = fill.At(k+s.shift), g.C[x].A|s.attr
			}
			w.Write(e.Append(nil, g))
			if rd.Buffered() == 0 {
				w.Flush()
			}
		}
		if err != nil {
			return nil
		}
	}
}

// ---- fonts for other programs --------------------------------------------------------------------------

// cmdConvert writes any font as a FIGlet font, so figlet, toilet and everything
// that reads their files can use it.
func (c *ctx) cmdConvert(args []string) error {
	s := c.set
	if len(args) < 1 || len(args) > 2 {
		return fmt.Errorf("spectre convert FONT [out.flf] --rows 8")
	}
	i, err := font.Find(args[0])
	if err != nil {
		return err
	}
	f, err := i.Open()
	if err != nil {
		return err
	}
	t := c.opts()
	t.Rows = s.rows
	if s.size > 0 {
		t.Scale = s.size
	}
	if s.rows > 0 && !i.Kind.Scalable() {
		t.Scale = float64(s.rows) / float64(max(1, i.Height))
	}
	glyph := func(r rune) *grid.Grid {
		return f.Line([]font.Letter{{R: r, L: 1, W: 1}}, &t.Opts)
	}
	codes := []rune{}
	for r := rune(32); r < 127; r++ {
		codes = append(codes, r)
	}
	codes = append(codes, 'Ä', 'Ö', 'Ü', 'ä', 'ö', 'ü', 'ß')
	extra := []rune{}
	for r := rune(0xa0); r < 0x530; r++ {
		if f.Has(r) && !strings.ContainsRune("ÄÖÜäöüß", r) {
			extra = append(extra, r)
		}
	}
	h, wide := 1, 1
	shapes := map[rune]*grid.Grid{}
	uni := false
	for _, r := range append(append([]rune{}, codes...), extra...) {
		q := r
		if !f.Has(r) {
			if v, ok := font.Resolve(f, r); ok {
				q = v
			} else {
				shapes[r] = grid.New(0, 0)
				continue
			}
		}
		g := glyph(q)
		shapes[r] = g
		h, wide = max(h, g.H), max(wide, g.W)
		for _, k := range g.C {
			uni = uni || k.R > 126
		}
	}
	var b strings.Builder
	sig := "flf2a"
	if uni {
		sig = "tlf2a"
	}
	fmt.Fprintf(&b, "%s$ %d %d %d -1 2 0 0 %d\n%s, converted by Spectre Graphics\nFrom: %s\n", sig, h, h, wide+3, len(extra), grid.Clean(i.Name), grid.Clean(i.Source))
	put := func(r rune) {
		g := shapes[r]
		for y := 0; y < h; y++ {
			for x := 0; x < g.W; x++ {
				k := g.At(x, y)
				switch {
				case k == nil || k.R == 0 || k.R == ' ':
					if r == ' ' {
						b.WriteByte('$')
					} else {
						b.WriteByte(' ')
					}
				case k.R == '$' || k.R == '@':
					b.WriteByte('S')
				case k.R != grid.Wide:
					b.WriteRune(k.R)
				}
			}
			b.WriteByte('@')
			if y == h-1 {
				b.WriteByte('@')
			}
			b.WriteByte('\n')
		}
	}
	for _, r := range codes {
		put(r)
	}
	for _, r := range extra {
		fmt.Fprintf(&b, "%d  %U\n", r, r)
		put(r)
	}
	name := s.out
	if len(args) == 2 {
		name = args[1]
	}
	if name == "" || name == "-" {
		_, err := c.out.Write([]byte(b.String()))
		return err
	}
	err = replace(name, false, func(w io.Writer) error {
		_, err := io.WriteString(w, b.String())
		return err
	})
	if err != nil {
		return err
	}
	c.hint("%s: %d rows high, %s; try spectre -f %s Hello", name, h, plural(len(codes)+len(extra), "character"), c.quote(name))
	return nil
}
