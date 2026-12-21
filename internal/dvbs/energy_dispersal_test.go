package dvbs

import (
	"bytes"
	"testing"
)

func testGroup() []byte {
	data := make([]byte, packetsPerGroup*TransportPacketSize)
	for packet := 0; packet < packetsPerGroup; packet++ {
		offset := packet * TransportPacketSize
		data[offset] = SyncByte
		for i := 1; i < TransportPacketSize; i++ {
			data[offset+i] = byte(packet*31 + i)
		}
	}
	return data
}

func TestRandomizeGroupSyncAndRoundTrip(t *testing.T) {
	input := testGroup()
	randomized, err := RandomizeGroup(input)
	if err != nil {
		t.Fatal(err)
	}
	if randomized[0] != InvertedSyncByte {
		t.Fatalf("first sync = 0x%02X, want 0xB8", randomized[0])
	}
	for packet := 1; packet < packetsPerGroup; packet++ {
		if got := randomized[packet*TransportPacketSize]; got != SyncByte {
			t.Fatalf("packet %d sync = 0x%02X, want 0x47", packet, got)
		}
	}
	restored, err := RandomizeGroup(randomized)
	if err != nil {
		t.Fatal(err)
	}
	if restored[0] != SyncByte {
		t.Fatalf("restored first sync = 0x%02X, want 0x47", restored[0])
	}
	if !bytes.Equal(restored, input) {
		t.Fatal("applying the randomizer twice did not restore the input")
	}
}

func TestRandomizeGroupRejectsInvalidInput(t *testing.T) {
	if _, err := RandomizeGroup(make([]byte, 188)); err == nil {
		t.Fatal("expected packet-count error")
	}
	input := testGroup()
	input[TransportPacketSize] = 0
	if _, err := RandomizeGroup(input); err == nil {
		t.Fatal("expected sync-byte error")
	}
}

func TestRandomizeGroupFirstPRBSByte(t *testing.T) {
	input := testGroup()
	randomized, err := RandomizeGroup(input)
	if err != nil {
		t.Fatal(err)
	}
	// The first PRBS byte after the inverted sync is 0x03 (MSB first).
	if got, want := randomized[1], input[1]^0x03; got != want {
		t.Fatalf("first randomized payload byte = 0x%02X, want 0x%02X", got, want)
	}
	if got, want := randomized[2], input[2]^0xF6; got != want {
		t.Fatalf("second randomized payload byte = 0x%02X, want 0x%02X", got, want)
	}
	// After 187 payload bytes, the generator clocks through packet 2's
	// sync byte with output disabled; the next payload byte is XORed by 0x9F.
	nextPacket := TransportPacketSize + 1
	if got, want := randomized[nextPacket], input[nextPacket]^0x9F; got != want {
		t.Fatalf("packet 2 first payload byte = 0x%02X, want 0x%02X", got, want)
	}
}
