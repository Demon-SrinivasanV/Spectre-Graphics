//go:build !linux && !darwin && !freebsd && !netbsd && !openbsd && !dragonfly && !windows

package term

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
)

// Everything else (Solaris, illumos, AIX, Plan 9, WebAssembly…) goes through
// the stty command when there is one and otherwise behaves like a plain pipe.

func stty(args ...string) (string, error) {
	c := exec.Command("stty", args...)
	c.Stdin = os.Stdin
	b, err := c.Output()
	return strings.TrimSpace(string(b)), err
}

func ttySize(f *os.File) (w, h int) {
	if f != os.Stdin || !isTTY(f) {
		return 0, 0
	}
	if s, err := stty("size"); err == nil {
		fmt.Sscan(s, &h, &w)
	}
	return w, h
}

func isTTY(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func rawMode() (func(), error) {
	old, err := stty("-g")
	if err != nil {
		return nil, errors.New("this system has no stty, so interactive keys are unavailable")
	}
	if _, err := stty("raw", "-echo", "opost"); err != nil {
		return nil, err
	}
	return func() { stty(old) }, nil
}

func enableVT() func()               { return func() {} }
func windowsDepth() col.Depth        { return col.C16 }
func onSignal(stop chan<- os.Signal) { signal.Notify(stop, os.Interrupt) }
