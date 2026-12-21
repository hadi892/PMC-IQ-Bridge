# PMC-IQ-Bridge

Go implementation of a pipeline that can carry an **actual PMC MPEG transport
stream** through a DVB-S-compatible baseband encoder and write raw complex
S16 IQ samples for file-based receiver input.

## Current status

- [x] Go module initialized.
- [x] 188-byte MPEG-TS packet reader with sync recovery.
- [ ] HLS playlist and segment reader (pin gohlslib v1.4.0).
- [ ] DVB-S energy dispersal (PRBS).
- [ ] DVB-S shortened RS(204,188) outer coding.
- [ ] DVB-S convolutional interleaver.
- [ ] DVB-S convolutional coding, rate 1/2.
- [ ] QPSK mapping and RRC pulse shaping.
- [x] Headerless interleaved complex-float32 LE writer for KISS-DVB CFileFrontend.
- [ ] End-to-end verification against KISS-DVB.

## Data path

`PMC M3U8 -> HLS -> MPEG-TS -> 188-byte packets -> DVB-S FEC -> QPSK/RRC
-> raw CF32_LE IQ -> KISS-DVB CFileFrontend`

The TS reader in `internal/mpegts` accepts arbitrary byte chunking, aligns
188-byte packets using the 0x47 sync byte, and attempts to recover after
junk or a lost alignment.

## IQ file contract (target)

- IEEE-754 complex float32 samples (8 bytes per complex sample).
- Interleaved I,Q components: float32(I), then float32(Q).
- Little-endian byte order.
- Headerless raw file; sample rate and symbol rate must be configured
  separately by the receiver.

**Compatibility finding:** the inspected KISS-DVB CFileFrontend reads into
`[]complex64` using `binary.Read` with little-endian encoding. The file writer
therefore targets CF32_LE, not CS16_LE. This verifies the file reader's data
representation, but does not yet prove that the generated DVB-S waveform will
lock and decode end-to-end.

## Scope and limitations

This software can generate digital baseband IQ samples that encode the
received PMC transport-stream bytes. It does not capture PMC satellite RF,
does not create a Ku-band RF transmission, and does not remove the need to
obtain the HLS media bytes at least once. Offline playback is possible only
from segments that were previously downloaded or cached.

## Build status

The code has not yet been built or tested in this repository. The included
unit tests define the first packet-alignment checks.
