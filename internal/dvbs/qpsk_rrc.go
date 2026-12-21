package dvbs

import (
	"fmt"
	"math"
	"math/cmplx"
)

// MapQPSK maps an MSB-first coded bit stream to Gray-labelled DVB-S QPSK
// symbols. The bit pairs 00, 01, 10, 11 map to (+,+), (+,-), (-,+), (-,-).
// The constellation is normalized to unit average symbol power.
func MapQPSK(bits []byte) ([]complex64, error) {
	if len(bits)%2 != 0 {
		return nil, fmt.Errorf("QPSK input must contain an even number of bits, got %d", len(bits))
	}
	const scale = 0.7071067811865476
	symbols := make([]complex64, len(bits)/2)
	for i := 0; i < len(bits); i += 2 {
		if bits[i] > 1 || bits[i+1] > 1 {
			return nil, fmt.Errorf("QPSK input bits must be 0 or 1")
		}
		iPart, qPart := float32(scale), float32(scale)
		if bits[i+1] != 0 {
			iPart = -iPart
		}
		if bits[i] != 0 {
			qPart = -qPart
		}
		symbols[i/2] = complex(iPart, qPart)
	}
	return symbols, nil
}

// UnpackBitsMSB expands packed bytes into individual bits, most-significant
// bit first. It is useful between byte-oriented FEC blocks and the mapper.
func UnpackBitsMSB(data []byte) []byte {
	out := make([]byte, 0, len(data)*8)
	for _, value := range data {
		for bit := 7; bit >= 0; bit-- {
			out = append(out, (value>>uint(bit))&1)
		}
	}
	return out
}

// RRCFilterTaps designs a root-raised-cosine FIR pulse-shaping filter.
// spanSymbols must be positive and samplesPerSymbol must be at least two.
// The returned taps are energy-normalized and symmetric.
func RRCFilterTaps(rolloff float64, spanSymbols, samplesPerSymbol int) ([]float64, error) {
	if rolloff <= 0 || rolloff > 1 || math.IsNaN(rolloff) {
		return nil, fmt.Errorf("RRC rolloff must be in (0,1]")
	}
	if spanSymbols <= 0 || samplesPerSymbol < 2 {
		return nil, fmt.Errorf("RRC span must be positive and samples per symbol at least 2")
	}
	if spanSymbols*samplesPerSymbol%2 != 0 {
		return nil, fmt.Errorf("RRC span times samples per symbol must be even")
	}

	count := spanSymbols*samplesPerSymbol + 1
	taps := make([]float64, count)
	mid := count / 2
	for n := range taps {
		t := float64(n-mid) / float64(samplesPerSymbol)
		switch {
		case math.Abs(t) < 1e-12:
			taps[n] = 1 + rolloff*(4/math.Pi-1)
		case math.Abs(math.Abs(4*rolloff*t)-1) < 1e-10:
			a := math.Pi / (4 * rolloff)
			taps[n] = rolloff / math.Sqrt2 *
				((1+2/math.Pi)*math.Sin(a) + (1-2/math.Pi)*math.Cos(a))
		default:
			numerator := math.Sin(math.Pi*t*(1-rolloff)) +
				4*rolloff*t*math.Cos(math.Pi*t*(1+rolloff))
			denominator := math.Pi * t * (1 - math.Pow(4*rolloff*t, 2))
			taps[n] = numerator / denominator
		}
	}

	var energy float64
	for _, tap := range taps {
		energy += tap * tap
	}
	scale := math.Sqrt(energy)
	for i := range taps {
		taps[i] /= scale
	}
	return taps, nil
}

// ShapeRRC upsamples symbols by samplesPerSymbol and applies an RRC FIR.
// The complete filter tail is retained; callers should account for the
// group delay (len(taps)-1)/2 when aligning a receiver.
func ShapeRRC(symbols []complex64, samplesPerSymbol, spanSymbols int, rolloff float64) ([]complex64, error) {
	taps, err := RRCFilterTaps(rolloff, spanSymbols, samplesPerSymbol)
	if err != nil {
		return nil, err
	}
	if len(symbols) == 0 {
		return []complex64{}, nil
	}

	upsampled := make([]complex64, len(symbols)*samplesPerSymbol)
	for i, symbol := range symbols {
		upsampled[i*samplesPerSymbol] = symbol
	}
	output := make([]complex64, len(upsampled)+len(taps)-1)
	for n, sample := range upsampled {
		if sample == 0 {
			continue
		}
		for k, tap := range taps {
			output[n+k] += sample * complex(float32(tap), 0)
		}
	}
	_ = cmplx.Abs // keep complex-number semantics explicit for downstream DSP users
	return output, nil
}
