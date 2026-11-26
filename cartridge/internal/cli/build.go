package cli

import (
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "build abstraction",
	RunE: func(cmd *cobra.Command, args []string) error {
		make := exec.Command("make")
		make.Stdout = os.Stdout
		make.Stderr = os.Stderr
		make.Stdin = os.Stdin
		return make.Run()
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}
