package dvbs

import (
	"math"
	"reflect"
	"testing"
)

func TestQPSKSoftSymbolsMatchesKISSScaling(t *testing.T) {
	got := QPSKSoftSymbols([]complex64{
		complex(1, 0), complex(-1, 1), complex(0, -1),
	})
	want := []byte{0, 127, 254, 0, 127, 254}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestQPSKSoftSymbolsClampsAndNeutralizesNaN(t *testing.T) {
	got := QPSKSoftSymbols([]complex64{
		complex(2, -2), complex(float32(math.NaN()), 0),
	})
	want := []byte{0, 254, 127, 127}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestRotateQPSKSoftSymbolsAllEightAmbiguities(t *testing.T) {
	input := []byte{254, 127}
	want := [][]byte{
		{254, 127}, {127, 254}, {0, 127}, {127, 0},
		{254, 127}, {127, 0}, {0, 127}, {127, 254},
	}
	for rotation := 0; rotation < 8; rotation++ {
		got := RotateQPSKSoftSymbols(input, rotation)
		if !reflect.DeepEqual(got, want[rotation]) {
			t.Errorf("rotation %d: got %v, want %v", rotation, got, want[rotation])
		}
	}
	if !reflect.DeepEqual(input, []byte{254, 127}) {
		t.Fatal("rotation modified its input")
	}
}

func TestRotateQPSKSoftSymbolsPreservesOddTrailingByte(t *testing.T) {
	got := RotateQPSKSoftSymbols([]byte{254, 127, 42}, 1)
	want := []byte{127, 254, 42}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestQPSKMapAndSoftDemodPreserveConvolutionalBitPolarity(t *testing.T) {
    input := []byte{0xA5, 0x00, 0x7E, 0xD3}
    coded := NewConvolutionalEncoder().Process(input)
    bits := UnpackBitsMSB(coded)
    symbols, err := MapQPSK(bits)
    if err != nil { t.Fatal(err) }
    soft := QPSKSoftSymbols(symbols)
    decoded, err := DecodeViterbi27(soft, len(input)*8)
    if err != nil { t.Fatal(err) }
    if !reflect.DeepEqual(decoded, input) {
        t.Fatalf("QPSK mapper/demapper polarity mismatch: got % X, want % X", decoded, input)
    }
}
