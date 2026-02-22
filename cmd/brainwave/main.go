package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/adarshakb/BrainWave/internal/fft"
)

func main() {
	n := flag.Int("n", 64, "number of samples in the generated constant signal")
	flag.Parse()

	signal := make([]float64, *n)
	for i := range signal {
		signal[i] = 1
	}

	freq, err := fft.DFT(signal)
	if err != nil {
		log.Fatal(err)
	}

	mags := fft.Magnitudes(freq)
	fmt.Printf("DFT computed for %d samples. DC=%.2f\n", *n, mags[0])
}
