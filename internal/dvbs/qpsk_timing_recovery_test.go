package dvbs

import (
	"math"
	"reflect"
	"testing"
)

func TestQPSKTimingRecoveryRejectsInvalidParameters(t *testing.T) {
	for _, tc := range []struct{ omega, gainOmega, mu, gainMu, limit float64 }{
		{0, 0, .5, .1, .005}, {2, -1, .5, .1, .005},
		{2, 0, 1, .1, .005}, {2, 0, .5, -1, .005},
	} {
		if _, err := NewQPSKSymbolTimingRecovery(tc.omega, tc.gainOmega, tc.mu, tc.gainMu, tc.limit); err == nil {
			t.Fatalf("expected invalid parameters to fail: %+v", tc)
		}
	}
}

func TestQPSKTimingRecoveryChunkingIsStable(t *testing.T) {
	input := make([]complex64, 400)
	for i := range input {
		v := float32(math.Sin(float64(i)*.31))
		w := float32(math.Cos(float64(i)*.31))
		input[i] = complex(v, w)
	}
	a := NewKISSDVBTimingRecovery()
	b := NewKISSDVBTimingRecovery()
	whole := a.Process(input)
	var chunked []complex64
	for start := 0; start < len(input); start += 37 {
		end := start + 37
		if end > len(input) { end = len(input) }
		chunked = append(chunked, b.Process(input[start:end])...)
	}
	if !reflect.DeepEqual(whole, chunked) {
		t.Fatalf("chunked timing output differs: whole=%d chunked=%d", len(whole), len(chunked))
	}
	if math.Abs(a.Omega()-b.Omega()) > 1e-12 || math.Abs(a.Mu()-b.Mu()) > 1e-12 {
		t.Fatalf("timing loop state differs beyond floating-point tolerance: omega %.16g/%.16g mu %.16g/%.16g", a.Omega(), b.Omega(), a.Mu(), b.Mu())
	}
}

func TestKISSDVBTimingRecoveryUsesTwoSamplesPerSymbol(t *testing.T) {
	r := NewKISSDVBTimingRecovery()
	input := make([]complex64, 202)
	for i := range input {
		if (i/2)%2 == 0 { input[i] = complex(1, 1) } else { input[i] = complex(-1, -1) }
	}
	out := r.Process(input)
	if len(out) < 90 || len(out) > 102 {
		t.Fatalf("unexpected recovered symbol count: %d", len(out))
	}
	if math.IsNaN(r.Omega()) || math.IsInf(r.Omega(), 0) || r.Omega() < 1.99 || r.Omega() > 2.01 {
		t.Fatalf("invalid samples-per-symbol estimate: %f", r.Omega())
	}
}
