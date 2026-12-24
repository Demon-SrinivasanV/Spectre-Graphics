package term

import (
	"os"
	"os/signal"
	"syscall"
	"unsafe"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
)

var (
	k32         = syscall.NewLazyDLL("kernel32.dll")
	pSetMode    = k32.NewProc("SetConsoleMode")
	pBufInfo    = k32.NewProc("GetConsoleScreenBufferInfo")
	pSetOutCP   = k32.NewProc("SetConsoleOutputCP")
	pGetOutCP   = k32.NewProc("GetConsoleOutputCP")
	vtSupported = false
)

func ttySize(f *os.File) (int, int) {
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
	var m uint32
	return syscall.GetConsoleMode(syscall.Handle(f.Fd()), &m) == nil
}

func setMode(f *os.File, m uint32) bool {
	r, _, _ := pSetMode.Call(f.Fd(), uintptr(m))
	return r != 0
}

// enableVT switches the console to UTF-8 and escape-code output.
func enableVT() func() {
	var m uint32
	if syscall.GetConsoleMode(syscall.Handle(os.Stdout.Fd()), &m) != nil {
		return func() {}
	}
	cp, _, _ := pGetOutCP.Call()
	pSetOutCP.Call(65001)
	vtSupported = setMode(os.Stdout, m|0x1|0x4)
	return func() {
		setMode(os.Stdout, m)
		if cp != 0 {
			pSetOutCP.Call(cp)
		}
	}
}

func rawMode() (func(), error) {
	var old uint32
	if err := syscall.GetConsoleMode(syscall.Handle(os.Stdin.Fd()), &old); err != nil {
		return nil, err
	}
	// Drop line input, echo and Ctrl-C processing; ask for escape-coded keys.
	setMode(os.Stdin, old&^(0x1|0x2|0x4|0x10|0x40)|0x80|0x200)
	return func() { setMode(os.Stdin, old) }, nil
}

func windowsDepth() col.Depth {
	if vtSupported || os.Getenv("ConEmuANSI") == "ON" || os.Getenv("ANSICON") != "" {
		return col.True
	}
	return col.Mono
}

func onSignal(stop chan<- os.Signal) { signal.Notify(stop, os.Interrupt) }
