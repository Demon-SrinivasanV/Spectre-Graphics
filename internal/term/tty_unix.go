//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package term

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
)

func ioctl(fd, req uintptr, p unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(p)); e != 0 {
		return e
	}
	return nil
}

func ttySize(f *os.File) (int, int) {
	var ws struct{ Row, Col, X, Y uint16 }
	if ioctl(f.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&ws)) != nil {
		return 0, 0
	}
	return int(ws.Col), int(ws.Row)
}

func isTTY(f *os.File) bool {
	var t syscall.Termios
	return ioctl(f.Fd(), ioGet, unsafe.Pointer(&t)) == nil
}

func rawMode() (func(), error) {
	fd := os.Stdin.Fd()
	var old syscall.Termios
	if err := ioctl(fd, ioGet, unsafe.Pointer(&old)); err != nil {
		return nil, err
	}
	t := old
	t.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	t.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	t.Cc[syscall.VMIN] = 1
	t.Cc[syscall.VTIME] = 0
	if err := ioctl(fd, ioSet, unsafe.Pointer(&t)); err != nil {
		return nil, err
	}
	return func() { ioctl(fd, ioSet, unsafe.Pointer(&old)) }, nil
}

func enableVT() func()        { return func() {} }
func lend() func()            { return func() {} }
func legible(b []byte) []byte { return b }
func escapes() bool           { return true }
func windowsDepth() col.Depth { return col.Mono }

func onSignal(stop chan<- os.Signal) {
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
}

func readInput() ([]byte, error) { return readBytes() }
func pipeClosed(err error) bool  { return errors.Is(err, syscall.EPIPE) }
func alone() bool                { return false }

// shell tells PowerShell from all others, which are alike enough.
func shell() string {
	if os.Getenv("PSModulePath") == "" { // it hands that on to whatever it starts
		return ""
	}
	b, _ := exec.Command("ps", "-o", "comm=", "-p", strconv.Itoa(os.Getppid())).Output()
	if n := filepath.Base(strings.TrimSpace(string(b))); strings.HasPrefix(n, "pwsh") {
		return "pwsh"
	}
	return ""
}

// copyText hands s to the program that keeps the clipboard, if there is one.
func copyText(s string) bool {
	tools := [][]string{{"pbcopy"}}
	if runtime.GOOS != "darwin" {
		tools = nil
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			tools = append(tools, []string{"wl-copy"})
		}
		if os.Getenv("DISPLAY") != "" {
			tools = append(tools, []string{"xclip", "-selection", "clipboard"}, []string{"xsel", "--clipboard", "--input"})
		}
	}
	for _, t := range tools {
		c := exec.Command(t[0], t[1:]...)
		c.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8") // pbcopy goes by it
		c.Stdin = strings.NewReader(s)
		if c.Run() == nil {
			return true
		}
	}
	return false
}

// The terminals of these systems paste by themselves.
func pasteText() string { return "" }
