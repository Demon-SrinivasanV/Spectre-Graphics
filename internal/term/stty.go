//go:build !linux && !darwin && !freebsd && !netbsd && !openbsd && !dragonfly

package term

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Where the system itself has no calls for it, the stty command knows the size of a
// terminal and switches its keys: on Solaris, illumos, AIX and other rare systems, and in
// the windows of Git Bash, MSYS2 and Cygwin.
func stty(tty *os.File, args ...string) (string, error) {
	c := exec.Command("stty", args...)
	c.Stdin = tty
	b, err := c.Output()
	return strings.TrimSpace(string(b)), err
}

func sttySize(tty *os.File) (w, h int) {
	if s, err := stty(tty, "size"); err == nil {
		fmt.Sscan(s, &h, &w)
	}
	return w, h
}

func sttyRaw(tty *os.File) (func(), error) {
	old, err := stty(tty, "-g")
	if err != nil {
		return nil, errors.New("this system has no stty, so interactive keys are unavailable")
	}
	if _, err := stty(tty, "raw", "-echo", "opost"); err != nil {
		return nil, err
	}
	return func() { stty(tty, old) }, nil
}
