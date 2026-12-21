# PMC-IQ-Bridge

A Go program that converts MPEG-TS bytes obtained from an HLS playlist into a
DVB-S QPSK complex-baseband IQ file intended for the **unchanged** KISS-DVB
`CFileFrontend`.

## Implemented modules

- HLS reader for master/media playlists, relative segment URLs, live playlist
  refresh, and lowest-bandwidth variant selection (or a configured cap).
- MPEG-TS 188-byte packet alignment and sync recovery.
- DVB-S energy dispersal in groups of eight TS packets.
- Shortened systematic RS(204,188) outer encoder and receiver-side decoder
  over GF(256), polynomial 0x11D, roots alpha^0 through alpha^15; decoder
  corrects up to eight byte errors per 204-byte codeword.
- Forney convolutional byte interleaver and matching receiver-side
deinterleaver, I=12 and M=17 (2244-byte combined latency).
- K=7, rate-1/2 convolutional encoder. Its bit order follows the
  0x4F/0x6D polynomial convention used by KISS-DVB's Viterbi27 implementation.
- Gray QPSK mapper and RRC pulse shaping (roll-off 0.35 by default).
- Headerless CF32_LE IQ writer: float32 I followed by float32 Q, little-endian.
- CLI: HLS URL in, raw IQ file and JSON metadata out.

## Pipeline

`M3U8 -> HLS TS segments -> 188-byte TS packets -> energy dispersal
-> RS(204,188) -> convolutional interleaver -> convolutional encoder
-> QPSK -> RRC -> CF32_LE IQ`

The CLI defaults to the publicly listed PMC playlist
`https://pmchls.wns.live/hls/stream.m3u8`. Example invocation:

```sh
go run ./cmd/pmc-iq-bridge -out pmc.cf32
```

The default HLS variant cap is 128 kbit/s. Use `-max-bandwidth 0` to select
the lowest advertised variant without a fixed cap. The defaults are 1 Msymbol/s and 2 samples/symbol (2 Msamples/s), matching
the values hard-coded in the inspected KISS-DVB `main.go`. At 2 samples per
symbol, the transmitter uses 15 RRC taps to match the current receiver filter
length. The metadata also reports the corresponding MPEG-TS rate:
`symbol_rate * 188 / 204` (about 921.6 kbit/s at 1 Msymbol/s).

**Important rate constraint:** choosing a sample rate alone does not make an
arbitrary HLS stream compatible. The input TS packet rate must correspond to
the chosen symbol rate, or a proper rate adapter with PCR handling is needed.
The current CLI does not yet insert null packets or retime PCR values. Therefore
the generated IQ must not be assumed to play at the original programme speed
or lock in KISS-DVB merely because the sample format and nominal clock match.
Other rates can be selected, but the receiver must use matching sample/symbol
rates and compatible filter settings.

## KISS-DVB compatibility

The KISS-DVB `CFileFrontend` source was inspected read-only. It reads a
`[]complex64` from a little-endian binary file, so the IQ output format is
headerless CF32_LE (8 bytes per complex sample), not CS16_LE. No source files
in the KISS-DVB repository are changed by this project.

The byte representation is confirmed. The transmitter's PRBS recurrence is
also checked against KISS-DVB's read-only `dvbs.go` implementation and ETSI
EN 300 421. The selected convolutional polynomials (0x4F/0x6D) match the
KISS-DVB Viterbi implementation. Full end-to-end demodulation by KISS-DVB has
**not** yet been demonstrated; soft-decision Viterbi decoding, filter response,
constellation orientation, timing recovery, and receiver lock still require
implementation or an independent test using an actual media stream.

## HLS limitations

The current HLS reader handles MPEG-TS media segments and one selected
master-playlist variant. It deliberately rejects AES-encrypted segments,
fragmented MP4 playlists, byte-range segments, and low-latency HLS parts.
Alternate audio renditions are not yet multiplexed. The PMC playlist URL and
its current availability have not been verified by this repository.

## Important scope

The generated IQ is a digital encoding of the actual MPEG-TS bytes fetched
from HLS; it is not a capture of satellite RF and does not create a Ku-band
signal. The first HLS download still consumes internet data. Replaying
previously saved TS or IQ files can be offline after the bytes have been
obtained.

This repository currently contains a Go CLI and Go unit tests, not an Android
APK or a complete on-device receiver. KISS-DVB's current desktop entry point
uses GLFW/OpenGL and desktop UI dependencies, so it cannot simply be dropped
into an Android app unchanged. A separate Android receiver/UI port would be
required; the upstream KISS-DVB repository remains read-only.

## Validation

GitHub Actions runs `go test ./...` and `go vet ./...` on pushes. Unit tests
cover packet parsing, RS correction up to eight byte errors, FEC primitives,
QPSK/RRC behavior, and the streaming pipeline. These are software tests, not proof of successful reception from a
satellite or a live PMC service.
