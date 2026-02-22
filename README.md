# BrainWave

A hobby Go project for experimenting with Fast Fourier Transform (FFT)-style signal analysis for brainwave data.

## Status
Work in progress, provided as-is.

## Features
- Baseline discrete Fourier transform (DFT) implementation in Go
- Simple synthetic-signal demonstration

## Requirements
- Go 1.22+

## Quick start
```bash
go run ./go
```

## Validate locally
```bash
go fmt ./...
go test ./...
```

## Project layout
- `go/fft.go` — CLI demo entrypoint + DFT helper
- `go/fft_test.go` — unit tests for DFT behavior

## Security
Do not commit private or sensitive data.
See `SECURITY.md` for vulnerability reporting.

## Contributing
See `CONTRIBUTING.md`.

## License
MIT — see `LICENSE`.
