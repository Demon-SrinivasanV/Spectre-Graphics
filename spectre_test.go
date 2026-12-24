package spectre

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func ExampleRender() {
	s, err := Render("-f", "small", "--depth", "mono", "Hello")
	if err != nil {
		panic(err)
	}
	fmt.Print(s)
	// Output:
	//  _  _     _ _
	// | || |___| | |___
	// | __ / -_) | / _ \
	// |_||_\___|_|_\___/
}

func ExampleRenderFrom() {
	s, _ := RenderFrom(strings.NewReader("tea\nand cake"), "box", "--depth", "mono")
	fmt.Print(s)
	// Output:
	// ╭──────────╮
	// │ tea      │
	// │ and cake │
	// ╰──────────╯
}

// Every test runs as if somebody with unusual taste sat at an old terminal.
func TestMain(m *testing.M) {
	d, err := os.MkdirTemp("", "spectre")
	if err != nil {
		panic(err)
	}
	p := filepath.Join(d, "config")
	if err := os.WriteFile(p, []byte("font = slant\ncolor = red\n[ember]\nfont = small\n"), 0o600); err != nil {
		panic(err)
	}
	os.Setenv("SPECTRE_CONFIG", p)
	os.Setenv("NO_COLOR", "1")
	os.Setenv("LC_ALL", "C")
	os.Setenv("COLUMNS", "20")
	code := m.Run()
	os.RemoveAll(d)
	os.Exit(code)
}

// The settings of the person at the keyboard must not change the result.
func TestSettings(t *testing.T) {
	s, err := Render("Hello")
	if err != nil {
		t.Fatal(err)
	}
	inks := map[string]bool{}
	for _, m := range regexp.MustCompile(`38;2;\d+;\d+;\d+`).FindAllString(s, -1) {
		inks[m] = true
	}
	if len(inks) < 5 || strings.Contains(s, "/_/") || !strings.Contains(s, "█") {
		t.Errorf("font or colour came from the settings (%d colours):\n%s", len(inks), s)
	}
	if s, err = Render("-l", "ember", "Hello"); err != nil || !strings.Contains(s, "█") {
		t.Errorf("a look of the user's took the place of a built-in one: %v\n%s", err, s)
	}
}

func TestErrors(t *testing.T) {
	for _, a := range [][]string{{"-f", "nosuchfont", "Hi"}, {"--nosuch"}, {}} {
		if s, err := Render(a...); err == nil || s != "" {
			t.Errorf("%q: got %q and no error", a, s)
		}
	}
}

func TestFonts(t *testing.T) {
	all := Fonts()
	if len(all) < 4000 {
		t.Errorf("only %d fonts", len(all))
	}
	seen := map[string]bool{}
	for _, f := range all {
		if seen[f] {
			t.Errorf("%s is there twice", f)
		}
		seen[f] = true
	}
}

func TestTogether(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := [][]string{{"-c", "fire", "Hi"}, {"art", "rocket"}, {"-x", "rain", "Hi"}, {"play", "donut", "--still"}, {"-f", "random", "Hi"}, {"say", "Boo"}}[i%6]
			if s, err := Render(a...); err != nil || strings.TrimSpace(s) == "" {
				t.Errorf("%q: %v, %d bytes", a, err, len(s))
			}
		}()
	}
	wg.Wait()
}
