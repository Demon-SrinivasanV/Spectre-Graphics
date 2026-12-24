package app

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

// argv takes a command line apart the way programs in Windows do.
func argv(line string) (o []string) {
	var b strings.Builder
	in, quoted := false, false
	for i := 0; i < len(line); {
		n := 0
		for i < len(line) && line[i] == '\\' {
			i, n = i+1, n+1
		}
		if i < len(line) && line[i] == '"' {
			b.WriteString(strings.Repeat(`\`, n/2))
			if in = true; n%2 == 1 {
				b.WriteByte('"')
			} else if quoted && i+1 < len(line) && line[i+1] == '"' {
				b.WriteByte('"')
				i++
			} else {
				quoted = !quoted
			}
			i++
			continue
		}
		if n > 0 {
			b.WriteString(strings.Repeat(`\`, n))
			in = true
			continue
		}
		if c := line[i]; !quoted && (c == ' ' || c == '\t') {
			if in {
				o = append(o, b.String())
				b.Reset()
			}
			in = false
		} else {
			b.WriteByte(c)
			in = true
		}
		i++
	}
	if in {
		o = append(o, b.String())
	}
	return o
}

// cmdLine is what cmd.exe hands on of a line that was typed.
func cmdLine(t *testing.T, line string) string {
	if p := strings.Split(line, "%"); len(p) > 2 {
		for _, name := range p[1 : len(p)-1] {
			if name == "PATH" || name == "x y" {
				t.Errorf("cmd puts the value of %%%s%% into %s", name, line)
			}
		}
	}
	var b strings.Builder
	quoted := false
	for i := 0; i < len(line); i++ {
		switch c := line[i]; {
		case c == '"':
			quoted = !quoted
			b.WriteByte(c)
		case c == '^' && !quoted:
			if i++; i < len(line) {
				b.WriteByte(line[i])
			}
		case strings.IndexByte("&|<>", c) >= 0 && !quoted:
			t.Errorf("cmd takes the %c in %s for itself", c, line)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// powerShell reads one word that is either bare or in single quotes.
func powerShell(t *testing.T, word string) string {
	if !strings.HasPrefix(word, "'") {
		if strings.ContainsAny(word, " \t\"'$`(){};&|<>#@‘’‚‛“”„") {
			t.Errorf("PowerShell takes %s apart", word)
		}
		return word
	}
	r := []rune(word[1:])
	var b strings.Builder
	for i := 0; i < len(r); i++ {
		if strings.ContainsRune("'‘’‚‛", r[i]) {
			if i == len(r)-1 {
				return b.String()
			}
			if i++; !strings.ContainsRune("'‘’‚‛", r[i]) {
				t.Errorf("PowerShell ends the word early: %s", word)
			}
		}
		b.WriteRune(r[i])
	}
	t.Errorf("no end: %s", word)
	return ""
}

// pass5 adds the quotes that version 5 of PowerShell adds, which are not enough. It counts
// those after a backslash too.
func pass5(arg string) string {
	n, blank := 0, false
	for i := 0; i < len(arg); i++ {
		if arg[i] == '"' {
			n++
		} else if (arg[i] == ' ' || arg[i] == '\t') && n%2 == 0 {
			blank = true
		}
	}
	if blank {
		return `"` + arg + `"`
	}
	return arg
}

func TestQuoteFor(t *testing.T) {
	for _, k := range [][5]string{ // the word, for sh, cmd, PowerShell 5 and 7
		{`Hello`, `Hello`, `Hello`, `Hello`, `Hello`},
		{`red,gold`, `red,gold`, `red,gold`, `red,gold`, `red,gold`},
		{`#f80`, `'#f80'`, `"#f80"`, `'#f80'`, `'#f80'`},
		{`it's`, `"it's"`, `"it's"`, `'it''s'`, `'it''s'`},
		{`it's on!`, `'it'\''s on!'`, `"it's on!"`, `'it''s on!'`, `'it''s on!'`},
		{`say "hi"`, `'say "hi"'`, `^"say \^"hi\^"^"`, `'say \"hi\"'`, `'say "hi"'`},
		{`C:\a b\`, `'C:\a b\'`, `"C:\a b\\"`, `'C:\a b\\'`, `'C:\a b\'`},
		{`50%`, `'50%'`, `^"50^%^"`, `'50%'`, `'50%'`},
		{``, `''`, `""`, `'""'`, `''`},
	} {
		for i, shell := range []string{"bash", "cmd", "powershell", "pwsh"} {
			if got := quoteFor(shell, k[0]); got != k[i+1] {
				t.Errorf("%s in %s: %s, want %s", k[0], shell, got, k[i+1])
			}
		}
	}
	d := rand.New(rand.NewSource(7))
	bits := []string{"a", "B", " ", "  ", `\`, `\\`, `"`, `""`, "'", "%", "%PATH%", "%x y%", "^", "&", "|", "<", ">", "!", "(", ")", "$", "$x", "`", "{red}", "{/}", ",", ";", "#", "@", "é", "日", "’", "“", "*", "~", "-", ".", "="}
	for i := 0; i < 20000; i++ {
		a := ""
		for n := d.Intn(9); n > 0; n-- {
			a += bits[d.Intn(len(bits))]
		}
		if got, want := argv(cmdLine(t, "-x "+quoteFor("cmd", a)+" end")), []string{"-x", a, "end"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("%q comes out of cmd as %q (%s)", a, got, quoteFor("cmd", a))
		}
		line, typed := "", ""
		for _, w := range words("powershell", a) {
			q := quoteFor("powershell", w)
			line, typed = line+pass5(powerShell(t, q))+" ", typed+q+" "
		}
		if got := strings.Join(argv(line), " "); got != a {
			t.Fatalf("%q comes out of powershell as %q (%s)", a, got, typed)
		}
		if got := powerShell(t, quoteFor("pwsh", a)); got != a {
			t.Fatalf("%q comes out of pwsh as %q", a, got)
		}
		if got := split(quoteFor("", a)); !strings.Contains(a, "!") && !reflect.DeepEqual(got, []string{a}) {
			t.Fatalf("%q comes out of sh as %q", a, got)
		}
		if t.Failed() {
			t.Fatalf("while quoting %q", a)
		}
	}
}

// The commands we show must draw the text and not run a command or an option of that name.
func TestLine(t *testing.T) {
	c := &ctx{}
	for text, want := range map[string]string{
		"Hello":     "spectre -c red Hello",
		"play ball": "spectre text -c red 'play ball'",
		"Play ball": "spectre -c red 'Play ball'", // names are in small letters
		" play":     "spectre text -c red ' play'",
		"playing":   "spectre -c red playing",
		"-x":        "spectre -c red -- -x",
		"minus -x":  "spectre -c red 'minus -x'",
		`24"  wide`: `spectre -c red '24"  wide'`,
		"":          "spectre -c red ''",
		"one\\ntwo": "spectre -c red 'one\\ntwo'",
	} {
		if got := c.line([]string{"-c", "red"}, text); got != want {
			t.Errorf("%q is typed as %s, want %s", text, got, want)
		}
	}
	for text, want := range map[string][]string{`24"  wide`: {`24"`, "", "wide"}, `a "b" c`: {`a "b" c`}, `"a b" c`: {`"a b" c`}, `"a b"`: {`"a`, `b"`}} {
		if got := words("powershell", text); !reflect.DeepEqual(got, want) {
			t.Errorf("PowerShell gets %q as %q, want %q", text, got, want)
		}
	}
}

func TestMend(t *testing.T) {
	for in, want := range map[string]string{
		"-s1 .5 Hello":            "-s1.5 Hello",
		"-x wave -a=0 .8 Hello":   "-x wave -a=0.8 Hello",
		"Hello -oghost .png":      "Hello -oghost.png",
		"-fslant .flf -s2 .5% Hi": "-fslant.flf -s2.5% Hi",
		"-fslant .net":            "-fslant .net",
		"-s 2 .5":                 "-s 2 .5",
		"-c red .5":               "-c red .5",
		"--size=2 .5":             "--size=2 .5",
		"-x fade -- -s1 .5":       "-x fade -- -s1 .5",
		"-o .png":                 "-o .png",
		"":                        "",
	} {
		if got := strings.Join(mend(strings.Fields(in), func() string { return "pwsh" }), " "); got != want {
			t.Errorf("%s becomes %s, want %s", in, got, want)
		}
		if got := strings.Join(mend(strings.Fields(in), func() string { return "bash" }), " "); got != in {
			t.Errorf("outside of PowerShell, %s becomes %s", in, got)
		}
	}
}

func TestComplete(t *testing.T) {
	for _, c := range []struct {
		typed     string // words, the last of which is unfinished
		want, not string
	}{
		{"pl", "play", "ghost"},
		{"--font=doo", "--font=doom", "doom"},
		{"--font = doo", "doom", "--font=doom"}, // bash takes the words apart there
		{"--font =", "doom", "--font=doom"},
		{"--colour=suns", "--colour=sunset", "sunset"},
		{"-c red -f doo", "doom", "play"},
		{"-f ", "doom", "play"},
		{`-f ""`, "doom", "play"}, // PowerShell drops an empty word, so it gets this one
		{`""`, "play", "--font"},
		{`"pl`, "play", "ghost"},
		{`play 'plas`, "plasma", "play"},
		{`--font="doo`, "--font=doom", "doom"},
		{`--font = "doo`, "doom", "--font=doom"},
		{"art ", "ghost", "play"},
		{"play plas", "plasma", "play"},
		{"-c red play plas", "plasma", "play"},
		{"spin dots -- l", "", ""}, // the words of another program
	} {
		out, err := spectre("", append([]string{"complete", "--"}, strings.Split(c.typed, " ")...)...)
		got := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		has := func(s string) bool {
			for _, l := range got {
				if l == s {
					return true
				}
			}
			return false
		}
		if err != nil || !has(c.want) || c.not != "" && has(c.not) {
			t.Errorf("%q: %v; want %q and not %q among %.200q", c.typed, err, c.want, c.not, got)
		}
	}
}
