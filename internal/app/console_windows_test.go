package app

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/term"
)

// console types into the console that this process is in, and reads what is on the screen.
type console struct {
	in, out *os.File
	k32     *syscall.LazyDLL
}

func (c *console) call(name string, a ...uintptr) uintptr {
	r, _, _ := c.k32.NewProc(name).Call(a...)
	return r
}

const (
	ctrl     = 0x8
	enhanced = 0x100 // what Windows says of the arrows and their neighbours
)

func (c *console) press(key, char uint16, with uint32) {
	for _, down := range []int32{1, 0} {
		e := struct {
			kind                   uint16
			down                   int32
			count, key, scan, char uint16
			with                   uint32
		}{1, down, 1, key, 0, char, with}
		var n uint32
		c.call("WriteConsoleInputW", c.in.Fd(), uintptr(unsafe.Pointer(&e)), 1, uintptr(unsafe.Pointer(&n)))
	}
}

// modes is everything about the console that a program may leave behind changed.
func (c *console) modes() (m [3]uint32) {
	syscall.GetConsoleMode(syscall.Handle(c.in.Fd()), &m[0])
	syscall.GetConsoleMode(syscall.Handle(c.out.Fd()), &m[1])
	m[2] = uint32(c.call("GetConsoleOutputCP"))
	return m
}

// text is what stands above the cursor.
func (c *console) text() string {
	var b struct {
		W, H, X, Y int16
		Attr       uint16
		Rest       [6]int16
	}
	c.call("GetConsoleScreenBufferInfo", c.out.Fd(), uintptr(unsafe.Pointer(&b)))
	var s strings.Builder
	line := make([]uint16, max(1, b.W))
	for y := 0; y <= int(b.Y); y++ {
		var n uint32
		c.call("ReadConsoleOutputCharacterW", c.out.Fd(), uintptr(unsafe.Pointer(&line[0])), uintptr(len(line)), uintptr(y)<<16, uintptr(unsafe.Pointer(&n)))
		s.WriteString(strings.TrimRight(string(utf16.Decode(line[:n])), " ") + "\n")
	}
	return s.String()
}

// patience is how long the test waits before it calls something broken. The computers that run
// it for GitHub can be slow.
const patience = 20 * time.Second

func eventually(what func() bool) bool {
	for end := time.Now().Add(patience); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if what() {
			return true
		}
	}
	return false
}

// TestConsole uses the program in a real console, key by key. A test has none of its own, so
// it starts itself once more in a new and hidden one.
func TestConsole(t *testing.T) {
	const inside = "SPECTRE_TEST_CONSOLE"
	if os.Getenv(inside) == "" {
		me, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		x := exec.Command(me, "-test.run=^TestConsole$", "-test.timeout=3m")
		x.Env = append(os.Environ(), inside+"=1", "TERM=")
		const newConsole = 0x10
		x.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: newConsole}
		if b, err := x.CombinedOutput(); err != nil {
			t.Errorf("%v\n%s", err, b)
		}
		return
	}
	c := &console{k32: syscall.NewLazyDLL("kernel32.dll")}
	var err error
	if c.in, err = os.OpenFile("CONIN$", os.O_RDWR, 0); err != nil {
		t.Fatal(err)
	}
	if c.out, err = os.OpenFile("CONOUT$", os.O_RDWR, 0); err != nil {
		t.Fatal(err)
	}
	defer func(a, b, c *os.File) { os.Stdin, os.Stdout, os.Stderr = a, b, c }(os.Stdin, os.Stdout, os.Stderr)
	os.Stdin, os.Stdout, os.Stderr = c.in, c.out, c.out
	wine := syscall.NewLazyDLL("ntdll.dll").NewProc("wine_get_version").Find() == nil
	before := c.modes()
	if wine && before[0] == 0 {
		t.Skip("Wine needs a display to open a console")
	}
	same := func(after string) {
		if m := c.modes(); m != before {
			t.Errorf("after %s, the console is set to %#x, not %#x as before", after, m, before)
		}
	}

	restore := term.Init()
	if !term.Escapes() {
		t.Fatalf("the console does not follow escape codes; it is set to %#x", c.modes())
	}
	s, err := term.Open(grid.Enc{})
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []struct {
		key, char uint16
		with      uint32
		want      term.Key
	}{
		{'A', 'a', 0, term.Key{R: 'a'}},
		{0, 'é', 0, term.Key{R: 'é'}},
		{0, '日', 0, term.Key{R: '日'}},
		{0, 0xd83d, 0, term.Key{}}, // 😀 comes in two halves
		{0, 0xde00, 0, term.Key{R: '😀'}},
		{'Z', 26, ctrl, term.Key{Name: "ctrl-z"}},
		{'C', 3, ctrl, term.Key{Name: "ctrl-c"}},
		{0x0d, '\r', 0, term.Key{Name: "enter"}},
		{0x09, '\t', 0, term.Key{Name: "tab"}},
		{0x08, 8, 0, term.Key{Name: "backspace"}},
		{0x1b, 27, 0, term.Key{Name: "esc"}},
		{0x26, 0, enhanced, term.Key{Name: "up"}},
		{0x25, 0, enhanced, term.Key{Name: "left"}},
		{0x2e, 0, enhanced, term.Key{Name: "delete"}},
		{0x22, 0, enhanced, term.Key{Name: "pgdn"}},
		{0x70, 0, 0, term.Key{Name: "f1"}},
		{'Q', 'q', 0, term.Key{R: 'q'}},
	} {
		if wine && k.char == 0 { // it does not make escape codes of keys
			continue
		}
		c.press(k.key, k.char, k.with)
		if k.want == (term.Key{}) {
			continue
		}
		select {
		case got := <-s.Keys:
			if got != k.want {
				t.Errorf("key %#x %q arrives as %+v, want %+v", k.key, rune(k.char), got, k.want)
			}
		case <-time.After(patience):
			t.Fatalf("key %#x %q never arrives", k.key, rune(k.char))
		}
	}
	if !wine { // there it comes too late, when nobody waits for it
		const ctrlBreak = 1
		c.call("GenerateConsoleCtrlEvent", ctrlBreak, 0)
		select {
		case got := <-s.Keys:
			if got.Name != "ctrl-c" {
				t.Errorf("Ctrl-Break arrives as %+v", got)
			}
		case <-time.After(patience):
			t.Error("Ctrl-Break does not stop anything")
		}
	}
	s.Close()
	restore()
	same("a screen")

	// run does what somebody does who starts the program and types. Unless they have left it by
	// themselves, a window that would close with the program waits.
	run := func(args []string, left bool, keys ...[3]uint16) (int, string) {
		t.Logf("spectre %s", strings.Join(args, " "))
		c.out.WriteString("\n") // away from what the last run has asked for
		done := make(chan int, 1)
		go func() { done <- Run(args) }()
		if len(keys) > 0 && !eventually(func() bool { return c.modes()[0] != before[0] }) {
			t.Fatalf("%q does not wait for keys", args)
		}
		for _, k := range keys {
			time.Sleep(80 * time.Millisecond)
			c.press(k[0], k[1], uint32(k[2]))
		}
		if term.Alone() && !left {
			if !eventually(func() bool { return strings.HasSuffix(c.text(), "Press any key to close this window.\n") }) {
				t.Errorf("%q does not wait before the window closes:\n%s", args, c.text())
			}
			time.Sleep(400 * time.Millisecond) // a key that comes at once may belong to what was before
			c.press('X', 'x', 0)
		}
		select {
		case code := <-done:
			same(strings.Join(args, " "))
			return code, c.text()
		case <-time.After(patience):
			t.Fatalf("%q does not end:\n%s", args, c.text())
		}
		return 0, ""
	}
	for _, k := range []struct {
		args string
		keys [][3]uint16
		left bool
		code int
		want func(text string) bool
	}{
		{"--depth mono Hi", nil, false, 0, func(s string) bool { return strings.Count(s, "█") > 20 }},
		{"studio Hi", [][3]uint16{{'U', 21, ctrl}, {'A', 'a'}, {'B', 'b'}, {0, 'é'}, {'Z', 26, ctrl}, {'Z', 26, ctrl}, {'Y', 25, ctrl}, {'C', 3, ctrl}}, false, 0,
			func(s string) bool { return strings.Contains(s, "\nspectre ab\n") }},
		{"play plasma", [][3]uint16{{'Q', 'q'}}, true, 0, nil},
		{"spin dots Work -- cmd /c echo done& exit 3", nil, false, 3, func(s string) bool { return strings.Contains(s, "\ndone") }},
		{"spin dots Work -- mklink", nil, false, 1, func(s string) bool { return strings.Contains(s, "cmd /c mklink") }},
		{"nonsense --wrong", nil, false, 1, func(s string) bool { return strings.Contains(s, "--wrong") }},
	} {
		code, text := run(strings.Fields(k.args), k.left, k.keys...)
		if code != k.code {
			t.Errorf("%s: code %d, want %d", k.args, code, k.code)
		}
		if wine { // it shows escape codes instead of following them
			continue
		}
		if k.want != nil && !k.want(text) || strings.Contains(text, "[") && k.want != nil {
			t.Errorf("%s: the screen shows\n%s", k.args, text)
		}
	}
}
