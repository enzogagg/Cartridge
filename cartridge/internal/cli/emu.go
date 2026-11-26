package cli

import (
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

// romFile matches the $(TARGET).gba convention used by the game's Makefile.
const (
	romFile     = "game.gba"
	emulatorBin = "mGBA" // open-source, HLE BIOS, no Nintendo firmware needed
)

var emuCmd = &cobra.Command{
	Use:   "emu",
	Short: "start the emulator",
	RunE: func(cmd *cobra.Command, args []string) error {
		emu := exec.Command(emulatorBin, romFile)
		emu.Stdout = os.Stdout
		emu.Stderr = os.Stderr
		return emu.Run()
	},
}

func init() {
	rootCmd.AddCommand(emuCmd)
}
