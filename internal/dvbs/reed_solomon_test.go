package dvbs

import (
	"bytes"
	"testing"
)

func TestEncodeRSPacketKnownParity(t *testing.T) {
	packet := make([]byte, RSDataBytes)
	packet[0] = SyncByte
	packet[1] = 1

	got, err := EncodeRSPacket(packet)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != RSPacketBytes {
		t.Fatalf("got %d bytes, want %d", len(got), RSPacketBytes)
	}
	if !bytes.Equal(got[:RSDataBytes], packet) {
		t.Fatal("systematic encoder changed input data")
	}
	want := []byte{4, 160, 12, 222, 11, 13, 226, 237, 118, 122, 122, 216, 65, 51, 99, 134}
	if !bytes.Equal(got[RSDataBytes:], want) {
		t.Fatalf("parity mismatch: got %v, want %v", got[RSDataBytes:], want)
	}
}

func TestEncodeRSPacketZeroPayload(t *testing.T) {
	packet := make([]byte, RSDataBytes)
	packet[0] = SyncByte
	got, err := EncodeRSPacket(packet)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{126, 52, 164, 147, 198, 44, 251, 35, 13, 240, 12, 158, 87, 150, 253, 91}
	if !bytes.Equal(got[RSDataBytes:], want) {
		t.Fatalf("sync-only packet parity mismatch: got %v, want %v", got[RSDataBytes:], want)
	}
}

func TestEncodeRSStreamRejectsPartialPacket(t *testing.T) {
	if _, err := EncodeRSStream(make([]byte, RSDataBytes+1)); err == nil {
		t.Fatal("expected partial-packet error")
	}
}

func TestEncodeRSPacketHasZeroSyndromes(t *testing.T) {
	packet := make([]byte, RSDataBytes)
	packet[0] = SyncByte
	for i := 1; i < len(packet); i++ {
		packet[i] = byte(i*73 + 19)
	}
	codeword, err := EncodeRSPacket(packet)
	if err != nil {
		t.Fatal(err)
	}
	for root := 0; root < RSParityBytes; root++ {
		x := rsExp[root]
		var syndrome byte
		for _, value := range codeword {
			syndrome = gfMul(syndrome, x) ^ value
		}
		if syndrome != 0 {
			t.Fatalf("syndrome at alpha^%d = 0x%02X, want zero", root, syndrome)
		}
	}
}
