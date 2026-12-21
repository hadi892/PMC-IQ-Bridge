// Package mobilebridge exposes the DVB-S HLS-to-IQ pipeline to Android via gomobile.
package mobilebridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"encoding/binary"
	"math"
	"net/http"
	"os"
	"time"

	"github.com/hadi892/PMC-IQ-Bridge/internal/dvbs"
	"github.com/hadi892/PMC-IQ-Bridge/internal/hls"
	"github.com/hadi892/PMC-IQ-Bridge/internal/iq"
	"github.com/hadi892/PMC-IQ-Bridge/internal/mpegts"
)

// Bridge owns one cancellable HLS-to-IQ conversion.
type Bridge struct {
	cancel context.CancelFunc
}

// NewBridge creates a bridge for one conversion at a time.
func NewBridge() *Bridge {
	return &Bridge{}
}

// Cancel stops the active HLS stream and finalizes the output file.
func (b *Bridge) Cancel() {
	if b != nil && b.cancel != nil {
		b.cancel()
	}
}

// GenerateHLS downloads an HLS MPEG-TS stream and writes DVB-S QPSK CF32_LE IQ.
// The source must be an unencrypted MPEG-TS HLS playlist. Live streams continue
// until Cancel is called. Incomplete groups of fewer than eight TS packets are
// discarded rather than replaced with fabricated transport packets.
func (b *Bridge) GenerateHLS(sourceURL, outputPath string, maxBandwidth int64, samplesPerSymbol int, rolloff float64) error {
	if b == nil {
		return errors.New("mobilebridge: nil bridge")
	}
	if sourceURL == "" || outputPath == "" {
		return errors.New("mobilebridge: source URL and output path are required")
	}
	if b.cancel != nil {
		return errors.New("mobilebridge: conversion already active")
	}

	ctx, cancel := context.WithCancel(context.Background())
	b.cancel = cancel
	defer func() {
		cancel()
		b.cancel = nil
	}()

	client := &http.Client{Timeout: 30 * time.Second}
	stream, err := hls.Open(ctx, sourceURL, client, maxBandwidth)
	if err != nil {
		return fmt.Errorf("open PMC HLS: %w", err)
	}
	tsReader := mpegts.NewReader(stream)

	encoder, err := dvbs.NewStreamEncoder(samplesPerSymbol, rolloff)
	if err != nil {
		return fmt.Errorf("create DVB-S encoder: %w", err)
	}
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create I/Q file: %w", err)
	}
	defer file.Close()

	writer, err := iq.NewFloat32LEWriter(file)
	if err != nil {
		return err
	}

	group := make([]byte, 0, 8*mpegts.PacketSize)
	var packets, groups uint64
	for {
		packet, readErr := tsReader.ReadPacket()
		if readErr == nil {
			group = append(group, packet[:]...)
			packets++
			if len(group) == 8*mpegts.PacketSize {
				samples, encodeErr := encoder.ProcessGroup(group)
				if encodeErr != nil {
					return fmt.Errorf("encode group %d: %w", groups, encodeErr)
				}
				if writeErr := writer.WriteSamples(samples); writeErr != nil {
					return fmt.Errorf("write I/Q group %d: %w", groups, writeErr)
				}
				groups++
				group = group[:0]
			}
			continue
		}
		if errors.Is(readErr, io.EOF) || errors.Is(readErr, io.ErrUnexpectedEOF) ||
			errors.Is(readErr, context.Canceled) || errors.Is(readErr, context.DeadlineExceeded) {
			break
		}
		return fmt.Errorf("read MPEG-TS: %w", readErr)
	}

	if err := writer.WriteSamples(encoder.Flush()); err != nil {
		return fmt.Errorf("write RRC tail: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync I/Q file: %w", err)
	}

	meta := struct {
		SourceURL string  `json:"source_url"`
		Format    string  `json:"format"`
		Modulation string `json:"modulation"`
		CodeRate  string  `json:"code_rate"`
		SPS       int     `json:"samples_per_symbol"`
		Rolloff   float64 `json:"rolloff"`
		Packets   uint64  `json:"complete_ts_packets"`
		Groups    uint64  `json:"encoded_groups"`
	}{
		SourceURL: sourceURL,
		Format: "CF32_LE (float32 I, float32 Q; headerless)",
		Modulation: "DVB-S QPSK",
		CodeRate: "1/2",
		SPS: samplesPerSymbol,
		Rolloff: rolloff,
		Packets: packets,
		Groups: groups,
	}
	metaFile, err := os.Create(outputPath + ".json")
	if err != nil {
		return fmt.Errorf("create metadata: %w", err)
	}
	if err := json.NewEncoder(metaFile).Encode(meta); err != nil {
		metaFile.Close()
		return fmt.Errorf("write metadata: %w", err)
	}
	if err := metaFile.Close(); err != nil {
		return fmt.Errorf("close metadata: %w", err)
	}
	if groups == 0 {
		return errors.New("PMC stream ended before eight complete MPEG-TS packets arrived; no valid DVB-S group was encoded")
	}
	return nil
}

// DecodeIQToTransportStream recovers MPEG-TS from a complete CF32_LE DVB-S
// baseband capture produced by this package. It is a software loopback
// decoder; it does not receive satellite RF.
func (b *Bridge) DecodeIQToTransportStream(inputPath, outputPath string) error {
	if inputPath == "" || outputPath == "" {
		return errors.New("mobilebridge: I/Q input and transport output paths are required")
	}
	info, err := os.Stat(inputPath)
	if err != nil {
		return fmt.Errorf("stat I/Q file: %w", err)
	}
	// The current batch Viterbi implementation retains a full-capture
	// traceback. Refuse large inputs rather than exhausting Android RAM.
	const maxBatchIQBytes = int64(16 << 20)
	if info.Size() > maxBatchIQBytes {
		return fmt.Errorf("I/Q file is %d bytes; safe batch decoder limit is %d bytes. Use a shorter I/Q capture or implement a streaming decoder", info.Size(), maxBatchIQBytes)
	}
	raw, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read I/Q file: %w", err)
	}
	if len(raw) == 0 || len(raw)%8 != 0 {
		return fmt.Errorf("I/Q file must contain complete CF32_LE complex samples (8-byte alignment), got %d bytes", len(raw))
	}
	samples := make([]complex64, len(raw)/8)
	for i := range samples {
		off := i * 8
		iv := math.Float32frombits(binary.LittleEndian.Uint32(raw[off:off+4]))
		qv := math.Float32frombits(binary.LittleEndian.Uint32(raw[off+4:off+8]))
		if math.IsNaN(float64(iv)) || math.IsInf(float64(iv), 0) || math.IsNaN(float64(qv)) || math.IsInf(float64(qv), 0) {
			return fmt.Errorf("invalid non-finite I/Q sample at index %d", i)
		}
		samples[i] = complex(iv, qv)
	}
	timing := dvbs.NewKISSDVBTimingRecovery()
	front, err := dvbs.NewQPSKReceiverFrontEnd(0.35, 7, 2, 0.01, -0.5, 0.5, timing)
	if err != nil {
		return fmt.Errorf("create QPSK receiver: %w", err)
	}
	soft := front.Process(samples)
	decoded, err := dvbs.DecodeDVBSSoftStream(soft)
	if err != nil {
		return fmt.Errorf("decode DVB-S I/Q: %w", err)
	}
	if err := os.WriteFile(outputPath, decoded.TransportStream, 0600); err != nil {
		return fmt.Errorf("write recovered MPEG-TS: %w", err)
	}
	return nil
}
