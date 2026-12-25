package experiments

import (
	"fmt"
	"math/rand"
	"time"
	"tree-range-lab/rangequery"
)

func Task09() {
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

		queries[i] = Query{Left: left, Right: right}
	}

	startBuild := time.Now()
	prefix := rangequery.BuildPrefix(data)
	buildTime := time.Since(startBuild)

	startPrefix := time.Now()

	prefixTotal := 0
	for _, query := range queries {
		prefixTotal += rangequery.RangeSumPrefix(
			prefix,
			query.Left,
			query.Right,
		)
	}

	prefixTime := time.Since(startPrefix)

	startNaive := time.Now()

	naiveTotal := 0
	for _, query := range queries {
		naiveTotal += rangequery.RangeSumNaive(
			data,
			query.Left,
			query.Right,
		)
	}

	naiveTime := time.Since(startNaive)

	fmt.Println("Размер массива:", dataSize)
	fmt.Println("Количество запросов:", queryCount)
	fmt.Println()

	fmt.Println("Время построения prefix:", buildTime)
	fmt.Println("Время запросов prefix:", prefixTime)
	fmt.Println("Время наивных запросов:", naiveTime)
	fmt.Println()

	fmt.Println("Сумма результатов prefix:", prefixTotal)
	fmt.Println("Сумма результатов naive:", naiveTotal)
	fmt.Println("Результаты совпадают:", prefixTotal == naiveTotal)
}
