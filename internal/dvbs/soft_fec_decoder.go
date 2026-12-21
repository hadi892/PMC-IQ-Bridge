package dvbs

import "fmt"

// DVBSSoftFECDecoder converts soft QPSK decisions into deinterleaved
// convolutional-code bytes. It is stateful: retain one instance for a stream.
// The caller must select the correct QPSK ambiguity rotation and provide
// byte-aligned decodedBits; RS framing is handled by the next stage.
type DVBSSoftFECDecoder struct {
    deinterleaver *ConvolutionalDeinterleaver
    rotation int
}

func NewDVBSSoftFECDecoder(rotation int) *DVBSSoftFECDecoder {
    return &DVBSSoftFECDecoder{
        deinterleaver: NewConvolutionalDeinterleaver(),
        rotation: ((rotation % 8) + 8) % 8,
    }
}

// Process decodes soft coded bits with the K=7, rate-1/2 Viterbi decoder,
// then reverses the DVB-S convolutional byte interleaver. decodedBits must
// be a multiple of eight so the Viterbi output is byte aligned.
func (d *DVBSSoftFECDecoder) Process(soft []byte, decodedBits int) ([]byte, error) {
    if d == nil || d.deinterleaver == nil {
        return nil, fmt.Errorf("DVB-S soft FEC decoder is not initialized")
    }
    if decodedBits < 0 || decodedBits%8 != 0 {
        return nil, fmt.Errorf("decoded bit count must be a non-negative multiple of 8")
    }
    if len(soft) != decodedBits*2 {
        return nil, fmt.Errorf("expected %d soft symbols, got %d", decodedBits*2, len(soft))
    }
    corrected := RotateQPSKSoftSymbols(soft, d.rotation)
    decoded, err := DecodeViterbi27(corrected, decodedBits)
    if err != nil { return nil, err }
    return d.deinterleaver.Process(decoded), nil
}

// Reset clears Viterbi-independent deinterleaver history. The Viterbi
// decoder itself is block-based and starts from state zero on each call.
func (d *DVBSSoftFECDecoder) Reset() {
    if d != nil && d.deinterleaver != nil { d.deinterleaver.Reset() }
}
