package main

import (
	"fmt"
	"math"
)

func discreteFourierTransform(x []float64) []float64 {
	n := len(x)
	ans := make([]float64, n)

	for k := 0; k < n; k++ {
		c := (-2.0 * math.Pi * float64(k)) / float64(n)
		for i := 0; i < n; i++ {
			ans[k] += x[i] * math.Pow(math.E, c*float64(i))
		}
	}

	return ans
}

func main() {
	fmt.Println("Hello world", math.E)

	const n = 100
	x := make([]float64, n)
	for i := range x {
		x[i] = 1
	}

	ans := discreteFourierTransform(x)
	fmt.Println(ans)
}
