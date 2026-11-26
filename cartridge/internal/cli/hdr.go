package cli

import "github.com/spf13/cobra"

var hdrCmd = &cobra.Command{
	Use:   "hdr",
	Short: "Cartridge header interface",
}

func init() {
	rootCmd.AddCommand(hdrCmd)
}
