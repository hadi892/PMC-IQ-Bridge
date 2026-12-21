package dvbs

import (
	"math"
	"reflect"
	"testing"
)

func TestQPSKCostasLoopRejectsInvalidParameters(t *testing.T) {
	for _, tc := range []struct{ bw, min, max float32 }{
		{-0.1, -1, 1}, {0.1, 2, 1},
		{float32(math.NaN()), -1, 1},
	} {
		if _, err := NewQPSKCostasLoop(tc.bw, tc.min, tc.max); err == nil {
			t.Fatalf("expected invalid parameters to fail: %+v", tc)
		}
	}
}

func TestQPSKCostasLoopPreservesStateAcrossChunks(t *testing.T) {
	a, err := NewQPSKCostasLoop(0.01, -0.2, 0.2)
	if err != nil { t.Fatal(err) }
	b, err := NewQPSKCostasLoop(0.01, -0.2, 0.2)
	if err != nil { t.Fatal(err) }

	input := []complex64{
		complex(0.7, 0.4), complex(-0.6, 0.8), complex(-0.5, -0.9),
		complex(0.9, -0.3), complex(0.4, 0.7),
	}
	whole := a.Process(input)
	first := b.Process(input[:2])
	second := b.Process(input[2:])
	joined := append(first, second...)
	if !reflect.DeepEqual(whole, joined) {
		t.Fatalf("chunked processing differs: %v != %v", joined, whole)
	}
	if a.Phase() != b.Phase() || a.Frequency() != b.Frequency() || a.Error() != b.Error() {
		t.Fatal("loop state differs after chunked processing")
	}
}

func TestQPSKCostasLoopFrequencyRemainsWithinLimits(t *testing.T) {
	loop, err := NewQPSKCostasLoop(0.2, -0.03, 0.03)
	if err != nil { t.Fatal(err) }
	input := make([]complex64, 100)
	for i := range input { input[i] = complex(1, 0.8) }
	loop.Process(input)
	if loop.Frequency() < -0.03 || loop.Frequency() > 0.03 {
		t.Fatalf("frequency escaped configured limits: %f", loop.Frequency())
	}
}
