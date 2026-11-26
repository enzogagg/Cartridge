// Command cartridge is the entry point of the Cartridge SDK CLI.
package main

import (
	"os"

	"cartridge/internal/cli"
)

func main() {
	// cli.Execute already prints any error itself (that's cobra's job);
	// main only needs to turn a non-nil error into a failing exit code.
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
