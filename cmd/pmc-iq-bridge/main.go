package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/hadi892/PMC-IQ-Bridge/internal/dvbs"
	"github.com/hadi892/PMC-IQ-Bridge/internal/hls"
	"github.com/hadi892/PMC-IQ-Bridge/internal/iq"
	"github.com/hadi892/PMC-IQ-Bridge/internal/mpegts"
)

type metadata struct {
	SourceURL      string  `json:"source_url"`
	OutputFormat   string  `json:"output_format"`
	Modulation     string  `json:"modulation"`
	CodeRate       string  `json:"code_rate"`
	SamplesPerSym  int     `json:"samples_per_symbol"`
	SymbolRate     int64   `json:"symbol_rate"`
	ExpectedTSBitrate int64 `json:"expected_ts_bitrate_bps"`
	SampleRate     int64   `json:"sample_rate"`
	RollOff        float64 `json:"rolloff"`
}

func main() {
	source := flag.String("url", "https://pmchls.wns.live/hls/stream.m3u8", "PMC HLS M3U8 URL")
	output := flag.String("out", "pmc.cf32", "output raw CF32_LE IQ file")
	maxBandwidth := flag.Int64("max-bandwidth", 128000, "maximum HLS variant bandwidth in bit/s; 0 selects the lowest variant")
	sps := flag.Int("sps", 2, "IQ samples per QPSK symbol (KISS-DVB default is 2)")
	symbolRate := flag.Int64("symbol-rate", 1000000, "QPSK symbol rate in symbols/s (KISS-DVB default is 1 MHz)")
	rolloff := flag.Float64("rolloff", 0.35, "RRC roll-off factor")
	flag.Parse()

	if *symbolRate <= 0 {
		log.Fatal("-symbol-rate must be positive")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := &http.Client{Timeout: 30 * time.Second}
	stream, err := hls.Open(ctx, *source, client, *maxBandwidth)
	if err != nil {
		log.Fatalf("open HLS: %v", err)
	}
	tsReader := mpegts.NewReader(stream)

	encoder, err := dvbs.NewStreamEncoder(*sps, *rolloff)
	if err != nil {
		log.Fatalf("create DVB-S encoder: %v", err)
	}
	file, err := os.Create(*output)
	if err != nil {
		log.Fatalf("create output: %v", err)
	}
	defer file.Close()
	writer, err := iq.NewFloat32LEWriter(file)
	if err != nil {
		log.Fatalf("create IQ writer: %v", err)
	}

	group := make([]byte, 0, 8*mpegts.PacketSize)
	var packets, groups uint64
	for {
		packet, readErr := tsReader.ReadPacket()
		if readErr == nil {
			group = append(group, packet[:]...)
			packets++
			if len(group) == 8*mpegts.PacketSize {
				if err := encodeAndWrite(encoder, writer, group); err != nil {
					log.Fatalf("encode group %d: %v", groups, err)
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
		log.Fatalf("read MPEG-TS: %v", readErr)
	}

	if len(group) > 0 {
		padded := make([]byte, 8*mpegts.PacketSize)
		copy(padded, group)
		for packet := len(group) / mpegts.PacketSize; packet < 8; packet++ {
			offset := packet * mpegts.PacketSize
			for i := 0; i < mpegts.PacketSize; i++ {
				padded[offset+i] = 0xFF
			}
			padded[offset] = mpegts.SyncByte
			padded[offset+1] = 0x1F
			padded[offset+2] = 0xFF
			padded[offset+3] = 0x10
		}
		if err := encodeAndWrite(encoder, writer, padded); err != nil {
			log.Fatalf("encode final padded group: %v", err)
		}
		groups++
	}
	if err := writer.WriteSamples(encoder.Flush()); err != nil {
		log.Fatalf("write RRC tail: %v", err)
	}

	meta := metadata{
		SourceURL: *source, OutputFormat: "CF32_LE (float32 I, float32 Q; headerless)",
		Modulation: "DVB-S QPSK", CodeRate: "1/2",
		SamplesPerSym: *sps, SymbolRate: *symbolRate,
		SampleRate: *symbolRate * int64(*sps),
		ExpectedTSBitrate: *symbolRate * 188 / 204, RollOff: *rolloff,
	}
	metaPath := *output + ".json"
	metaFile, err := os.Create(metaPath)
	if err != nil {
		log.Fatalf("create metadata: %v", err)
	}
	if err := json.NewEncoder(metaFile).Encode(meta); err != nil {
		metaFile.Close()
		log.Fatalf("write metadata: %v", err)
	}
	if err := metaFile.Close(); err != nil {
		log.Fatalf("close metadata: %v", err)
	}
	absOutput, _ := filepath.Abs(*output)
	fmt.Printf("Finished: %d TS packets, %d eight-packet groups\nIQ file: %s\nMetadata: %s\n", packets, groups, absOutput, metaPath)
}

func encodeAndWrite(encoder *dvbs.StreamEncoder, writer *iq.Float32LEWriter, group []byte) error {
	samples, err := encoder.ProcessGroup(group)
	if err != nil {
		return err
	}
	return writer.WriteSamples(samples)
}
