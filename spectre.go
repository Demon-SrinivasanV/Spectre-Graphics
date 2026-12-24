// Package spectre draws big letters, ASCII art, boxes and terminal animations.
//
// It gives Go programs everything the spectre command can do, without having to
// install or start it. The words are the same as on the command line:
//
//	banner, err := spectre.Render("-f", "slant", "-c", "fire", "Hello")
//
// Fonts and drawings are part of the package, so nothing is loaded from disk or
// from the network. Run "spectre help" for the commands and options, or read
// them with spectre.Render("help", "options").
package spectre

import (
	"io"
	"strings"
	"sync"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/app"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
)

var mu sync.Mutex

// Render returns what a spectre command line prints: text with colour codes, one
// line per row. It lays out for 80 columns in full colour, unless options such
// as "--width", "100" or "--depth", "mono" say otherwise. The settings file of
// the person at the keyboard has no influence on the result.
//
// Moving things are drawn as they look when they have finished. An option that
// saves a file, such as "-o", does so here as well.
//
// Render may be called from several goroutines; the calls wait for each other.
func Render(args ...string) (string, error) {
	return RenderFrom(strings.NewReader(""), args...)
}

// RenderFrom is like Render for command lines that read standard input, such as
// "paint" and "box".
func RenderFrom(in io.Reader, args ...string) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	b, err := app.Render(80, 24, in, args)
	return string(b), err
}

// Run does what the spectre command does, with the real terminal and the
// person's own settings, and returns the exit code. It is the way to show
// something that moves:
//
//	spectre.Run("play", "donut", "--secs", "5")
func Run(args ...string) int {
	mu.Lock()
	defer mu.Unlock()
	return app.Run(args)
}

// Fonts lists the names of all fonts that come with the package.
func Fonts() []string {
	mu.Lock()
	defer mu.Unlock()
	var o []string
	for _, i := range font.All() {
		o = append(o, i.ID)
	}
	return o
}
