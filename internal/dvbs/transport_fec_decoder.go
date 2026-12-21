package dvbs

import "fmt"

// DecodeDVBSTransportGroups accepts byte-aligned, deinterleaved DVB-S
// RS(204,188) codewords. It corrects each codeword, removes parity, then
// reverses energy dispersal on complete groups of eight MPEG-TS packets.
// Input must therefore contain complete groups of 8*204 bytes.
func DecodeDVBSTransportGroups(codewords []byte) ([]byte, error) {
    groupBytes := packetsPerGroup * RSPacketBytes
    if len(codewords)%groupBytes != 0 {
        return nil, fmt.Errorf("DVB-S FEC input must contain complete groups of %d RS bytes, got %d", groupBytes, len(codewords))
    }
    randomized, err := DecodeRSStream(codewords)
    if err != nil { return nil, err }
    out := make([]byte, 0, len(randomized))
    groupSize := packetsPerGroup * TransportPacketSize
    for offset := 0; offset < len(randomized); offset += groupSize {
        group, err := DerandomizeGroup(randomized[offset:offset+groupSize])
        if err != nil { return nil, fmt.Errorf("transport group at byte %d: %w", offset, err) }
        out = append(out, group...)
    }
    return out, nil
}
