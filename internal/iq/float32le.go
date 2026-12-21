// Package iq writes raw complex float32 samples in little-endian I/Q order.
package iq

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
)

// Float32LEWriter writes headerless samples as I0,Q0,I1,Q1,... where each
// component is IEEE-754 float32 little-endian. This matches the current
// KISS-DVB CFileFrontend implementation, which binary.Reads []complex64.
type Float32LEWriter struct {
	w io.Writer
}

// NewFloat32LEWriter creates a writer around dst.
func NewFloat32LEWriter(dst io.Writer) (*Float32LEWriter, error) {
	if dst == nil {
		return nil, errors.New("iq: nil destination")
	}
	return &Float32LEWriter{w: dst}, nil
}

// WriteSamples writes n complex samples. Each sample occupies 8 bytes.
func (w *Float32LEWriter) WriteSamples(samples []complex64) error {
	if w == nil || w.w == nil {
		return errors.New("iq: uninitialized writer")
	}
	var raw [8]byte
	for _, sample := range samples {
		binary.LittleEndian.PutUint32(raw[0:4], math.Float32bits(real(sample)))
		binary.LittleEndian.PutUint32(raw[4:8], math.Float32bits(imag(sample)))
		if _, err := w.w.Write(raw[:]); err != nil {
			return err
		}
	}
	return nil
}
