package dvbs

import (
    "bytes"
    "fmt"
)

// DVBSSoftStreamResult is the result of decoding one complete soft-symbol
// capture. This batch API keeps the Viterbi trellis continuous across the
// capture and searches all eight QPSK phase/conjugation ambiguities.
type DVBSSoftStreamResult struct {
    TransportStream []byte
    Rotation int
    DiscardedInterleaverBytes int
}

// DecodeDVBSSoftStream decodes a complete, byte-aligned DVB-S soft stream.
// The soft input contains one confidence byte per coded bit, ordered I then Q
// as emitted by QPSKSoftSymbols. It is a batch decoder: pass the full capture,
// not arbitrary independent chunks. It discards the 2244-byte deinterleaver
// startup transient, then decodes complete groups of eight RS codewords.
func DecodeDVBSSoftStream(soft []byte) (*DVBSSoftStreamResult, error) {
    if len(soft) == 0 || len(soft)%16 != 0 {
        return nil, fmt.Errorf("DVB-S soft stream must contain a non-empty whole number of bytes and coded-bit pairs")
    }
    decodedBits := len(soft)/2
    if decodedBits%8 != 0 {
        return nil, fmt.Errorf("DVB-S soft stream does not produce byte-aligned Viterbi output")
    }
    decodedBytes := decodedBits/8
    const startup = InterleaverBranches * InterleaverStep * (InterleaverBranches-1) / 2
    const groupBytes = packetsPerGroup * RSPacketBytes
    if decodedBytes < startup+groupBytes {
        return nil, fmt.Errorf("DVB-S capture too short: need at least %d decoded bytes for interleaver startup and one transport group, got %d", startup+groupBytes, decodedBytes)
    }

    var lastErr error
    for rotation := 0; rotation < 8; rotation++ {
        rotated := RotateQPSKSoftSymbols(soft, rotation)
        decoded, err := DecodeViterbi27(rotated, decodedBits)
        if err != nil {
            lastErr = err
            continue
        }
        deinterleaver := NewConvolutionalDeinterleaver()
        deinterleaved := deinterleaver.Process(decoded)
        if len(deinterleaved) <= startup {
            lastErr = fmt.Errorf("capture contains only deinterleaver startup bytes")
            continue
        }
        aligned := deinterleaved[startup:]
        usable := len(aligned)/groupBytes*groupBytes
        if usable == 0 {
            lastErr = fmt.Errorf("capture has no complete RS transport group after interleaver startup")
            continue
        }
        transport, err := DecodeDVBSTransportGroups(aligned[:usable])
        if err != nil {
            lastErr = err
            continue
        }
        if !validDVBSTransportSync(transport) {
            lastErr = fmt.Errorf("rotation %d did not produce aligned MPEG-TS sync bytes", rotation)
            continue
        }
        return &DVBSSoftStreamResult{
            TransportStream: transport,
            Rotation: rotation,
            DiscardedInterleaverBytes: startup,
        }, nil
    }
    if lastErr == nil { lastErr = fmt.Errorf("no QPSK ambiguity rotation decoded") }
    return nil, fmt.Errorf("DVB-S soft stream decode failed for all eight rotations: %w", lastErr)
}

func validDVBSTransportSync(data []byte) bool {
    if len(data) == 0 || len(data)%TransportPacketSize != 0 { return false }
    for offset := 0; offset < len(data); offset += TransportPacketSize {
        if data[offset] != SyncByte { return false }
    }
    return true
}

// EqualDVBSTransport is a small helper for callers that need exact TS equality.
func EqualDVBSTransport(a, b []byte) bool { return bytes.Equal(a, b) }
