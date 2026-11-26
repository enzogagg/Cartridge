package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"cartridge/internal/header"
)

var dumpCmd = &cobra.Command{
	Use:   "dump [GBA_FILES]...",
	Short: "dump / display cartridge header information",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		for _, path := range args {
			h, err := header.Load(path)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			printHeaderTree(path, h)
		}
		return nil
	},
}

func init() {
	hdrCmd.AddCommand(dumpCmd)
}

func validStr(ok bool) string {
	if ok {
		return "valid"
	}
	return "invalid"
}

// printHeaderTree mirrors the fixed, known shape of a GBA header: there is
// no reason to build a generic tree-printer for a structure that never
// varies, so each line is written out explicitly.
func printHeaderTree(name string, h *header.Header) {
	fmt.Printf("%s:\n", name)

	entry := header.DecodeEntry(h.EntryPoint)
	fmt.Println("├── entry")
	fmt.Printf("│   ├── valid: %s\n", validStr(entry.Valid))
	fmt.Printf("│   ├── raw: 0x%08x\n", entry.Raw)
	fmt.Printf("│   └── opcode: %s\n", entry.Opcode)

	logo := header.DecodeLogo(h.NintendoLogo)
	fmt.Println("├── nintendo logo:")
	fmt.Printf("│   ├── status: %s\n", validStr(logo.Valid))
	fmt.Printf("│   └── debugging: %s\n", logo.Debugging)

	title := strings.TrimRight(string(h.GameTitle[:]), "\x00")
	fmt.Printf("├── game title: %s\n", title)

	date, language := header.DecodeGameCode(h.GameCode)
	fmt.Println("├── game code:")
	fmt.Printf("│   ├── code: %s\n", string(h.GameCode[:]))
	fmt.Printf("│   ├── date: %s\n", date)
	fmt.Printf("│   └── language: %s\n", language)

	fmt.Println("├── marker code:")
	fmt.Printf("│   ├── id: %s\n", string(h.MakerCode[:]))
	fmt.Printf("│   └── developer: %s\n", header.DecodeMaker(h.MakerCode))

	fmt.Printf("├── fixed value: %s (%02xh)\n", validStr(h.FixedValue == 0x96), h.FixedValue)
	fmt.Printf("├── unit code: %02x\n", h.UnitCode)
	fmt.Printf("├── device type: %02xh\n", h.DeviceType)
	fmt.Printf("├── reserved: %s\n", validStr(header.AllZero(h.Reserved1[:]) && header.AllZero(h.Reserved2[:])))
	fmt.Printf("├── software_ver: %02xh\n", h.SoftwareVersion)

	ourChecksum := header.ComputeChecksum(h)
	fmt.Println("└── checksum:")
	fmt.Printf("    ├── valid: %s\n", validStr(ourChecksum == h.Checksum))
	fmt.Printf("    ├── rom: %02x\n", h.Checksum)
	fmt.Printf("    └── our: %02x\n", ourChecksum)
}
