package experiments

import (
	"fmt"
	"tree-range-lab/rangequery"
	"tree-range-lab/tree"
)

func Task13() {
	sensorIDs := []int{205, 101, 512, 310, 404}

	var root *tree.Node

	sensors := make(map[int][]int)

	for _, id := range sensorIDs {
		root = tree.Insert(root, id)

		measurements := make([]int, 1200)

		for i := range measurements {
			measurements[i] = (i*17+id*3)%101 - 20
		}

		sensors[id] = measurements
	}

	fmt.Println("=== Анализ датчиков ===")
	fmt.Println("\nИдентификаторы датчиков в отсортированном порядке:")

	tree.Inorder(root)
	fmt.Println()

	sensorID := 310

	fmt.Printf("\nПоиск датчика с ID %d:\n", sensorID)

	node, visited := tree.Search(root, sensorID)

	if node == nil {
		fmt.Println("Датчик не найден.")
		return
	}

	fmt.Printf("Датчик найден: ID = %d\n", node.Key)
	fmt.Printf("Посещено узлов дерева: %d\n", visited)

	data := sensors[sensorID]

	fmt.Printf("Количество измерений: %d\n", len(data))

	prefix := rangequery.BuildPrefix(data)
	fenwick := rangequery.NewFenwickTree(data)
	segment := rangequery.NewSegmentTree(data)
	segmentStats := rangequery.NewSegmentTreeStats(data)

	left, right := 100, 399

	fmt.Printf("\n=== Запрос [%d, %d] до обновления ===\n", left, right)

	naiveSum := ordinarySum(data, left, right)
	prefixSum := rangequery.RangeSumPrefix(prefix, left, right)
	fenwickSum := fenwick.RangeSum(left, right)
	segmentSum := segment.Query(left, right)

	stats := segmentStats.Query(left, right)

	fmt.Printf("Обычный перебор:       %d\n", naiveSum)
	fmt.Printf("Префиксные суммы:      %d\n", prefixSum)
	fmt.Printf("Дерево Фенвика:        %d\n", fenwickSum)
	fmt.Printf("Дерево отрезков:       %d\n", segmentSum)
	fmt.Printf("Минимум:               %d\n", stats.Min)
	fmt.Printf("Максимум:              %d\n", stats.Max)

	fmt.Printf(
		"Все суммы совпадают: %t\n",
		naiveSum == prefixSum &&
			naiveSum == fenwickSum &&
			naiveSum == segmentSum &&
			naiveSum == stats.Sum,
	)

	index := 250
	oldValue := data[index]
	newValue := oldValue + 50
	delta := newValue - oldValue

	fmt.Printf("\n=== Обновление измерения ===\n")
	fmt.Printf(
		"Датчик %d, индекс %d: %d -> %d\n",
		sensorID, index, oldValue, newValue,
	)

	data[index] = newValue

	prefix = rangequery.BuildPrefix(data)

	fenwick.Update(index, delta)

	segment.Update(index, newValue)
	segmentStats.Update(index, newValue)

	fmt.Printf("\n=== Запрос [%d, %d] после обновления ===\n", left, right)

	naiveSum = ordinarySum(data, left, right)
	prefixSum = rangequery.RangeSumPrefix(prefix, left, right)
	fenwickSum = fenwick.RangeSum(left, right)
	segmentSum = segment.Query(left, right)
	stats = segmentStats.Query(left, right)

	fmt.Printf("Обычный перебор:       %d\n", naiveSum)
	fmt.Printf("Префиксные суммы:      %d\n", prefixSum)
	fmt.Printf("Дерево Фенвика:        %d\n", fenwickSum)
	fmt.Printf("Дерево отрезков:       %d\n", segmentSum)
	fmt.Printf("Минимум:               %d\n", stats.Min)
	fmt.Printf("Максимум:              %d\n", stats.Max)

	fmt.Printf(
		"Все суммы совпадают: %t\n",
		naiveSum == prefixSum &&
			naiveSum == fenwickSum &&
			naiveSum == segmentSum &&
			naiveSum == stats.Sum,
	)

	left, right = 0, len(data)-1
	stats = segmentStats.Query(left, right)

	fmt.Printf("\n=== Весь массив [%d, %d] ===\n", left, right)
	fmt.Printf("Количество измерений: %d\n", len(data))
	fmt.Printf("Сумма:                 %d\n", stats.Sum)
	fmt.Printf("Минимум:               %d\n", stats.Min)
	fmt.Printf("Максимум:              %d\n", stats.Max)
}
