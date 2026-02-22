package main

import (
	"fmt"
	"log"

	"github.com/adarshakb/BrainWave/internal/fft"
)

func main() {
	n := 100
	signal := make([]float64, n)
	for i := range signal {
		signal[i] = 1
	}

	freq, err := fft.DFT(signal)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(fft.Magnitudes(freq))
}
