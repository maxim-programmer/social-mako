package experiments

import (
	"fmt"
	"lab6/data"
	"lab6/kll"
	"math"
	"sort"
)

func Task4(events []data.Event) {
	durations := make([]float64, 0, len(events))

	for _, event := range events {
		durations = append(durations, float64(event.Duration))
	}

	sortedDurations := make([]float64, len(durations))
	copy(sortedDurations, durations)
	sort.Float64s(sortedDurations)

	quantiles := []float64{0.50, 0.90, 0.95}

	exact := make(map[float64]float64)

	for _, q := range quantiles {
		index := int(math.Ceil(q*float64(len(sortedDurations)))) - 1
		exact[q] = sortedDurations[index]
	}

	fmt.Println("=== KLL Sketch experiment ===")
	fmt.Printf("Events: %d\n", len(durations))
	fmt.Printf("Exact P50: %.0f ms\n", exact[0.50])
	fmt.Printf("Exact P90: %.0f ms\n", exact[0.90])
	fmt.Printf("Exact P95: %.0f ms\n\n", exact[0.95])

	ks := []int{64, 128, 256}
	const seed = 2026

	for _, k := range ks {
		sketch := kll.New(k, seed)

		for _, duration := range durations {
			sketch.Add(duration)
		}

		fmt.Printf("=== k = %d ===\n", k)
		fmt.Printf("Stored elements: %d\n", sketch.StoredCount())

		for _, q := range quantiles {
			estimated := sketch.Quantile(q)
			absoluteError := math.Abs(estimated - exact[q])

			fmt.Printf(
				"P%.0f: estimate = %.0f ms | exact = %.0f ms | absolute error = %.0f ms\n",
				q*100,
				estimated,
				exact[q],
				absoluteError,
			)
		}

		mass := sketch.Mass()

		fmt.Printf("Mass: %d\n", mass)
		fmt.Printf("Mass invariant: %t\n\n", mass == uint64(len(durations)))
	}
}
