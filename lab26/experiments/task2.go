package experiments

import (
	"fmt"
	"lab6/countsketch"
	"lab6/data"
	"math"
)

func Task2(events []data.Event) {
	exact := make(map[string]int64)

	for _, event := range events {
		exact[event.UserID]++
	}

	keys := []string{
		"user_0000",
		"user_1000",
	}

	for i := 1; i <= 20; i++ {
		keys = append(keys, fmt.Sprintf("user_%04d", i))
	}

	widths := []uint64{64, 256, 1024}
	const depth = 5
	const seed = 2026

	fmt.Println("=== Count Sketch experiment ===")
	fmt.Printf("Events: %d\n", len(events))
	fmt.Printf("Unique users: %d\n", len(exact))
	fmt.Printf("Depth: %d\n\n", depth)

	for _, width := range widths {
		cs := countsketch.New(width, depth, seed)

		for _, event := range events {
			cs.Add(event.UserID, 1)
		}

		fmt.Printf("=== Width: %d ===\n", width)
		fmt.Printf("%-14s %-12s %-12s\n", "User", "Exact", "Estimate")

		var totalError float64

		for _, key := range keys {
			exactCount := exact[key]
			estimatedCount := cs.Estimate(key)

			error := math.Abs(float64(estimatedCount - exactCount))
			totalError += error

			fmt.Printf(
				"%-14s %-12d %-12d\n",
				key,
				exactCount,
				estimatedCount,
			)
		}

		mae := totalError / float64(len(keys))

		fmt.Printf("MAE: %.4f\n\n", mae)
	}
}
