package cli

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"cartridge/internal/header"
)

var (
	genBinaryPath string
	genOutputPath string
	genName       string
)

var genCmd = &cobra.Command{
	Use:   "gen",
	Short: "header generation",
	RunE: func(cmd *cobra.Command, args []string) error {
		payload, err := os.ReadFile(genBinaryPath)
		if err != nil {
			return err
		}

		name := genName
		if name == "" {
			base := filepath.Base(genBinaryPath)
			name = strings.TrimSuffix(base, filepath.Ext(base))
		}

		h := header.Build(name)

		out, err := os.Create(genOutputPath)
		if err != nil {
			return err
		}
		defer out.Close()

		if err := binary.Write(out, binary.LittleEndian, &h); err != nil {
			return err
		}
		_, err = out.Write(payload)
		return err
	},
}

func init() {
	genCmd.Flags().StringVarP(&genBinaryPath, "binary", "b", "", "input binary file")
	genCmd.Flags().StringVarP(&genOutputPath, "output", "o", "", "ouput filename")
	genCmd.Flags().StringVarP(&genName, "name", "n", "", "internal cartridge name (default: filename)")
	genCmd.MarkFlagRequired("binary")
	genCmd.MarkFlagRequired("output")
	hdrCmd.AddCommand(genCmd)
}
