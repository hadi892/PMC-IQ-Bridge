package dvbs

const (
	InterleaverBranches    = 12
	InterleaverStep        = 17
	InterleaverMaxDelay    = (InterleaverBranches - 1) * InterleaverStep
)

// ConvolutionalInterleaver implements the byte-wise DVB-S convolutional
// interleaver: 12 branches, selected cyclically, with branch j delayed by
// 17*j bytes. New instances start with zero-filled delay lines.
type ConvolutionalInterleaver struct {
	branch int
	lines  [InterleaverBranches][]byte
	pos    [InterleaverBranches]int
}

// NewConvolutionalInterleaver returns a fresh DVB-S interleaver.
func NewConvolutionalInterleaver() *ConvolutionalInterleaver {
	i := &ConvolutionalInterleaver{}
	for branch := 0; branch < InterleaverBranches; branch++ {
		delay := branch * InterleaverStep
		i.lines[branch] = make([]byte, delay)
	}
	return i
}

// Reset clears all delay lines and returns the commutator to branch zero.
func (i *ConvolutionalInterleaver) Reset() {
	i.branch = 0
	for branch := 0; branch < InterleaverBranches; branch++ {
		clear(i.lines[branch])
		i.pos[branch] = 0
	}
}

// Process interleaves bytes while preserving state between calls. The output
// length equals the input length. The initial output includes the defined
// zero-filled delay-line transient; callers must keep stream framing aligned.
func (i *ConvolutionalInterleaver) Process(input []byte) []byte {
	output := make([]byte, len(input))
	for n, value := range input {
		branch := i.branch
		line := i.lines[branch]
		if len(line) == 0 {
			output[n] = value
		} else {
			position := i.pos[branch]
			output[n] = line[position]
			line[position] = value
			position++
			if position == len(line) {
				position = 0
			}
			i.pos[branch] = position
		}
		i.branch++
		if i.branch == InterleaverBranches {
			i.branch = 0
		}
	}
	return output
}

// InterleaveBytes interleaves one byte slice with freshly initialized state.
func InterleaveBytes(input []byte) []byte {
	return NewConvolutionalInterleaver().Process(input)
}
