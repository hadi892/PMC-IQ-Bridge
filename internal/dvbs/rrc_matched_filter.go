package dvbs

// RRCMatchedFilter is a stateful receive-side root-raised-cosine FIR.
// It uses the same symmetric tap design as ShapeRRC and retains delay-line
// state across Process calls. Its output includes the causal filter delay.
type RRCMatchedFilter struct {
	taps []float32
	history []complex64
}

// NewRRCMatchedFilter designs a receive RRC filter with the requested
// rolloff, span and samples-per-symbol.
func NewRRCMatchedFilter(rolloff float64, spanSymbols, samplesPerSymbol int) (*RRCMatchedFilter, error) {
	taps, err := RRCFilterTaps(rolloff, spanSymbols, samplesPerSymbol)
	if err != nil { return nil, err }
	f := &RRCMatchedFilter{taps: make([]float32, len(taps))}
	for i, tap := range taps { f.taps[i] = float32(tap) }
	if len(taps) > 1 { f.history = make([]complex64, len(taps)-1) }
	return f, nil
}

// Process filters a chunk of complex baseband samples. Calling Process with
// consecutive chunks is equivalent to filtering their concatenation.
func (f *RRCMatchedFilter) Process(input []complex64) []complex64 {
	if f == nil || len(input) == 0 { return nil }
	joined := make([]complex64, len(f.history)+len(input))
	copy(joined, f.history)
	copy(joined[len(f.history):], input)
	out := make([]complex64, len(input))
	offset := len(f.history)
	for n := range input {
		var acc complex64
		end := offset+n
		for k, tap := range f.taps {
			idx := end-k
			if idx < 0 { break }
			acc += joined[idx] * complex(tap, 0)
		}
		out[n] = acc
	}
	if len(f.history) > 0 {
		copy(f.history, joined[len(joined)-len(f.history):])
	}
	return out
}

// GroupDelaySamples returns the linear-phase FIR delay in samples.
func (f *RRCMatchedFilter) GroupDelaySamples() int {
	if f == nil || len(f.taps) == 0 { return 0 }
	return (len(f.taps)-1)/2
}
