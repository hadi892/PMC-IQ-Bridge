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
	want := []byte{229, 208, 170, 118, 63, 176, 203, 140, 52, 231, 48, 66, 65, 98, 211, 113}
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
