// Package mpegts reads 188-byte MPEG transport-stream packets.
package mpegts

import (
	"bufio"
	"errors"
	"io"
)

const (
	PacketSize = 188
	SyncByte   = 0x47
)

var ErrSyncLost = errors.New("mpegts: unable to find packet sync")

// Packet is one complete 188-byte MPEG-TS packet.
type Packet [PacketSize]byte

// Reader extracts aligned TS packets from a byte stream. It tolerates
// arbitrary input chunking and scans forward after damaged or non-TS bytes.
type Reader struct {
	r *bufio.Reader
}

// NewReader creates a packet reader. A nil reader is not accepted.
func NewReader(src io.Reader) *Reader {
	return &Reader{r: bufio.NewReaderSize(src, 64*1024)}
}

// ReadPacket returns the next aligned packet. It verifies the next sync byte
// when another complete packet is available, reducing false sync matches.
func (r *Reader) ReadPacket() (Packet, error) {
	var out Packet
	if r == nil || r.r == nil {
		return out, errors.New("mpegts: nil reader")
	}

	for {
		window, err := r.r.Peek(PacketSize * 2)
		if len(window) == 0 {
			if err != nil {
				return out, err
			}
			return out, io.EOF
		}

		// At end-of-stream, a final single packet is still valid.
		if len(window) < PacketSize*2 {
			if len(window) >= PacketSize && window[0] == SyncByte {
				copy(out[:], window[:PacketSize])
				_, _ = r.r.Discard(PacketSize)
				return out, nil
			}
			if err != nil {
				return out, err
			}
			return out, io.ErrUnexpectedEOF
		}

		if window[0] == SyncByte && window[PacketSize] == SyncByte {
			copy(out[:], window[:PacketSize])
			_, _ = r.r.Discard(PacketSize)
			return out, nil
		}

		// Advance one byte and retry; this recovers after junk or a lost packet.
		_, discardErr := r.r.Discard(1)
		if discardErr != nil {
			return out, discardErr
		}
	}
}
