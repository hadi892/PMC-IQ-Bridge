package dvbs

import (
	"fmt"
	"math"
)

const (
	costasTwoPi = float32(2 * math.Pi)
	costasInvTwoPi = float32(1 / (2 * math.Pi))
)

// QPSKCostasLoop is a streaming fourth-order QPSK carrier-recovery loop.
// Its detector and second-order loop coefficients follow the CostasLoop4
// convention used by KISS-DVB's current receive path.
type QPSKCostasLoop struct {
	phase, frequency float32
	alpha, beta float32
	minFrequency, maxFrequency float32
	lastError float32
}

// NewQPSKCostasLoop creates a carrier loop. Loop bandwidth is normalized
// radians/sample; frequency limits are normalized radians/sample as well.
func NewQPSKCostasLoop(loopBandwidth, minFrequency, maxFrequency float32) (*QPSKCostasLoop, error) {
	if math.IsNaN(float64(loopBandwidth)) || loopBandwidth < 0 {
		return nil, fmt.Errorf("loop bandwidth must be non-negative")
	}
	if math.IsNaN(float64(minFrequency)) || math.IsNaN(float64(maxFrequency)) || minFrequency > maxFrequency {
		return nil, fmt.Errorf("invalid Costas frequency limits")
	}
	const damping = float32(math.Sqrt2 / 2)
	denom := 1 + 2*damping*loopBandwidth + loopBandwidth*loopBandwidth
	alpha := 4*damping*loopBandwidth/denom
	beta := 4*loopBandwidth*loopBandwidth/denom
	return &QPSKCostasLoop{
		alpha: alpha, beta: beta,
		minFrequency: minFrequency, maxFrequency: maxFrequency,
	}, nil
}

// Process corrects carrier phase/frequency and preserves loop state across
// calls. Input is expected to be complex samples after the receive RRC filter.
func (l *QPSKCostasLoop) Process(input []complex64) []complex64 {
	if l == nil {
		return nil
	}
	out := make([]complex64, len(input))
	for i, sample := range input {
		c, s := float32(math.Cos(float64(l.phase))), float32(math.Sin(float64(l.phase)))
		rotator := complex(c, -s)
		corrected := sample * rotator
		out[i] = corrected

		vr, vi := float32(1), float32(1)
		if real(corrected) <= 0 { vr = -1 }
		if imag(corrected) <= 0 { vi = -1 }
		err := imag(corrected)*vr - real(corrected)*vi
		if err > 1 { err = 1 } else if err < -1 { err = -1 }
		l.lastError = err

		l.frequency += l.beta * err
		if l.frequency > l.maxFrequency { l.frequency = l.maxFrequency }
		if l.frequency < l.minFrequency { l.frequency = l.minFrequency }
		l.phase += l.alpha*err + l.frequency
		if l.phase > costasTwoPi || l.phase < -costasTwoPi {
			l.phase -= float32(int(l.phase*costasInvTwoPi))*costasTwoPi
		}
	}
	return out
}

// Phase returns the loop's current phase estimate in radians.
func (l *QPSKCostasLoop) Phase() float32 {
	if l == nil { return 0 }
	return l.phase
}

// Frequency returns the estimated carrier offset in radians/sample.
func (l *QPSKCostasLoop) Frequency() float32 {
	if l == nil { return 0 }
	return l.frequency
}

// Error returns the most recent normalized phase-detector error.
func (l *QPSKCostasLoop) Error() float32 {
	if l == nil { return 0 }
	return l.lastError
}
