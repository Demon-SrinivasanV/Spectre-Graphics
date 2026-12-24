// Package assets carries the bundled fonts and art. The archive is produced by
// tools/pack; CREDITS.md lists where everything in it came from.
package assets

import _ "embed"

// Pak is the archive itself.
//
//go:embed spectre.pak
var Pak string
