// Command spectre is a studio for text and art in the terminal.
package main

import (
	"os"
	_ "time/tzdata" // so that clock --zone works where the system has no zone files

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/app"
)

func main() { os.Exit(app.Run(os.Args[1:])) }
