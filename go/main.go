package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/davidmh115/week8assignment/internal/bootstrap"
	"github.com/davidmh115/week8assignment/internal/stats"
	"github.com/seehuhn/mt19937"
)

func main() {
	// Wrap MT19937 in rand.Rand
	source := mt19937.New()
	rng := rand.New(source)
	rng.Seed(time.Now().UnixNano()) // Seed the RNG

	// Generate 150 random observations ~ N(50, 10)
	n := 150
	data := make([]float64, n)
	for i := 0; i < n; i++ {
		u1 := rng.Float64()
		u2 := rng.Float64()
		z := math.Sqrt(-2*math.Log(u1)) * math.Cos(2*math.Pi*u2) // Box-Muller
		data[i] = 50 + 10*z
	}

	// Run bootstrap
	bootResults := bootstrap.Bootstrap(data, 1000)

	// Print first few results
	fmt.Println("Bootstrap sample means (first 10):", bootResults[:10])

	// Estimate bootstrap statistics
	bootMean := stats.Mean(bootResults)
	bootSE := stats.StdDev(bootResults)
	bootMedian := stats.Median(bootResults)

	fmt.Printf("Bootstrap Mean: %.4f\n", bootMean)
	fmt.Printf("Bootstrap Standard Error: %.4f\n", bootSE)
	fmt.Printf("Bootstrap Median: %.4f\n", bootMedian)
}
