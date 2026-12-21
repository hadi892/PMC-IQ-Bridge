package dvbs

import (
    "bytes"
    "testing"
)

func TestDecodeDVBSTransportGroupsRoundTrip(t *testing.T) {
    ts := make([]byte, packetsPerGroup*TransportPacketSize)
    for packet := 0; packet < packetsPerGroup; packet++ {
        offset := packet*TransportPacketSize
        ts[offset] = SyncByte
        for i := 1; i < TransportPacketSize; i++ {
            ts[offset+i] = byte(packet*31+i)
        }
    }
    randomized, err := RandomizeGroup(ts)
    if err != nil { t.Fatal(err) }
    codewords, err := EncodeRSStream(randomized)
    if err != nil { t.Fatal(err) }
    decoded, err := DecodeDVBSTransportGroups(codewords)
    if err != nil { t.Fatal(err) }
    if !bytes.Equal(decoded, ts) {
        t.Fatal("DVB-S RS and energy-dispersal receive chain did not restore TS group")
    }
}

func TestDVBSSoftFECDecoderRejectsUnalignedBits(t *testing.T) {
    decoder := NewDVBSSoftFECDecoder(0)
    if _, err := decoder.Process(make([]byte, 18), 9); err == nil {
        t.Fatal("expected non-byte-aligned Viterbi output to be rejected")
    }
}
