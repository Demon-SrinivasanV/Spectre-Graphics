package style

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestStyles(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range All() {
		if seen[s.Name] || s.About == "" || s.Group == "" {
			t.Errorf("%s: duplicate or undescribed", s.Name)
		}
		seen[s.Name] = true
		for _, in := range []string{"", " ", "Hello, World! 123", "The quick brown fox\njumps", "ünïcödé ✓", "\t"} {
			if out := s.F(in); !utf8.ValidString(out) {
				t.Errorf("%s(%q) is not valid text: %q", s.Name, in, out)
			}
		}
	}
	for _, c := range []struct{ style, in, want string }{
		{"bold", "Ab1", "𝐀𝐛𝟏"},
		{"italic", "h", "ℎ"},
		{"script", "Be", "ℬℯ"},
		{"fraktur", "CHIRZ", "ℭℌℑℜℨ"},
		{"double-struck", "CNR2", "ℂℕℝ𝟚"},
		{"fullwidth", "a b", "ａ　ｂ"},
		{"morse", "SOS now", "... --- ... / -. --- .--"},
		{"braille", "Hi 42", "⠠⠓⠊⠀⠼⠙⠃"},
		{"rot13", "Hello", "Uryyb"},
		{"rot47", "Hello", "w6==@"},
		{"atbash", "abc", "zyx"},
		{"pig-latin", "Hello quiet apple rhythm", "Ellohay ietquay appleway ythmrhay"},
		{"binary", "A", "01000001"},
		{"leet", "taste", "74573"},
		{"spongebob", "mocking bird", "mOcKiNg BiRd"},
		{"bold+rot13", "a", "𝐚"},
		{"rot13+bold", "a", "𝐧"},
	} {
		if got, err := Apply(c.style, c.in); err != nil || got != c.want {
			t.Errorf("%s(%q) = %q, %v; want %q", c.style, c.in, got, err, c.want)
		}
	}
	for _, n := range []string{"reverse", "rot13", "rot47", "atbash"} {
		if got, _ := Apply(n+"+"+n, "Round trip 42!"); got != "Round trip 42!" {
			t.Errorf("%s twice gives %q", n, got)
		}
	}
	if _, err := Apply("bolt", "x"); err == nil || !strings.Contains(err.Error(), `"bold"`) {
		t.Errorf("no suggestion for a typo: %v", err)
	}
}
