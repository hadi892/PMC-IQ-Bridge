package dvbs

import (
	"fmt"
	"math/bits"
)

const (
	viterbiStates = 64
	viterbiInf    = int(^uint(0) >> 2)
)

// DecodeViterbi27 decodes rate-1/2, K=7 soft symbols.
// Each coded bit is one byte: 0 means strong zero, 255 strong one,
// and 128 is an erasure. Symbols are ordered A then B, MSB-first
// within each input byte. The trellis starts in the all-zero state;
// the final state is selected by minimum path metric (no forced tail).
func DecodeViterbi27(soft []byte, decodedBits int) ([]byte, error) {
	if decodedBits < 0 {
		return nil, fmt.Errorf("decoded bit count cannot be negative")
	}
	if len(soft) != decodedBits*2 {
		return nil, fmt.Errorf("Viterbi input requires %d soft symbols, got %d", decodedBits*2, len(soft))
	}
	if decodedBits == 0 {
		return []byte{}, nil
	}

	metrics := [viterbiStates]int{}
	nextMetrics := [viterbiStates]int{}
	for i := range metrics {
		metrics[i] = viterbiInf
	}
	metrics[0] = 0

	// One bit per trellis step records whether the winning predecessor
	// came from the upper (state+32) half.
	decisions := make([]uint64, decodedBits)

	for step := 0; step < decodedBits; step++ {
		for i := range nextMetrics {
			nextMetrics[i] = viterbiInf
		}
		a, b := int(soft[2*step]), int(soft[2*step+1])
		for prev := 0; prev < viterbiStates; prev++ {
			if metrics[prev] == viterbiInf {
				continue
			}
			for input := 0; input <= 1; input++ {
				reg := byte((prev << 1) | input)
				outA := bits.OnesCount8(reg&0x4F) & 1
				outB := bits.OnesCount8(reg&0x6D) & 1
				costA, costB := a, b
				if outA != 0 {
					costA = 255 - a
				}
				if outB != 0 {
					costB = 255 - b
				}
				next := int(reg & 0x3F)
				candidate := metrics[prev] + costA + costB
				if candidate < nextMetrics[next] {
					nextMetrics[next] = candidate
					if prev >= 32 {
						decisions[step] |= uint64(1) << uint(next)
					}
				}
			}
		}
		metrics, nextMetrics = nextMetrics, metrics
	}

	bestState := 0
	for state := 1; state < viterbiStates; state++ {
		if metrics[state] < metrics[bestState] {
			bestState = state
		}
	}
	out := make([]byte, (decodedBits+7)/8)
	state := bestState
	for step := decodedBits - 1; step >= 0; step-- {
		input := state & 1
		out[step/8] |= byte(input) << uint(7-step%8)
		prevHigh := (decisions[step] >> uint(state)) & 1
		state = (state >> 1) | (int(prevHigh) << 5)
	}
	return out, nil
}
