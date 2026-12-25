package experiments

import (
	"fmt"
	"lab6/data"
	"lab6/hyperloglog"
	"math"
)

func Task3(events []data.Event) {
	exactUsers := make(map[string]struct{})

	for _, event := range events {
		exactUsers[event.UserID] = struct{}{}
	}

	exactCount := len(exactUsers)

	fmt.Println("=== HyperLogLog experiment ===")
	fmt.Printf("Events: %d\n", len(events))
	fmt.Printf("Exact unique users: %d\n\n", exactCount)

	precisions := []uint8{6, 8, 10}

	for _, p := range precisions {
		hll := hyperloglog.New(p)

		for _, event := range events {
			hll.Add(event.UserID)
		}

		estimate := hll.Count()

		relativeError := math.Abs(estimate-float64(exactCount)) /
			float64(exactCount) * 100

		for _, event := range events {
			hll.Add(event.UserID)
		}

		repeatedEstimate := hll.Count()

		fmt.Printf("=== p = %d ===\n", p)
		fmt.Printf("Registers: %d\n", 1<<p)
		fmt.Printf("Exact count: %d\n", exactCount)
		fmt.Printf("HLL estimate: %.2f\n", estimate)
		fmt.Printf("Relative error: %.4f%%\n", relativeError)
		fmt.Printf("After repeated additions: %.2f\n", repeatedEstimate)
		fmt.Printf("Estimate unchanged: %t\n\n", estimate == repeatedEstimate)
	}
}
