package main

import (
	"math"
	"testing"

	"github.com/adarshakb/BrainWave/internal/fft"
)

func TestDFTAllOnesHasExpectedDCComponent(t *testing.T) {
	n := 8
	x := make([]float64, n)
	for i := range x {
		x[i] = 1
	}

	freq, err := fft.DFT(x)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(real(freq[0])-float64(n)) > 1e-6 {
		t.Fatalf("expected DC=%d, got %f", n, real(freq[0]))
	}
}
