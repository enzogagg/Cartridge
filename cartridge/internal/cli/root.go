// Package cli wires up the cartridge command tree (cobra) and renders
// command output. It is the only package allowed to import cobra or to
// know about terminal/tree formatting; header-parsing logic itself lives
// in the header package.
package cli

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "cartridge",
	Short: "Cartridge SDK CLI entry",
	// cobra already prints RunE errors itself; the usage block is only
	// useful for argument/flag mistakes, not runtime errors like a
	// missing file, so it's silenced here rather than on every command.
	SilenceUsage: true,
}

// Execute runs the cartridge CLI, routing os.Args to the right subcommand.
func Execute() error {
	return rootCmd.Execute()
}
