package app

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unicode/utf16"
)

func writes(text string) func(io.Writer) error {
	return func(w io.Writer) error { _, err := io.WriteString(w, text); return err }
}

func TestReplace(t *testing.T) {
	dir := t.TempDir()
	at := func(n string) string { return filepath.Join(dir, n) }
	holds := func(n, want string) {
		t.Helper()
		if b, err := os.ReadFile(at(n)); err != nil || string(b) != want {
			t.Errorf("%s holds %q, want %q (%v)", n, b, want, err)
		}
	}
	unix, root := runtime.GOOS != "windows", os.Getuid() == 0
	mode := func(n string, want os.FileMode) {
		t.Helper()
		if st, err := os.Stat(at(n)); unix && (err != nil || st.Mode().Perm() != want) {
			t.Errorf("%s: %v %v, want %v", n, st.Mode(), err, want)
		}
	}

	if err := replace(at("new"), false, writes("one")); err != nil {
		t.Fatal(err)
	}
	holds("new", "one")
	os.WriteFile(at("plain"), nil, 0o666) // what this system makes of the usual rights
	if st, err := os.Stat(at("plain")); err == nil {
		mode("new", st.Mode().Perm())
	}

	os.Chmod(at("new"), 0o600)
	if err := replace(at("new"), false, writes("two")); err != nil {
		t.Fatal(err)
	}
	holds("new", "two")
	mode("new", 0o600)
	if err := replace(at("new"), true, writes("#!/bin/sh")); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(at("new")); unix && st.Mode()&0o100 == 0 {
		t.Error("a script has to be executable")
	}

	if err := replace(at("new"), false, func(w io.Writer) error { writes("half")(w); return errors.New("stop") }); err == nil || err.Error() != "stop" {
		t.Error(err)
	}
	holds("new", "#!/bin/sh")

	os.Symlink("new", at("link"))
	if _, err := os.Lstat(at("link")); err == nil { // not everybody may make links in Windows
		if err := replace(at("link"), false, writes("through")); err != nil {
			t.Error(err)
		}
		holds("new", "through")
		if st, _ := os.Lstat(at("link")); st.Mode()&os.ModeSymlink == 0 {
			t.Error("the link is gone")
		}
		os.Symlink("later", at("ahead"))
		if err := replace(at("ahead"), false, writes("now")); err != nil {
			t.Error(err)
		}
		holds("later", "now")
	}

	for n, want := range map[string]string{".": "is a folder", "none/file": "there is no folder"} {
		if err := replace(at(n), false, writes("x")); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", n, err, want)
		}
	}
	if err := replace(os.DevNull, false, writes("nothing")); err != nil {
		t.Error(err)
	}
	if st, err := os.Stat(os.DevNull); err != nil || st.Mode().IsRegular() {
		t.Fatalf("%s has become a file", os.DevNull)
	}

	if !root {
		os.Chmod(at("new"), 0o444)
		if err := replace(at("new"), false, writes("x")); err == nil {
			t.Error("a protected file was overwritten")
		}
		os.Chmod(at("new"), 0o644)
	}
	if unix && !root { // the folder is closed, the file in it is not
		os.Mkdir(at("shut"), 0o755)
		os.WriteFile(at("shut/file"), []byte("something long"), 0o644)
		os.Chmod(at("shut"), 0o555)
		if err := replace(at("shut/file"), false, writes("short")); err != nil {
			t.Error(err)
		}
		holds("shut/file", "short")
		if err := replace(at("shut/other"), false, writes("x")); err == nil || strings.Contains(err.Error(), ".spectre-") {
			t.Error(err)
		}
		os.Chmod(at("shut"), 0o755)
	}
	filepath.WalkDir(dir, func(p string, _ os.DirEntry, _ error) error {
		if strings.HasPrefix(filepath.Base(p), ".spectre-") {
			t.Errorf("%s was left behind", p)
		}
		return nil
	})
}

// utf16le is what > makes of a text in version 5 of PowerShell.
func utf16le(s string) string {
	b := []byte{0xff, 0xfe}
	for _, u := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, u)
	}
	return string(b)
}

// Text from Windows comes in other encodings and with other line ends. Nothing of that
// may show.
func TestEncodings(t *testing.T) {
	art := "┌─┐\n│😀│\nüb\n"
	dos := strings.ReplaceAll(art, "\n", "\r\n")
	dir := t.TempDir()
	for _, args := range [][]string{{"--depth", "mono"}, {"box", "--depth", "mono"}, {"view", "-"}, {"paint", "-c", "red"}, {"paint", "-c", "red", "-m", "letter"}, {"style", "bold"}} {
		want, err := spectre(art, args...)
		if err != nil || want == "" {
			t.Fatal(args, err)
		}
		for name, in := range map[string]string{"line ends": dos, "UTF-8 with a mark": "\ufeff" + dos, "UTF-16": utf16le(dos)} {
			if got, err := spectre(in, args...); err != nil || got != want {
				t.Errorf("%v, %s: %v\n%q, want\n%q", args, name, err, got, want)
			}
			if args[0] == "view" {
				p := filepath.Join(dir, "x.txt")
				os.WriteFile(p, []byte(in), 0o600)
				if got, err := spectre("", "view", p); err != nil || got != want {
					t.Errorf("view %s: %v %q", name, err, got)
				}
			}
		}
	}

	p := filepath.Join(dir, "config")
	os.WriteFile(p, []byte("\ufefffont = slant\r\ncolor = red\r\n\r\n[mine]\r\nfont = big\r\n"), 0o600)
	if err := editConfig(p, "font", "doom", false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "font = doom\r\ncolor = red\r\n\r\n[mine]\r\nfont = big\r\n" {
		t.Errorf("%q", b)
	}

	flf, err := spectre("", "convert", "standard")
	if err != nil {
		t.Fatal(err)
	}
	want := ""
	for i, in := range []string{flf, strings.ReplaceAll(flf, "\n", "\r\n"), "\ufeff" + flf, utf16le(flf)} {
		p := filepath.Join(dir, "own.flf")
		os.WriteFile(p, []byte(in), 0o600)
		got, err := spectre("", "-f", p, "--depth", "mono", "Hi")
		if i == 0 {
			want = got
		}
		if err != nil || got == "" || got != want {
			t.Errorf("%v\n%s\nwant\n%s", err, got, want)
		}
	}
}

func TestNames(t *testing.T) {
	dir := t.TempDir()
	at := func(n string) string { return filepath.Join(dir, n) }
	for _, n := range []string{"a1.png", "a2.png", "b[1].png", "c.flf", "d.nfo"} {
		os.WriteFile(at(n), []byte("x"), 0o600)
	}
	got := glob([]string{at("a?.png"), "-", at("b[1]*"), at("none*"), at("c.flf")})
	if want := []string{at("a1.png"), at("a2.png"), "-", at("b[1].png"), at("none*"), at("c.flf")}; !reflect.DeepEqual(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	for n, want := range map[string]string{"a1.png": "image", "c.flf": "studio", "d.nfo": "view", "none.png": at("none.png")} {
		if got := dropped(at(n)); got[0] != want {
			t.Errorf("%s: %q, want %s", n, got, want)
		}
	}
	s := &studio{c: &ctx{set: fresh()}}
	for text, want := range map[string]string{"Con": "spectre-con.png", "nul": "spectre-nul.png", "Console": "console.png", "": "spectre.png", "a/b:c": "a-b-c.png"} {
		if s.text = []rune(text); s.fileName() != want {
			t.Errorf("%q would be saved as %s, want %s", text, s.fileName(), want)
		}
	}
}

func TestSink(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "x"))
	if err != nil {
		t.Fatal(err)
	}
	s := &sink{f: f}
	if _, err := s.Write([]byte("ok")); err != nil || s.err != nil {
		t.Fatal(err)
	}
	f.Close()
	if s.Write([]byte("lost")); s.err == nil {
		t.Error("nobody noticed that nothing was written")
	}
}

// With --ascii, nothing but the letters of "style" may go beyond ASCII.
func TestPlainPages(t *testing.T) {
	for _, line := range []string{"help", "help options", "help art", "help markup", "doctor", "credits", "info", "info slant", "info ghost", "looks", "maps", "colors", "fonts", "fonts gothic", "fonts --list", "art ghost", "say Hi", "box --box=double Hi", "rule hearts", "spin --list", "play --list", "config", "version", "Grüße 日本"} {
		out, err := spectre("", append(split(line), "--ascii")...)
		if err != nil {
			t.Errorf("%s: %v", line, err)
		}
		for _, r := range out {
			if r > 126 {
				t.Errorf("%s prints %q", line, r)
				break
			}
		}
	}
}

// Programs next to us are started as people write it, and what does not start gets advice.
func TestSpinHere(t *testing.T) {
	was, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(was)
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	windows := runtime.GOOS == "windows"
	name, text := "hello", "#!/bin/sh\necho from here\n"
	if windows {
		name, text = "hello.cmd", "@echo from here\r\n"
	} else if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("no shell")
	}
	for n, s := range map[string]string{name: text, "text.sh": text, "text.ps1": ""} {
		if err := os.WriteFile(n, []byte(s), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name, out, err string
		windows        bool
	}{
		{"./" + name, "from here", "", false},
		{name, "", "write ./" + name, false},
		{"nosuchprogram", "", `no program called "nosuchprogram"`, false},
		{"text.sh", "", `"sh text.sh"`, true},
		{"./text.sh", "", `"sh ./text.sh"`, true},
		{"text.ps1", "", `"powershell -File text.ps1"`, true},
		{"mklink", "", `"cmd /c mklink"`, true},
	} {
		if c.windows && !windows {
			continue
		}
		out, err := spectre("", "spin", "dots", "--", c.name)
		if !strings.Contains(out, c.out) || c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s: %q, %v; want %q, %q", c.name, out, err, c.out, c.err)
		}
	}
}
