package dvbs

import (
	"bytes"
	"testing"
)

func TestConvolutionalEncoderImpulseVector(t *testing.T) {
	encoder := NewConvolutionalEncoder()
	got := encoder.Process([]byte{0x80})
	want := []byte{0xEF, 0x1C}
	if !bytes.Equal(got, want) {
		t.Fatalf("impulse encoding mismatch: got %08b, want %08b", got, want)
	}
}

func TestConvolutionalEncoderOutputLength(t *testing.T) {
	got := NewConvolutionalEncoder().Process([]byte{0x00, 0xFF, 0xA5})
	if len(got) != 6 {
		t.Fatalf("got %d bytes, want 6", len(got))
	}
}

func TestConvolutionalEncoderChunkedEqualsContinuous(t *testing.T) {
	input := []byte{0x80, 0x13, 0xA7, 0x00, 0xFF}
	whole := NewConvolutionalEncoder().Process(input)

	chunkedEncoder := NewConvolutionalEncoder()
	chunked := append([]byte{}, chunkedEncoder.Process(input[:2])...)
	chunked = append(chunked, chunkedEncoder.Process(input[2:])...)
	if !bytes.Equal(chunked, whole) {
		t.Fatal("chunked processing differs from continuous processing")
	}
}

func TestConvolutionalEncoderReset(t *testing.T) {
	encoder := NewConvolutionalEncoder()
	first := encoder.Process([]byte{0x80})
	encoder.Reset()
	again := encoder.Process([]byte{0x80})
	if !bytes.Equal(first, again) {
		t.Fatal("reset did not restore the initial encoder state")
	}
}
