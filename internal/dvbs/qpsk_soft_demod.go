package dvbs

import "math"

// QPSKSoftSymbols converts recovered, matched-filtered QPSK symbols into
// interleaved soft I/Q decisions. Each complex symbol produces two bytes:
// I first, then Q. Values follow KISS-DVB's convention: 0 is strong negative,
// 127 is neutral, and 254 is strong positive.
func QPSKSoftSymbols(symbols []complex64) []byte {
	out := make([]byte, len(symbols)*2)
	for i, symbol := range symbols {
		out[2*i] = softComponent(real(symbol))
		out[2*i+1] = softComponent(imag(symbol))
	}
	return out
}

func softComponent(v float32) byte {
	if math.IsNaN(float64(v)) {
		return 127
	}
	if v > 1 {
		v = 1
	} else if v < -1 {
		v = -1
	}
	return byte(float32(v)*127 + 127)
}

// RotateQPSKSoftSymbols applies one of KISS-DVB's eight tested ambiguity
// transforms to interleaved I/Q soft bytes. Rotations 0..3 are quarter-turns;
// rotations 4..7 additionally conjugate the Q component. The input is copied.
func RotateQPSKSoftSymbols(soft []byte, rotation int) []byte {
	out := append([]byte(nil), soft...)
	if len(out)%2 != 0 {
		return out
	}
	rotation %= 8
	if rotation < 0 {
		rotation += 8
	}
	turns := rotation % 4
	conjugate := rotation >= 4
	for i := 0; i < len(out); i += 2 {
		for turn := 0; turn < turns; turn++ {
			x, y := out[i], out[i+1]
			out[i] = 254 - y
			out[i+1] = x
		}
		if conjugate {
			out[i+1] = 254 - out[i+1]
		}
	}
	return out
}
