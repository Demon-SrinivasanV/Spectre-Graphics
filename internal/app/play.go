package app

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pix"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/term"
)

// clip is anything that can be shown: a still piece, text in motion, a scene, a
// film. Players and exporters know nothing else.
type clip struct {
	title  string
	w, h   int     // canvas size; 0 fills whatever there is
	length float64 // seconds; 0 = goes on for ever
	cycle  float64 // seconds after which an endless clip repeats exactly, if known
	still  bool    // one frame is all there is
	draw   func(g *grid.Grid, t, dt float64)
	resize func(w, h int)              // the canvas changed size
	after  func(t float64) *grid.Grid  // what to leave in the scrollback
	key    func(k term.Key) bool       // extra keys; true = handled
	delay  func(i int) (float64, bool) // own frame times, for films
}

func stillClip(g *grid.Grid, title string) *clip {
	return &clip{title: title, w: g.W, h: g.H, still: true, draw: func(d *grid.Grid, _, _ float64) { d.Blit(g, 0, 0) },
		after: func(float64) *grid.Grid { return g }}
}

// clip turns a piece into something playable, with whatever effects were asked for.
func (c *ctx) clip(p *piece, title string) *clip {
	s := c.set
	first := p.at(0)
	if s.show == nil && !p.moves() {
		return stillClip(first, title)
	}
	cl := &clip{title: title, w: first.W, h: first.H, after: p.at}
	if s.flow != 0 {
		cl.cycle = 1 / math.Abs(s.flow*s.speed)
		if s.fill != nil && !s.fill.Cyclic {
			cl.cycle *= 2 // runs back and forth
		}
	}
	if s.show == nil {
		cl.draw = func(g *grid.Grid, t, _ float64) { g.Blit(p.at(t), 0, 0) }
		return cl
	}
	sh := s.show
	sh.Speed, sh.Hold, sh.Chars = s.speed, s.hold, c.ascii
	room := sh.Room(first.H)
	cl.h += 2 * room
	x := 0
	saving := s.out != "" || s.as != ""
	switch {
	case saving && room > 0:
		x = 4
		cl.w += 8
	case !saving && c.codes && !s.full && s.scene == "" && c.w > cl.w: // let things fly in from the edge of the window
		if s.center {
			x = (c.w - cl.w) / 2
		}
		cl.w = c.w
	}
	if max := c.h - 1; !saving && c.codes && !s.full && cl.h > max && first.H <= max {
		room = (max - first.H) / 2
		cl.h = first.H + 2*room
	}
	if !saving && c.codes && s.full { // the whole window is the stage
		cl.w, cl.h = max(cl.w, c.w), max(cl.h, c.h)
		x, room = (cl.w-first.W)/2, (cl.h-first.H)/2
	}
	cl.length, cl.cycle = sh.Length(), 0
	cl.draw = func(g *grid.Grid, t, _ float64) { sh.Frame(g, p.at(t), x, room, t) }
	cl.after = func(t float64) *grid.Grid {
		if sh.Out != nil && t >= sh.Length()-0.05 {
			return nil
		}
		return p.at(t)
	}
	return cl
}

// show plays, prints or saves a clip, whichever fits.
func (c *ctx) show(cl *clip) error {
	s := c.set
	if s.scene != "" && cl.w > 0 {
		cl = c.backdrop(cl, s.scene)
	}
	switch {
	case s.out != "" || s.as != "":
		return c.save(cl)
	case !c.codes || cl.still && !s.full:
		if cl.w == 0 {
			cl.w, cl.h = c.w, c.h-1
		}
		var g *grid.Grid
		if cl.after != nil {
			g = cl.after(0)
		}
		if g == nil {
			g = c.frameAt(cl, 2)
		}
		return c.print(g)
	case s.full || cl.w == 0 || cl.h > c.h-1:
		return c.playFull(1, func(int) *clip { return cl })
	}
	return c.playInline(cl)
}

// frameAt runs a clip up to time t and returns what it looks like.
func (c *ctx) frameAt(cl *clip, t float64) *grid.Grid {
	g := grid.New(cl.w, cl.h)
	if cl.resize != nil {
		cl.resize(cl.w, cl.h)
	}
	const dt = 1.0 / 30
	for k := 0.0; ; k += dt {
		g.Clear()
		cl.draw(g, k, dt)
		if k >= t {
			return g
		}
	}
}

// print writes a finished canvas to standard output.
func (c *ctx) print(g *grid.Grid) error {
	if c.set.center && c.tty && g.W < c.w {
		g = g.Pad((c.w-g.W)/2, 0, 0, 0)
	}
	if c.tty && !c.codes && g.W > c.w {
		g = g.Sub(0, 0, c.w-1, g.H)
	}
	b := c.enc().Append(nil, g)
	if c.codes && g.W > c.w { // crop rather than wrap into a mess
		b = append(append([]byte("\x1b[?7l"), b...), "\x1b[?7h"...)
	}
	_, err := c.out.Write(b)
	return err
}

func (c *ctx) enc() grid.Enc {
	return grid.Enc{Depth: c.depth, ASCII: c.ascii, NoAttr: c.depth == col.Mono && !c.codes}
}

func (c *ctx) rate() float64 {
	if c.set.fps > 0 {
		return c.set.fps
	}
	return 30
}

// playInline animates below the prompt and leaves the result in the scrollback.
func (c *ctx) playInline(cl *clip) error {
	end := cl.length
	if c.set.secs > 0 && (end == 0 || c.set.secs < end) {
		end = c.set.secs
	}
	if end == 0 && !term.IsTTY(os.Stdin) {
		end = 5 // nobody could press a key to stop it
	}
	sc, err := term.Inline(c.enc(), cl.h)
	if err != nil {
		return err
	}
	defer sc.Close()
	g := grid.New(min(cl.w, c.w), cl.h)
	if cl.resize != nil {
		cl.resize(g.W, g.H)
	}
	t, stop := 0.0, false
	pace := newPace(c.rate())
	for !stop && (end == 0 || t < end) {
		g.Clear()
		cl.draw(g, t, pace.dt)
		sc.Draw(g)
		if sc.Resized() && sc.W < g.W {
			break
		}
		select {
		case <-sc.Quit:
			stop = true
		case k := <-sc.Keys:
			switch {
			case cl.key != nil && cl.key(k):
			case k.R == 'q' || k.R == ' ' || k.Name == "esc" || k.Name == "enter" || k.Name == "ctrl-c" || k.Name == "ctrl-d":
				stop = true
			}
		case <-time.After(pace.wait()):
		}
		t += pace.tick()
	}
	sc.Close()
	if cl.after != nil {
		if stop && cl.length > 0 { // cut short: jump to the end
			t = cl.length
		}
		if f := cl.after(t); f != nil {
			return c.print(f)
		}
	}
	return nil
}

// pace keeps a steady frame rate and measures how long frames really take.
type pace struct {
	step float64
	last time.Time
	next time.Time
	dt   float64
}

func newPace(fps float64) *pace {
	n := time.Now()
	return &pace{step: 1 / fps, last: n, next: n, dt: 1 / fps}
}

func (p *pace) wait() time.Duration {
	p.next = p.next.Add(time.Duration(p.step * float64(time.Second)))
	d := time.Until(p.next)
	if d < -200*time.Millisecond { // hopelessly behind: start afresh
		p.next = time.Now()
	}
	return max(d, 0)
}

func (p *pace) tick() float64 {
	n := time.Now()
	p.dt = math.Min(n.Sub(p.last).Seconds(), 0.25)
	p.last = n
	return p.dt
}

// playFull uses the whole window. With several clips the arrow keys walk through
// them; get is asked for clip i, 0 … n-1.
func (c *ctx) playFull(n int, get func(i int) *clip) error {
	sc, err := term.Open(c.enc())
	if err != nil {
		return err
	}
	c.gone = true
	defer sc.Close()
	s := c.set
	at := 0
	cl := get(0)
	var g *grid.Grid
	t, shown, speed, paused, help := 0.0, 0.0, 1.0, false, false
	note, noteEnd := "", 0.0
	say := func(f string, a ...any) { note, noteEnd = fmt.Sprintf(f, a...), shown+2.2 }
	ox, oy := 0, 0
	canvas := (*grid.Grid)(nil)
	setup := func() {
		canvas = grid.New(sc.W, sc.H)
		w, h := cl.w, cl.h
		if w == 0 {
			w, h = sc.W, sc.H
		}
		g = grid.New(w, h)
		ox, oy = (sc.W-w)/2, (sc.H-h)/2
		if cl.resize != nil {
			cl.resize(w, h)
		}
	}
	pick := func(i int) {
		at = (i%n + n) % n
		cl = get(at)
		t = 0
		setup()
		if n > 1 && !s.quiet {
			say("%s", cl.title)
		}
	}
	pick(0)
	total := time.Now()
	p := newPace(c.rate())
	for {
		if sc.Resized() {
			c.w, c.h = sc.W, sc.H
			setup()
			t = 0
		}
		if !paused {
			g.Clear()
			cl.draw(g, t, p.dt*speed)
		}
		canvas.Clear()
		if cl.w == 0 {
			copy(canvas.C, g.C)
		} else {
			canvas.Blit(g, ox, oy)
		}
		if note != "" && shown < noteEnd {
			overlay(canvas, []string{note})
		}
		if help {
			overlay(canvas, helpKeys(n > 1))
		}
		sc.Draw(canvas)
		wait := time.After(p.wait())
	keys:
		for {
			select {
			case <-sc.Quit:
				return nil
			case k := <-sc.Keys:
				switch {
				case cl.key != nil && cl.key(k):
				case k.R == 'q' || k.Name == "esc" || k.Name == "ctrl-c" || k.Name == "ctrl-d":
					return nil
				case k.R == ' ' || k.R == 'p' && n == 1:
					paused = !paused
				case n > 1 && (k.Name == "right" || k.R == 'n' || k.Name == "enter"):
					pick(at + 1)
				case n > 1 && (k.Name == "left" || k.R == 'p'):
					pick(at - 1)
				case k.Name == "up" || k.R == '+' || k.R == '=':
					speed = math.Min(8, speed*1.25)
					say("speed %.0f%%", speed*100)
				case k.Name == "down" || k.R == '-':
					speed = math.Max(0.1, speed/1.25)
					say("speed %.0f%%", speed*100)
				case k.R == 'r':
					pick(at)
				case k.R == 's':
					if name, err := c.snapshot(g, cl.title); err != nil {
						say("could not save: %v", err)
					} else {
						say("saved %s", name)
					}
				case k.R == 'h' || k.R == '?':
					help = !help
				}
			case <-wait:
				break keys
			}
		}
		dt := p.tick()
		shown += dt
		if !paused {
			t += dt * speed
		}
		switch {
		case s.secs > 0 && time.Since(total).Seconds() > s.secs:
			return nil
		case n > 1 && s.shuffle && t > s.every*speed:
			pick(at + 1)
		case n == 1 && cl.length > 0 && t > cl.length+1.2:
			return nil
		}
	}
}

func helpKeys(many bool) []string {
	k := []string{"q        quit", "space    pause", "↑ ↓      faster, slower", "r        start again", "s        save a picture"}
	if many {
		k = append(k, "← →      previous, next")
	}
	return append(k, "h        hide this")
}

// overlay shows a small message in the bottom left corner.
func overlay(g *grid.Grid, ls []string) {
	w := 0
	for _, l := range ls {
		w = max(w, grid.StringWidth(l))
	}
	y0 := g.H - len(ls) - 1
	for i, l := range ls {
		for x := 1; x < w+5 && x < g.W; x++ {
			if d := g.At(x, y0+i); d != nil {
				*d = grid.Cell{R: ' ', BG: col.Hex(0x1c1a2e)}
			}
		}
		g.Put(3, y0+i, l, col.Hex(0xe8e4ff))
	}
}

// replace writes a file next to the one it is to become and moves it into place when it is
// complete, so a failure cannot destroy what was there.
func replace(name string, program bool, write func(io.Writer) error) error {
	mode := os.FileMode(0o666) // less what the user does not want to grant to others
	if program {
		mode = 0o777
	}
	device := strings.HasPrefix(name, "/dev/")
	if p, err := filepath.EvalSymlinks(name); err == nil && !device {
		name = p // a link stays a link
	}
	old, _ := os.Stat(name)
	inPlace := func(write func(io.Writer) error) error {
		how := os.O_WRONLY
		if old == nil || old.Mode().IsRegular() {
			how |= os.O_CREATE | os.O_TRUNC
		}
		f, err := os.OpenFile(name, how, mode)
		if err != nil {
			return err
		}
		return firstErr(write(f), f.Close())
	}
	if st, err := os.Lstat(name); old == nil && err == nil && st.Mode()&os.ModeSymlink != 0 {
		return inPlace(write) // the link is there, the file it names not yet
	}
	if old != nil {
		if old.IsDir() {
			return fmt.Errorf("%s is a folder", name)
		}
		if device || !old.Mode().IsRegular() {
			return inPlace(write)
		}
		f, err := os.OpenFile(name, os.O_WRONLY, 0) // what is protected stays as it is
		if err != nil {
			return err
		}
		f.Close()
	}
	var tmp *os.File
	var err error
	for i := 0; i < 100; i++ {
		n := filepath.Join(filepath.Dir(name), fmt.Sprintf(".spectre-%d-%d", os.Getpid(), i))
		if tmp, err = os.OpenFile(n, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode); !os.IsExist(err) {
			break
		}
	}
	var pe *os.PathError
	switch {
	case err != nil && old != nil: // the file may be changed, its folder not
		return inPlace(write)
	case os.IsNotExist(err):
		return fmt.Errorf("there is no folder %s", filepath.Dir(name))
	case errors.As(err, &pe):
		return fmt.Errorf("%s: %w", name, pe.Err)
	case err != nil:
		return err
	}
	defer os.Remove(tmp.Name())
	err = write(tmp)
	if st, e := tmp.Stat(); err == nil && e == nil && old != nil {
		err = tmp.Chmod(old.Mode().Perm() | st.Mode().Perm()&0o111)
	}
	if err = firstErr(err, tmp.Close()); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), name); err != nil && old != nil { // it is open in another program, or mounted by itself
		if in, e := os.Open(tmp.Name()); e == nil {
			defer in.Close()
			err = inPlace(func(w io.Writer) error { _, err := io.Copy(w, in); return err })
		}
	}
	var le *os.LinkError
	if errors.As(err, &le) {
		err = fmt.Errorf("%s: %w", name, le.Err)
	}
	return err
}

// snapshot saves the current frame as a picture in the working folder.
func (c *ctx) snapshot(g *grid.Grid, title string) (string, error) {
	base := "spectre-" + strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, strings.ToLower(title))
	base = strings.Trim(base[:min(len(base), 40)], "-")
	for i := 0; i < 1000; i++ {
		name := base + ".png"
		if i > 0 {
			name = fmt.Sprintf("%s-%d.png", base, i+1)
		}
		f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		err = pix.FormatFor("png").Write(f, &pix.Shot{Frames: []*grid.Grid{g}, Look: c.look(), Title: title})
		if e := f.Close(); err == nil {
			err = e
		}
		return name, err
	}
	return "", fmt.Errorf("too many pictures called %s", base)
}

func (c *ctx) look() pix.Look {
	s := c.set
	k := pix.Look{Scale: 2, Pad: 8, Round: 8, FG: col.Hex(0xd8d8e8), BG: col.Hex(0x0d0d14), Clear: s.clear}
	if s.zoom > 0 {
		k.Scale = s.zoom
	}
	if s.bg.Ok() {
		k.BG = s.bg
		if s.bg.Lum() > 0.6 {
			k.FG = col.Hex(0x181820)
		}
	}
	return k
}

// save renders a clip into a file, or to standard output when only --as is given.
func (c *ctx) save(cl *clip) error {
	if c.saved != nil {
		*c.saved = true
	}
	s := c.set
	name := s.as
	if name == "" {
		name = s.out
	}
	f := pix.FormatFor(name)
	if f == nil {
		return fmt.Errorf("cannot tell the format of %q; use a known ending (%s) or add --as", s.out, strings.Join(formatNames(), ", "))
	}
	if cl.w == 0 {
		cl.w, cl.h = 100, 30
		if s.width > 0 {
			cl.w = s.width
		}
		if s.rows > 0 {
			cl.h = s.rows
		}
	}
	shot := &pix.Shot{Look: c.look(), Depth: c.depth, ASCII: c.ascii, Title: cl.title, Loop: s.loops}
	if s.depth < 0 {
		shot.Depth = col.True // a file is not limited by this terminal
	}
	if cl.still || !f.Moves || s.freeze {
		var g *grid.Grid
		if cl.after != nil && s.secs == 0 {
			g = cl.after(0)
		}
		if g == nil {
			t := s.secs
			if t == 0 {
				if t = 2; cl.length > 0 {
					t = cl.length / 2
				}
			}
			g = c.frameAt(cl, t)
		}
		shot.Frames = []*grid.Grid{g}
	} else if err := c.film(cl, shot, f.Name); err != nil {
		return err
	}
	if c.take != nil {
		*c.take = *shot
		return nil
	}
	if s.out == "" || s.out == "-" {
		return f.Write(c.out, shot)
	}
	err := replace(s.out, f.Name == "sh", func(w io.Writer) error { return f.Write(w, shot) })
	if err == nil && !s.quiet {
		size := int64(0)
		if st, e := os.Stat(s.out); e == nil {
			size = st.Size()
		}
		fmt.Fprintf(c.err, "%s: %s, %d×%d cells", s.out, f.Name, shot.Frames[0].W, shot.Frames[0].H)
		if n := len(shot.Frames); n > 1 {
			fmt.Fprintf(c.err, ", %d frames", n)
		}
		fmt.Fprintf(c.err, ", %s\n", bytesize(size))
	}
	return err
}

func bytesize(n int64) string {
	switch {
	case n >= 10<<20:
		return fmt.Sprintf("%d MB", n>>20)
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d kB", (n+1023)>>10)
	}
	return fmt.Sprintf("%d bytes", n)
}

// film renders every frame of a moving clip.
func (c *ctx) film(cl *clip, shot *pix.Shot, format string) error {
	s := c.set
	fps := s.fps
	if fps == 0 {
		fps = 20
	}
	secs := s.secs
	switch {
	case secs > 0:
	case cl.length > 0:
		secs = cl.length + 1 // rest on the finished piece for a moment
	case cl.cycle > 0:
		secs = cl.cycle
		for secs < 1.5 {
			secs += cl.cycle
		}
		fps = math.Max(1, math.Round(secs*fps)) / secs // end exactly where it began
	default:
		secs = 5
	}
	n := max(1, int(math.Round(secs*fps)))
	const budget = 14 << 20 // cells; about 350 MB
	if n*cl.w*cl.h > budget {
		return fmt.Errorf("%d frames of %d×%d cells are too many; lower --secs, --fps or the size", n, cl.w, cl.h)
	}
	if cl.resize != nil {
		cl.resize(cl.w, cl.h)
	}
	if cl.delay != nil && s.fps == 0 && s.secs == 0 { // a film with its own timing
		for i, t := 0, 0.0; ; i++ {
			d, ok := cl.delay(i)
			if !ok {
				return nil
			}
			g := grid.New(cl.w, cl.h)
			cl.draw(g, t+d/2, d)
			shot.Frames, shot.Delay = append(shot.Frames, g), append(shot.Delay, d)
			t += d
			if (i+1)*cl.w*cl.h > budget {
				return fmt.Errorf("the film is too long to convert at this size; use a smaller --width")
			}
		}
	}
	for i := 0; i < n; i++ {
		g := grid.New(cl.w, cl.h)
		cl.draw(g, float64(i)/fps, 1/fps)
		shot.Frames, shot.Delay = append(shot.Frames, g), append(shot.Delay, 1/fps)
	}
	return nil
}
