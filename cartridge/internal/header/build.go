package header

import (
	"encoding/binary"
	"strings"
)

// Build assembles a header that will pass the two checks the BIOS actually
// enforces (logo, checksum) plus the required fixed value, for an internal
// cartridge name. Fields that aren't enforced (game/maker code) get honest
// placeholders instead of impersonating a real publisher.
func Build(name string) Header {
	var h Header

	binary.LittleEndian.PutUint32(h.EntryPoint[:], 0xEA00002E) // b 0xc0, code right after header
	h.NintendoLogo = ReferenceLogo

	copy(h.GameTitle[:], strings.ToUpper(name))
	copy(h.GameCode[:], deriveGameCode(name))
	copy(h.MakerCode[:], "00")

	h.FixedValue = 0x96

	h.Checksum = ComputeChecksum(&h)
	return h
}

// deriveGameCode builds a 4-char placeholder: category 'A', two letters
// pulled from name (padded with 'X'), destination 'E' (English).
func deriveGameCode(name string) string {
	upper := strings.ToUpper(name)
	letters := make([]byte, 0, 2)
	for i := 0; i < len(upper) && len(letters) < 2; i++ {
		if c := upper[i]; c >= 'A' && c <= 'Z' {
			letters = append(letters, c)
		}
	}
	for len(letters) < 2 {
		letters = append(letters, 'X')
	}
	return "A" + string(letters) + "E"
}
