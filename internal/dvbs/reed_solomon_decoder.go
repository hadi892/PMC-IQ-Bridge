package dvbs

import "fmt"

// DecodeRSPacket corrects up to eight byte errors in one DVB-S
// shortened RS(204,188) codeword. It returns the corrected 204-byte
// codeword, including parity. The caller may take [:RSDataBytes] for TS data.
func DecodeRSPacket(received []byte) ([]byte, error) {
	if len(received) != RSPacketBytes {
		return nil, fmt.Errorf("DVB-S RS decoder requires %d bytes, got %d", RSPacketBytes, len(received))
	}
	word := append([]byte(nil), received...)
	syndromes := make([]byte, RSParityBytes)
	allZero := true
	for root := 0; root < RSParityBytes; root++ {
		x := rsExp[root]
		var value byte
		for _, b := range word {
			value = gfMul(value, x) ^ b
		}
		syndromes[root] = value
		if value != 0 {
			allZero = false
		}
	}
	if allZero {
		return word, nil
	}

	locator, degree := berlekampMassey(syndromes)
	if degree == 0 || degree > RSParityBytes/2 {
		return nil, fmt.Errorf("uncorrectable RS codeword: locator degree %d", degree)
	}

	// Find error locations. A byte at position p contributes X^j to S_j,
	// where X=alpha^(n-1-p); roots of Lambda are therefore X^-1.
	positions := make([]int, 0, degree)
	powers := make([]int, 0, degree)
	for pos := 0; pos < len(word); pos++ {
		power := len(word) - 1 - pos
		z := rsExp[(255-(power%255))%255]
		if polyEvalAscending(locator, z) == 0 {
			positions = append(positions, pos)
			powers = append(powers, power)
		}
	}
	if len(positions) != degree {
		return nil, fmt.Errorf("uncorrectable RS codeword: found %d error locations, expected %d", len(positions), degree)
	}

	// Solve the first degree syndrome equations for error magnitudes.
	matrix := make([][]byte, degree)
	for row := 0; row < degree; row++ {
		matrix[row] = make([]byte, degree+1)
		matrix[row][degree] = syndromes[row]
		for col, power := range powers {
			matrix[row][col] = rsExp[(row*power)%255]
		}
	}
	magnitudes, ok := solveGF(matrix)
	if !ok {
		return nil, fmt.Errorf("uncorrectable RS codeword: singular error-magnitude system")
	}
	for i, pos := range positions {
		word[pos] ^= magnitudes[i]
	}
	for root := 0; root < RSParityBytes; root++ {
		x := rsExp[root]
		var value byte
		for _, b := range word {
			value = gfMul(value, x) ^ b
		}
		if value != 0 {
			return nil, fmt.Errorf("uncorrectable RS codeword: nonzero syndrome after correction")
		}
	}
	return word, nil
}

// DecodeRSStream corrects a stream of complete 204-byte RS codewords.
func DecodeRSStream(data []byte) ([]byte, error) {
	if len(data)%RSPacketBytes != 0 {
		return nil, fmt.Errorf("DVB-S RS input length must be a multiple of %d, got %d", RSPacketBytes, len(data))
	}
	out := make([]byte, 0, len(data)/RSPacketBytes*RSDataBytes)
	for offset := 0; offset < len(data); offset += RSPacketBytes {
		corrected, err := DecodeRSPacket(data[offset : offset+RSPacketBytes])
		if err != nil {
			return nil, fmt.Errorf("codeword at byte %d: %w", offset, err)
		}
		out = append(out, corrected[:RSDataBytes]...)
	}
	return out, nil
}

func berlekampMassey(sequence []byte) ([]byte, int) {
	c := make([]byte, len(sequence)+1)
	b := make([]byte, len(sequence)+1)
	c[0], b[0] = 1, 1
	degree, shift := 0, 1
	lastDiscrepancy := byte(1)

	for n := 0; n < len(sequence); n++ {
		discrepancy := sequence[n]
		for i := 1; i <= degree; i++ {
			discrepancy ^= gfMul(c[i], sequence[n-i])
		}
		if discrepancy == 0 {
			shift++
			continue
		}
		previous := append([]byte(nil), c...)
		scale := gfMul(discrepancy, gfInverse(lastDiscrepancy))
		for i := 0; i+shift < len(c); i++ {
			if b[i] != 0 {
				c[i+shift] ^= gfMul(scale, b[i])
			}
		}
		if 2*degree <= n {
			degree = n + 1 - degree
			b = previous
			lastDiscrepancy = discrepancy
			shift = 1
		} else {
			shift++
		}
	}
	return c[:degree+1], degree
}

func polyEvalAscending(poly []byte, x byte) byte {
	var value byte
	for i := len(poly)-1; i >= 0; i-- {
		value = gfMul(value, x) ^ poly[i]
	}
	return value
}

func solveGF(matrix [][]byte) ([]byte, bool) {
	n := len(matrix)
	for col := 0; col < n; col++ {
		pivot := col
		for pivot < n && matrix[pivot][col] == 0 {
			pivot++
		}
		if pivot == n {
			return nil, false
		}
		matrix[col], matrix[pivot] = matrix[pivot], matrix[col]
		inv := gfInverse(matrix[col][col])
		for j := col; j <= n; j++ {
			matrix[col][j] = gfMul(matrix[col][j], inv)
		}
		for row := 0; row < n; row++ {
			if row == col || matrix[row][col] == 0 {
				continue
			}
			factor := matrix[row][col]
			for j := col; j <= n; j++ {
				matrix[row][j] ^= gfMul(factor, matrix[col][j])
			}
		}
	}
	result := make([]byte, n)
	for i := range result {
		result[i] = matrix[i][n]
	}
	return result, true
}

func gfInverse(value byte) byte {
	if value == 0 {
		return 0
	}
	return rsExp[255-int(rsLog[value])]
}
