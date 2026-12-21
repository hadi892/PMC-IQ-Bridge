package dvbs

// ConvolutionalDeinterleaver reverses the DVB-S Forney interleaver.
// Receiver branch delays are reversed: branch j has delay 17*(11-j).
// With matched transmitter/receiver states, the combined fixed latency
// is 12 * 17 * 11 = 2244 bytes.
type ConvolutionalDeinterleaver struct {
	branch int
	lines  [InterleaverBranches][]byte
	pos    [InterleaverBranches]int
}

// NewConvolutionalDeinterleaver returns a zero-initialized DVB-S deinterleaver.
func NewConvolutionalDeinterleaver() *ConvolutionalDeinterleaver {
	d := &ConvolutionalDeinterleaver{}
	for branch := 0; branch < InterleaverBranches; branch++ {
		delay := (InterleaverBranches - 1 - branch) * InterleaverStep
		d.lines[branch] = make([]byte, delay)
	}
	return d
}

// Reset clears all delay lines and returns the commutator to branch zero.
func (d *ConvolutionalDeinterleaver) Reset() {
	if d == nil {
		return
	}
	d.branch = 0
	for branch := 0; branch < InterleaverBranches; branch++ {
		clear(d.lines[branch])
		d.pos[branch] = 0
	}
}

// Process deinterleaves bytes while preserving state between calls.
// The first 2244 output bytes are the expected zero-filled startup transient.
func (d *ConvolutionalDeinterleaver) Process(input []byte) []byte {
	if d == nil {
		return nil
	}
	output := make([]byte, len(input))
	for n, value := range input {
		branch := d.branch
		line := d.lines[branch]
		if len(line) == 0 {
			output[n] = value
		} else {
			position := d.pos[branch]
			output[n] = line[position]
			line[position] = value
			position++
			if position == len(line) {
				position = 0
			}
			d.pos[branch] = position
		}
		d.branch++
		if d.branch == InterleaverBranches {
			d.branch = 0
		}
	}
	return output
}

// DerandomizeGroup reverses DVB-S energy dispersal. The XOR PRBS and sync-byte
// inversion are self-inverse, so the same standards-checked operation applies.
func DerandomizeGroup(input []byte) ([]byte, error) {
	return RandomizeGroup(input)
}
