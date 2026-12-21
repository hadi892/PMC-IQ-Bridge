package dvbs

import (
	"fmt"
	"math"
)

// QPSKSymbolTimingRecovery is a streaming Mueller-and-Muller timing loop.
// It uses linear fractional-delay interpolation; KISS-DVB uses the same
// M&M detector with an MMSE FIR interpolator, so this is algorithm-compatible
// but not yet tap-for-tap interpolation-equivalent.
type QPSKSymbolTimingRecovery struct {
	omega, omegaMid, omegaLimit float64
	gainOmega, gainMu float64
	mu float64
	p2, p1, p0 complex64
	c2, c1, c0 complex64
	haveHistory int
	buffer []complex64
}

// NewQPSKSymbolTimingRecovery configures a timing loop. omega is input
// samples per output symbol; for KISS-DVB's 2 Msamples/s and 1 Msymbol/s,
// omega is 2.0. mu is the initial fractional sample position in [0,1).
func NewQPSKSymbolTimingRecovery(omega, gainOmega, mu, gainMu, omegaRelativeLimit float64) (*QPSKSymbolTimingRecovery, error) {
	if math.IsNaN(omega) || math.IsInf(omega, 0) || omega <= 0 {
		return nil, fmt.Errorf("omega must be finite and positive")
	}
	if math.IsNaN(gainOmega) || math.IsInf(gainOmega, 0) || math.IsNaN(gainMu) || math.IsInf(gainMu, 0) || gainOmega < 0 || gainMu < 0 {
		return nil, fmt.Errorf("timing loop gains must be finite and non-negative")
	}
	if math.IsNaN(mu) || math.IsInf(mu, 0) || mu < 0 || mu >= 1 {
		return nil, fmt.Errorf("mu must be in [0,1)")
	}
	if math.IsNaN(omegaRelativeLimit) || math.IsInf(omegaRelativeLimit, 0) || omegaRelativeLimit < 0 {
		return nil, fmt.Errorf("omega relative limit must be finite and non-negative")
	}
	return &QPSKSymbolTimingRecovery{
		omega: omega, omegaMid: omega,
		omegaLimit: omegaRelativeLimit * omega,
		gainOmega: gainOmega, gainMu: gainMu, mu: mu,
	}, nil
}

// NewKISSDVBTimingRecovery returns the timing-loop constants used by the
// inspected KISS-DVB receive path: sps=2, gainOmega=.000625, mu=.5,
// gainMu=.05, omegaRelativeLimit=.005.
func NewKISSDVBTimingRecovery() *QPSKSymbolTimingRecovery {
	r, _ := NewQPSKSymbolTimingRecovery(2, 0.000625, 0.5, 0.05, 0.005)
	return r
}

func timingSlicer(v complex64) complex64 {
	r, i := float32(0), float32(0)
	if real(v) > 0 { r = 1 }
	if imag(v) > 0 { i = 1 }
	return complex(r, i)
}

func linearComplex(a, b complex64, mu float64) complex64 {
	m := float32(mu)
	return a*(1-m) + b*m
}

// Process returns recovered symbol samples. State and unconsumed input are
// retained across calls, so arbitrary chunk boundaries are supported.
func (r *QPSKSymbolTimingRecovery) Process(input []complex64) []complex64 {
	if r == nil || len(input) == 0 { return nil }
	r.buffer = append(r.buffer, input...)
	out := make([]complex64, 0, len(input)/2+2)
	pos := 0.0
	for pos+1 < float64(len(r.buffer)) {
		idx := int(math.Floor(pos))
		frac := pos - float64(idx)
		r.p2, r.p1, r.p0 = r.p1, r.p0, linearComplex(r.buffer[idx], r.buffer[idx+1], frac)
		r.c2, r.c1, r.c0 = r.c1, r.c0, timingSlicer(r.p0)
		x := (r.c0-r.c2) * complex(real(r.p1), -imag(r.p1))
		y := (r.p0-r.p2) * complex(real(r.c1), -imag(r.c1))
		err := float64(real(y-x))
		if err > 1 { err = 1 } else if err < -1 { err = -1 }
		out = append(out, r.p0)

		r.omega += r.gainOmega * err
		delta := r.omega - r.omegaMid
		if delta > r.omegaLimit { delta = r.omegaLimit }
		if delta < -r.omegaLimit { delta = -r.omegaLimit }
		r.omega = r.omegaMid + delta
		r.mu += r.omega + r.gainMu*err
		step := math.Floor(r.mu)
		pos += step
		r.mu -= step
	}
	consumed := int(math.Floor(pos))
	if consumed > 0 {
		if consumed >= len(r.buffer) { consumed = len(r.buffer)-1 }
		r.buffer = append(r.buffer[:0], r.buffer[consumed:]...)
		pos -= float64(consumed)
	}
	// pos is local to the retained buffer and is normally zero after integer
	// stepping; preserve its fractional part as the loop's next interpolation.
	if pos > 0 { r.mu = math.Mod(r.mu+pos, 1) }
	return out
}

// Omega returns the current samples-per-symbol estimate.
func (r *QPSKSymbolTimingRecovery) Omega() float64 {
	if r == nil { return 0 }
	return r.omega
}

// Mu returns the current fractional interpolation phase.
func (r *QPSKSymbolTimingRecovery) Mu() float64 {
	if r == nil { return 0 }
	return r.mu
}
