package header

import (
	"encoding/binary"
	"fmt"
	"os"
)

// Load reads the first Size bytes of path into a Header.
// Since every Header field is a byte array, binary.Read just copies the
// file's bytes in order into the struct fields, with no endianness
// conversion happening at this stage.
func Load(path string) (*Header, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var h Header
	if err := binary.Read(f, binary.LittleEndian, &h); err != nil {
		return nil, fmt.Errorf("reading header: %w", err)
	}
	return &h, nil
}
