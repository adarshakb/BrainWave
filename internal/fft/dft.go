package fft

import (
	"errors"
	"math"
	"math/cmplx"
)

var ErrEmptySignal = errors.New("signal cannot be empty")

// DFT computes the discrete Fourier transform for a real-valued signal.
func DFT(signal []float64) ([]complex128, error) {
	if len(signal) == 0 {
		return nil, ErrEmptySignal
	}

	n := len(signal)
	out := make([]complex128, n)

	for k := 0; k < n; k++ {
		var sum complex128
		for i := 0; i < n; i++ {
			angle := -2 * math.Pi * float64(k*i) / float64(n)
			sum += complex(signal[i], 0) * cmplx.Exp(complex(0, angle))
		}
		out[k] = sum
	}

	return out, nil
}

// IDFT computes the inverse transform.
func IDFT(freq []complex128) ([]float64, error) {
	if len(freq) == 0 {
		return nil, ErrEmptySignal
	}

	n := len(freq)
	out := make([]float64, n)

	for i := 0; i < n; i++ {
		var sum complex128
		for k := 0; k < n; k++ {
			angle := 2 * math.Pi * float64(k*i) / float64(n)
			sum += freq[k] * cmplx.Exp(complex(0, angle))
		}
		out[i] = real(sum) / float64(n)
	}

	return out, nil
}

func Magnitudes(freq []complex128) []float64 {
	out := make([]float64, len(freq))
	for i := range freq {
		out[i] = cmplx.Abs(freq[i])
	}
	return out
}
