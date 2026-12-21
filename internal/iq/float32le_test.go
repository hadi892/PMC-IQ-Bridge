package iq

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestFloat32LEWriter(t *testing.T) {
	var buf bytes.Buffer
	w, err := NewFloat32LEWriter(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteSamples([]complex64{complex(1.0, -0.5)}); err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 8 {
		t.Fatalf("got %d bytes, want 8", buf.Len())
	}
	i := math.Float32frombits(binary.LittleEndian.Uint32(buf.Bytes()[0:4]))
	q := math.Float32frombits(binary.LittleEndian.Uint32(buf.Bytes()[4:8]))
	if i != 1.0 || q != -0.5 {
		t.Fatalf("decoded (%v,%v), want (1,-0.5)", i, q)
	}
}
