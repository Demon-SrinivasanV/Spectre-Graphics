// Package app is the spectre command: its options, commands, players and the
// interactive studio.
package app

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pix"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/term"
)

// Version is set when a release is built.
var Version = "2.0.1"

var dice = rand.New(rand.NewSource(time.Now().UnixNano()))

// ctx is one run of the program.
type ctx struct {
	in       io.Reader
	out, err io.Writer
	tty      bool // out is a terminal
	codes    bool // and one that understands escape codes, so things can move
	person   bool // somebody typed this command, no other program calls us
	gone     bool // what was shown last filled the window and left nothing behind
	w, h     int
	depth    col.Depth
	ascii    bool
	set      *set
	dash     int // words before "--", -1 when there was none
	auto     bool
	code     int
	hits     []hit     // the options as they were typed
	taken    int       // columns that text must leave free
	take     *pix.Shot // hand over the frames here instead of saving them
	saved    *bool     // set when the result goes into a file; tells whether it has
}

// command is one verb.
type command struct {
	name, args, about string
	group             string
	opts              string // option groups it understands
	examples          []string
	also              []string
	live              bool // plays for the person in front of the screen, nothing to save
	files             bool // writes its files itself, in a format of its own
	run               func(c *ctx, args []string) error
}

var commands []*command

func findCommand(s string) *command {
	for _, k := range commands {
		if k.name == s {
			return k
		}
		for _, a := range k.also {
			if a == s {
				return k
			}
		}
	}
	return nil
}

// Run executes one command line and returns the exit code.
func Run(args []string) int {
	defer term.Init()()
	out := &sink{f: os.Stdout}
	c := &ctx{in: os.Stdin, out: out, err: os.Stderr, tty: term.IsTTY(os.Stdout), person: true}
	c.codes = c.tty && term.Escapes()
	alone := c.tty && term.IsTTY(os.Stdin) && term.Alone()
	if alone && len(args) == 1 {
		args = dropped(args[0])
	}
	err := c.run(mend(args, term.Shell))
	if err == nil {
		err = out.err
	}
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) && (errors.Is(err, os.ErrNotExist) || runtime.GOOS == "windows" && strings.ContainsAny(pe.Path, "*?")) {
			err = fmt.Errorf("%s: no such file", pe.Path)
		}
		fmt.Fprintf(c.err, "spectre: %v\n", err)
		c.code = 1
	}
	if alone && (err != nil || !c.gone) { // after a double-click, the window would take the result with it
		fmt.Fprint(c.err, "\nPress any key to close this window.")
		term.Pause()
	}
	return c.code
}

// sink is standard output. It remembers when writing fails, for a full disk must not go
// unnoticed, and ends the program quietly when nobody reads on, as in "spectre fonts | more".
type sink struct {
	f   *os.File
	err error
}

func (s *sink) Write(b []byte) (int, error) {
	n, err := s.f.Write(b)
	if err != nil && s.err == nil {
		if term.PipeClosed(err) {
			os.Exit(1)
		}
		s.err = err
	}
	return n, err
}

// dropped is the command for a file that was dropped on the program in the Explorer.
func dropped(path string) []string {
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return []string{path}
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".ico", ".tga", ".qoi", ".ff", ".pbm", ".pgm", ".ppm", ".pnm":
		return []string{"image", path}
	case ".flf", ".tlf", ".tdf", ".bdf", ".psf", ".jhf", ".ttf", ".otf", ".ttc", ".otc":
		return []string{"studio", "--font=" + path}
	}
	return []string{"view", path}
}

var halves = regexp.MustCompile(`^-[A-Za-z][^. ]*\d \.\d+%?$`)

// mend puts together what PowerShell takes apart: it passes -s1.5 as -s1 and .5, and
// -oghost.png as -oghost and .png.
func mend(args []string, shell func() string) []string {
	for i := 1; i < len(args) && args[i-1] != "--"; i++ {
		a, b := args[i-1], args[i]
		file := len(a) > 2 && b != "" && b[0] == '.' && !strings.Contains(a, ".") &&
			(a[:2] == "-o" && pix.FormatFor(b) != nil || a[:2] == "-f" && font.IsFile(b))
		if (file || halves.MatchString(a+" "+b)) && powershell(shell()) {
			return append(append(append([]string{}, args[:i-1]...), a+b), mend(args[i+1:], shell)...)
		}
	}
	return args
}

func powershell(name string) bool { return name == "powershell" || name == "pwsh" }

// expand does what the shells of Windows leave to the programs: it turns *.png into the
// names of the files that are meant.
func expand(args []string) []string {
	if runtime.GOOS != "windows" {
		return args
	}
	return glob(args)
}

func glob(args []string) (o []string) {
	for _, a := range args {
		var m []string
		if strings.ContainsAny(a, "*?") {
			m, _ = filepath.Glob(strings.ReplaceAll(a, "[", "[[]")) // a mere part of a name in Windows
		}
		if len(m) == 0 {
			m = []string{a}
		}
		o = append(o, m...)
	}
	return o
}

// bare is set while the program is used as a library. Then neither the settings
// file nor the surroundings count.
var bare bool

// Render executes one command line as a pipe would see it, w columns wide with
// full colour, and returns what was printed. Only one call may run at a time.
func Render(w, h int, in io.Reader, args []string) ([]byte, error) {
	bare = true
	defer func() { bare = false }()
	var out bytes.Buffer
	c := &ctx{in: in, out: &out, err: io.Discard, w: w, h: h}
	err := c.run(args)
	if err == nil && c.code != 0 {
		err = fmt.Errorf("finished with code %d", c.code)
	}
	return out.Bytes(), err
}

// Film executes one command line and returns the frames that saving it would put
// into a file. A command that only prints gives a single frame. Only one call may
// run at a time.
func Film(w, h int, in io.Reader, args []string) (*pix.Shot, error) {
	bare = true
	defer func() { bare = false }()
	c := &ctx{in: in, out: io.Discard, err: io.Discard, w: w, h: h, take: &pix.Shot{}}
	err := c.run(args)
	if err == nil && c.code != 0 {
		err = fmt.Errorf("finished with code %d", c.code)
	}
	return c.take, err
}

func (c *ctx) run(args []string) error {
	hits, rest, dash, err := scan(args)
	if err != nil {
		return err
	}
	c.dash, c.set, c.hits = dash, fresh(), hits
	if c.w == 0 {
		c.w, c.h = term.Size()
	}
	cfg := config()
	if cfg.err != nil {
		fmt.Fprintf(c.err, "spectre: %s: %v (ignored)\n", cfg.path, cfg.err)
	}
	if err := c.set.apply(append(append([]hit{}, cfg.defaults...), hits...)); err != nil {
		return err
	}
	if c.take != nil && c.set.as == "" {
		c.set.as = "svg"
	}
	if c.depth, c.ascii = col.True, false; !bare {
		c.depth, c.ascii = term.Depth(c.codes), !term.UTF8()
	}
	if c.set.depth >= 0 {
		c.depth = col.Depth(c.set.depth)
	}
	if c.set.ascii >= 0 {
		c.ascii = c.set.ascii == 1
	}
	if !c.set.seeded {
		c.set.seed = dice.Int63n(1 << 30)
	}
	var k *command
	if len(rest) > 0 && dash != 0 {
		k = findCommand(rest[0])
	}
	named := k != nil
	if named {
		if rest = rest[1:]; c.dash > 0 {
			c.dash--
		}
	} else {
		k = findCommand("text")
	}
	if c.set.number {
		return c.cmdVersion(nil)
	}
	if c.set.yes {
		if !named && len(rest) == 0 {
			return c.help(nil)
		}
		return c.explain(k)
	}
	if !k.files && (c.take != nil || typed(hits, "out", "as")) {
		return c.keep(k, rest)
	}
	return k.run(c, rest)
}

// typed reports whether one of the named options stands on the command line.
func typed(hits []hit, names ...string) bool {
	for _, h := range hits {
		for _, n := range names {
			if h.o.name == n && h.v != "" {
				return true
			}
		}
	}
	return false
}

// keep runs a command whose result goes into a file. Drawings save themselves.
// What the other commands print, lists and pages, is caught here and saved like a
// drawing.
func (c *ctx) keep(k *command, args []string) error {
	if k.live {
		return fmt.Errorf("%q plays in the terminal; there is nothing to save", k.name)
	}
	if c.set.depth < 0 {
		c.depth = col.True // a file is not limited by this terminal
	}
	var page bytes.Buffer
	out := c.out
	c.out, c.saved = &page, new(bool)
	err := k.run(c, args)
	c.out = out
	if err != nil {
		return err
	}
	if *c.saved {
		_, err = c.out.Write(page.Bytes())
		return err
	}
	if page.Len() == 0 {
		return fmt.Errorf("%q printed nothing to save", k.name)
	}
	r, err := pix.OpenPage(page.Bytes(), "page.ansi", 0)
	if err != nil {
		return err
	}
	return c.save(stillClip(r.G, "spectre "+k.name))
}

// input joins the words of a command, or reads standard input when there are none.
func (c *ctx) input(args []string) (string, error) {
	if len(args) == 0 || len(args) == 1 && args[0] == "-" {
		if f, ok := c.in.(*os.File); ok && term.IsTTY(f) && len(args) == 0 {
			return "", errNoText
		}
		b, err := c.piped()
		if err != nil {
			return "", err
		}
		return strings.TrimRight(strings.ReplaceAll(string(grid.UTF8(b)), "\r\n", "\n"), "\r\n"), nil
	}
	return strings.Join(args, " "), nil
}

func (c *ctx) piped() ([]byte, error) { return io.ReadAll(io.LimitReader(c.in, 1<<24)) }

var errNoText = errors.New("nothing to write; add some text, or pipe it in")

// ---- small pieces of output ------------------------------------------------------------

var (
	inkTitle = col.Hex(0xc8a8ff)
	inkName  = col.Hex(0x8ad8ff)
	inkSoft  = col.Hex(0x8a88a8)
	inkWarm  = col.Hex(0xffc86a)
	inkGood  = col.Hex(0x7ae8a0)
	inkBad   = col.Hex(0xff7a8a)
)

// ink colours a few words the way this terminal can show them.
func (c *ctx) ink(s string, fg col.C, a ...grid.Attr) string {
	g := grid.New(max(1, grid.StringWidth(s)), 1)
	g.Put(0, 0, s, fg, a...)
	e := c.enc()
	e.Keep = true
	return strings.TrimSuffix(string(e.Append(nil, g)), "\n")
}

func pad(s string, n int) string {
	return s + strings.Repeat(" ", max(0, n-grid.StringWidth(s)))
}

// cut takes off what goes beyond n columns.
func cut(s string, n int) string {
	for i, r := range s {
		if n -= grid.RuneWidth(r); n < 0 {
			return s[:i]
		}
	}
	return s
}

func (c *ctx) p(f string, a ...any) {
	s := fmt.Sprintf(f, a...)
	if c.ascii {
		s = strings.Map(func(r rune) rune {
			if r > 126 {
				return rune(grid.ToASCII(r))
			}
			return r
		}, strings.ReplaceAll(s, "…", "..."))
	}
	io.WriteString(c.out, s)
}

func (c *ctx) heading(s string, note string) {
	c.p("%s", c.ink(s, inkTitle, grid.Bold))
	if note != "" {
		c.p("  %s", c.ink(note, inkSoft))
	}
	c.p("\n")
}

// hint tells people about something without disturbing pipelines.
func (c *ctx) hint(f string, a ...any) {
	if c.tty && !c.set.quiet && (!c.person || term.IsTTY(os.Stderr)) {
		fmt.Fprintf(c.err, "%s\n", c.ink(fmt.Sprintf(f, a...), inkSoft))
	}
}

// names prints words in columns.
func (c *ctx) names(ws []string, indent int) {
	if c.set.list {
		for _, w := range ws {
			c.p("%s\n", w)
		}
		return
	}
	wide := 0
	for _, w := range ws {
		wide = max(wide, grid.StringWidth(w))
	}
	per := max(1, (c.w-indent)/(wide+2))
	rows := (len(ws) + per - 1) / per
	for y := 0; y < rows; y++ {
		var b strings.Builder
		b.WriteString(strings.Repeat(" ", indent))
		for x := 0; x < per && y+x*rows < len(ws); x++ {
			b.WriteString(pad(ws[y+x*rows], wide+2))
		}
		c.p("%s\n", c.ink(strings.TrimRight(b.String(), " "), inkName))
	}
}

func sorted[V any](m map[string]V) []string {
	var o []string
	for k := range m {
		o = append(o, k)
	}
	sort.Strings(o)
	return o
}

func plural(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	if strings.HasSuffix(one, "y") && !strings.HasSuffix(one, "ay") {
		return fmt.Sprintf("%d %sies", n, one[:len(one)-1])
	}
	return fmt.Sprintf("%d %ss", n, one)
}

// ---- settings file ---------------------------------------------------------------------

// settings is what the user keeps between runs: default options, and looks of
// their own.
type settings struct {
	path     string
	defaults []hit
	looks    []Look
	err      error
}

var (
	cfgOnce sync.Once
	cfg     settings
)

func config() *settings {
	if bare {
		return &settings{path: font.SettingsFile()}
	}
	cfgOnce.Do(func() {
		cfg.path = font.SettingsFile()
		if cfg.path == "" {
			return
		}
		b, err := os.ReadFile(cfg.path)
		if err != nil {
			if !os.IsNotExist(err) {
				cfg.err = err
			}
			return
		}
		cfg.err = cfg.read(bytes.NewReader(grid.UTF8(b)))
	})
	return &cfg
}

// read parses lines of "option = value". A [name] line starts a look.
func (s *settings) read(r io.Reader) error {
	var defaults []string
	var look *Look
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		l := strings.TrimSpace(sc.Text())
		if l == "" || l[0] == '#' || l[0] == ';' {
			continue
		}
		if l[0] == '[' && strings.HasSuffix(l, "]") {
			s.looks = append(s.looks, Look{Name: strings.TrimSpace(l[1 : len(l)-1]), About: "yours", Own: true})
			look = &s.looks[len(s.looks)-1]
			continue
		}
		k, v, has := strings.Cut(l, "=")
		k, v = strings.TrimLeft(strings.TrimSpace(k), "-"), strings.TrimSpace(v)
		a := "--" + k
		if has {
			a += "=" + strings.Trim(v, `"`)
		}
		if _, _, _, err := scan([]string{a}); err != nil {
			return fmt.Errorf("line %d: %v", n, err)
		}
		if look != nil {
			look.Args = strings.TrimSpace(look.Args + " " + quote(a))
		} else {
			defaults = append(defaults, a)
		}
	}
	var err error
	if s.defaults, _, _, err = scan(defaults); err != nil {
		return err
	}
	return sc.Err()
}
