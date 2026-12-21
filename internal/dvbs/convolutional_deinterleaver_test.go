package dvbs

import (
	"bytes"
	"testing"
)

func TestConvolutionalInterleaverRoundTrip(t *testing.T) {
	input := make([]byte, 4096)
	for i := range input {
		input[i] = byte(i*37 + 11)
	}
	interleaved := NewConvolutionalInterleaver().Process(input)
	got := NewConvolutionalDeinterleaver().Process(interleaved)
	if len(got) != len(input) {
		t.Fatalf("got %d bytes, want %d", len(got), len(input))
	}
	const latency = InterleaverBranches * InterleaverMaxDelay
	if !bytes.Equal(got[latency:], input[:len(input)-latency]) {
		t.Fatal("deinterleaved stream does not match input after 2244-byte latency")
	}
}

func TestConvolutionalDeinterleaverChunkedEqualsBatch(t *testing.T) {
	input := make([]byte, 1000)
	for i := range input {
		input[i] = byte(i*19 + 7)
	}
	batch := NewConvolutionalDeinterleaver().Process(input)
	stream := NewConvolutionalDeinterleaver()
	var got []byte
	for start := 0; start < len(input); start += 73 {
		end := start + 73
		if end > len(input) {
			end = len(input)
		}
		got = append(got, stream.Process(input[start:end])...)
	}
	if !bytes.Equal(got, batch) {
		t.Fatal("chunked deinterleaving differs from batch result")
	}
}

func TestDerandomizeGroupRoundTrip(t *testing.T) {
	input := testGroup()
	randomized, err := RandomizeGroup(input)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := DerandomizeGroup(randomized)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(restored, input) {
		t.Fatal("derandomization did not restore original transport packets")
	}
}
