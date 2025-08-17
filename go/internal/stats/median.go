// median.go
package stats

import "sort"

// Median calculates the median of a slice of float64 values
func Median(x []float64) float64 {
	n := len(x)
	if n == 0 {
		return 0
	}
	y := make([]float64, n)
	copy(y, x)
	sort.Float64s(y)
	mid := n / 2
	if n%2 == 1 {
		return y[mid]
	}
	return 0.5 * (y[mid-1] + y[mid])
}
