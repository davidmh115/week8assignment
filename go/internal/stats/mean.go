// mean.go
package stats

// Mean calculates the mean of a slice of float64 values
func Mean(data []float64) float64 {
	sum := 0.0
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}
