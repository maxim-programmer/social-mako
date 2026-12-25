package experiments

import (
	"fmt"
	"math/rand"
	"time"
	"tree-range-lab/rangequery"
)

func Task08() {
	const (
		dataSize   = 100_000
		queryCount = 1_000
	)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	data := make([]int, dataSize)
	for i := range data {
		data[i] = rng.Intn(100)
	}

	type Query struct {
		Left  int
		Right int
	}

	queries := make([]Query, queryCount)

	for i := range queries {
		left := rng.Intn(dataSize)
		right := rng.Intn(dataSize)

		if left > right {
			left, right = right, left
		}

		queries[i] = Query{
			Left:  left,
			Right: right,
		}
	}

	start := time.Now()

	totalSum := 0

	for _, query := range queries {
		totalSum += rangequery.RangeSumNaive(
			data,
			query.Left,
			query.Right,
		)
	}

	elapsed := time.Since(start)

	fmt.Println("Размер массива:", dataSize)
	fmt.Println("Количество запросов:", queryCount)
	fmt.Println("Общая сумма результатов:", totalSum)
	fmt.Println("Время выполнения:", elapsed)
}
