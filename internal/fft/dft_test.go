package fft

import (
	"math"
	"math/rand"
	"testing"
)

func TestDFT_ConstantSignalDC(t *testing.T) {
	n := 16
	s := make([]float64, n)
	for i := range s {
		s[i] = 1
	}

	freq, err := DFT(s)
	if err != nil {
		t.Fatal(err)
	}
	if got := real(freq[0]); math.Abs(got-float64(n)) > 1e-6 {
		t.Fatalf("DC mismatch: got %.6f want %d", got, n)
	}
}

func TestRoundTripDFT_IDFT(t *testing.T) {
	sig := []float64{0, 1, 0.5, -1.2, 3.4, 2.1, -0.7, 0}
	freq, err := DFT(sig)
	if err != nil {
		t.Fatal(err)
	}
	out, err := IDFT(freq)
	if err != nil {
		t.Fatal(err)
	}
	for i := range sig {
		if math.Abs(sig[i]-out[i]) > 1e-6 {
			t.Fatalf("roundtrip mismatch at %d: in=%.8f out=%.8f", i, sig[i], out[i])
		}
	}
}

func TestEmptySignal(t *testing.T) {
	if _, err := DFT(nil); err == nil {
		t.Fatal("expected error for empty signal")
	}
	if _, err := IDFT(nil); err == nil {
		t.Fatal("expected error for empty frequency")
	}
}

func FuzzRoundTrip(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4})
	f.Fuzz(func(t *testing.T, in []byte) {
		if len(in) == 0 {
			t.Skip()
		}
		sig := make([]float64, len(in))
		for i, b := range in {
			sig[i] = float64(int(b)-128) / 10
		}
		freq, err := DFT(sig)
		if err != nil {
			t.Fatal(err)
		}
		out, err := IDFT(freq)
		if err != nil {
			t.Fatal(err)
		}
		for i := range sig {
			if math.Abs(sig[i]-out[i]) > 1e-5 {
				t.Fatalf("mismatch at %d", i)
			}
		}
	})
}

func BenchmarkDFT(b *testing.B) {
	n := 256
	sig := make([]float64, n)
	for i := range sig {
		sig[i] = rand.Float64()
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = DFT(sig)
	}
}
