package header

import (
	"encoding/binary"
	"testing"
)

// Reference values transcribed verbatim from the subject's own documented
// example (a Super Mario Advance 2 cartridge header dumped by the author),
// not from any redistributed ROM file. This cross-checks our decoding
// against a real, hardware-verified header without us ever touching the
// actual ROM.
func TestAgainstSubjectReference(t *testing.T) {
	var h Header
	binary.LittleEndian.PutUint32(h.EntryPoint[:], 0xea00002e)
	copy(h.GameTitle[:], "SUPER MARIOB")
	copy(h.GameCode[:], "AA2E")
	copy(h.MakerCode[:], "01")
	h.FixedValue = 0x96
	// UnitCode, DeviceType, Reserved1, SoftwareVersion: documented as
	// 00h/00h/valid(zero)/00h, which is the Header zero value already.

	entry := DecodeEntry(h.EntryPoint)
	if !entry.Valid || entry.Opcode != "b 0xc0" {
		t.Errorf("entry: got valid=%v opcode=%q, want valid=true opcode=\"b 0xc0\"", entry.Valid, entry.Opcode)
	}

	date, lang := DecodeGameCode(h.GameCode)
	if date != "2001..2003 (old)" || lang != "USA/English" {
		t.Errorf("game code: got date=%q language=%q, want \"2001..2003 (old)\" / \"USA/English\"", date, lang)
	}

	if dev := DecodeMaker(h.MakerCode); dev != "Nintendo" {
		t.Errorf("maker: got %q, want \"Nintendo\"", dev)
	}

	if got := ComputeChecksum(&h); got != 0x8e {
		t.Errorf("checksum: got 0x%02x, want 0x8e (subject documents rom=8e, our=8e)", got)
	}
}
