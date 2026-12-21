package dvbs

import "fmt"

// QPSKReceiverFrontEnd composes the streaming receive-side baseband stages:
// RRC matched filtering, carrier recovery, symbol timing recovery and soft
// I/Q demapping. It accepts complex baseband samples, not RF captures.
type QPSKReceiverFrontEnd struct {
    matched *RRCMatchedFilter
    costas *QPSKCostasLoop
    timing *QPSKSymbolTimingRecovery
}

// NewQPSKReceiverFrontEnd builds a stateful front end. The timing loop is
// supplied explicitly so callers control samples-per-symbol and loop gains.
func NewQPSKReceiverFrontEnd(rolloff float64, spanSymbols, samplesPerSymbol int,
    loopBandwidth, minFrequency, maxFrequency float32,
    timing *QPSKSymbolTimingRecovery) (*QPSKReceiverFrontEnd, error) {
    if timing == nil {
        return nil, fmt.Errorf("timing recovery loop is required")
    }
    matched, err := NewRRCMatchedFilter(rolloff, spanSymbols, samplesPerSymbol)
    if err != nil {
        return nil, err
    }
    costas, err := NewQPSKCostasLoop(loopBandwidth, minFrequency, maxFrequency)
    if err != nil {
        return nil, err
    }
    return &QPSKReceiverFrontEnd{matched: matched, costas: costas, timing: timing}, nil
}

// Process converts one chunk of complex baseband samples to interleaved
// soft I/Q bytes. Call it with consecutive chunks to preserve loop state.
func (r *QPSKReceiverFrontEnd) Process(input []complex64) []byte {
    if r == nil || len(input) == 0 {
        return nil
    }
    filtered := r.matched.Process(input)
    corrected := r.costas.Process(filtered)
    symbols := r.timing.Process(corrected)
    return QPSKSoftSymbols(symbols)
}

// GroupDelaySamples reports the receive RRC filter's linear-phase delay.
func (r *QPSKReceiverFrontEnd) GroupDelaySamples() int {
    if r == nil { return 0 }
    return r.matched.GroupDelaySamples()
}

// CarrierFrequency returns the Costas loop's current frequency estimate.
func (r *QPSKReceiverFrontEnd) CarrierFrequency() float32 {
    if r == nil { return 0 }
    return r.costas.Frequency()
}

// SamplesPerSymbol returns the timing loop's current estimate.
func (r *QPSKReceiverFrontEnd) SamplesPerSymbol() float64 {
    if r == nil { return 0 }
    return r.timing.Omega()
}
