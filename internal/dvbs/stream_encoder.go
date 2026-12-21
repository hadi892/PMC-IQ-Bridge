package dvbs

import "fmt"

// RRCShaper is a stateful root-raised-cosine transmit filter. It preserves
// FIR history between calls so independently received HLS groups join
// without resetting the pulse-shaping filter.
type RRCShaper struct {
	taps []float64
	sps  int
	hist []complex64
}

// NewRRCShaper constructs a streaming RRC shaper.
func NewRRCShaper(samplesPerSymbol, spanSymbols int, rolloff float64) (*RRCShaper, error) {
	taps, err := RRCFilterTaps(rolloff, spanSymbols, samplesPerSymbol)
	if err != nil {
		return nil, err
	}
	return &RRCShaper{
		taps: taps,
		sps:  samplesPerSymbol,
		hist: make([]complex64, len(taps)-1),
	}, nil
}

// Process pulse-shapes symbols and returns exactly sps samples per symbol.
func (s *RRCShaper) Process(symbols []complex64) []complex64 {
	if s == nil || s.sps <= 0 {
		return nil
	}
	input := make([]complex64, len(symbols)*s.sps)
	for i, symbol := range symbols {
		input[i*s.sps] = symbol
	}
	return s.filter(input)
}

// Flush emits the FIR tail. Call once after the final symbol block.
func (s *RRCShaper) Flush() []complex64 {
	if s == nil || len(s.hist) == 0 {
		return nil
	}
	return s.filter(make([]complex64, len(s.hist)))
}

func (s *RRCShaper) filter(input []complex64) []complex64 {
	output := make([]complex64, len(input))
	for n, sample := range input {
		var acc complex64
		acc += sample * complex(float32(s.taps[0]), 0)
		for k, previous := range s.hist {
			acc += previous * complex(float32(s.taps[k+1]), 0)
		}
		output[n] = acc

		for k := len(s.hist) - 1; k > 0; k-- {
			s.hist[k] = s.hist[k-1]
		}
		if len(s.hist) > 0 {
			s.hist[0] = sample
		}
	}
	return output
}

// StreamEncoder joins the DVB-S byte-domain FEC and complex-baseband stages.
// It accepts complete groups of eight 188-byte TS packets.
type StreamEncoder struct {
	interleaver *ConvolutionalInterleaver
	convolution *ConvolutionalEncoder
	shaper      *RRCShaper
}

// NewStreamEncoder creates a DVB-S rate-1/2 QPSK modulator.
func NewStreamEncoder(samplesPerSymbol int, rolloff float64) (*StreamEncoder, error) {
	spanSymbols := 10
	if samplesPerSymbol == 2 {
		// KISS-DVB's current receiver config uses a 15-tap RRC at 2 sps.
		spanSymbols = 7
	}
	shaper, err := NewRRCShaper(samplesPerSymbol, spanSymbols, rolloff)
	if err != nil {
		return nil, err
	}
	return &StreamEncoder{
		interleaver: NewConvolutionalInterleaver(),
		convolution: NewConvolutionalEncoder(),
		shaper:      shaper,
	}, nil
}

// ProcessGroup encodes eight MPEG-TS packets into shaped complex baseband IQ.
func (e *StreamEncoder) ProcessGroup(tsGroup []byte) ([]complex64, error) {
	if e == nil || e.interleaver == nil || e.convolution == nil || e.shaper == nil {
		return nil, fmt.Errorf("DVB-S stream encoder is not initialized")
	}
	if len(tsGroup) != 8*TransportPacketSize {
		return nil, fmt.Errorf("DVB-S stream encoder requires %d TS bytes, got %d", 8*TransportPacketSize, len(tsGroup))
	}

	randomized, err := RandomizeGroup(tsGroup)
	if err != nil {
		return nil, err
	}
	rsEncoded, err := EncodeRSStream(randomized)
	if err != nil {
		return nil, err
	}
	interleaved := e.interleaver.Process(rsEncoded)
	coded := e.convolution.Process(interleaved)
	bits := UnpackBitsMSB(coded)
	symbols, err := MapQPSK(bits)
	if err != nil {
		return nil, err
	}
	return e.shaper.Process(symbols), nil
}

// Flush returns the final RRC filter tail after the last input group.
func (e *StreamEncoder) Flush() []complex64 {
	if e == nil || e.shaper == nil {
		return nil
	}
	return e.shaper.Flush()
}
