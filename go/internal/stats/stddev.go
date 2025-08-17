// stddev.go
package stats

import "math"

// StdDev calculates the sample standard deviation of a slice of float64 values
func StdDev(data []float64) float64 {
	mean := Mean(data)
	sum := 0.0
	for _, v := range data {
		sum += (v - mean) * (v - mean)
	}
	return math.Sqrt(sum / float64(len(data)-1))
}
