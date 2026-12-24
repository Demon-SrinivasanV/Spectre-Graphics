package app

import (
	"bytes"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/spin"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/style"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/term"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "spectre")
	if err != nil {
		panic(err)
	}
	os.Setenv("SPECTRE_CONFIG", filepath.Join(dir, "config"))
	os.Unsetenv("NO_COLOR")
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// spectre runs a command line the way a pipe would see it.
func spectre(in string, args ...string) (string, error) {
	var out, errs bytes.Buffer
	c := &ctx{in: strings.NewReader(in), out: &out, err: &errs, w: 100, h: 40}
	err := c.run(args)
	return out.String(), err
}

func TestLooks(t *testing.T) {
	seen := map[string]bool{}
	for _, l := range builtin {
		if seen[l.Name] {
			t.Errorf("%s is there twice", l.Name)
		}
		seen[l.Name] = true
		s := fresh()
		hits, rest, _, err := scan([]string{"--look", l.Name})
		if err == nil {
			err = s.apply(hits)
		}
		if err != nil || len(rest) > 0 {
			t.Errorf("%s: %v %q", l.Name, err, rest)
			continue
		}
		for _, f := range strings.Split(s.fonts, ",") {
			if i, err := font.Find(f); err != nil {
				t.Errorf("%s: %v", l.Name, err)
			} else if i.ID != strings.TrimPrefix(f, "tdf:") {
				t.Errorf("%s: font %q is really called %q", l.Name, f, i.ID)
			}
		}
		if out, err := spectre("", "-l", l.Name, l.Name); err != nil || strings.TrimSpace(out) == "" {
			t.Errorf("%s: %v, %d bytes", l.Name, err, len(out))
		}
	}
}

// Text over a scene has to be saved as a film that shows both.
func TestSceneToFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.gif")
	if _, err := spectre("", "--scene", "plasma", "-f", "slant", "-c", "white", "Hi", "--secs", "1", "--fps", "6", "--width", "50", "-o", p); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	f, err := pix.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	inks := map[col.C]bool{}
	white := 0
	for _, c := range f.Frames[len(f.Frames)-1].P {
		inks[c] = true
		if c == col.Hex(0xffffff) {
			white++
		}
	}
	if len(f.Frames) != 6 || len(inks) < 40 || white < 50 {
		t.Errorf("%d frames, %d colours, %d white pixels", len(f.Frames), len(inks), white)
	}
	if out, err := spectre("", "--scene", "aquarium", "-f", "slant", "Hi"); err != nil || strings.Count(out, "\n") > 6 {
		t.Errorf("a pipe should get the text alone: %v\n%s", err, out)
	}
}

// Saving a recording keeps all of it, whether a name or a format is given.
func TestRecordingToFile(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.cast"), filepath.Join(dir, "out.gif")
	if _, err := spectre("", "play", "donut", "--secs", "1", "--fps", "6", "--width", "40", "--rows", "12", "-o", in); err != nil {
		t.Fatal(err)
	}
	if _, err := spectre("", "view", in, "-o", out); err != nil {
		t.Fatal(err)
	}
	named, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	piped, err := spectre("", "view", in, "--as", "gif")
	if err != nil {
		t.Fatal(err)
	}
	for how, b := range map[string][]byte{"-o": named, "--as": []byte(piped)} {
		if f, err := pix.Decode(b); err != nil || len(f.Frames) < 5 {
			t.Errorf("%s: %v, %+v", how, err, f)
		}
	}
}

// Film gives the frames that saving would write, and changes nothing for others.
func TestFilm(t *testing.T) {
	for _, c := range []struct {
		args   string
		frames int
	}{
		{"-f slant Hi", 1},
		{"-f slant -c rainbow -a Hi --secs 1 --fps 5", 5},
		{"play donut --secs 1 --fps 5 --width 40 --rows 12", 5},
		{"fx type Hi --secs 2 --fps 5", 10},
		{"art cat", 1},
		{"gradients", 1},
	} {
		s, err := Film(80, 24, strings.NewReader(""), strings.Fields(c.args))
		if err != nil {
			t.Errorf("%s: %v", c.args, err)
			continue
		}
		if len(s.Frames) != c.frames || len(s.Frames) > 1 && len(s.Delay) != c.frames {
			t.Errorf("%s: %d frames and %d delays, want %d", c.args, len(s.Frames), len(s.Delay), c.frames)
		}
		ink := 0
		for _, g := range s.Frames {
			for i := range g.C {
				if !g.C[i].Empty() {
					ink++
				}
			}
		}
		if ink < 20 {
			t.Errorf("%s: hardly anything to see", c.args)
		}
	}
	if _, err := Film(80, 24, strings.NewReader(""), []string{"--nonsense"}); err == nil || bare {
		t.Errorf("a wrong option gives %v; bare is %v", err, bare)
	}
}

// Whatever a command shows can go into a file, lists and pages too.
func TestSaveAnything(t *testing.T) {
	was, _ := os.Getwd()
	defer os.Chdir(was)
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"in.png", "in.ans"} {
		if _, err := spectre("", "art", "cat", "-o", name); err != nil {
			t.Fatal(err)
		}
	}
	words := map[string]string{"text": "Hi", "image": "in.png", "view": "in.ans", "say": "Boo", "box": "Hi", "rule": "wave", "completion": "zsh", "timer": "1 Tea"}
	for _, k := range commands {
		if k.group == "" || k.files || k.name == "studio" {
			continue
		}
		name := k.name + ".svg"
		_, err := spectre("some words", append(append([]string{k.name}, strings.Fields(words[k.name])...), "--secs", "1", "-o", name)...)
		b, _ := os.ReadFile(name)
		if k.live {
			if err == nil || b != nil {
				t.Errorf("%s: %v, and %d bytes saved", k.name, err, len(b))
			}
		} else if err != nil || !strings.Contains(string(b), "</svg>") {
			t.Errorf("%s: %v, and %d bytes saved", k.name, err, len(b))
		}
	}
	for _, a := range []string{"styles", "fonts tag:3d", "spin --list", "help files", "info slant"} {
		w := strings.Fields(a)
		printed, err := spectre("", append(w, "--depth", "mono")...)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := spectre("", append(w, "-o", "page.txt", "--seed", "1")...); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile("page.txt")
		if a == "styles" { // some of them are different each time
			printed, b = printed[:900], b[:min(900, len(b))]
		}
		if got, want := trimLines(string(b)), trimLines(printed); got != want {
			t.Errorf("%s: saved\n%.600s\nprinted\n%.600s", a, got, want)
		}
	}
	if s, err := Film(80, 24, strings.NewReader(""), []string{"spin", "moon", "Hi"}); err != nil {
		t.Error(err)
	} else {
		sum := 0.0
		for _, d := range s.Delay {
			sum += d
		}
		if n := len(s.Frames); n%8 != 0 || math.Abs(sum-float64(n)*0.08) > 1e-9 || s.Frames[0].String() != s.Frames[8].String() {
			t.Errorf("the moon takes %d frames and %.2f s", n, sum)
		}
	}
}

func trimLines(s string) string {
	o := strings.Split(strings.TrimRight(s, "\n "), "\n")
	for i := range o {
		o[i] = strings.TrimRight(o[i], " ")
	}
	return strings.Join(o, "\n")
}

// --width is the width of a whole gallery; the pieces keep their size.
func TestGalleryWidth(t *testing.T) {
	for _, w := range []string{"60", "120", "0"} {
		out, err := spectre("", "art", "rocket", "cat", "dragon", "--width", w, "--depth", "mono")
		if err != nil {
			t.Fatal(err)
		}
		wide, lines := 0, strings.Split(strings.TrimSpace(out), "\n")
		for _, l := range lines {
			wide = max(wide, grid.StringWidth(l))
		}
		if w == "60" && wide > 60 || w == "120" && (wide < 70 || wide > 120) || w == "0" && wide < 80 || len(lines) > 80 {
			t.Errorf("--width %s: %d columns, %d lines", w, wide, len(lines))
		}
	}
}

// tryAll runs command lines in a folder with the files that examples speak of.
func tryAll(t *testing.T, all []string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("SPECTRE_CONFIG", filepath.Join(dir, "config")) // one of them changes the settings
	was, _ := os.Getwd()
	defer os.Chdir(was)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	picture := grid.New(30, 12)
	for i := range picture.C {
		picture.C[i].BG = col.HSV(float64(i)/360, 0.8, 0.9)
	}
	for _, n := range []string{"photo.png", "cat.gif", "art.ans", "session.cast"} {
		var b bytes.Buffer
		if err := pix.FormatFor(n).Write(&b, &pix.Shot{Frames: []*grid.Grid{picture, picture}, Delay: []float64{0.1, 0.1}}); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(n, b.Bytes(), 0o644)
	}
	b, _ := os.ReadFile("photo.png")
	os.WriteFile("photo.jpg", b, 0o644) // read by content, not by name
	for _, e := range all {
		line := e
		in := "Some words\nto work on\n"
		if a, b, ok := strings.Cut(line, " | "); ok {
			if line = b; strings.HasPrefix(a, "spectre") {
				line = a
			}
		}
		if a, _, ok := strings.Cut(line, " > "); ok {
			line = a
		}
		if strings.HasPrefix(line, "source <(") {
			line = strings.TrimSuffix(strings.TrimPrefix(line, "source <("), ")")
		}
		w := split(line)
		if len(w) == 0 || w[0] != "spectre" {
			t.Errorf("%q does not start with spectre", e)
			continue
		}
		w = w[1:]
		skip := len(w) == 0
		for _, x := range w {
			switch x {
			case "timer", "stopwatch", "studio", "demo", "make", "npm", "my.ttf", "./file.ttf", "./MyFont.ttf", "NAME", "tdf:NAME", "WORDS", "THEME", "SHELL", "--system", "all":
				skip = true
			}
		}
		if skip {
			if _, _, _, err := scan(w); err != nil {
				t.Errorf("%s: %v", e, err)
			}
			continue
		}
		if strings.Contains(line, " play ") && strings.Contains(line, "-o") {
			w = append(w, "--fps", "5", "--width", "40", "--rows", "12")
		}
		if out, err := spectre(in, w...); err != nil {
			t.Errorf("%s: %v", e, err)
		} else if out == "" && !strings.Contains(line, " -o ") && !strings.Contains(line, "config") && !strings.Contains(line, "convert") {
			t.Errorf("%s: printed nothing", e)
		}
	}
	for _, e := range all { // what they save has to be there
		if _, n, ok := strings.Cut(e+" ", " -o "); ok {
			n, _, _ = strings.Cut(n, " ")
			if st, err := os.Stat(n); err != nil || st.Size() < 200 {
				t.Errorf("%s was not written properly: %v", n, err)
			}
		}
	}
}

// Every example in the help pages has to work.
func TestExamples(t *testing.T) {
	var all []string
	for _, k := range commands {
		all = append(all, k.examples...)
	}
	for _, h := range []string{markupHelp, colorHelp, filesHelp, fontsHelp} {
		for _, l := range strings.Split(h, "\n") {
			if l = strings.TrimSpace(l); strings.HasPrefix(l, "spectre ") {
				if i := strings.Index(l, "   "); i > 0 { // a remark follows
					l = l[:i]
				}
				all = append(all, l)
			}
		}
	}
	tryAll(t, all)
}

// So does everything the README tells people to type, and its numbers have to be
// true.
func TestReadme(t *testing.T) {
	page, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Skip(err)
	}
	for _, n := range []string{"FONTS", "ART", "MOTION"} {
		b, err := os.ReadFile("../../docs/" + n + ".md")
		if err != nil {
			t.Fatal(err)
		}
		page = append(page, b...)
	}
	text := strings.ReplaceAll(string(page), "\r\n", "\n")
	var all []string
	block := "" // the kind of code block we are in
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "```") {
			if block == "" {
				block = l
			} else {
				block = ""
			}
			continue
		}
		if block != "" && block != "```sh" {
			continue
		}
		if block != "" {
			l, _, _ = strings.Cut(l, "  #")
			if l = strings.TrimSpace(l); strings.HasPrefix(l, "spectre") || strings.Contains(l, "| spectre ") || strings.HasPrefix(l, "source <(spectre ") {
				all = append(all, l)
			}
			continue
		}
		if l, ok := strings.CutPrefix(l, "<!-- $ "); ok {
			all = append(all, strings.TrimSuffix(l, " -->"))
			continue
		}
		for i, s := range strings.Split(l, "`") {
			switch {
			case i%2 == 0:
			case strings.HasPrefix(s, "spectre ") || strings.Contains(s, "| spectre "):
				all = append(all, s)
			case strings.HasPrefix(s, "-") && strings.ContainsAny(s, " ="):
				all = append(all, "spectre "+s+" Hello")
			case strings.HasPrefix(s, "-"):
				if _, _, _, err := scan([]string{s}); err != nil && !strings.Contains(err.Error(), "needs") {
					t.Errorf("%s: %v", s, err)
				}
			}
		}
	}
	if len(all) < 110 {
		t.Errorf("only %d commands found", len(all))
	}
	tryAll(t, all)

	kinds := map[string]int{}
	for _, i := range font.All() {
		kinds[i.Kind.String()]++
	}
	for _, p := range art.All() {
		kinds[p.Kind]++
	}
	number := func(n int) string {
		if n < 1000 {
			return fmt.Sprint(n)
		}
		return fmt.Sprintf("%d,%03d", n/1000, n%1000)
	}
	for f, n := range map[string]int{
		"%s fonts · ":                            len(font.All()),
		" · %s pieces of art · ":                 len(art.All()),
		" · %s moving scenes · ":                 len(scene.All()),
		" · %s text effects · ":                  len(fx.All()),
		"**[%s fonts](":                          len(font.All()),
		"**[%s pieces of art](":                  len(art.All()),
		"| %s scenes, ":                          len(scene.All()),
		" %s text effects, ":                     len(fx.All()),
		" %s spinners, ":                         len(spin.All()),
		"| %s gradients and ":                    len(col.Gradients()),
		" gradients and %s ways ":                len(paint.Names()),
		"the logos of %s systems":                kinds["logo"],
		"**%s formats**":                         len(pix.Formats()),
		"[See all %s fonts]":                     len(font.All()),
		"since 1991: %s fonts drawn":             kinds["figlet"],
		"%s fonts from the bulletin boards":      kinds["tdf"],
		"%s of them, around letters":             len(deco.BoxOrder),
		"Here are all %s.":                       len(builtin),
		"%s pieces of pixel art from the game":   kinds["sprite"],
		"%s operating systems and distributions": kinds["logo"],
		"[See all %s scenes and ":                len(scene.All()),
		" scenes and %s effects move]":           len(fx.All()),
		"all %s.\n\n<p align=\"center\"><img src=\"docs/spinners.svg": len(spin.All()),
		"in %s styles, for chats":                                     len(style.All()),
		"<b>All %s styles</b>":                                        len(style.All()),
		"<b>All %s commands</b>":                                      shown(),
		"# All %s fonts\n":                                            len(font.All()),
		"\n%s pieces come with":                                       len(art.All()),
		"\n%s scenes and ":                                            len(scene.All()),
		" scenes and %s effects. ":                                    len(fx.All()),
		"Soup, %s pieces. These are":                                  kinds["sprite"],
	} {
		if s := fmt.Sprintf(f, number(n)); strings.Count(text, s) != 1 {
			t.Errorf("%q is there %d times", s, strings.Count(text, s))
		}
	}
}

func shown() (n int) {
	for _, k := range commands {
		if k.group != "" {
			n++
		}
	}
	return n
}

func TestCommands(t *testing.T) {
	for _, k := range commands {
		if k.group == "" {
			continue
		}
		if out, err := spectre("", k.name, "--help"); err != nil || !strings.Contains(out, "spectre "+k.name) {
			t.Errorf("%s --help: %v", k.name, err)
		}
		for _, a := range k.also {
			if f := findCommand(a); f != k {
				t.Errorf("%q leads to %v instead of %s", a, f, k.name)
			}
		}
	}
	for _, c := range []struct {
		args string
		want string
	}{
		{"Hello --depth mono", "██╗  ██╗███████╗"},
		{"-f standard Hi --ascii --depth mono", "| |_| | |"},
		{"help", "studio"},
		{"--version", "Spectre Graphics "},
		{"version", "Spectre Graphics "},
		{"help options", "--gamma"},
		{"help files", "asciinema"},
		{"help markup", "{red}"},
		{"fonts", "figlet"},
		{"fonts --list tag:3d figlet", "larry-3d"},
		{"art --list", "rocket"},
		{"play --list", "donut"},
		{"fx --list", "decrypt"},
		{"spin --list", "moon"},
		{"colors --list", "sunset"},
		{"maps --list", "plasma"},
		{"looks --list", "synthwave"},
		{"styles --list", "fraktur"},
		{"info slant", "capitals and lowercase"},
		{"info", "fonts"},
		{"version", Version},
		{"style fraktur Abc", "𝔄𝔟𝔠"},
		{"box --box=double Hi --depth mono", "║ Hi ║"},
		{"rule heavy --width 5 --depth mono", "━━━━━"},
		{"complete -- pl", "play"},
		{"complete -- --col", "--color"},
		{"complete -- -c suns", "sunset"},
		{"complete -- --font=doo", "--font=doom"},
		{"complete -- help mar", "markup"},
		{"Hi --as json", `"width"`},
		{"Hi --as svg", "<svg"},
		{"Hi --as html", "<pre"},
	} {
		out, err := spectre("", split(c.args)...)
		if err != nil || !strings.Contains(out, c.want) {
			t.Errorf("%s: %v; %q is missing from %.300q", c.args, err, c.want, out)
		}
	}
}

func TestMistakes(t *testing.T) {
	for args, want := range map[string]string{
		"--nosuch Hi":           "unknown option --nosuch",
		"--colr red Hi":         `did you mean --color?`,
		"-Z Hi":                 "unknown option -Z",
		"-f nosuchfont Hi":      `no font called "nosuchfont"`,
		"art --list nosuchart":  `no art matches "nosuchart"`,
		"-c nosuchcolour Hi":    "unknown colour",
		"-m nosuchmap Hi":       "no map called",
		"-x nosuchfx Hi":        "nosuchfx",
		"-l nosuchlook Hi":      "no look called",
		"--size 9999 Hi":        "between",
		"--pad x Hi":            "not a whole number",
		"--font":                "needs a value",
		"play nosuchscene":      "no scene called",
		"art nosuchart":         "nosuchart",
		"image nosuch.png":      "nosuch.png",
		"view nosuch.ans":       "nosuch.ans",
		"help nosuch":           "no command or help topic",
		"timer 1:3x":            "not a length of time",
		"Hi -o x.nosuch":        "cannot tell the format",
		"completion tcsh":       "bash, zsh, fish, powershell",
		"-x type,burn,laser Hi": "already set",
		"config set nosuch 1":   "unknown option",
		"--words red Hi":        "word=colour",
		"--chars red Hi":        "letters=colour",
	} {
		out, err := spectre("", split(args)...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want something about %q", args, err, want)
		}
		if out != "" {
			t.Errorf("%s: printed %q as well", args, out)
		}
	}
	if _, err := spectre("", ""); err != errNoText {
		t.Errorf("no text: %v", err)
	}
}

func TestScan(t *testing.T) {
	hits, rest, dash, err := scan([]string{"-f", "slant", "-csunset", "-aq", "-a", "0.5", "Hello", "--box", "World", "--shadow", "1,1", "--reflect=0.3", "--no-glow", "--", "--raw"})
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	for _, h := range hits {
		got += h.o.name + "=" + h.v + " "
	}
	if want := "font=slant color=sunset animate= quiet= animate=0.5 box= shadow=1,1 reflect=0.3 glow=off "; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if fmt.Sprint(rest) != "[Hello World --raw]" || dash != 2 {
		t.Errorf("rest %q, dash %d", rest, dash)
	}
}

func TestQuote(t *testing.T) {
	for _, s := range []string{"", "plain", "two words", "it's", `say "hi"`, `a\b`, "$HOME", "`x`", "{red}x{/}", "it's \"both\" $x \\ `y`", "ünï"} {
		if got := split(quote(s)); len(got) != 1 && s != "" || len(got) == 1 && got[0] != s {
			t.Errorf("%q → %s → %q", s, quote(s), got)
		}
	}
}

func TestSettings(t *testing.T) {
	p := filepath.Join(t.TempDir(), "deep", "config")
	if err := editConfig(p, "font", "slant", false); err != nil {
		t.Fatal(err)
	}
	editConfig(p, "color", "red,gold", false)
	if err := saveLook(p, "mine", []string{"--font=doom", "--box=double", "--title=Two words", "--fine"}); err != nil {
		t.Fatal(err)
	}
	editConfig(p, "font", "big", false)
	editConfig(p, "quiet", "", false)
	editConfig(p, "color", "", true)
	saveLook(p, "other", []string{"--font=mini"})
	saveLook(p, "mine", []string{"--font=doom", "--title=Two words", "--fine"})
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	want := "font = big\nquiet\n\n[other]\nfont = mini\n\n[mine]\nfont = doom\ntitle = Two words\nfine\n"
	if string(b) != want {
		t.Errorf("got\n%s\nwant\n%s", b, want)
	}
	var s settings
	if err := s.read(bytes.NewReader(b)); err != nil {
		t.Fatal(err)
	}
	if len(s.defaults) != 2 || len(s.looks) != 2 || s.looks[1].Name != "mine" {
		t.Fatalf("%+v", s)
	}
	hits, _, _, err := scan(split(s.looks[1].Args))
	k := fresh()
	if err == nil {
		err = k.apply(hits)
	}
	if err != nil || k.title != "Two words" || !k.fine || k.fonts != "doom" {
		t.Errorf("%v %+v", err, k)
	}
	if err := new(settings).read(strings.NewReader("font = slant\nnonsense = 1\n")); err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("bad line: %v", err)
	}
}

func TestColourPerWord(t *testing.T) {
	c := &ctx{set: fresh(), w: 200, h: 50, depth: col.True}
	c.set.raw = true
	c.set.fonts, c.set.words = "term", "hello=#ff0000,3=#00ff00"
	c.set.initials = col.Solid(col.Hex(0x0000ff))
	p, err := c.banner("say Hello, you there")
	if err != nil {
		t.Fatal(err)
	}
	g := p.at(0)
	want := map[int]uint32{0: 0x0000ff, 4: 0xff0000, 8: 0xff0000, 11: 0x00ff00, 13: 0x00ff00, 15: 0x0000ff}
	for x, v := range want {
		if got := g.At(x, 0).FG; got != col.Hex(v) {
			t.Errorf("column %d (%c) is %s, want %s", x, g.At(x, 0).R, got, col.Hex(v))
		}
	}
	if got := g.At(1, 0).FG; got == col.Hex(0x0000ff) || !got.Ok() {
		t.Errorf("the rest should keep the gradient, got %s", got)
	}
}

func TestReadable(t *testing.T) {
	for _, g := range col.Gradients() {
		for _, r := range [][2]float64{{0.45, 1}, {0, 0.72}} {
			k := g.Within(r[0], r[1])
			for i := 0; i <= 100; i++ {
				if l := k.At(float64(i) / 100).Lab().L; l < r[0]-0.03 || l > r[1]+0.03 {
					t.Errorf("%s: brightness %.2f at %d%% is outside %v", g.Name, l, i, r)
					break
				}
			}
		}
	}
}

// ---- studio ----------------------------------------------------------------------------------

func newTestStudio(t *testing.T, text string, args ...string) *studio {
	t.Helper()
	hits, _, _, err := scan(args)
	if err != nil {
		t.Fatal(err)
	}
	c := &ctx{set: fresh(), tty: true, w: 100, h: 40, depth: col.True, out: &bytes.Buffer{}, err: &bytes.Buffer{}, hits: hits}
	s := &studio{c: c, rows: studioRows(), text: []rune(text), sc: &term.Screen{W: 100, H: 40}}
	s.cursor = len(s.text)
	s.take(hits)
	s.base = s.snap()
	s.w, s.h = 100, 40-s.panel()
	return s
}

func (s *studio) screen() string {
	if s.stale || s.cl == nil {
		s.build()
	}
	g := grid.New(s.sc.W, s.sc.H)
	s.draw(g, 0.03)
	return g.String()
}

// keys types a string; <name> stands for a named key.
func (s *studio) keys(k string) (done bool) {
	for k != "" {
		if i := strings.IndexByte(k, '>'); k[0] == '<' && i > 0 {
			done = s.press(term.Key{Name: k[1:i]})
			k = k[i+1:]
			continue
		}
		r := []rune(k)[0]
		done = s.press(term.Key{R: r})
		k = k[len(string(r)):]
	}
	return done
}

func TestStudio(t *testing.T) {
	s := newTestStudio(t, "Hi")
	s.screen()
	if got := s.command(); got != "spectre Hi" {
		t.Errorf("got %s", got)
	}
	s.keys(" you<left><left><left><backspace>-<end>!")
	if got := s.command(); got != "spectre 'Hi-you!'" {
		t.Errorf("after typing: %s", got)
	}
	s.keys("<down><down>slant<enter>") // Look, then Font
	s.keys("<tab><up>sunset<enter>")   // Colour
	if got := s.command(); got != "spectre -f slant -c sunset 'Hi-you!'" {
		t.Errorf("after choosing: %s", got)
	}
	if v := s.screen(); !strings.Contains(v, "slant") || !strings.Contains(v, "sunset") || !strings.Contains(v, "____") {
		t.Errorf("the screen does not show it:\n%s", v)
	}
	s.keys("red,gold<enter>")
	if got := s.command(); !strings.Contains(got, "-c red,gold") {
		t.Errorf("own colours: %s", got)
	}
	s.keys("<ctrl-z>")
	if got := s.command(); !strings.Contains(got, "-c sunset") {
		t.Errorf("undo: %s", got)
	}
	s.keys("<ctrl-y>")
	if got := s.command(); !strings.Contains(got, "-c red,gold") {
		t.Errorf("redo: %s", got)
	}
	s.keys("ocean<esc>")
	if got := s.command(); !strings.Contains(got, "-c red,gold") {
		t.Errorf("a list that was left should change nothing: %s", got)
	}
	s.keys("<backspace>")
	if got := s.command(); strings.Contains(got, "-c ") {
		t.Errorf("reset: %s", got)
	}
	if !s.keys("<esc>") {
		t.Error("esc should leave")
	}
	s.c.set = fresh()
	err := s.finish()
	page, _ := pix.OpenPage(s.c.out.(*bytes.Buffer).Bytes(), "x.ansi", 0)
	if got := page.G.String(); err != nil || !strings.Contains(got, "\nspectre -f slant 'Hi-you!'") {
		t.Errorf("finish: %v\n%s", err, got)
	}
}

func TestStudioKeepsCommandLine(t *testing.T) {
	for _, line := range []string{
		"-f doom -c sunset -m vertical -p letter --animate=0.5 --shadow=2,1 --box=double",
		"-l neon --wear=0.1", "--hollow --outline=heavy", "-x type,neon,burn", "-x wave,shine", "-x decrypt", "-s 12r --with=drawing:rocket --scene=starfield", "-c red,gold,#08f",
	} {
		s := newTestStudio(t, "Hi", split(line)...)
		a, b := fresh(), fresh()
		h, _, _, err := scan(split(line))
		if err == nil {
			err = a.apply(h)
		}
		if err == nil {
			h, _, _, err = scan(split(strings.TrimPrefix(s.command(), "spectre "))[:len(split(s.command()))-2])
		}
		if err == nil {
			err = b.apply(h)
		}
		if err != nil {
			t.Errorf("%s: %v", line, err)
			continue
		}
		x, y := fmt.Sprintf("%+v", printable(a)), fmt.Sprintf("%+v", printable(b))
		if x != y {
			t.Errorf("%s became %s\n%s\n%s", line, s.command(), x, y)
		}
		s.screen()
		if s.err != nil {
			t.Errorf("%s: %v", line, s.err)
		}
	}
}

// printable turns pointers into names, so that two settings can be compared.
func printable(s *set) any {
	k := *s
	f := func(g *col.Gradient) string {
		if g == nil {
			return "-"
		}
		return fmt.Sprint(g.Name, g.Stops)
	}
	m := func(m *paint.Map) string {
		if m == nil {
			return "-"
		}
		return m.Name
	}
	x := ""
	if k.show != nil {
		if k.show.In != nil {
			x += "in:" + k.show.In.Name
		}
		for _, l := range k.show.Loops {
			x += " loop:" + l.Name
		}
		if k.show.Out != nil {
			x += " out:" + k.show.Out.Name
		}
	}
	names := []string{f(k.fill), f(k.back), f(k.boxFill), f(k.initials), m(k.paintMap), m(k.backMap), x}
	k.fill, k.back, k.boxFill, k.initials, k.paintMap, k.backMap, k.show = nil, nil, nil, nil, nil, nil, nil
	return fmt.Sprintf("%v %+v", names, k)
}

// Every choice of every setting must give a picture.
func TestStudioChoices(t *testing.T) {
	s := newTestStudio(t, "Hi there")
	r := rand.New(rand.NewSource(1))
	for i, row := range s.rows {
		cs := row.choices()
		if len(cs) < 4 {
			t.Errorf("%s has only %d choices", row.label, len(cs))
		}
		for n, c := range cs {
			if len(cs) > 200 && r.Intn(len(cs)) > 120 { // a sample of the long lists
				continue
			}
			row.now = c
			if c.label == row.zero {
				row.now = choice{}
			}
			s.at, s.stale = i+1, true
			s.build()
			if s.err != nil {
				t.Errorf("%s %d %s: %v", row.label, n, c.label, s.err)
			}
		}
		row.now = choice{}
	}
}

// Whatever is typed, the studio must neither crash nor draw outside its window.
func TestStudioMonkey(t *testing.T) {
	names := []string{"up", "down", "left", "right", "enter", "esc", "tab", "shift-tab", "backspace", "delete", "home", "end", "pgup", "pgdn",
		"ctrl-r", "ctrl-z", "ctrl-y", "ctrl-n", "ctrl-p", "ctrl-g", "ctrl-u", "ctrl-w", "ctrl-a", "ctrl-e", "alt-enter", "ctrl-l", ""}
	runes := []rune("abc xyz,0123{}/\\#-=é日\"'$")
	r := rand.New(rand.NewSource(7))
	end := time.Now().Add(6 * time.Second)
	for round := 0; round < 40 && time.Now().Before(end); round++ {
		s := newTestStudio(t, "Hi")
		s.sc.W, s.sc.H = 10+r.Intn(150), 3+r.Intn(60)
		log := ""
		func() {
			defer func() {
				if e := recover(); e != nil {
					t.Errorf("%d×%d, after %s: %v", s.sc.W, s.sc.H, log, e)
					panic(e)
				}
			}()
			for i := 0; i < 60; i++ {
				k := term.Key{Name: names[r.Intn(len(names))]}
				if r.Intn(3) == 0 {
					k = term.Key{R: runes[r.Intn(len(runes))]}
				}
				log += fmt.Sprintf(" %s%c", k.Name, k.R)
				if s.ask != "" && k.Name == "enter" { // would write to the disk
					k.Name = "esc"
				}
				s.press(k)
				s.w, s.h = s.sc.W, s.sc.H
				if !s.bare {
					s.h = max(1, s.sc.H-s.panel())
				}
				s.screen()
				s.t += r.Float64()
			}
		}()
	}
}

// Options in any combination may be refused but must not crash.
func TestOptionMonkey(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	values := []string{"", "0", "1", "2", "-3", "0.5", "50%", "red", "sunset", "red,gold", "x", "2,1", "slant", "double", "heavy", "left", "word", "90", "wave", "3,left", "ghost", "h", "fit", "12r", "off", "upper", "#f80", "half", "ascii", "🎃"}
	end := time.Now().Add(6 * time.Second)
	for i := 0; i < 1500 && time.Now().Before(end); i++ {
		var a []string
		for n := 1 + r.Intn(5); n > 0; n-- {
			o := options[r.Intn(len(options))]
			switch o.name {
			case "out", "help", "system", "scene", "full", "text":
				continue
			}
			v := values[r.Intn(len(values))]
			if o.vals != nil && r.Intn(2) == 0 {
				if vs := o.vals(); len(vs) > 0 {
					v = vs[r.Intn(len(vs))]
				}
			}
			a = append(a, spell(o.name, v))
		}
		func() {
			defer func() {
				if e := recover(); e != nil {
					t.Errorf("%q: %v", a, e)
					panic(e)
				}
			}()
			c := &ctx{in: strings.NewReader("Hi there"), out: &bytes.Buffer{}, err: &bytes.Buffer{}, w: 20 + r.Intn(100), h: 10 + r.Intn(40)}
			if r.Intn(2) == 0 {
				a = append(a, "Hi", "there, 日本 é!")
			}
			c.run(append([]string{"text"}, a...))
		}()
	}
}
