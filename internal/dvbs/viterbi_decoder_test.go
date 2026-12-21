package dvbs

import (
	"bytes"
	"testing"
)

func hardSoft(encoded []byte) []byte {
	out := make([]byte, len(encoded)*8)
	for i, value := range encoded {
		for bit := 0; bit < 8; bit++ {
			if value&(1<<uint(7-bit)) != 0 {
				out[i*8+bit] = 255
			}
		}
	}
	return out
}

func TestDecodeViterbi27RoundTrip(t *testing.T) {
	input := []byte{0xA5, 0x00, 0x7E, 0xD3, 0x81, 0x42}
	encoded := NewConvolutionalEncoder().Process(input)
	decoded, err := DecodeViterbi27(hardSoft(encoded), len(input)*8)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, input) {
		t.Fatalf("decoded % X, want % X", decoded, input)
	}
}

func TestDecodeViterbi27CorrectsSoftUncertainty(t *testing.T) {
	input := []byte{0x96, 0x3C, 0xE1, 0x5A}
	encoded := NewConvolutionalEncoder().Process(input)
	soft := hardSoft(encoded)
	// Mark several coded symbols as erasures; the trellis uses the
	// remaining observations instead of treating them as hard bits.
	for _, i := range []int{0, 7, 19, 31, 44, 58} {
		soft[i] = 128
	}
	decoded, err := DecodeViterbi27(soft, len(input)*8)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, input) {
		t.Fatalf("decoded % X, want % X", decoded, input)
	}
}

func TestDecodeViterbi27RejectsWrongLength(t *testing.T) {
	if _, err := DecodeViterbi27([]byte{0, 255}, 2); err == nil {
		t.Fatal("expected soft-symbol length error")
	}
}
