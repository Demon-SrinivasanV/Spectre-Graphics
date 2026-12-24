package term

import "testing"

// Consoles that do not make escape codes of keys leave that to us.
func TestEvent(t *testing.T) {
	const shift, ctrl, leftAlt, altGr = 0x10, 0x8, 0x2, 0x1 | 0x8
	for _, c := range []struct {
		events []event
		want   string
	}{
		{[]event{{1, 1, 1, 'A', 0, 'a', 0}, {1, 0, 1, 'A', 0, 'a', 0}}, "a"},
		{[]event{{1, 1, 3, 'A', 0, 'a', 0}}, "aaa"}, // held down
		{[]event{{1, 1, 1, 'Z', 0, 26, ctrl}}, "\x1a"},
		{[]event{{1, 1, 1, 'X', 0, 'x', leftAlt}}, "\x1bx"},
		{[]event{{1, 1, 1, 'Q', 0, '@', altGr}}, "@"},
		{[]event{{1, 1, 1, 0, 0, 0xd83d, 0}, {1, 1, 1, 0, 0, 0xde00, 0}}, "😀"},
		{[]event{{1, 1, 1, 0x12, 0, 0, leftAlt}, {1, 0, 1, 0x12, 0, 'é', 0}}, "é"}, // Alt with 0233
		{[]event{{1, 1, 1, 0x26, 0, 0, 0x100}, {1, 0, 1, 0x26, 0, 0, 0x100}}, "\x1b[A"},
		{[]event{{1, 1, 1, 0x28, 0, 0, leftAlt}, {1, 0, 1, 0x12, 0, 'é', 0}}, "é"}, // the same without NumLock
		{[]event{{1, 1, 1, 0x28, 0, 0, 0}, {1, 1, 1, 0x28, 0, 0, 0x100 | leftAlt}}, "\x1b[B\x1b[B"},
		{[]event{{1, 1, 2, 0x25, 0, 0, 0x100 | ctrl}}, "\x1b[1;5D\x1b[1;5D"},
		{[]event{{1, 1, 1, 0x27, 0, 0, 0x100 | shift}}, "\x1b[1;2C"},
		{[]event{{1, 1, 1, 9, 0, '\t', shift}}, "\x1b[Z"},
		{[]event{{1, 1, 1, 0x7b, 0, 0, 0}}, "\x1b[24~"},
		{[]event{{1, 1, 1, 0x10, 0, 0, shift}, {2, 1, 1, 'A', 0, 'a', 0}, {4, 1, 1, 0, 0, 0, 0}}, ""}, // Shift alone, the mouse, the window
	} {
		var got string
		for _, e := range c.events {
			got += e.text()
		}
		if got != c.want {
			t.Errorf("%+v gives %q, want %q", c.events, got, c.want)
		}
	}
}
