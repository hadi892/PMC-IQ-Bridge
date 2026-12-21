package dvbs

import "math/bits"

const (
	ConvolutionalConstraintLength = 7
	ConvolutionalRateNumerator    = 1
	ConvolutionalRateDenominator  = 2
	convolutionalMask             = 0x7F
	convolutionalPolyX            = 0o117
	convolutionalPolyY            = 0o155
)

// ConvolutionalEncoder is the DVB-S K=7, rate-1/2 inner encoder.
// Input and output bytes are processed MSB-first. Each input bit emits
// the parity of the shift register masked by the bit-reversed 0117 and 0155 masks (the decoder's 0x4F/0x6D convention).
// State is preserved between Process calls; no tail bits are inserted.
type ConvolutionalEncoder struct {
	state byte
}

// NewConvolutionalEncoder returns an encoder in the all-zero state.
func NewConvolutionalEncoder() *ConvolutionalEncoder {
	return &ConvolutionalEncoder{}
}

// Reset returns the encoder to the all-zero state.
func (e *ConvolutionalEncoder) Reset() {
	e.state = 0
}

// Process encodes bytes into twice as many bytes. Each input byte produces
// sixteen coded bits, packed MSB-first into two output bytes.
func (e *ConvolutionalEncoder) Process(input []byte) []byte {
	output := make([]byte, len(input)*2)
	outBit := 0

	for _, value := range input {
		for bit := 7; bit >= 0; bit-- {
			in := (value >> uint(bit)) & 1
			e.state = ((e.state << 1) | in) & convolutionalMask

			x := byte(bits.OnesCount8(e.state&convolutionalPolyX) & 1)
			y := byte(bits.OnesCount8(e.state&convolutionalPolyY) & 1)

			if x != 0 {
				output[outBit/8] |= 1 << uint(7-outBit%8)
			}
			outBit++
			if y != 0 {
				output[outBit/8] |= 1 << uint(7-outBit%8)
			}
			outBit++
		}
	}
	return output
}
