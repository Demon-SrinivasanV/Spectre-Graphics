package pix

import (
	"encoding/json"
	"strings"
	"testing"
)

// screen plays terminal output on a small window and returns what is left on it.
func screen(t *testing.T, w, h int, out string) string {
	t.Helper()
	q, _ := json.Marshal(out)
	head, _ := json.Marshal(map[string]int{"version": 2, "width": w, "height": h})
	r, err := NewReel([]byte(string(head)+"\n[0.1, \"o\", "+string(q)+"]\n"), "x.cast", 0)
	if err != nil {
		t.Fatal(err)
	}
	for r.Step(7) {
	}
	return strings.TrimRight(r.G.String(), "\n")
}

// The longest line of a text sets the width of the page. The line after it must
// follow directly, while art for DOS moves on by itself at its 80th column.
func TestPageWidth(t *testing.T) {
	long := strings.Repeat("x", 80)
	for _, c := range []struct{ name, in, want string }{
		{"a.txt", "one\ntwo\nsix\n", "one\ntwo\nsix"},
		{"a.nfo", "\xda\xc4\xbf\r\n\xb3\xb1\xb3\r\n\xc0\xc4\xd9\r\n", "┌─┐\n│▒│\n└─┘"},
		{"a.ansi", "┌─┐\n│▒│\n└─┘\n", "┌─┐\n│▒│\n└─┘"},
		{"a.ans", "\x1b[31m" + long + "y", long + "\ny"},
		{"b.ans", "\x1b[31m" + long + "\r\ny", long + "\n\ny"},
	} {
		r, err := OpenPage([]byte(c.in), c.name, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimRight(r.G.String(), "\n"); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestReelScreenCodes(t *testing.T) {
	for _, c := range []struct{ name, out, want string }{
		{"wrap", "abcdefgh", "abcdef\ngh"},
		{"no wrap", "\x1b[?7labcdefgh", "abcdeh"},
		{"scroll", "1\r\n2\r\n3\r\n4\r\n5", "2\n3\n4\n5"},
		{"other screen", "one\x1b[?1049h\x1b[Htwo\x1b[?1049l!", "one!"},
		{"region", "1\r\n2\r\n3\r\n4\x1b[2;3r\x1b[3;1H\nx", "1\n3\nx\n4"},
		{"insert line", "1\r\n2\r\n3\x1b[2;1H\x1b[L", "1\n\n2\n3"},
		{"delete line", "1\r\n2\r\n3\x1b[2;1H\x1b[M", "1\n3"},
		{"reverse index", "1\r\n2\x1b[H\x1bM0", "0\n1\n2"},
		{"scroll down", "1\r\n2\x1b[T", "\n1\n2"},
		{"scroll up", "1\r\n2\x1b[S", "2"},
		{"line drawing", "\x1b(0lqk\x1b(Bq", "┌─┐q"},
		{"second set", "\x1b)0\x0ex\x0fx", "│x"},
		{"repeat", "-\x1b[4b", "-----"},
		{"insert characters", "abcd\x1b[2G\x1b[2@", "a  bcd"},
		{"delete characters", "abcd\x1b[2G\x1b[2P", "ad"},
		{"title is not text", "\x1b]0;hello\aok", "ok"},
		{"reset", "junk\x1bcok", "ok"},
	} {
		if got := screen(t, 6, 4, c.out); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
