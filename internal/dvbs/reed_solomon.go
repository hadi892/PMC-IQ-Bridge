package dvbs

import "fmt"

const (
	RSDataBytes    = 188
	RSParityBytes  = 16
	RSPacketBytes  = RSDataBytes + RSParityBytes
	rsFieldPoly    = 0x11D
)

var (
	rsExp [512]byte
	rsLog [256]byte
	rsGenerator [RSParityBytes + 1]byte
)

func init() {
	// GF(256), primitive polynomial x^8+x^4+x^3+x^2+1 (0x11D).
	x := 1
	for i := 0; i < 255; i++ {
		rsExp[i] = byte(x)
		rsLog[byte(x)] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= rsFieldPoly
		}
	}
	for i := 255; i < len(rsExp); i++ {
		rsExp[i] = rsExp[i-255]
	}

	// g(x) = product (x + alpha^i), i=0..15.
	poly := []byte{1}
	for i := 0; i < RSParityBytes; i++ {
		root := rsExp[i]
		next := make([]byte, len(poly)+1)
		for j, coefficient := range poly {
			next[j] ^= coefficient
			next[j+1] ^= gfMul(coefficient, root)
		}
		poly = next
	}
	copy(rsGenerator[:], poly)
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return rsExp[int(rsLog[a])+int(rsLog[b])]
}

// EncodeRSPacket encodes one randomized 188-byte DVB-S transport packet
// as a systematic shortened RS(204,188,T=8) codeword. The sync byte is
// included in the Reed-Solomon calculation, as required by EN 300 421.
func EncodeRSPacket(packet []byte) ([]byte, error) {
	if len(packet) != RSDataBytes {
		return nil, fmt.Errorf("DVB-S RS encoder requires %d bytes, got %d", RSDataBytes, len(packet))
	}
	if packet[0] != SyncByte && packet[0] != InvertedSyncByte {
		return nil, fmt.Errorf("invalid DVB-S packet sync byte 0x%02X", packet[0])
	}

	work := make([]byte, RSPacketBytes)
	copy(work, packet)

	// Polynomial division by the degree-16 generator. The 51 leading
	// shortening zeroes do not change the zero-initialized remainder.
	for i := 0; i < RSDataBytes; i++ {
		coefficient := work[i]
		if coefficient == 0 {
			continue
		}
		for j := 1; j <= RSParityBytes; j++ {
			work[i+j] ^= gfMul(rsGenerator[j], coefficient)
		}
	}

	out := make([]byte, RSPacketBytes)
	copy(out, packet)
	copy(out[RSDataBytes:], work[RSDataBytes:])
	return out, nil
}

// EncodeRSStream encodes a sequence of complete 188-byte transport packets.
func EncodeRSStream(data []byte) ([]byte, error) {
	if len(data)%RSDataBytes != 0 {
		return nil, fmt.Errorf("DVB-S RS input length must be a multiple of %d, got %d", RSDataBytes, len(data))
	}
	out := make([]byte, 0, len(data)/RSDataBytes*RSPacketBytes)
	for offset := 0; offset < len(data); offset += RSDataBytes {
		codeword, err := EncodeRSPacket(data[offset : offset+RSDataBytes])
		if err != nil {
			return nil, fmt.Errorf("packet at byte %d: %w", offset, err)
		}
		out = append(out, codeword...)
	}
	return out, nil
}
