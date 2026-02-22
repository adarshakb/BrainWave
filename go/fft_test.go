package main

import (
	"math"
	"testing"
)

func TestDFTAllOnesHasExpectedDCComponent(t *testing.T) {
	n := 8
	x := make([]float64, n)
	for i := range x {
		x[i] = 1
	}

	ans := discreteFourierTransform(x)

	if math.Abs(ans[0]-float64(n)) > 1e-6 {
		t.Fatalf("expected ans[0]=%d, got %f", n, ans[0])
	}
}
