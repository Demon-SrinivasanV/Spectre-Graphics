package term

import (
	"errors"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
)

var (
	k32       = syscall.NewLazyDLL("kernel32.dll")
	pSetMode  = k32.NewProc("SetConsoleMode")
	pBufInfo  = k32.NewProc("GetConsoleScreenBufferInfo")
	pSetOutCP = k32.NewProc("SetConsoleOutputCP")
	pGetOutCP = k32.NewProc("GetConsoleOutputCP")
	pProcs    = k32.NewProc("GetConsoleProcessList")
	pToWide   = k32.NewProc("MultiByteToWideChar")
	pReadKeys = k32.NewProc("ReadConsoleInputW")
	pFileInfo = k32.NewProc("GetFileInformationByHandleEx")
	pAlloc    = k32.NewProc("GlobalAlloc")
	pLock     = k32.NewProc("GlobalLock")
	pUnlock   = k32.NewProc("GlobalUnlock")
	pFree     = k32.NewProc("GlobalFree")

	u32       = syscall.NewLazyDLL("user32.dll")
	pOpenClip = u32.NewProc("OpenClipboard")
	pShutClip = u32.NewProc("CloseClipboard")
	pWipeClip = u32.NewProc("EmptyClipboard")
	pSetClip  = u32.NewProc("SetClipboardData")
	pGetClip  = u32.NewProc("GetClipboardData")
)

// The bits of a console's mode.
const (
	inProcessed = 0x1
	inLine      = 0x2
	inEcho      = 0x4
	inMouse     = 0x10
	inQuickEdit = 0x40
	inExtended  = 0x80
	inEscapes   = 0x200

	outProcessed = 0x1
	outEscapes   = 0x4
	outNoReturn  = 0x8
)

func mode(f *os.File) (m uint32, ok bool) {
	ok = syscall.GetConsoleMode(syscall.Handle(f.Fd()), &m) == nil
	return m, ok
}

func setMode(f *os.File, m uint32) bool {
	r, _, _ := pSetMode.Call(f.Fd(), uintptr(m))
	return r != 0
}

// ---- windows that are not consoles ----------------------------------------------------------

var (
	ptyLock sync.Mutex
	ptys    = map[*os.File]bool{}
)

// isPty finds the windows of Git Bash, MSYS2 and Cygwin. To a Windows program they are
// pipes, but with a telling name: \msys-dd50a72ab4668b33-pty0-to-master.
func isPty(f *os.File) bool {
	ptyLock.Lock()
	defer ptyLock.Unlock()
	is, known := ptys[f]
	if !known {
		is = f != nil && namedPty(pipeName(f))
		ptys[f] = is
	}
	return is
}

func pipeName(f *os.File) string {
	if t, err := syscall.GetFileType(syscall.Handle(f.Fd())); err != nil || t != syscall.FILE_TYPE_PIPE {
		return ""
	}
	var b struct {
		Len  uint32
		Name [syscall.MAX_PATH]uint16
	}
	const fileNameInfo = 2
	if r, _, _ := pFileInfo.Call(f.Fd(), fileNameInfo, uintptr(unsafe.Pointer(&b)), unsafe.Sizeof(b)); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(b.Name[:min(int(b.Len/2), len(b.Name))])
}

// Asking such a window for its size starts a program, so it is asked once a second at most
// and, after the first time, in the background.
var ptySize struct {
	sync.Mutex
	w, h   int
	at     time.Time
	asking bool
}

func ptyDims(f *os.File) (int, int) {
	p := &ptySize
	p.Lock()
	defer p.Unlock()
	if p.at.IsZero() {
		p.w, p.h = sttySize(f)
		p.at = time.Now()
	} else if !p.asking && time.Since(p.at) > time.Second {
		p.asking = true
		go func() {
			w, h := sttySize(f)
			p.Lock()
			defer p.Unlock()
			if p.asking, p.at = false, time.Now(); w > 0 {
				p.w, p.h = w, h
			}
		}()
	}
	return p.w, p.h
}

// ---- size, modes, keys ----------------------------------------------------------------------

func ttySize(f *os.File) (int, int) {
	if isPty(f) {
		return ptyDims(f)
	}
	var b struct {
		SizeX, SizeY, CurX, CurY int16
		Attr                     uint16
		L, T, R, B               int16
		MaxX, MaxY               int16
	}
	if r, _, _ := pBufInfo.Call(f.Fd(), uintptr(unsafe.Pointer(&b))); r == 0 {
		return 0, 0
	}
	return int(b.R-b.L) + 1, int(b.B-b.T) + 1
}

func isTTY(f *os.File) bool {
	_, ok := mode(f)
	return ok || isPty(f)
}

var vt bool // the console has understood that it will get escape codes

// enableVT asks the console to follow escape codes.
func enableVT() func() {
	m, ok := mode(os.Stdout)
	if !ok {
		return func() {}
	}
	// A line feed has to begin a new line, whatever the program before us set up.
	vt = setMode(os.Stdout, m&^outNoReturn|outProcessed|outEscapes)
	return func() { setMode(os.Stdout, m) }
}

// lend sets the encoding that programs in this console go by. Our own output does not need
// it. Some programs change how keys and the mouse are read, cmd among them.
func lend() func() {
	m, ok := mode(os.Stdin)
	cp, _, _ := pGetOutCP.Call()
	pSetOutCP.Call(65001)
	return func() {
		if ok {
			setMode(os.Stdin, m)
		}
		if cp != 0 {
			pSetOutCP.Call(cp)
		}
	}
}

// legible takes b for text in the ANSI encoding of this computer.
func legible(b []byte) []byte {
	from := uintptr(unsafe.Pointer(&b[0]))
	n, _, _ := pToWide.Call(0, 0, from, uintptr(len(b)), 0, 0)
	if n == 0 {
		return b
	}
	u := make([]uint16, n)
	pToWide.Call(0, 0, from, uintptr(len(b)), uintptr(unsafe.Pointer(&u[0])), n)
	return []byte(string(utf16.Decode(u)))
}

func escapes() bool {
	return vt || isPty(os.Stdout) || os.Getenv("ConEmuANSI") == "ON" || os.Getenv("ANSICON") != ""
}

func rawMode() (func(), error) {
	old, ok := mode(os.Stdin)
	if !ok {
		if isPty(os.Stdin) {
			return sttyRaw(os.Stdin)
		}
		return nil, syscall.EINVAL
	}
	// No waiting for Enter, no echo, Ctrl-C is a key like others, a click does not stop
	// the output, and keys such as the arrows arrive as escape codes.
	m := old &^ (inProcessed | inLine | inEcho | inMouse)
	if old&inExtended != 0 { // otherwise the console keeps to itself what clicks do now
		m &^= inQuickEdit
	}
	if !setMode(os.Stdin, m|inEscapes) && !setMode(os.Stdin, m) {
		return nil, syscall.EINVAL
	}
	return func() { setMode(os.Stdin, old) }, nil
}

// event is what the console tells about a key, or about something else if kind is not 1.
type event struct {
	kind             uint16
	down             int32
	times, key, scan uint16
	char             uint16
	with             uint32
}

// What terminals send for keys that have no character.
var named = map[uint16]string{
	0x21: "5~", 0x22: "6~", 0x23: "F", 0x24: "H", 0x25: "D", 0x26: "A", 0x27: "C", 0x28: "B", 0x2d: "2~", 0x2e: "3~",
	0x70: "11~", 0x71: "12~", 0x72: "13~", 0x73: "14~", 0x74: "15~", 0x75: "17~", 0x76: "18~", 0x77: "19~",
	0x78: "20~", 0x79: "21~", 0x7a: "23~", 0x7b: "24~",
}

var half rune // the first half of a character whose second one is still to come

// text is what a terminal would send for the event. Most of the work is done already where
// the console has agreed to make escape codes of keys.
func (e *event) text() (s string) {
	const altKey, alt, ctrl, shift, apart = 0x12, 0x3, 0xc, 0x10, 0x100
	c := rune(e.char)
	switch {
	case e.kind != 1 || e.down == 0 && (e.key != altKey || c == 0): // a character that is typed as a number comes when Alt is let go
		return ""
	case c == 0 && (named[e.key] == "" || e.with&alt != 0 && e.with&apart == 0 && e.key < 0x70): // the digits of that number may be arrows too
		return ""
	case c == 0:
		s = named[e.key]
		if len(s) == 1 && e.with&ctrl != 0 {
			s = "1;5" + s
		} else if len(s) == 1 && e.with&shift != 0 {
			s = "1;2" + s
		}
		s = "\x1b[" + s
	case c == '\t' && e.with&shift != 0:
		s = "\x1b[Z"
	case c >= 0xd800 && c < 0xdc00:
		half = c
		return ""
	case utf16.IsSurrogate(c):
		s = string(utf16.DecodeRune(half, c))
	default:
		s = string(c)
	}
	if e.with&alt != 0 && e.with&ctrl == 0 && e.down != 0 && c != 0 { // both together are AltGr
		s = "\x1b" + s
	}
	return strings.Repeat(s, max(1, int(e.times)))
}

// readInput reads what is typed. It asks for keys, not for text: text would end at Ctrl-Z, as
// it did in DOS, and a call that began while the console was reading whole lines would go on
// waiting for Enter.
func readInput() ([]byte, error) {
	if _, ok := mode(os.Stdin); !ok {
		return readBytes()
	}
	for {
		var e [32]event
		var n uint32
		if r, _, err := pReadKeys.Call(os.Stdin.Fd(), uintptr(unsafe.Pointer(&e)), uintptr(len(e)), uintptr(unsafe.Pointer(&n))); r == 0 {
			return nil, err
		}
		var s string
		for i := range e[:n] {
			s += e[i].text()
		}
		if s != "" {
			return []byte(s), nil
		}
	}
}

func windowsDepth() col.Depth {
	if vt || os.Getenv("ConEmuANSI") == "ON" || os.Getenv("ANSICON") != "" {
		return col.True
	}
	return col.Mono
}

func onSignal(stop chan<- os.Signal) { signal.Notify(stop, os.Interrupt, syscall.SIGTERM) }

func pipeClosed(err error) bool {
	const brokenPipe, noData = syscall.Errno(109), syscall.Errno(232)
	return errors.Is(err, brokenPipe) || errors.Is(err, noData)
}

// ---- who started us -------------------------------------------------------------------------

// shell looks upwards from this program until it meets a shell, since a launcher may stand
// in between.
func shell() string {
	s, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(s)
	type process struct {
		parent uint32
		name   string
	}
	all := map[uint32]process{}
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(s, &e); err == nil; err = syscall.Process32Next(s, &e) {
		n := strings.ToLower(syscall.UTF16ToString(e.ExeFile[:]))
		all[e.ProcessID] = process{e.ParentProcessID, strings.TrimSuffix(n, ".exe")}
	}
	id := all[uint32(os.Getpid())].parent
	for i := 0; i < 6; i++ {
		p, ok := all[id]
		if !ok {
			return ""
		}
		switch p.name {
		case "cmd", "powershell", "pwsh", "bash", "sh", "zsh", "fish", "nu", "explorer":
			return p.name
		}
		id = p.parent
	}
	return ""
}

func alone() bool {
	var ids [2]uint32
	n, _, _ := pProcs.Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)))
	return n == 1 && Shell() != "" // nobody looks at the window of a scheduled task
}

// ---- clipboard --------------------------------------------------------------------------------

const unicodeText = 13

// openClipboard has to be followed by everything else on the same thread.
func openClipboard() bool {
	for i := 0; i < 10; i++ { // another program may be busy with it
		if r, _, _ := pOpenClip.Call(0); r != 0 {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

func copyText(s string) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	u, err := syscall.UTF16FromString(s)
	if err != nil || !openClipboard() {
		return false
	}
	defer pShutClip.Call()
	const moveable = 2
	h, _, _ := pAlloc.Call(moveable, uintptr(len(u)*2))
	if h == 0 {
		return false
	}
	if p, _, _ := pLock.Call(h); p != 0 {
		copy(unsafe.Slice((*uint16)(at(p)), len(u)), u)
		pUnlock.Call(h)
		pWipeClip.Call()
		if r, _, _ := pSetClip.Call(unicodeText, h); r != 0 {
			return true // the memory belongs to Windows now
		}
	}
	pFree.Call(h)
	return false
}

func pasteText() string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !openClipboard() {
		return ""
	}
	defer pShutClip.Call()
	h, _, _ := pGetClip.Call(unicodeText)
	if h == 0 {
		return ""
	}
	p, _, _ := pLock.Call(h)
	if p == 0 {
		return ""
	}
	defer pUnlock.Call(h)
	var u []uint16
	for i := uintptr(0); i < 1<<20; i++ {
		c := *(*uint16)(at(p + 2*i))
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return syscall.UTF16ToString(u)
}

// at makes a pointer out of an address that Windows gave us. The memory is not Go's, so
// nothing can move it.
func at(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }
