//go:build !linux && !darwin && !freebsd && !netbsd && !openbsd && !dragonfly && !windows

package term

import (
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
)

// Everything else (Solaris, illumos, AIX, Plan 9, WebAssembly…) goes through the stty
// command when there is one and otherwise behaves like a plain pipe.

var (
	ttyLock sync.Mutex
	ttys    = map[*os.File]bool{}
)

func isTTY(f *os.File) bool {
	ttyLock.Lock()
	defer ttyLock.Unlock()
	is, known := ttys[f]
	if !known {
		if st, err := f.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
			_, err = stty(f, "-g") // /dev/null is such a device, too
			is = err == nil
		}
		ttys[f] = is
	}
	return is
}

func ttySize(f *os.File) (w, h int) {
	if !isTTY(f) {
		return 0, 0
	}
	return sttySize(f)
}

func rawMode() (func(), error)       { return sttyRaw(os.Stdin) }
func enableVT() func()               { return func() {} }
func lend() func()                   { return func() {} }
func legible(b []byte) []byte        { return b }
func escapes() bool                  { return true }
func windowsDepth() col.Depth        { return col.Mono }
func onSignal(stop chan<- os.Signal) { signal.Notify(stop, os.Interrupt, syscall.SIGTERM) }
func readInput() ([]byte, error)     { return readBytes() }
func pipeClosed(error) bool          { return false }
func shell() string                  { return "" }
func alone() bool                    { return false }
func copyText(string) bool           { return false }
func pasteText() string              { return "" }
