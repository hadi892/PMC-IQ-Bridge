package dvbs

import "fmt"

const (
	TransportPacketSize = 188
	SyncByte            = 0x47
	InvertedSyncByte    = 0xB8
	packetsPerGroup     = 8
)

// RandomizeGroup applies DVB-S energy dispersal to exactly eight MPEG-TS
// packets. The operation is its own inverse when applied to an already
// randomized group. Input packets must each begin with the MPEG-TS sync byte.
func RandomizeGroup(input []byte) ([]byte, error) {
	if len(input) != packetsPerGroup*TransportPacketSize {
		return nil, fmt.Errorf("DVB-S energy dispersal requires exactly %d bytes, got %d", packetsPerGroup*TransportPacketSize, len(input))
	}

	out := append([]byte(nil), input...)
	for packet := 0; packet < packetsPerGroup; packet++ {
		offset := packet * TransportPacketSize
		expected := byte(SyncByte)
		if packet == 0 && input[offset] == InvertedSyncByte {
			expected = byte(InvertedSyncByte)
		}
		if input[offset] != expected {
			return nil, fmt.Errorf("packet %d: invalid MPEG-TS sync byte 0x%02X", packet, input[offset])
		}
	}

	// ETSI EN 300 421: the first sync byte in each group is inverted.
	if input[0] == SyncByte {
		out[0] = InvertedSyncByte
	} else {
		out[0] = SyncByte
	}

	// The DVB-S PRBS is x^15 + x^14 + 1, initialized with
	// 100101010000000. This register representation is equivalent to the ETSI loading sequence
	// and matches the read-only KISS-DVB derandomizer implementation.
	reg := uint16(0x00A9)
	clockByte := func() byte {
		var value byte
		for bit := 0; bit < 8; bit++ {
			feedback := byte(((reg >> 13) ^ (reg >> 14)) & 1)
			reg = ((reg << 1) | uint16(feedback)) & 0x7FFF
			value = (value << 1) | feedback
		}
		return value
	}

	for packet := 0; packet < packetsPerGroup; packet++ {
		offset := packet * TransportPacketSize
		if packet > 0 {
			// PRBS continues through the seven unrandomized sync bytes.
			_ = clockByte()
		}
		for i := 1; i < TransportPacketSize; i++ {
			out[offset+i] ^= clockByte()
		}
	}
	return out, nil
}
