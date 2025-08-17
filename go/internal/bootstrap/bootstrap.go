package bootstrap

import (
	"math/rand"
	"time"

	"github.com/davidmh115/week8assignment/internal/stats"
)

// Bootstrap takes a dataset and performs bootstrapping to estimate the distribution of the mean.
// nBoot is the number of bootstrap samples.
func Bootstrap(data []float64, nBoot int) []float64 {
	rand.Seed(time.Now().UnixNano())

	results := make([]float64, nBoot)
	n := len(data)

	for i := 0; i < nBoot; i++ {
		sample := make([]float64, n)
		for j := 0; j < n; j++ {
			// sample with replacement
			sample[j] = data[rand.Intn(n)]
		}
		results[i] = stats.Mean(sample)
	}
	return results
}
