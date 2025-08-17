package bootstrap

import (
	"math"
	"testing"

	"github.com/davidmh115/week8assignment/internal/stats"
)

// ----------------------
// Unit Tests
// ----------------------

func TestMean(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5}
	expected := 3.0
	result := stats.Mean(data)
	if math.Abs(result-expected) > 1e-9 {
		t.Errorf("Mean() = %.5f; want %.5f", result, expected)
	}
}

func TestStdDev(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5}
	expected := math.Sqrt(2.5) // sample standard deviation
	result := stats.StdDev(data)
	if math.Abs(result-expected) > 1e-9 {
		t.Errorf("StdDev() = %.5f; want %.5f", result, expected)
	}
}

func TestBootstrapLength(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5}
	nBoot := 100
	result := Bootstrap(data, nBoot)
	if len(result) != nBoot {
		t.Errorf("Bootstrap length = %d; want %d", len(result), nBoot)
	}
}

// ----------------------
// Benchmarks
// ----------------------

func BenchmarkBootstrapSmall(b *testing.B) {
	data := make([]float64, 100)
	for i := range data {
		data[i] = float64(i + 1)
	}
	for n := 0; n < b.N; n++ {
		Bootstrap(data, 1000)
	}
}

func BenchmarkBootstrapLarge(b *testing.B) {
	data := make([]float64, 10000)
	for i := range data {
		data[i] = float64(i + 1)
	}
	for n := 0; n < b.N; n++ {
		Bootstrap(data, 10000)
	}
}
