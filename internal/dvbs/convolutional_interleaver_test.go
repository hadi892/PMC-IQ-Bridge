package dvbs

import (
	"bytes"
	"testing"
)

func TestInterleaverBranchDelays(t *testing.T) {
	input := make([]byte, InterleaverBranches*(InterleaverMaxDelay+1))
	input[0] = 0xA1       // branch 0, delay 0
	input[1] = 0xB2       // branch 1, delay 17 bytes
	input[11] = 0xC3      // branch 11, delay 187 bytes

	got := InterleaveBytes(input)
	if got[0] != 0xA1 {
		t.Fatalf("branch 0 output = 0x%02X, want 0xA1", got[0])
	}
	if got[1+InterleaverStep*InterleaverBranches] != 0xB2 {
		t.Fatal("branch 1 did not produce its byte after 17 branch cycles")
	}
	if got[11+InterleaverMaxDelay*InterleaverBranches] != 0xC3 {
		t.Fatal("branch 11 did not produce its byte after 187 branch cycles")
	}
}

func TestInterleaverStreamingMatchesSingleCall(t *testing.T) {
	input := make([]byte, 9000)
	for n := range input {
		input[n] = byte((n*37 + 11) & 0xff)
	}
	oneShot := InterleaveBytes(input)

	streaming := NewConvolutionalInterleaver()
	var chunked []byte
	for start := 0; start < len(input); {
		end := start + 137
		if end > len(input) {
			end = len(input)
		}
		chunked = append(chunked, streaming.Process(input[start:end])...)
		start = end
	}
	if !bytes.Equal(chunked, oneShot) {
		t.Fatal("chunked processing differs from one-shot processing")
	}
}

func TestInterleaverReset(t *testing.T) {
	input := make([]byte, 5000)
	for n := range input {
		input[n] = byte(n)
	}
	interleaver := NewConvolutionalInterleaver()
	first := interleaver.Process(input)
	interleaver.Reset()
	second := interleaver.Process(input)
	if !bytes.Equal(first, second) {
		t.Fatal("reset did not restore initial interleaver state")
	}
}
