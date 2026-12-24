//go:build darwin || freebsd || netbsd || openbsd || dragonfly

package term

import "syscall"

const ioGet, ioSet = syscall.TIOCGETA, syscall.TIOCSETA
