package dvbs

import (
	"math"
	"reflect"
	"testing"
)

func TestRRCMatchedFilterChunkingMatchesSingleBlock(t *testing.T) {
	input := make([]complex64, 257)
	for i := range input {
		input[i] = complex(float32(math.Sin(float64(i)*.17)), float32(math.Cos(float64(i)*.11)))
	}
	a, err := NewRRCMatchedFilter(.35, 7, 2)
	if err != nil { t.Fatal(err) }
	b, err := NewRRCMatchedFilter(.35, 7, 2)
	if err != nil { t.Fatal(err) }
	whole := a.Process(input)
	var chunks []complex64
	for start := 0; start < len(input); start += 19 {
		end := start+19
		if end > len(input) { end = len(input) }
		chunks = append(chunks, b.Process(input[start:end])...)
	}
	if !reflect.DeepEqual(whole, chunks) { t.Fatal("chunked FIR output differs from single-block output") }
}

func TestRRCMatchedFilterImpulseAndDelay(t *testing.T) {
	f, err := NewRRCMatchedFilter(.35, 7, 2)
	if err != nil { t.Fatal(err) }
	if f.GroupDelaySamples() != 7 { t.Fatalf("unexpected group delay: %d", f.GroupDelaySamples()) }
	input := make([]complex64, 40)
	input[0] = 1
	out := f.Process(input)
	for i, v := range out {
		if math.IsNaN(float64(real(v))) || math.IsNaN(float64(imag(v))) {
			t.Fatalf("non-finite output at %d", i)
		}
	}
	if math.Abs(float64(real(out[7]))-float64(f.taps[7])) > 1e-6 {
		t.Fatalf("unexpected impulse center: %v", out[7])
	}
}
