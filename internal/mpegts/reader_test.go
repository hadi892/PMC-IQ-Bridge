package mpegts

import (
	"bytes"
	"io"
	"testing"
)

func TestReadPacketAndResync(t *testing.T) {
	a := bytes.Repeat([]byte{0x11}, PacketSize)
	b := bytes.Repeat([]byte{0x22}, PacketSize)
	a[0], b[0] = SyncByte, SyncByte

	input := append([]byte{0x00, 0x99, 0x12}, a...)
	input = append(input, b...)
	r := NewReader(bytes.NewReader(input))

	gotA, err := r.ReadPacket()
	if err != nil {
		t.Fatal(err)
	}
	if gotA[1] != 0x11 {
		t.Fatalf("first packet payload marker = %#x, want 0x11", gotA[1])
	}

	gotB, err := r.ReadPacket()
	if err != nil {
		t.Fatal(err)
	}
	if gotB[1] != 0x22 {
		t.Fatalf("second packet payload marker = %#x, want 0x22", gotB[1])
	}

	if _, err := r.ReadPacket(); err != io.EOF {
		t.Fatalf("third ReadPacket error = %v, want EOF", err)
	}
}

func TestReadSingleFinalPacket(t *testing.T) {
	p := bytes.Repeat([]byte{0x33}, PacketSize)
	p[0] = SyncByte
	r := NewReader(bytes.NewReader(p))
	got, err := r.ReadPacket()
	if err != nil {
		t.Fatal(err)
	}
	if got[0] != SyncByte || got[1] != 0x33 {
		t.Fatal("final packet was not preserved")
	}
}
