package dvbs

import (
	"bytes"
	"testing"
)

func TestRRCShaperChunkedEqualsBatch(t *testing.T) {
	symbols := []complex64{1 + 1i, -1 + 1i, 1 - 1i, -1 - 1i}
	taps, err := RRCFilterTaps(0.35, 10, 4)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := ShapeRRC(symbols, 4, 10, 0.35)
	if err != nil {
		t.Fatal(err)
	}
	shaper, err := NewRRCShaper(4, 10, 0.35)
	if err != nil {
		t.Fatal(err)
	}
	streamed := shaper.Process(symbols)
	streamed = append(streamed, shaper.Flush()...)
	if len(streamed) != len(batch) {
		t.Fatalf("streamed length %d, batch length %d (tap count %d)", len(streamed), len(batch), len(taps))
	}
	for i := range batch {
		if real(streamed[i]-batch[i]) > 1e-5 || imag(streamed[i]-batch[i]) > 1e-5 {
			t.Fatalf("sample %d differs: streamed=%v batch=%v", i, streamed[i], batch[i])
		}
	}
}

func TestStreamEncoderRejectsWrongGroupSize(t *testing.T) {
	encoder, err := NewStreamEncoder(4, 0.35)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := encoder.ProcessGroup(make([]byte, 188)); err == nil {
		t.Fatal("expected group-size error")
	}
}

func TestStreamEncoderProducesIQ(t *testing.T) {
	group := make([]byte, 8*TransportPacketSize)
	for packet := 0; packet < 8; packet++ {
		offset := packet * TransportPacketSize
		group[offset] = SyncByte
		for i := 1; i < TransportPacketSize; i++ {
			group[offset+i] = byte(i + packet)
		}
	}
	encoder, err := NewStreamEncoder(4, 0.35)
	if err != nil {
		t.Fatal(err)
	}
	iq, err := encoder.ProcessGroup(group)
	if err != nil {
		t.Fatal(err)
	}
	// 8 TS packets -> 8*204 RS bytes -> 8*204*8 coded bits
	// -> 6528 QPSK symbols -> 26112 samples at 4 samples/symbol.
	if len(iq) != 6528*4 {
		t.Fatalf("got %d IQ samples, want %d", len(iq), 6528*4)
	}
	_ = bytes.Equal
}
