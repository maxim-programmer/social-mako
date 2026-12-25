package experiments

import (
	"fmt"
	"lab6/bloom"
	"lab6/data"
	"math"
)

const (
	insertCount = 8_000
	testCount   = 4_000
	hashCount   = 5
)

func Task1(events []data.Event) {
	fmt.Println("Задание 1")

	if len(events) != data.EventCount {
		panic("unexpected number of events")
	}

	fmt.Println("=== Source data validation ===")

	users := make(map[string]int)

	for _, event := range events {
		users[event.UserID]++
	}

	fmt.Printf("Events: %d\n", len(events))
	fmt.Printf("Unique users: %d\n", len(users))
	fmt.Printf("user_0000 events: %d\n", users["user_0000"])
	fmt.Printf("user_1000 events: %d\n", users["user_1000"])

	fmt.Println()

	sizes := []uint64{
		32_768,
		65_536,
		131_072,
	}

	fmt.Println("=== Bloom Filter experiment ===")

	fmt.Printf(
		"%-12s %-12s %-16s %-16s %-16s\n",
		"Bits",
		"Bytes",
		"False Negatives",
		"False Positives",
		"Theoretical FP",
	)

	for _, m := range sizes {
		filter := bloom.New(m, hashCount)

		for i := 0; i < insertCount; i++ {
			filter.Add(events[i].EventID)
		}

		falseNegatives := 0

		for i := 0; i < insertCount; i++ {
			if !filter.Contains(events[i].EventID) {
				falseNegatives++
			}
		}

		falsePositives := 0

		for i := insertCount; i < insertCount+testCount; i++ {
			if filter.Contains(events[i].EventID) {
				falsePositives++
			}
		}

		actualRate := float64(falsePositives) / float64(testCount)

		theoreticalRate := math.Pow(
			1-math.Exp(
				-float64(hashCount*insertCount)/float64(m),
			),
			hashCount,
		)

		fmt.Printf(
			"%-12d %-12d %-16d %-16d %-15.4f%%\n",
			m,
			filter.SizeBytes(),
			falseNegatives,
			falsePositives,
			theoreticalRate*100,
		)

		fmt.Printf(
			"FP rate: %.4f%% | Theoretical: %.4f%%\n\n",
			actualRate*100,
			theoreticalRate*100,
		)
	}
}
