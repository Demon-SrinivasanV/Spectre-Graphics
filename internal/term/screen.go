package term

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// Init prepares standard output (on Windows: UTF-8 and escape codes) and
// returns a function that puts everything back.
func Init() func() { return enableVT() }

// Key is one keypress: a printable rune, or a named key with R == 0.
type Key struct {
	R    rune
	Name string // "up", "enter", "esc", "ctrl-r", "f1", …
}

// Screen owns the terminal while something full-screen is running.
type Screen struct {
	Enc     grid.Enc
	Keys    chan Key
	W, H    int
	prev    *grid.Grid
	buf     []byte
	restore func()
	once    sync.Once
	sig     chan os.Signal
	Quit    chan struct{} // closed when the process is asked to stop
	checked time.Time
	inline  bool
}

// Open switches to the alternate screen, hides the cursor and starts reading keys.
func Open(enc grid.Enc) (*Screen, error) { return start(enc, 0) }

// Inline makes room for h rows below the prompt and animates there. Close wipes
// them again and leaves the cursor where they began.
func Inline(enc grid.Enc, h int) (*Screen, error) { return start(enc, h) }

func start(enc grid.Enc, rows int) (*Screen, error) {
	s := &Screen{Enc: enc, Keys: make(chan Key, 64), Quit: make(chan struct{}), sig: make(chan os.Signal, 2), inline: rows > 0}
	s.W, s.H = Size()
	restore, err := rawMode()
	if err != nil {
		restore = func() {}
	}
	s.restore = restore
	if s.inline {
		os.Stdout.WriteString("\x1b[?25l\x1b[?7l" + strings.Repeat("\n", rows) + "\x1b[" + strconv.Itoa(rows) + "A")
	} else {
		os.Stdout.WriteString("\x1b[?1049h\x1b[?25l\x1b[?7l\x1b[0m\x1b[2J")
	}
	onSignal(s.sig)
	go func() {
		<-s.sig
		close(s.Quit)
	}()
	if err == nil {
		go s.read()
	}
	return s, nil
}

// Close puts the terminal back exactly as it was. Safe to call twice.
func (s *Screen) Close() {
	s.once.Do(func() {
		if s.inline {
			os.Stdout.WriteString("\r\x1b[0m\x1b[J\x1b[?7h\x1b[?25h")
		} else {
			os.Stdout.WriteString("\x1b[0m\x1b[?7h\x1b[?25h\x1b[?1049l")
		}
		s.restore()
	})
}

// Resized re-reads the terminal size a few times a second and reports changes.
func (s *Screen) Resized() bool {
	if time.Since(s.checked) < 200*time.Millisecond {
		return false
	}
	s.checked = time.Now()
	w, h := Size()
	if w == s.W && h == s.H {
		return false
	}
	s.W, s.H, s.prev = w, h, nil
	return true
}

// Draw shows g, sending only the cells that changed, inside a synchronised
// update so terminals that support it never show a half-drawn frame.
func (s *Screen) Draw(g *grid.Grid) {
	b := append(s.buf[:0], "\x1b[?2026h"...)
	switch {
	case s.inline && s.prev == nil:
		b = append(b, "\x1b[0m\x1b[J"...)
	case s.prev == nil:
		b = append(b, "\x1b[0m\x1b[2J"...)
	}
	if s.inline {
		b = s.Enc.DiffHere(b, g, s.prev)
	} else {
		b = s.Enc.Diff(b, g, s.prev, 0, 0)
	}
	b = append(b, "\x1b[?2026l"...)
	os.Stdout.Write(b)
	s.buf = b
	if s.prev == nil || s.prev.W != g.W || s.prev.H != g.H {
		s.prev = g.Clone()
	} else {
		copy(s.prev.C, g.C)
	}
}

// Redraw forces the next Draw to repaint everything.
func (s *Screen) Redraw() { s.prev = nil }

func (s *Screen) read() {
	b := make([]byte, 0, 256)
	in := make(chan []byte)
	go func() {
		for {
			t := make([]byte, 128)
			n, err := os.Stdin.Read(t)
			if n > 0 {
				in <- t[:n]
			}
			if err != nil {
				close(in)
				return
			}
		}
	}()
	for {
		var ok bool
		var t []byte
		if len(b) > 0 && b[0] == 0x1b {
			// A lone ESC and the start of a sequence look alike: wait briefly.
			select {
			case t, ok = <-in:
				if !ok {
					return
				}
				b = append(b, t...)
			case <-time.After(30 * time.Millisecond):
				k, n := parseKey(b, true)
				b = b[n:]
				if k != (Key{}) {
					s.Keys <- k
				}
				continue
			}
		} else {
			if t, ok = <-in; !ok {
				return
			}
			b = append(b, t...)
		}
		for len(b) > 0 {
			k, n := parseKey(b, false)
			if n == 0 {
				break
			}
			b = b[n:]
			if k != (Key{}) {
				s.Keys <- k
			}
		}
	}
}

var csiKeys = map[string]string{
	"A": "up", "B": "down", "C": "right", "D": "left", "H": "home", "F": "end", "Z": "shift-tab",
	"1~": "home", "2~": "insert", "3~": "delete", "4~": "end", "5~": "pgup", "6~": "pgdn", "7~": "home", "8~": "end",
	"11~": "f1", "12~": "f2", "13~": "f3", "14~": "f4", "15~": "f5", "17~": "f6", "18~": "f7", "19~": "f8",
	"20~": "f9", "21~": "f10", "23~": "f11", "24~": "f12",
	"1;5A": "ctrl-up", "1;5B": "ctrl-down", "1;5C": "ctrl-right", "1;5D": "ctrl-left",
	"1;2A": "shift-up", "1;2B": "shift-down", "1;2C": "shift-right", "1;2D": "shift-left",
}

// parseKey decodes one key from b and says how many bytes it used; 0 means more
// input is needed. With final set, a lone ESC is reported as the Escape key.
func parseKey(b []byte, final bool) (Key, int) {
	c := b[0]
	switch {
	case c == 0x1b:
		if len(b) == 1 {
			if final {
				return Key{Name: "esc"}, 1
			}
			return Key{}, 0
		}
		if b[1] == '[' {
			for i := 2; i < len(b); i++ {
				if b[i] >= 0x40 && b[i] <= 0x7e {
					return Key{Name: csiKeys[string(b[2:i+1])]}, i + 1
				}
			}
			if final {
				return Key{}, len(b)
			}
			return Key{}, 0
		}
		if b[1] == 'O' {
			if len(b) < 3 {
				if final {
					return Key{}, 2
				}
				return Key{}, 0
			}
			if b[2] >= 'P' && b[2] <= 'S' {
				return Key{Name: "f" + string(b[2]-'P'+'1')}, 3
			}
			return Key{Name: csiKeys[string(b[2:3])]}, 3
		}
		if b[1] == 0x1b {
			return Key{Name: "esc"}, 1
		}
		k, n := parseKey(b[1:], final)
		if n == 0 {
			return Key{}, 0
		}
		if k.Name == "" {
			return Key{Name: "alt-" + string(k.R)}, n + 1
		}
		return Key{Name: "alt-" + k.Name}, n + 1
	case c == '\r' || c == '\n':
		return Key{Name: "enter"}, 1
	case c == '\t':
		return Key{Name: "tab"}, 1
	case c == 0x7f || c == 8:
		return Key{Name: "backspace"}, 1
	case c == 0:
		return Key{Name: "ctrl-space"}, 1
	case c < 32:
		return Key{Name: "ctrl-" + string(rune('a'+c-1))}, 1
	}
	if !utf8.FullRune(b) && !final {
		return Key{}, 0
	}
	r, n := utf8.DecodeRune(b)
	return Key{R: r}, n
}
