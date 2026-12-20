// Command ghctl is the command-line client of the hub and of the admin
// service of glasshouse. F006 adds the commands that read the hub.
package main

import (
	"fmt"
	"os"

	"github.com/scuq/glasshouse/internal/version"
)

const usage = `usage: ghctl COMMAND

commands:
  version   print the version
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version", "--version":
		fmt.Println(version.Version)
	default:
		fmt.Fprintf(os.Stderr, "ghctl: unknown command %q\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}
