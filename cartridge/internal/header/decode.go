package header

import (
	"encoding/binary"
	"fmt"
)

// --- entry point (0x00) ---

// EntryInfo is the decoded form of the header's entry point field.
type EntryInfo struct {
	Valid  bool
	Raw    uint32
	Opcode string
}

// DecodeEntry only understands the one instruction a GBA header entry point
// is supposed to contain: an unconditional ARM "B <target>". It is not a
// general ARM disassembler.
func DecodeEntry(raw [4]byte) EntryInfo {
	v := binary.LittleEndian.Uint32(raw[:])
	valid := v&0xFF000000 == 0xEA000000 // cond=AL(1110), 101=branch, L=0

	info := EntryInfo{Valid: valid, Raw: v}
	if valid {
		offset := int32(v<<8) >> 8 // sign-extend the 24bit displacement
		target := 8 + offset*4     // PC-relative: PC = instruction addr + 8
		info.Opcode = fmt.Sprintf("b 0x%x", target)
	} else {
		info.Opcode = "??"
	}
	return info
}

// --- nintendo logo (0x04-0x9F) ---

// LogoInfo is the decoded form of the header's Nintendo logo field.
type LogoInfo struct {
	Valid     bool
	Debugging string
}

// DecodeLogo compares against ReferenceLogo, masking the two bytes GBATEK
// documents as legitimately variable (debug enable bits, cartridge key
// number bits) so a debug-enabled ROM isn't reported as corrupted.
func DecodeLogo(logo [156]byte) LogoInfo {
	masked, refMasked := logo, ReferenceLogo
	masked[0x98] &^= 0x84
	refMasked[0x98] &^= 0x84
	masked[0x9A] &^= 0x03
	refMasked[0x9A] &^= 0x03

	debugging := "disabled"
	if logo[0x98]&0x84 == 0x84 {
		debugging = "enabled"
	}

	return LogoInfo{Valid: masked == refMasked, Debugging: debugging}
}

// --- game code (0xAC) ---

// DecodeGameCode interprets the game code's category letter and
// destination/language letter, per GBATEK's documented convention.
func DecodeGameCode(code [4]byte) (date, language string) {
	switch code[0] {
	case 'A':
		date = "2001..2003 (old)"
	case 'B':
		date = "2003.. (new)"
	case 'F':
		date = "Famicom/Classic NES Series"
	case 'K':
		date = "Yoshi / Koro Koro Puzzle (accelerometer)"
	case 'P':
		date = "e-Reader"
	case 'R':
		date = "WarioWare Twisted (rumble + gyro)"
	case 'U':
		date = "Boktai (RTC + solar sensor)"
	case 'V':
		date = "Drill Dozer (rumble)"
	default:
		date = "unknown"
	}

	switch code[3] {
	case 'J':
		language = "Japan"
	case 'E':
		language = "USA/English"
	case 'P':
		language = "Europe/Elsewhere"
	case 'D':
		language = "German"
	case 'F':
		language = "French"
	case 'S':
		language = "Spanish"
	case 'I':
		language = "Italian"
	default:
		language = "unknown"
	}
	return date, language
}

// --- maker code (0xB0) ---

// KnownMakers is not exhaustive: only what the subject's own example
// confirms. Extend as you identify more codes against real cartridges.
var KnownMakers = map[string]string{
	"01": "Nintendo",
}

// DecodeMaker looks up the licensee behind a maker code.
func DecodeMaker(code [2]byte) string {
	if name, ok := KnownMakers[string(code[:])]; ok {
		return name
	}
	return "unknown"
}

// --- checksum (0xBD) ---

// ComputeChecksum implements GBATEK's header checksum:
//
//	chk=0; for i=0A0h to 0BCh: chk=chk-[i]; next; chk=(chk-19h) and 0FFh
//
// byte arithmetic in Go already wraps mod 256, so no explicit "& 0xFF" is
// needed.
func ComputeChecksum(h *Header) byte {
	var sum byte
	sub := func(bs []byte) {
		for _, b := range bs {
			sum -= b
		}
	}
	sub(h.GameTitle[:])
	sub(h.GameCode[:])
	sub(h.MakerCode[:])
	sum -= h.FixedValue
	sum -= h.UnitCode
	sum -= h.DeviceType
	sub(h.Reserved1[:])
	sum -= h.SoftwareVersion
	sum -= 0x19
	return sum
}

// AllZero reports whether every byte in bs is zero, used to validate
// reserved areas of the header.
func AllZero(bs []byte) bool {
	for _, b := range bs {
		if b != 0 {
			return false
		}
	}
	return true
}
