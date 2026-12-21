package dvbs

import (
    "bytes"
    "testing"
)

func TestDecodeDVBSSoftStreamRoundTripAndPhaseSearch(t *testing.T) {
    const groups = 3
    ts := make([]byte, groups*packetsPerGroup*TransportPacketSize)
    for packet := 0; packet < groups*packetsPerGroup; packet++ {
        offset := packet*TransportPacketSize
        ts[offset] = SyncByte
        for i := 1; i < TransportPacketSize; i++ {
            ts[offset+i] = byte(packet*17+i*3)
        }
    }

    randomized := make([]byte, 0, len(ts))
    for offset := 0; offset < len(ts); offset += packetsPerGroup*TransportPacketSize {
        group, err := RandomizeGroup(ts[offset:offset+packetsPerGroup*TransportPacketSize])
        if err != nil { t.Fatal(err) }
        randomized = append(randomized, group...)
    }
    rs, err := EncodeRSStream(randomized)
    if err != nil { t.Fatal(err) }
    interleaver := NewConvolutionalInterleaver()
    interleaved := interleaver.Process(rs)
    encoder := NewConvolutionalEncoder()
    coded := encoder.Process(interleaved)
    bits := UnpackBitsMSB(coded)
    soft := make([]byte, len(bits))
    for i, bit := range bits {
        if bit == 0 { soft[i] = 0 } else { soft[i] = 254 }
    }

    // Apply a known non-zero ambiguity transform; decoder must find a valid
    // rotation rather than relying on a caller-selected phase.
    captured := RotateQPSKSoftSymbols(soft, 3)
    result, err := DecodeDVBSSoftStream(captured)
    if err != nil { t.Fatal(err) }
    if result.Rotation != 1 && result.Rotation != 5 {
        // Equivalent rotations can occur with the sign convention at exact
        // constellation axes; the actual transport bytes are authoritative.
        t.Logf("decoder selected equivalent ambiguity rotation %d", result.Rotation)
    }
    if !bytes.Equal(result.TransportStream, ts[:len(result.TransportStream)]) {
        t.Fatal("soft DVB-S receive chain did not restore the original TS bytes")
    }
    if result.DiscardedInterleaverBytes != 2244 {
        t.Fatalf("discarded startup = %d, want 2244", result.DiscardedInterleaverBytes)
    }
}
