package app

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // Windows has no time zones that Go can read

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/art"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/deco"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/fx"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/paint"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pix"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/scene"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/style"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/term"
)

// ---- text --------------------------------------------------------------------------------

func (c *ctx) cmdText(args []string) error {
	if len(args) == 0 && c.codes {
		if f, ok := c.in.(*os.File); ok && term.IsTTY(f) {
			return c.cmdStudio(nil)
		}
	}
	text, err := c.input(args)
	if err != nil {
		return err
	}
	if strings.TrimSpace(text) == "" {
		return errNoText
	}
	p, err := c.banner(text)
	if err != nil {
		return err
	}
	return c.show(c.clip(p, text))
}

// ---- fonts -------------------------------------------------------------------------------

func (c *ctx) cmdFonts(args []string) error {
	s := c.set
	if len(args) == 0 && !s.list && s.preview == "" && !s.system {
		return c.fontOverview()
	}
	found := font.Search(args)
	if s.system {
		var sys []*font.Info
	next:
		for _, i := range font.System() {
			for _, w := range args {
				if !strings.Contains(i.ID, strings.ToLower(w)) && !strings.Contains(strings.ToLower(i.Name), strings.ToLower(w)) {
					continue next
				}
			}
			sys = append(sys, i)
		}
		found = sys
	}
	if len(found) == 0 {
		return fmt.Errorf("no font matches %q; \"spectre fonts\" shows the tags you can search for", strings.Join(args, " "))
	}
	if s.list {
		for _, i := range found {
			c.p("%s\n", i.ID)
		}
		return nil
	}
	limit := 30
	if s.preview == "" && len(found) > limit {
		for _, i := range found {
			c.p("%s %s %s\n", c.ink(pad(i.ID, 30), inkName), c.ink(pad(fmt.Sprintf("%s %d", i.Kind, i.Height), 11), inkSoft), c.ink(pad(i.Case(), 3)+strings.Join(traits(i), " "), inkSoft))
		}
		c.hint("%s; add --text \"your words\" to see them", plural(len(found), "font"))
		return nil
	}
	text := s.preview
	for n, i := range found {
		if n == 400 && c.tty {
			c.hint("… and %d more; narrow the search to see them", len(found)-n)
			break
		}
		if text == "" {
			if text = i.Name; i.Flags&font.HasLower == 0 {
				text = strings.ToUpper(text)
			}
		}
		if err := c.fontSample(i, text); err != nil {
			return err
		}
		text = s.preview
	}
	c.hint("%s; use one with: spectre -f NAME your text", plural(len(found), "font"))
	return nil
}

func (c *ctx) fontSample(i *font.Info, text string) error {
	c.p("%s  %s\n", c.ink(i.ID, inkName, grid.Bold), c.ink(fmt.Sprintf("%s, %d high, %s", i.Kind, i.Height, i.Case()), inkSoft))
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
	if err := d.print(p.at(0)); err != nil {
		return err
	}
	c.p("\n")
	return nil
}

func traits(i *font.Info) (o []string) {
	for _, t := range i.Tags() {
		switch t {
		case "3d", "shadow", "hollow", "slant", "script", "gothic", "color", "retro", "novelty", "pick":
			o = append(o, t)
		}
	}
	return o
}

func (c *ctx) fontOverview() error {
	all := font.All()
	count := func(q ...string) int { return len(font.Search(q)) }
	c.heading("Fonts", plural(len(all), "font")+" built in")
	c.p("\n")
	for _, k := range [][2]string{
		{"figlet", "letters drawn with characters, from FIGlet and TOIlet"},
		{"tdf", "coloured fonts from the bulletin boards of the 1990s (TheDraw)"},
		{"pixel", "bitmap fonts of real computers"},
		{"stroke", "single-line pen fonts, any size"},
		{"outline", "TrueType fonts, any size"},
	} {
		c.p("  %s %s  %s\n", c.ink(pad(k[0], 9), inkName), c.ink(fmt.Sprintf("%5d", count("tag:"+k[0])), inkWarm), c.ink(k[1], inkSoft))
	}
	c.p("\n")
	c.heading("Search by name or trait", "")
	var ts []string
	for _, t := range font.TagNames() {
		if n := count("tag:" + t); n > 0 {
			ts = append(ts, fmt.Sprintf("%s (%d)", t, n))
		}
	}
	c.names(ts, 2)
	c.p("\n")
	c.heading("Try", "")
	for _, l := range [][2]string{
		{"spectre fonts pick", "the favourites, each written in itself"},
		{"spectre fonts tag:3d figlet", "several words narrow the search, -word excludes"},
		{"spectre fonts gothic --text Dracula", "see your own words in every match"},
		{"spectre fonts --system", "TrueType fonts installed on this computer"},
		{"spectre -f ./my-font.flf Hello", "use a file: flf tlf tdf bdf psf hex jhf ttf otf"},
		{"spectre info FONT", "everything about one font"},
	} {
		c.p("  %s %s\n", c.ink(pad(l[0], 38), inkName), c.ink(l[1], inkSoft))
	}
	return nil
}

// ---- art -----------------------------------------------------------------------------------

func (c *ctx) artSize(p *art.Piece) art.Size {
	s := c.set
	z := art.Size{Scale: s.size, Mode: s.mode, Seed: s.seed}
	if !s.seeded {
		z.Seed = 1
	}
	if c.ascii && z.Mode == raster.Auto {
		z.Mode = raster.ASCII
	}
	switch {
	case s.fit == "width":
		z.W = c.columns()
	case s.fit == "screen":
		z.W, z.H = c.columns(), c.h-2
	case s.width > 0:
		z.W = s.width
	}
	if s.rows > 0 {
		z.H = s.rows
	}
	return z
}

func (c *ctx) draw(p *art.Piece) (*grid.Grid, error) {
	z := c.artSize(p)
	g, err := p.Draw(z)
	if err == nil && z == (art.Size{Mode: z.Mode, Seed: z.Seed}) && c.tty && g.W > c.columns() && c.columns() > 0 {
		z.W = c.columns() // too wide for the window
		return p.Draw(z)
	}
	return g, err
}

func (c *ctx) cmdArt(args []string) error {
	s := c.set
	if len(args) == 0 && !s.list {
		return c.artOverview()
	}
	if s.list {
		ps := art.Search(args)
		if len(ps) == 0 {
			return fmt.Errorf("no art matches %q; \"spectre art\" shows the groups", strings.Join(args, " "))
		}
		for _, p := range ps {
			c.p("%s\n", p.ID)
		}
		return nil
	}
	var ps []*art.Piece
	if args[0] == "random" {
		ps = []*art.Piece{art.Random(dice)}
	} else if p, err := art.Find(strings.Join(args, " ")); err == nil {
		ps = []*art.Piece{p}
	} else {
		for _, a := range args {
			p, e := art.Find(a)
			if e != nil {
				ps = nil
				break
			}
			ps = append(ps, p)
		}
		if ps == nil {
			if ps = art.Search(args); len(ps) == 0 {
				return err
			}
		}
	}
	if len(ps) == 1 {
		g, err := c.draw(ps[0])
		if err != nil {
			return err
		}
		return c.show(c.clip(c.dress(g, nil), ps[0].Title))
	}
	return c.gallery(ps)
}

// gallery hangs several pieces side by side, wrapping at the window's edge.
func (c *ctx) gallery(ps []*art.Piece) error {
	var row, rows []*grid.Grid
	w := 0
	room := c.columns()
	switch s := c.set; {
	case s.width == 0:
		room = 1 << 30
	case room == 0:
		room = 120
	default:
		room = max(20, room)
	}
	// A given width is for all pieces together, not for each of them.
	defer func(w int) { c.set.width = w }(c.set.width)
	c.set.width = -1
	flush := func() {
		if len(row) > 0 {
			rows = append(rows, grid.Beside(row, 3, true))
			row, w = nil, 0
		}
	}
	limit := 400
	for n, p := range ps {
		if n == limit {
			break
		}
		g, err := c.draw(p)
		if err == nil && g.W > room {
			z := c.artSize(p)
			z.W = room
			g, err = p.Draw(z)
		}
		if err != nil {
			return err
		}
		g = c.dress(g, nil).at(0)
		name := p.ID
		if len(name) > max(g.W, 14) {
			name = name[strings.IndexByte(name, ':')+1:]
		}
		cap := grid.New(max(g.W, grid.StringWidth(name)), g.H+1)
		cap.Blit(g, (cap.W-g.W)/2, 0)
		cap.Put((cap.W-grid.StringWidth(name))/2, g.H, name, inkSoft)
		if w > 0 && w+3+cap.W > room {
			flush()
		}
		row = append(row, cap)
		w += cap.W + 3
		if len(rows) == 8 && c.set.out == "" && c.set.as == "" { // print as we go
			if err := c.print(grid.Stack(rows, 1, 0).Pad(0, 0, 0, 1)); err != nil {
				return err
			}
			rows = nil
		}
	}
	flush()
	err := c.show(stillClip(grid.Stack(rows, 1, 0), "gallery"))
	if len(ps) > limit {
		c.hint("… and %d more; narrow the search to see them", len(ps)-limit)
	}
	return err
}

func (c *ctx) artOverview() error {
	type key struct{ kind, group string }
	n := map[key]int{}
	var order []key
	ids := map[key][]string{}
	for _, p := range art.All() {
		k := key{p.Kind, p.Group}
		if n[k] == 0 {
			order = append(order, k)
		}
		n[k]++
		ids[k] = append(ids[k], p.ID[strings.IndexByte(p.ID, ':')+1:])
	}
	c.heading("Gallery", plural(len(art.All()), "piece"))
	for _, k := range [][2]string{{"drawing", "line art, including the drawings of the original program"}, {"computed", "drawn by formula, sharp at any size; --seed gives another one"},
		{"sprite", "pixel art from Dungeon Crawl Stone Soup"}, {"logo", "operating systems and distributions"}} {
		c.p("\n%s  %s\n", c.ink(k[0], inkTitle, grid.Bold), c.ink(k[1], inkSoft))
		for _, o := range order {
			if o.kind != k[0] {
				continue
			}
			names := strings.Join(ids[o], " ")
			if room := c.w - 24; len(names) > room {
				names = names[:max(0, strings.LastIndexByte(names[:max(10, room)], ' '))] + " …"
			}
			c.p("  %s %s %s\n", c.ink(pad(o.group, 12), inkName), c.ink(fmt.Sprintf("%4d", n[o]), inkWarm), c.ink(names, inkSoft))
		}
	}
	c.p("\n")
	c.hint("spectre art dragon · spectre art ghosts · spectre art computed:mandelbrot --size fit · spectre art random")
	return nil
}

// ---- scenes --------------------------------------------------------------------------------

func (c *ctx) sceneClip(d scene.Def) (*clip, error) {
	s := c.set
	o := scene.Opts{Grad: s.fill, Density: s.density, Seed: s.seed, Text: s.preview, Chars: c.ascii}
	if s.pieceName != "" {
		p, err := art.Find(s.pieceName)
		if err != nil {
			return nil, err
		}
		if o.Piece, err = p.Draw(art.Size{}); err != nil {
			return nil, err
		}
	}
	var sc scene.Scene
	cl := &clip{title: d.Name}
	cl.resize = func(w, h int) { sc = scene.Start(&d, w, h, o) }
	cl.draw = func(g *grid.Grid, t, dt float64) { sc.Frame(g, t*s.speed, dt*s.speed) }
	return cl, nil
}

func (c *ctx) cmdPlay(args []string) error {
	s := c.set
	var ds []scene.Def
	if len(args) == 0 && !s.shuffle {
		if s.list {
			c.names(sceneNames()[:len(scene.All())], 0)
			return nil
		}
		c.heading("Scenes", plural(len(scene.All()), "scene")+"; play one with: spectre play NAME")
		var order []string
		by := map[string][]string{}
		for _, d := range scene.All() {
			if by[d.Group] == nil {
				order = append(order, d.Group)
			}
			by[d.Group] = append(by[d.Group], d.Name)
		}
		sort.Strings(order)
		for _, g := range order {
			sort.Strings(by[g])
			c.p("  %s", c.ink(pad(g, 12), inkWarm))
			x := 14
			for _, n := range by[g] {
				if x+len(n)+1 > c.w {
					c.p("\n%s", strings.Repeat(" ", 14))
					x = 14
				}
				c.p("%s ", c.ink(n, inkName))
				x += len(n) + 1
			}
			c.p("\n")
		}
		c.hint("spectre play --shuffle runs them all, like a screen saver")
		return nil
	}
	if len(args) == 0 || args[0] == "all" {
		ds = append(ds, scene.All()...)
	}
	for _, a := range args {
		if a == "all" {
			continue
		}
		if a == "random" {
			ds = append(ds, scene.All()[dice.Intn(len(scene.All()))])
			continue
		}
		if d := scene.Find(a); d != nil {
			ds = append(ds, *d)
			continue
		}
		n := len(ds)
		for _, d := range scene.All() {
			if d.Group == a {
				ds = append(ds, d)
			}
		}
		if len(ds) == n {
			return unknown("scene", a, sceneNames())
		}
	}
	if s.shuffle {
		dice.Shuffle(len(ds), func(i, j int) { ds[i], ds[j] = ds[j], ds[i] })
	}
	first, err := c.sceneClip(ds[0])
	if err != nil {
		return err
	}
	if s.out != "" || s.as != "" || !c.codes {
		return c.show(first)
	}
	return c.playFull(len(ds), func(i int) *clip { cl, _ := c.sceneClip(ds[i]); return cl })
}

// ---- effects -------------------------------------------------------------------------------

func (c *ctx) cmdFx(args []string) error {
	s := c.set
	if len(args) == 0 {
		if s.list {
			c.names(fxNames(), 0)
			return nil
		}
		c.heading("Effects", "put text into motion: spectre fx NAME[,NAME…] your text")
		for _, loop := range []bool{false, true} {
			t := "Entrances, which also play backwards as exits"
			if loop {
				t = "Loops, which go on until you press a key and can be combined"
			}
			c.p("\n%s\n", c.ink(t, inkWarm))
			for _, f := range fx.All() {
				if f.Loop() == loop {
					c.p("  %s %s\n", c.ink(pad(f.Name, 14), inkName), c.ink(f.About, inkSoft))
				}
			}
		}
		c.p("\n")
		c.hint("spectre fx decrypt Hello · spectre fx type,neon,burn Hello · spectre fx all")
		return nil
	}
	if args[0] == "all" {
		return c.fxTour(strings.Join(args[1:], " "))
	}
	if err := setShow(s, args[0]); err != nil {
		return err
	}
	text := strings.Join(args[1:], " ")
	if text == "" {
		if f, ok := c.in.(*os.File); ok && term.IsTTY(f) {
			text = strings.Split(args[0], ",")[0]
		} else {
			t, err := c.input(nil)
			if err != nil {
				return err
			}
			text = t
		}
	}
	p, err := c.banner(text)
	if err != nil {
		return err
	}
	return c.show(c.clip(p, text))
}

func (c *ctx) fxTour(text string) error {
	if !c.codes || c.saved != nil {
		return fmt.Errorf("the tour plays in the terminal; there is nothing to save")
	}
	all := fx.All()
	c.set.full = true
	c.set.shuffle, c.set.every = true, 6
	var fail error
	return firstErr(c.playFull(len(all), func(i int) *clip {
		f := all[i]
		sh := &fx.Show{Speed: 1}
		if f.Loop() {
			sh.Loops = []*fx.Effect{f}
		} else {
			sh.In, sh.Out = f, f
		}
		t := text
		if t == "" {
			t = f.Name
		}
		d, s := *c, *c.set
		s.show = sh
		d.set = &s
		p, err := d.banner(t)
		if err != nil {
			fail = err
			return stillClip(grid.New(1, 1), f.Name)
		}
		cl := d.clip(p, f.Name+" — "+f.About)
		cl.length = 0
		return cl
	}), fail)
}

func firstErr(es ...error) error {
	for _, e := range es {
		if e != nil {
			return e
		}
	}
	return nil
}

// ---- unicode styles --------------------------------------------------------------------------

func (c *ctx) cmdStyle(args []string) error {
	if len(args) >= 1 {
		if style.Find(strings.Split(args[0], "+")[0]) != nil {
			text := strings.Join(args[1:], " ")
			if text == "" {
				t, err := c.input(nil)
				if err != nil {
					return fmt.Errorf("add some text: spectre style %s Hello", args[0])
				}
				text = t
			}
			out, err := style.Apply(args[0], text)
			if err != nil {
				return err
			}
			fmt.Fprintf(c.out, "%s\n", c.colourful(out)) // these letters are what was asked for, even with --ascii
			return nil
		}
	}
	if c.set.list {
		for _, s := range style.All() {
			c.p("%s\n", s.Name)
		}
		return nil
	}
	text := strings.Join(args, " ")
	if text == "" {
		text = "Spectre 123"
	}
	c.heading("Text styles", "plain characters you can paste anywhere: spectre style NAME your text")
	group := ""
	for _, s := range style.All() {
		if s.Group != group {
			group = s.Group
			c.p("\n%s\n", c.ink(group, inkWarm))
		}
		out := s.F(text)
		fmt.Fprintf(c.out, "  %s %s\n", c.ink(pad(s.Name, 16), inkName), c.colourful(strings.ReplaceAll(out, "\n", "\n"+strings.Repeat(" ", 19))))
	}
	return nil
}

// colourful lays the chosen colours over a string without touching its
// characters, so combining marks survive.
func (c *ctx) colourful(s string) string {
	if c.depth == col.Mono || c.set.noFill {
		return s
	}
	fill := c.set.fill
	if fill == nil {
		fill = c.house()
	}
	fill = c.legible(fill)
	var b strings.Builder
	for i, l := range strings.Split(s, "\n") {
		if i > 0 {
			b.WriteByte('\n')
		}
		w, x := max(1, style.Width(l)), 0
		last := col.C(0)
		for _, r := range l {
			k := grid.RuneWidth(r)
			if v := fill.Clamp(float64(x) / float64(w)); k > 0 && r != ' ' && v != last {
				b.WriteString("\x1b[")
				b.Write(c.depth.AppendSGR(nil, v, false))
				b.WriteByte('m')
				last = v
			}
			b.WriteRune(r)
			x += k
		}
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// ---- pictures ---------------------------------------------------------------------------------

func (c *ctx) cmdImage(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("which picture? spectre image photo.jpg")
	}
	for i, a := range expand(args) {
		if i > 0 {
			c.p("\n")
		}
		if err := c.picture(a); err != nil {
			return err
		}
	}
	return nil
}

func (c *ctx) picture(path string) error {
	s := c.set
	f, err := pix.Load(path)
	if err != nil {
		return err
	}
	st := s.img
	st.Mode, st.W = s.mode, s.width
	if s.width < 0 {
		if st.W = c.columns(); st.W == 0 {
			st.W = 80
		}
	}
	st.H = s.rows
	if st.W > 0 && st.H == 0 && c.tty && s.width < 0 && s.fit != "width" { // keep it in the window
		if w, h := st.Size(f.Frames[0].W, f.Frames[0].H); h > c.h-2 && s.out == "" {
			st.W, st.H = 0, max(1, c.h-2)
			if w2, _ := st.Size(f.Frames[0].W, f.Frames[0].H); w2 > w {
				st.W, st.H = w, 0
			}
		}
	}
	if s.size > 0 {
		w, _ := st.Size(f.Frames[0].W, f.Frames[0].H)
		st.W, st.H = max(1, int(float64(w)*s.size)), 0
	}
	if c.ascii && st.Mode == raster.Auto {
		st.Mode = raster.ASCII
	}
	if s.fill != nil {
		st.Tint = s.fill
	}
	if s.hd && c.codes {
		proto := s.proto
		if proto == "" {
			if proto = pix.Protocol(); proto == "" {
				return fmt.Errorf("this terminal does not say it can show real pictures; force it with --hd=kitty, --hd=iterm or --hd=sixel")
			}
		}
		w, h := st.Size(f.Frames[0].W, f.Frames[0].H)
		p := f.Frames[0]
		if proto == "sixel" { // sixels have no scaling of their own
			p = p.Scale(w*10, h*20)
		}
		b, err := pix.Direct(p.Image(), proto, w, h)
		if err == nil {
			_, err = c.out.Write(b)
		}
		return err
	}
	title := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	first := pix.Convert(f.Frames[0], st)
	if len(f.Frames) == 1 {
		save := *s
		s.fill, s.noFill = nil, true // already part of the conversion
		p := c.dress(first, nil)
		p.s = s
		err := c.show(c.clip(p, title))
		*s = save
		return err
	}
	cl := &clip{title: title, w: first.W, h: first.H}
	total := 0.0
	for _, d := range f.Delay {
		total += d
	}
	done := map[int]*grid.Grid{0: first}
	cl.cycle = total
	if f.Loop > 0 {
		cl.length = total * float64(f.Loop)
	}
	cl.draw = func(g *grid.Grid, t, _ float64) {
		t = math.Mod(t*s.speed, total)
		i := 0
		for i < len(f.Frames)-1 && t >= f.Delay[i] {
			t -= f.Delay[i]
			i++
		}
		if done[i] == nil {
			if len(done) > 300 {
				done = map[int]*grid.Grid{}
			}
			done[i] = pix.Convert(f.Frames[i], st)
		}
		g.Blit(done[i], 0, 0)
	}
	cl.delay = func(i int) (float64, bool) {
		if i >= len(f.Frames) {
			return 0, false
		}
		return f.Delay[i], true
	}
	cl.after = func(t float64) *grid.Grid {
		g := grid.New(first.W, first.H)
		cl.draw(g, t, 0)
		return g
	}
	return c.show(cl)
}

// ---- ansi files --------------------------------------------------------------------------------

func (c *ctx) cmdView(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("which file? spectre view art.ans (also nfo, diz, asc, bin, xb, adf, tnd, pcb, cast)")
	}
	for _, a := range expand(args) {
		if err := c.view(a); err != nil {
			return err
		}
	}
	return nil
}

func (c *ctx) view(path string) error {
	s := c.set
	var b []byte
	var err error
	if path == "-" {
		b, err = c.piped()
	} else {
		b, err = os.ReadFile(path)
	}
	if err != nil {
		return err
	}
	width := 0
	if s.width > 0 {
		width = s.width
	}
	r, err := pix.NewReel(b, path, width)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	title := filepath.Base(path)
	about := ""
	if q := r.Sauce; q != nil {
		var ps []string
		for _, p := range []string{q.Title, q.Author, q.Group, q.Date} {
			if p != "" {
				ps = append(ps, p)
			}
		}
		about = strings.Join(ps, " · ")
	}
	movie := len(r.Marks) > 0 || r.Sauce != nil && r.Sauce.Movie
	if (movie || s.baud > 0) && (c.codes || s.out != "" || s.as != "") && r.Len() > 0 {
		return firstErr(c.show(c.reelClip(b, path, width, title)), c.about(about))
	}
	page, err := pix.OpenPage(b, path, width)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	g := page.G
	if page.Colours && !s.clear { // drawn for a black screen
		for i := range g.C {
			if !g.C[i].BG.Ok() {
				g.C[i].BG = col.Hex(0x000000)
			}
			if g.C[i].R > ' ' && !g.C[i].FG.Ok() {
				g.C[i].FG = col.Hex(0xaaaaaa)
			}
		}
	}
	if s.fill != nil {
		g = c.dress(g, nil).at(0)
	}
	if s.full && c.codes {
		return c.scroll(g, title)
	}
	return firstErr(c.show(stillClip(g, title)), c.about(about))
}

func (c *ctx) about(s string) error {
	if s != "" && c.set.out == "" {
		c.hint("%s", s)
	}
	return nil
}

// reelClip plays a recording, or a file at modem speed.
func (c *ctx) reelClip(b []byte, path string, width int, title string) *clip {
	s := c.set
	var r *pix.Reel
	start := func() {
		r, _ = pix.NewReel(b, path, width)
		if r.Rows == 0 {
			r.Rows = min(max(10, c.h-1), 60)
			if !c.codes {
				r.Rows = 25
			}
			r.G = grid.New(r.G.W, r.Rows)
		}
	}
	start()
	per := float64(max(s.baud, 0)) / 10 // eight bits, a start and a stop
	if per == 0 {
		per = 2880
	}
	cl := &clip{title: title, w: r.G.W, h: r.G.H}
	mark := 0
	if n := len(r.Marks); n > 0 {
		cl.length = r.Marks[n-1].Secs/s.speed + 0.5
	} else {
		cl.length = float64(r.Len())/per/s.speed + 1
	}
	cl.draw = func(g *grid.Grid, t, _ float64) {
		t *= s.speed
		want := int(t * per)
		if len(r.Marks) > 0 {
			if mark > 0 && r.Marks[mark-1].Secs > t+0.5 { // back to the start
				start()
				mark = 0
			}
			for mark < len(r.Marks) && r.Marks[mark].Secs <= t {
				mark++
			}
			want = 0
			if mark > 0 {
				want = r.Marks[mark-1].At
			}
		} else if want < r.Pos()-int(per) {
			start()
		}
		if want > r.Pos() {
			r.Step(want - r.Pos())
		}
		g.Blit(r.G, 0, 0)
	}
	cl.after = func(t float64) *grid.Grid {
		r.Step(r.Len())
		return r.G
	}
	return cl
}

// scroll lets the user move around something larger than the window.
func (c *ctx) scroll(g *grid.Grid, title string) error {
	x, y := 0, 0
	cl := &clip{title: title}
	var w, h int
	cl.resize = func(a, b int) { w, h = a, b }
	lim := func() { x, y = max(0, min(x, g.W-w)), max(0, min(y, g.H-h)) }
	cl.draw = func(d *grid.Grid, _, _ float64) {
		lim()
		d.Blit(g.Sub(x, y, w, h), max(0, (w-g.W)/2), max(0, (h-g.H)/2))
	}
	cl.key = func(k term.Key) bool {
		switch {
		case k.Name == "down" || k.R == 'j':
			y++
		case k.Name == "up" || k.R == 'k':
			y--
		case k.Name == "right" || k.R == 'l':
			x += 4
		case k.Name == "left" || k.R == 'h':
			x -= 4
		case k.Name == "pgdn" || k.R == ' ':
			y += h - 1
		case k.Name == "pgup" || k.R == 'b':
			y -= h - 1
		case k.Name == "home" || k.R == 'g':
			x, y = 0, 0
		case k.Name == "end" || k.R == 'G':
			y = g.H
		default:
			return false
		}
		return true
	}
	return c.playFull(1, func(int) *clip { return cl })
}

// ---- speech ------------------------------------------------------------------------------------

func (c *ctx) cmdSay(args []string) error {
	s := c.set
	text, err := c.input(args)
	if err != nil {
		return err
	}
	who := s.who
	if who == "" {
		if who = "drawing:wisp"; s.shuffle {
			who = "random"
		}
	}
	var p *art.Piece
	if who == "random" {
		p = art.Random(dice)
	} else if p, err = art.Find(who); err != nil {
		if p, err = art.Find(strings.TrimPrefix(who, "drawing:")); err != nil {
			return err
		}
	}
	z := *s
	z.fit = ""
	d := *c
	d.set = &z
	z.width = -1
	body, err := d.draw(p)
	if err != nil {
		return err
	}
	room := 48
	if s.width > 0 {
		room = s.width
	} else if c.tty {
		room = min(room, max(12, c.w-8))
		if s.side == "right" {
			room = min(room, max(12, c.w-body.W-10))
		}
	}
	g, over, err := c.plain(text, room)
	if err != nil {
		return err
	}
	fill := s.fill
	if s.fill == nil && !s.noFill {
		s.fill, s.noFill = nil, over == nil
	}
	words := c.dress(g, over)
	s.fill = fill
	words.s = &set{speed: 1} // ornament goes around the whole picture, not the words
	if words.paint == nil && !s.noFill {
		words.paint = &paint.Paint{Fill: c.house()}
	}
	bubble := s.bubble
	if c.ascii && bubble == "" {
		bubble = "cow"
	}
	border := s.boxFill
	if border == nil {
		border = col.New(col.Hex(0x8a88a8), col.Hex(0xc8c4e8))
	}
	all := deco.Say(words.at(0), body, bubble, s.side, border)
	q := c.dressed(all)
	return c.show(c.clip(q, text))
}

// dressed keeps a picture's own colours but still adds ornament and motion.
func (c *ctx) dressed(g *grid.Grid) *piece {
	s := *c.set
	s.fill, s.noFill = nil, true
	return &piece{s: &s, base: g}
}

// ---- frames and rules ---------------------------------------------------------------------------

func (c *ctx) cmdBox(args []string) error {
	s := c.set
	if len(args) == 0 && s.box == "" {
		if f, ok := c.in.(*os.File); ok && term.IsTTY(f) {
			return c.boxOverview()
		}
	}
	text, err := c.input(args)
	if err != nil {
		return err
	}
	if s.box == "" {
		if s.box = "rounded"; c.ascii {
			s.box = "ascii"
		}
	}
	if !s.padSet {
		s.padX, s.padSet = 1, true
	}
	width := s.width
	if width < 0 && c.tty {
		width = max(8, c.w-4-2*s.padX)
	}
	var g *grid.Grid
	var over map[int16]*paint.Mark
	if strings.Contains(text, "\x1b[") { // already coloured: keep it that way
		r, err := pix.OpenPage([]byte(text), "input.ansi", 0)
		if err != nil {
			return err
		}
		g = r.G
	} else if g, over, err = c.plain(text, max(0, width)); err != nil {
		return err
	}
	return c.show(c.clip(c.dress(g, over), text))
}

func (c *ctx) boxOverview() error {
	var gs, row []*grid.Grid
	w := 0
	for _, n := range deco.BoxOrder {
		t := grid.New(len(n), 1)
		t.Put(0, 0, n, inkName)
		b := deco.Box(t, deco.Frame{Style: n, PadX: 1, Fill: c.house()})
		b = b.Pad(0, 0, max(0, 18-b.W), 0)
		if w+b.W+2 > c.w {
			gs, row, w = append(gs, grid.Beside(row, 2, false)), nil, 0
		}
		row = append(row, b)
		w += b.W + 2
	}
	gs = append(gs, grid.Beside(row, 2, false))
	c.heading("Frames", "spectre box --box=NAME your text")
	c.p("\n")
	return c.print(grid.Stack(gs, 0, 0))
}

var rules = map[string]string{
	"single": "─", "heavy": "━", "double": "═", "dashed": "╌", "dotted": "┈", "ascii": "-", "stars": "✦ · ", "wave": "﹏", "zigzag": "╱╲", "hash": "#",
	"block": "▀", "shade": "░▒▓█▓▒", "beads": "─●─○", "vines": "~❀~", "hearts": "♥ ♡ ", "notes": "♪ ♫ ", "arrows": "»", "chain": "─⊙", "stitch": "┄", "slash": "/",
	"braille": "⠤⠒", "dots": "· ", "diamonds": "◆◇", "rails": "╪═", "bricks": "▚▞", "steps": "▁▂▃▄▅▆▇█▇▆▅▄▃▂",
}

func (c *ctx) cmdRule(args []string) error {
	s := c.set
	name := s.box
	if len(args) > 0 {
		if _, ok := rules[args[0]]; ok && name == "" {
			name, args = args[0], args[1:]
		}
	}
	if name == "" {
		name = "single"
	}
	pat, ok := rules[name]
	if !ok {
		pat = rules["single"]
	}
	if c.ascii && name != "hash" && name != "slash" {
		pat = "-"
	}
	w := s.width
	if w < 0 {
		w = c.w
	}
	g := grid.New(w, 1)
	rs := []rune(pat)
	for x, i := 0, 0; x+grid.RuneWidth(rs[i%len(rs)]) <= w; i++ {
		x = g.Put(x, 0, string(rs[i%len(rs)]), 0)
	}
	for x := range g.C {
		if k := &g.C[x]; k.R > ' ' {
			k.L, k.W, k.N = 1, 1, 1
		}
	}
	if text := strings.Join(args, " "); text != "" {
		text = " " + text + " "
		n := grid.StringWidth(text)
		x := (w - n) / 2
		if s.aligned {
			x = []int{3, x, w - n - 3}[s.align]
		}
		x = max(0, x)
		for i := 0; i < n && x+i < w; i++ {
			g.C[x+i] = grid.Cell{}
		}
		g.Put(x, 0, text, 0, grid.Bold)
	}
	s.box = ""
	if s.fill == nil && s.paintMap == nil {
		s.paintMap = paint.ByName("mirror")
	}
	return c.show(c.clip(c.dress(g, nil), "rule"))
}

// ---- clocks --------------------------------------------------------------------------------------

func (c *ctx) dial(text func(t float64) (string, string), length float64, title string) (*clip, error) {
	s := c.set
	if s.fonts == "auto" {
		if s.fonts = "ansi-shadow"; c.ascii {
			s.fonts = "standard"
		}
	}
	if s.flow == 0 && s.fill == nil {
		s.flow = 0.12
	}
	var last string
	var p *piece
	var fail error
	cl := &clip{title: title, length: length}
	cl.draw = func(g *grid.Grid, t, _ float64) {
		big, small := text(t)
		if big != last || p == nil {
			last = big
			d, z := *c, *s
			z.raw, z.width, z.steady = true, g.W, true
			d.set = &z
			if p, fail = d.banner(big); fail != nil {
				return
			}
		}
		b := p.at(t)
		x, y := (g.W-b.W)/2, (g.H-b.H)/2
		g.Blit(b, x, y)
		for i, l := range strings.Split(small, "\n") {
			g.Put((g.W-grid.StringWidth(l))/2, y+b.H+1+i, l, inkSoft)
		}
	}
	probe, _ := text(0)
	if _, err := c.banner(probe); err != nil {
		return nil, err
	}
	return cl, nil
}

func (c *ctx) cmdClock(args []string) error {
	s := c.set
	loc := time.Local
	if s.zone != "" {
		l, err := time.LoadLocation(s.zone)
		if err != nil {
			return fmt.Errorf("--zone: no time zone called %q here; try one like Europe/Paris", s.zone)
		}
		loc = l
	}
	layout := "15:04:05"
	switch {
	case s.hours12 && s.noSecs:
		layout = "3:04 PM"
	case s.hours12:
		layout = "3:04:05 PM"
	case s.noSecs:
		layout = "15:04"
	}
	text := func(float64) (string, string) {
		n := time.Now().In(loc)
		date := n.Format("Monday, 2 January 2006")
		if s.noDate {
			date = ""
		}
		if s.zone != "" {
			date += "\n" + s.zone
		}
		return n.Format(layout), date
	}
	if !c.codes || c.saved != nil {
		big, _ := text(0)
		return c.cmdText([]string{big})
	}
	cl, err := c.dial(text, 0, "clock")
	if err != nil {
		return err
	}
	return c.playFull(1, func(int) *clip { return cl })
}

// span reads 90, 90s, 5m, 1h30m or 1:30.
func span(v string) (time.Duration, error) {
	if p := strings.Split(v, ":"); len(p) > 1 && len(p) < 4 {
		total := 0
		for _, x := range p {
			n, err := strconv.Atoi(x)
			if err != nil || n < 0 || n > 99999 {
				return 0, fmt.Errorf("%q is not a length of time", v)
			}
			total = total*60 + n
		}
		return time.Duration(total) * time.Second, nil
	}
	if f, err := num(v); err == nil && f > 0 && f < 1e7 {
		return time.Duration(f * float64(time.Second)), nil
	}
	d, err := time.ParseDuration(strings.ToLower(v))
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%q is not a length of time; try 90, 5m, 1h30m or 1:30", v)
	}
	return d, nil
}

func hms(d time.Duration) string {
	s := int(d.Seconds())
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

func (c *ctx) cmdTimer(args []string) error {
	s := c.set
	if len(args) == 0 {
		return fmt.Errorf("how long? spectre timer 5m Tea is ready")
	}
	d, err := span(args[0])
	if err != nil {
		return err
	}
	msg := s.message
	if msg == "" {
		if msg = strings.Join(args[1:], " "); msg == "" {
			msg = "Time is up"
		}
	}
	if !c.codes {
		time.Sleep(d)
		c.p("%s\n", msg)
		return nil
	}
	const wide = 40
	rung := false
	cl, err := c.dial(func(t float64) (string, string) {
		left := d - time.Duration(t*float64(time.Second))
		if left <= 0 {
			if !rung {
				rung = true
				os.Stdout.WriteString("\a")
			}
			return msg, "press q to leave"
		}
		n := int(math.Round(float64(wide) * (1 - left.Seconds()/d.Seconds())))
		return hms(left + 999*time.Millisecond), strings.Repeat("━", n) + strings.Repeat("┄", wide-n)
	}, 0, "timer")
	if err != nil {
		return err
	}
	s.width = -1
	return c.playFull(1, func(int) *clip { return cl })
}

func (c *ctx) cmdStopwatch([]string) error {
	if !c.codes {
		return fmt.Errorf("the stopwatch needs a terminal")
	}
	start, held, running := time.Now(), time.Duration(0), true
	var laps []string
	now := func() time.Duration {
		if running {
			return held + time.Since(start)
		}
		return held
	}
	cl, err := c.dial(func(float64) (string, string) {
		d := now()
		note := "space stops, l marks a lap, r starts over, q quits"
		if n := len(laps); n > 0 {
			note += "\n\n" + strings.Join(laps[max(0, n-8):], "\n")
		}
		return fmt.Sprintf("%s.%d", hms(d), d.Milliseconds()/100%10), note
	}, 0, "stopwatch")
	if err != nil {
		return err
	}
	cl.key = func(k term.Key) bool {
		switch {
		case k.R == ' ':
			held, running = now(), !running
			start = time.Now()
		case k.R == 'l' || k.Name == "enter":
			laps = append(laps, fmt.Sprintf("lap %d   %s.%02d", len(laps)+1, hms(now()), now().Milliseconds()/10%100))
		case k.R == 'r':
			start, held, laps = time.Now(), 0, nil
		default:
			return false
		}
		return true
	}
	return c.playFull(1, func(int) *clip { return cl })
}
