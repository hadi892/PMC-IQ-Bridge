package dvbs

import (
    "math"
    "reflect"
    "testing"
)

func newTestQPSKFrontEnd(t *testing.T) *QPSKReceiverFrontEnd {
    t.Helper()
    timing, err := NewQPSKSymbolTimingRecovery(2, 0.000625, 0.5, 0.05, 0.005)
    if err != nil { t.Fatal(err) }
    rx, err := NewQPSKReceiverFrontEnd(0.35, 7, 2, 0.01, -0.1, 0.1, timing)
    if err != nil { t.Fatal(err) }
    return rx
}

func TestQPSKReceiverFrontEndChunkingIsStable(t *testing.T) {
    input := make([]complex64, 1200)
    for i := range input {
        phase := float64(i)*math.Pi/2 + 0.13
        input[i] = complex(float32(math.Cos(phase)), float32(math.Sin(phase)))
    }
    whole := newTestQPSKFrontEnd(t).Process(input)
    chunkedRX := newTestQPSKFrontEnd(t)
    var chunked []byte
    for start := 0; start < len(input); start += 73 {
        end := start+73
        if end > len(input) { end = len(input) }
        chunked = append(chunked, chunkedRX.Process(input[start:end])...)
    }
    if !reflect.DeepEqual(whole, chunked) {
        t.Fatalf("front-end output differs across chunks: whole=%d bytes, chunked=%d bytes", len(whole), len(chunked))
    }
}

func TestQPSKReceiverFrontEndReportsFilterDelay(t *testing.T) {
    rx := newTestQPSKFrontEnd(t)
    if got := rx.GroupDelaySamples(); got != 7 {
        t.Fatalf("group delay = %d, want 7", got)
    }
    if got := rx.SamplesPerSymbol(); got != 2 {
        t.Fatalf("initial samples per symbol = %f, want 2", got)
    }
}
