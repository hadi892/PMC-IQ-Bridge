package dvbs

import (
	"math"
	"testing"
)

func TestMapQPSKGrayConstellation(t *testing.T) {
	got, err := MapQPSK([]byte{0, 0, 0, 1, 1, 0, 1, 1})
	if err != nil {
		t.Fatal(err)
	}
	want := []complex64{
		complex(float32(1/math.Sqrt2), float32(1/math.Sqrt2)),
		complex(float32(1/math.Sqrt2), float32(-1/math.Sqrt2)),
		complex(float32(-1/math.Sqrt2), float32(1/math.Sqrt2)),
		complex(float32(-1/math.Sqrt2), float32(-1/math.Sqrt2)),
	}
	for i := range want {
		if real(got[i]) != real(want[i]) || imag(got[i]) != imag(want[i]) {
			t.Fatalf("symbol %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestMapQPSKRejectsInvalidBits(t *testing.T) {
	if _, err := MapQPSK([]byte{0, 2}); err == nil {
		t.Fatal("expected invalid-bit error")
	}
	if _, err := MapQPSK([]byte{0}); err == nil {
		t.Fatal("expected odd-bit-count error")
	}
}

func TestRRCFilterTapsSymmetricAndFinite(t *testing.T) {
	taps, err := RRCFilterTaps(0.35, 10, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(taps) != 41 {
		t.Fatalf("got %d taps, want 41", len(taps))
	}
	var energy float64
	for i, tap := range taps {
		if math.IsNaN(tap) || math.IsInf(tap, 0) {
			t.Fatalf("tap %d is not finite", i)
		}
		if math.Abs(tap-taps[len(taps)-1-i]) > 1e-12 {
			t.Fatalf("tap %d is not symmetric", i)
		}
		energy += tap * tap
	}
	if math.Abs(energy-1) > 1e-12 {
		t.Fatalf("tap energy is %g, want 1", energy)
	}
}

func TestShapeRRCOutputLength(t *testing.T) {
	got, err := ShapeRRC([]complex64{1, 1}, 4, 10, 0.35)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 8+41-1 {
		t.Fatalf("got %d samples, want 48", len(got))
	}
}
