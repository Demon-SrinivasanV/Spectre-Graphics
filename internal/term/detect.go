// Package term talks to the terminal: what it can show, how big it is, raw key
// input and flicker-free drawing. It uses only the standard library.
package term

import (
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
)

// Size returns the terminal's columns and rows, falling back to the COLUMNS and
// LINES variables and finally to 80×24.
func Size() (w, h int) {
	for _, f := range []*os.File{os.Stdout, os.Stderr, os.Stdin} {
		if w, h = ttySize(f); w > 0 && h > 0 {
			return w, h
		}
	}
	w, _ = strconv.Atoi(os.Getenv("COLUMNS"))
	h, _ = strconv.Atoi(os.Getenv("LINES"))
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 24
	}
	return w, h
}

// IsTTY reports whether f is an interactive terminal.
func IsTTY(f *os.File) bool { return isTTY(f) }

// Depth works out how many colours to use. The rules follow the common
// conventions: NO_COLOR and FORCE_COLOR first, then what the terminal claims.
func Depth(tty bool) col.Depth {
	env := os.Getenv
	switch strings.ToLower(env("SPECTRE_COLOR")) {
	case "none", "0", "mono":
		return col.Mono
	case "16":
		return col.C16
	case "256":
		return col.C256
	case "true", "24", "24bit", "truecolor", "full":
		return col.True
	}
	force := env("FORCE_COLOR")
	if force == "" && env("CLICOLOR_FORCE") != "" && env("CLICOLOR_FORCE") != "0" {
		force = "1"
	}
	switch force {
	case "0", "false":
		return col.Mono
	case "2":
		return col.C256
	case "3":
		return col.True
	}
	if env("NO_COLOR") != "" {
		return col.Mono
	}
	if !tty && force == "" {
		return col.Mono
	}
	d := claimed()
	if d == col.Mono && force != "" {
		d = col.C16
	}
	return d
}

// Claimed is the depth the environment advertises, ignoring NO_COLOR and pipes.
func Claimed() col.Depth { return claimed() }

func claimed() col.Depth {
	t := strings.ToLower(os.Getenv("TERM"))
	ct := strings.ToLower(os.Getenv("COLORTERM"))
	switch {
	case ct == "truecolor" || ct == "24bit":
		return col.True
	case os.Getenv("WT_SESSION") != "" || os.Getenv("KONSOLE_VERSION") != "" || os.Getenv("KITTY_WINDOW_ID") != "":
		return col.True
	case strings.Contains(t, "direct") || strings.Contains(t, "truecolor"):
		return col.True
	}
	for _, k := range []string{"kitty", "alacritty", "wezterm", "ghostty", "foot", "contour", "rio"} {
		if strings.Contains(t, k) {
			return col.True
		}
	}
	switch os.Getenv("TERM_PROGRAM") {
	case "iTerm.app", "WezTerm", "vscode", "Hyper", "ghostty", "mintty", "Tabby", "rio", "WarpTerminal":
		return col.True
	case "Apple_Terminal":
		// Terminal.app gained 24-bit colour in macOS 26 (build 460 and later).
		v, _ := strconv.Atoi(strings.SplitN(os.Getenv("TERM_PROGRAM_VERSION"), ".", 2)[0])
		if v >= 460 {
			return col.True
		}
		return col.C256
	}
	if v, _ := strconv.Atoi(os.Getenv("VTE_VERSION")); v >= 3600 {
		return col.True
	}
	if runtime.GOOS == "windows" {
		return windowsDepth()
	}
	switch {
	case t == "" || t == "dumb":
		return col.Mono
	case strings.Contains(t, "256color"):
		return col.C256
	case t == "vt100" || t == "vt102" || t == "vt220" || t == "vt52":
		return col.Mono
	}
	return col.C16
}

// Light reports whether the terminal says that its background is light. Most
// say nothing, and most are dark.
func Light() bool {
	switch strings.ToLower(os.Getenv("SPECTRE_BACKGROUND")) {
	case "light":
		return true
	case "dark":
		return false
	}
	v := os.Getenv("COLORFGBG") // foreground;background as palette numbers
	switch v[strings.LastIndexByte(v, ';')+1:] {
	case "7", "15":
		return true
	}
	return false
}

// UTF8 reports whether block and box characters are safe to print.
func UTF8() bool {
	switch strings.ToLower(os.Getenv("SPECTRE_CHARSET")) {
	case "ascii":
		return false
	case "utf8", "utf-8", "unicode":
		return true
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" || runtime.GOOS == "darwin" {
		return true
	}
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := os.Getenv(k); v != "" {
			v = strings.ToLower(v)
			return strings.Contains(v, "utf-8") || strings.Contains(v, "utf8")
		}
	}
	// No locale at all is typical of containers, whose terminals are modern.
	return os.Getenv("TERM") != "linux" && os.Getenv("TERM") != "vt100"
}
