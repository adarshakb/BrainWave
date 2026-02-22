# BrainWave

A Go project for experimenting with FFT/DFT-style signal analysis for brainwave-like signals.

## Modernized architecture
- `internal/fft` — transform library (DFT, inverse DFT, magnitudes)
- `cmd/brainwave` — CLI entrypoint
- `go/fft.go` — legacy-compatible demo entrypoint

## Requirements
- Go 1.22+

## Run
```bash
go run ./cmd/brainwave
```

## Test
```bash
go test ./...
go test -race ./...
```

## Extras
```bash
# Benchmark
go test -bench=. ./internal/fft

# Optional fuzzing
go test -fuzz=FuzzRoundTrip ./internal/fft
```

## Notes
This repo intentionally uses a straightforward O(n²) DFT implementation for clarity and educational value.
