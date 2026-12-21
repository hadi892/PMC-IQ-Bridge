package dvbs

import (
	"bytes"
	"testing"
)

func TestDecodeRSPacketNoErrors(t *testing.T) {
	packet := make([]byte, RSDataBytes)
	packet[0] = SyncByte
	for i := 1; i < len(packet); i++ { packet[i] = byte(i*31 + 7) }
	encoded, err := EncodeRSPacket(packet)
	if err != nil { t.Fatal(err) }
	decoded, err := DecodeRSPacket(encoded)
	if err != nil { t.Fatal(err) }
	if !bytes.Equal(decoded, encoded) { t.Fatal("decoder changed a valid codeword") }
}

func TestDecodeRSPacketCorrectsEightByteErrors(t *testing.T) {
	packet := make([]byte, RSDataBytes)
	packet[0] = SyncByte
	for i := 1; i < len(packet); i++ { packet[i] = byte(i*73 + 19) }
	encoded, err := EncodeRSPacket(packet)
	if err != nil { t.Fatal(err) }
	corrupted := append([]byte(nil), encoded...)
	positions := []int{0, 3, 17, 52, 91, 127, 188, 203}
	for i, pos := range positions { corrupted[pos] ^= byte(0xA5 + i*13) }
	decoded, err := DecodeRSPacket(corrupted)
	if err != nil { t.Fatal(err) }
	if !bytes.Equal(decoded, encoded) { t.Fatal("eight-error correction did not restore original codeword") }
}

func TestDecodeRSStream(t *testing.T) {
	packets := make([]byte, 2*RSDataBytes)
	packets[0], packets[RSDataBytes] = SyncByte, SyncByte
	for i := 1; i < len(packets); i++ { packets[i] = byte(i*11 + 5) }
	encoded, err := EncodeRSStream(packets)
	if err != nil { t.Fatal(err) }
	encoded[42] ^= 0x55
	encoded[RSPacketBytes+190] ^= 0xA7
	decoded, err := DecodeRSStream(encoded)
	if err != nil { t.Fatal(err) }
	if !bytes.Equal(decoded, packets) { t.Fatal("stream decoder did not restore TS packets") }
}

func TestDecodeRSStreamRejectsPartialCodeword(t *testing.T) {
	if _, err := DecodeRSStream(make([]byte, RSPacketBytes+1)); err == nil {
		t.Fatal("expected partial-codeword error")
	}
}
