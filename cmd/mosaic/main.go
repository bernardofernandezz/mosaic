// Command mosaic shows what coding agents use, and runs the daemon that records it.
package main

import (
	"os"

	"github.com/bernardofernandezz/mosaic/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
